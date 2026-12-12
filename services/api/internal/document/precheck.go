package document

import "strings"

// Category identifies customer-submitted document classifications.
type Category string

const (
	CatContractorQuote Category = "CONTRACTOR_QUOTE"
	CatContractorBOQ   Category = "CONTRACTOR_BOQ"
	CatArchDrawing     Category = "ARCH_DRAWING"
	CatStructDrawing   Category = "STRUCT_DRAWING"
	CatSpecification   Category = "SPECIFICATION"
	CatOther           Category = "OTHER"
)

// DocumentInput summarizes an uploaded file revision for instant automated pre-check.
type DocumentInput struct {
	RevisionID      string   `json:"revision_id"`
	Filename        string   `json:"filename"`
	Category        Category `json:"category"`
	MimeType        string   `json:"mime_type"`
	FileSizeBytes   int64    `json:"file_size_bytes"`
	IsReadable      bool     `json:"is_readable"`
	CorruptReason   string   `json:"corrupt_reason,omitempty"`
	HasVectorScale  bool     `json:"has_vector_scale,omitempty"`
	PageCount       int      `json:"page_count,omitempty"`
}

// PrecheckDefect documents why a submitted file failed automated pre-check.
type PrecheckDefect struct {
	RevisionID string `json:"revision_id"`
	Filename   string `json:"filename"`
	Reason     string `json:"reason"`
}

// PrecheckResult captures instant tier auto-assignment and file readability outcome.
type PrecheckResult struct {
	Passed             bool             `json:"passed"`
	AssignedTier       string           `json:"assigned_tier,omitempty"`
	Defects            []PrecheckDefect `json:"defects,omitempty"`
	NeedsScaleCalib    bool             `json:"needs_scale_calibration"`
	ScopeSummary       string           `json:"scope_summary"`
}

// RunAutomatedPrecheck validates uploaded files and deterministically locks the Audit Depth Tier.
func RunAutomatedPrecheck(service string, docs []DocumentInput) PrecheckResult {
	if len(docs) == 0 {
		return PrecheckResult{
			Passed: false,
			Defects: []PrecheckDefect{{
				Filename: "(none)",
				Reason:   "at least one project document is required before pre-check",
			}},
		}
	}

	var defects []PrecheckDefect
	hasQuoteOrBOQ := false
	hasArch := false
	hasStruct := false
	needsScale := false

	for _, d := range docs {
		if d.FileSizeBytes <= 0 || !d.IsReadable {
			reason := d.CorruptReason
			if strings.TrimSpace(reason) == "" {
				reason = "file is unreadable, encrypted, or corrupt"
			}
			defects = append(defects, PrecheckDefect{
				RevisionID: d.RevisionID,
				Filename:   d.Filename,
				Reason:     reason,
			})
			continue
		}

		switch d.Category {
		case CatContractorQuote, CatContractorBOQ:
			hasQuoteOrBOQ = true
		case CatArchDrawing:
			hasArch = true
			if !d.HasVectorScale {
				needsScale = true
			}
		case CatStructDrawing:
			hasStruct = true
			if !d.HasVectorScale {
				needsScale = true
			}
		}
	}

	if len(defects) > 0 {
		return PrecheckResult{
			Passed:  false,
			Defects: defects,
		}
	}

	switch service {
	case "SERVICE_1_AUDIT":
		if !hasQuoteOrBOQ {
			return PrecheckResult{
				Passed: false,
				Defects: []PrecheckDefect{{
					Filename: "(missing)",
					Reason:   "Service 1 Contractor Audit requires at least one Contractor Quotation or BOQ file",
				}},
			}
		}
		if hasArch && hasStruct {
			return PrecheckResult{
				Passed:          true,
				AssignedTier:    "TIER_3_FULL_BBS",
				NeedsScaleCalib: needsScale,
				ScopeSummary:    "Tier 3 Full Architectural + Structural BBS Quantity, Rate & Scope Audit",
			}
		}
		if hasArch {
			return PrecheckResult{
				Passed:          true,
				AssignedTier:    "TIER_2_ARCH_QTY",
				NeedsScaleCalib: needsScale,
				ScopeSummary:    "Tier 2 Architectural Quantity, Rate & Scope Audit (steel via indicative allowance)",
			}
		}
		return PrecheckResult{
			Passed:       true,
			AssignedTier: "TIER_1_RATE_SCOPE",
			ScopeSummary: "Tier 1 Quotation Rate, Arithmetic & Scope Completeness Audit (no drawings provided)",
		}

	case "SERVICE_2_ESTIMATE":
		if !hasArch {
			return PrecheckResult{
				Passed: false,
				Defects: []PrecheckDefect{{
					Filename: "(missing)",
					Reason:   "Service 2 Drawing-to-BOQ Estimation requires at least one Architectural Plan",
				}},
			}
		}
		if hasStruct {
			return PrecheckResult{
				Passed:          true,
				AssignedTier:    "SERVICE_2B_FULL",
				NeedsScaleCalib: needsScale,
				ScopeSummary:    "Service 2B Complete Drawing-to-BOQ & BBS Cost Estimate",
			}
		}
		return PrecheckResult{
			Passed:          true,
			AssignedTier:    "SERVICE_2A_ARCH",
			NeedsScaleCalib: needsScale,
			ScopeSummary:    "Service 2A Architectural Preliminary QTO & Cost Estimate",
		}

	default:
		return PrecheckResult{
			Passed: false,
			Defects: []PrecheckDefect{{
				Filename: "(service)",
				Reason:   "unrecognized service type",
			}},
		}
	}
}
