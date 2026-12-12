package staging

import (
	"errors"
	"fmt"
	"strings"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// ConfidenceThreshold defines the minimum extraction confidence (0.85) for zero-touch auto-promotion.
var ConfidenceThreshold = decimalx.D("0.85")

// Status tracks staging verification state matching PostgreSQL staging_status enum.
type Status string

const (
	StatusPending            Status = "PENDING"
	StatusAutoHighConfidence Status = "AUTO_HIGH_CONFIDENCE"
	StatusCustomerConfirmed  Status = "CUSTOMER_CONFIRMED"
	StatusAdminEdited        Status = "ADMIN_EDITED"
	StatusRejected           Status = "REJECTED"
)

// StagingRecord represents one parsed candidate row in extracted_staging_records.
type StagingRecord struct {
	ID                 string          `json:"id"`
	DocumentRevisionID string          `json:"document_revision_id"`
	RecordKind         string          `json:"record_kind"` // BOQ_ROW | DIMENSION | OPENING | ELEMENT | SPEC_NOTE
	PageNumber         int             `json:"page_number,omitempty"`
	SourceSheet        string          `json:"source_sheet,omitempty"`
	ItemCode           string          `json:"item_code"`
	WBSCode            string          `json:"wbs_code"`
	Description        string          `json:"description"`
	RawUnit            string          `json:"raw_unit"`
	BrassMode          decimalx.BrassMode `json:"brass_mode,omitempty"`
	Quantity           decimal.Decimal `json:"quantity"`
	RateINR            decimal.Decimal `json:"rate_inr"`
	StatedAmountINR    decimal.Decimal `json:"stated_amount_inr"`
	ConfidenceScore    decimal.Decimal `json:"confidence_score"`
	ConfirmationReason string          `json:"confirmation_reason,omitempty"`
	ReviewStatus       Status          `json:"review_status"`
	ReviewActor        string          `json:"review_actor,omitempty"`
}

// RoutingResult summarizes auto-promoted vs flagged staging items needing customer confirmation.
type RoutingResult struct {
	NeedsUserConfirmation bool            `json:"needs_user_confirmation"`
	AutoPromotedCount     int             `json:"auto_promoted_count"`
	PendingConfirmCount   int             `json:"pending_confirm_count"`
	ReasonCounts          map[string]int  `json:"reason_counts"`
	Records               []StagingRecord `json:"records"`
}

// ConfirmationDecision captures a customer's guided confirmation or edit on a flagged row.
type ConfirmationDecision struct {
	RecordID        string             `json:"record_id"`
	Reject          bool               `json:"reject,omitempty"`
	WBSCode         string             `json:"wbs_code,omitempty"`
	Description     string             `json:"description,omitempty"`
	RawUnit         string             `json:"raw_unit,omitempty"`
	BrassMode       decimalx.BrassMode `json:"brass_mode,omitempty"`
	Quantity        *decimal.Decimal   `json:"quantity,omitempty"`
	RateINR         *decimal.Decimal   `json:"rate_inr,omitempty"`
	StatedAmountINR *decimal.Decimal   `json:"stated_amount_inr,omitempty"`
}

// CalibrateScaleFromPoints deterministically computes pixels-per-meter from a 2-point drawing click
// and real-world length using pure decimal Newton-Raphson sqrt (zero float64).
func CalibrateScaleFromPoints(x1, y1, x2, y2, realLen decimal.Decimal, unit string) (decimal.Decimal, error) {
	if realLen.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("real-world calibration length must be positive")
	}
	meters, canonicalUnit, err := decimalx.ConvertToCanonical(realLen, unit, decimalx.BrassUnknown)
	if err != nil || canonicalUnit != "m" || meters.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("calibration unit must convert cleanly to linear meters (m or ft)")
	}
	dx := x2.Sub(x1)
	dy := y2.Sub(y1)
	distSq := dx.Mul(dx).Add(dy.Mul(dy))
	if distSq.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("calibration points must not be identical")
	}
	pxDist, err := decimalx.Sqrt(distSq, 6)
	if err != nil {
		return decimal.Zero, err
	}
	return decimalx.Round4(pxDist.DivRound(meters, 6)), nil
}

// RouteStagingRecords enforces confidence gating: high-confidence digital rows auto-promote,
// while low-confidence, ambiguous-unit, arithmetic-mismatched, or uncalibrated items pause for customer confirmation.
func RouteStagingRecords(records []StagingRecord, drawingScaleRequired bool, drawingScaleCalibrated bool) RoutingResult {
	out := RoutingResult{
		ReasonCounts: make(map[string]int),
		Records:      make([]StagingRecord, len(records)),
	}
	one := decimal.NewFromInt(1)

	if drawingScaleRequired && !drawingScaleCalibrated {
		out.NeedsUserConfirmation = true
		out.ReasonCounts["SCALE_MISSING"]++
	}

	for i, r := range records {
		rec := r
		if rec.ReviewStatus == StatusCustomerConfirmed || rec.ReviewStatus == StatusAdminEdited || rec.ReviewStatus == StatusRejected {
			out.Records[i] = rec
			continue
		}

		reason := ""
		// 1. Ambiguous regional or blank unit check
		if strings.TrimSpace(rec.RawUnit) == "" {
			reason = "UNIT_AMBIGUOUS"
		} else if _, _, err := decimalx.ConvertToCanonical(rec.Quantity, rec.RawUnit, rec.BrassMode); err != nil {
			reason = "UNIT_AMBIGUOUS"
		}

		// 2. Confidence score check (< 0.85)
		if reason == "" && rec.ConfidenceScore.LessThan(ConfidenceThreshold) {
			reason = "LOW_CONFIDENCE"
		}

		// 3. BOQ line arithmetic check
		if reason == "" && rec.RecordKind == "BOQ_ROW" && rec.StatedAmountINR.GreaterThan(decimal.Zero) {
			calcAmt := decimalx.Round2(rec.Quantity.Mul(rec.RateINR))
			if calcAmt.Sub(rec.StatedAmountINR).Abs().GreaterThan(one) {
				reason = "ARITH_MISMATCH"
			}
		}

		if reason != "" {
			rec.ReviewStatus = StatusPending
			rec.ConfirmationReason = reason
			out.PendingConfirmCount++
			out.NeedsUserConfirmation = true
			out.ReasonCounts[reason]++
		} else {
			rec.ReviewStatus = StatusAutoHighConfidence
			rec.ReviewActor = "SYSTEM"
			rec.ConfirmationReason = ""
			out.AutoPromotedCount++
		}
		out.Records[i] = rec
	}
	return out
}

// ApplyCustomerConfirmations updates flagged records with customer decisions, normalizes to SI units,
// and emits canonical audit.ContractorItem records for deterministic Go computation.
func ApplyCustomerConfirmations(records []StagingRecord, decisions []ConfirmationDecision) ([]StagingRecord, []audit.ContractorItem, error) {
	decByID := make(map[string]ConfirmationDecision, len(decisions))
	for _, d := range decisions {
		decByID[d.RecordID] = d
	}

	updated := make([]StagingRecord, len(records))
	var contractorItems []audit.ContractorItem

	for i, rec := range records {
		if dec, ok := decByID[rec.ID]; ok {
			if dec.Reject {
				rec.ReviewStatus = StatusRejected
				rec.ReviewActor = "CUSTOMER"
				updated[i] = rec
				continue
			}
			if dec.WBSCode != "" {
				rec.WBSCode = dec.WBSCode
			}
			if dec.Description != "" {
				rec.Description = dec.Description
			}
			if dec.RawUnit != "" {
				rec.RawUnit = dec.RawUnit
			}
			if dec.BrassMode != "" {
				rec.BrassMode = dec.BrassMode
			}
			if dec.Quantity != nil {
				rec.Quantity = *dec.Quantity
			}
			if dec.RateINR != nil {
				rec.RateINR = *dec.RateINR
			}
			if dec.StatedAmountINR != nil {
				rec.StatedAmountINR = *dec.StatedAmountINR
			}
			rec.ReviewStatus = StatusCustomerConfirmed
			rec.ReviewActor = "CUSTOMER"
			rec.ConfirmationReason = ""
		} else if rec.ReviewStatus == StatusPending {
			return nil, nil, fmt.Errorf("staging record %s still requires customer confirmation", rec.ID)
		}

		updated[i] = rec
		if rec.ReviewStatus == StatusRejected || rec.RecordKind != "BOQ_ROW" {
			continue
		}

		normQty, normUnit, err := decimalx.ConvertToCanonical(rec.Quantity, rec.RawUnit, rec.BrassMode)
		if err != nil {
			return nil, nil, fmt.Errorf("record %s unit conversion error: %w", rec.ID, err)
		}
		normRate := rec.RateINR
		if normQty.GreaterThan(decimal.Zero) && !normQty.Equal(rec.Quantity) {
			// Preserve total value across unit conversion: rate_canonical = (orig_qty * orig_rate) / norm_qty
			normRate = decimalx.Round2(rec.Quantity.Mul(rec.RateINR).Div(normQty))
		}
		stated := rec.StatedAmountINR
		if stated.IsZero() {
			stated = decimalx.Round2(rec.Quantity.Mul(rec.RateINR))
		}
		contractorItems = append(contractorItems, audit.ContractorItem{
			ItemID:          rec.ItemCode,
			WBSCode:         rec.WBSCode,
			Description:     rec.Description,
			Unit:            normUnit,
			Quantity:        decimalx.Round2(normQty),
			RateINR:         normRate,
			StatedAmountINR: stated,
		})
	}

	return updated, contractorItems, nil
}
