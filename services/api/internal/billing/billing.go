package billing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// SlabCode classifies the 4 locked built-up area slabs (DEC-01).
type SlabCode string

const (
	SlabUpTo1500   SlabCode = "UP_TO_1500"
	Slab1501To3000 SlabCode = "1501_TO_3000"
	Slab3001To5000 SlabCode = "3001_TO_5000"
	SlabAbove5000  SlabCode = "ABOVE_5000"
)

// Settings models billing_settings governing slab pricing, Razorpay, and DEC-03 GST toggle.
type Settings struct {
	GSTEnabled       bool                         `json:"gst_enabled"`
	CompanyLegalName string                       `json:"company_legal_name"`
	CompanyGSTIN     string                       `json:"company_gstin,omitempty"`
	CompanyStateCode string                       `json:"company_state_code"` // e.g. "09" UP
	DefaultSACCode   string                       `json:"default_sac_code"`   // e.g. "998349"
	GSTRatePct       decimal.Decimal              `json:"gst_rate_pct"`       // e.g. 18.00
	TierFees         map[SlabCode]map[string]decimal.Decimal `json:"tier_fees"`
	Above5000PerSqFt decimal.Decimal              `json:"above_5000_per_sqft"`
}

// DefaultSettings returns V1 defaults: GST disabled until registration, DEC-01 area slabs.
func DefaultSettings() Settings {
	return Settings{
		GSTEnabled:       false,
		CompanyLegalName: "BuildCost Intelligence",
		CompanyStateCode: "09",
		DefaultSACCode:   "998349",
		GSTRatePct:       decimalx.D("18.00"),
		Above5000PerSqFt: decimalx.D("1.50"),
		TierFees: map[SlabCode]map[string]decimal.Decimal{
			SlabUpTo1500: {
				"TIER_1_RATE_SCOPE": decimalx.D("1299.00"),
				"TIER_2_ARCH_QTY":   decimalx.D("2499.00"),
				"TIER_3_FULL_BBS":   decimalx.D("3499.00"),
				"SERVICE_2A_ARCH":   decimalx.D("2999.00"),
				"SERVICE_2B_FULL":   decimalx.D("3999.00"),
			},
			Slab1501To3000: {
				"TIER_1_RATE_SCOPE": decimalx.D("1799.00"),
				"TIER_2_ARCH_QTY":   decimalx.D("3499.00"),
				"TIER_3_FULL_BBS":   decimalx.D("4999.00"),
				"SERVICE_2A_ARCH":   decimalx.D("4299.00"),
				"SERVICE_2B_FULL":   decimalx.D("5499.00"),
			},
			Slab3001To5000: {
				"TIER_1_RATE_SCOPE": decimalx.D("2499.00"),
				"TIER_2_ARCH_QTY":   decimalx.D("4999.00"),
				"TIER_3_FULL_BBS":   decimalx.D("6999.00"),
				"SERVICE_2A_ARCH":   decimalx.D("5999.00"),
				"SERVICE_2B_FULL":   decimalx.D("7499.00"),
			},
		},
	}
}

// QuoteBreakdown holds fee, tax mode, CGST/SGST vs IGST split, and document kind.
type QuoteBreakdown struct {
	AreaSlab     SlabCode        `json:"area_slab"`
	Tier         string          `json:"tier"`
	BaseFeeINR   decimal.Decimal `json:"base_fee_inr"`
	GSTApplied   bool            `json:"gst_applied"`
	DocumentKind string          `json:"document_kind"` // BILL_OF_SUPPLY | TAX_INVOICE
	SACCode      string          `json:"sac_code,omitempty"`
	GSTRatePct   decimal.Decimal `json:"gst_rate_pct"`
	CGSTINR      decimal.Decimal `json:"cgst_inr"`
	SGSTINR      decimal.Decimal `json:"sgst_inr"`
	IGSTINR      decimal.Decimal `json:"igst_inr"`
	TotalGSTINR  decimal.Decimal `json:"total_gst_inr"`
	TotalFeeINR  decimal.Decimal `json:"total_fee_inr"`
}

// ResolveSlab maps built-up area in sq ft to the exact DEC-01 slab.
func ResolveSlab(areaSqFt decimal.Decimal) (SlabCode, error) {
	if areaSqFt.LessThanOrEqual(decimal.Zero) {
		return "", errors.New("built-up area must be positive")
	}
	if areaSqFt.LessThanOrEqual(decimal.NewFromInt(1500)) {
		return SlabUpTo1500, nil
	}
	if areaSqFt.LessThanOrEqual(decimal.NewFromInt(3000)) {
		return Slab1501To3000, nil
	}
	if areaSqFt.LessThanOrEqual(decimal.NewFromInt(5000)) {
		return Slab3001To5000, nil
	}
	return SlabAbove5000, nil
}

// CalculateServiceQuote deterministically computes flat area-slab fee + configurable GST (DEC-03).
func CalculateServiceQuote(settings Settings, areaSqFt decimal.Decimal, tier string, customerStateCode string) (QuoteBreakdown, error) {
	slab, err := ResolveSlab(areaSqFt)
	if err != nil {
		return QuoteBreakdown{}, err
	}

	var baseFee decimal.Decimal
	if slab == SlabAbove5000 {
		baseSlabFees, ok := settings.TierFees[Slab3001To5000]
		if !ok {
			return QuoteBreakdown{}, errors.New("missing base slab configuration for >5000 sq ft calculation")
		}
		f, ok := baseSlabFees[tier]
		if !ok {
			return QuoteBreakdown{}, fmt.Errorf("unknown tier %q", tier)
		}
		extraSqFt := areaSqFt.Sub(decimal.NewFromInt(5000))
		baseFee = decimalx.Round2(f.Add(extraSqFt.Mul(settings.Above5000PerSqFt)))
	} else {
		fees, ok := settings.TierFees[slab]
		if !ok {
			return QuoteBreakdown{}, fmt.Errorf("missing slab fees for %s", slab)
		}
		f, ok := fees[tier]
		if !ok {
			return QuoteBreakdown{}, fmt.Errorf("unknown tier %q", tier)
		}
		baseFee = decimalx.Round2(f)
	}

	out := QuoteBreakdown{
		AreaSlab:     slab,
		Tier:         tier,
		BaseFeeINR:   baseFee,
		GSTApplied:   settings.GSTEnabled,
		DocumentKind: "BILL_OF_SUPPLY",
		GSTRatePct:   decimal.Zero,
		TotalFeeINR:  baseFee,
	}

	if settings.GSTEnabled {
		hundred := decimal.NewFromInt(100)
		two := decimal.NewFromInt(2)
		out.DocumentKind = "TAX_INVOICE"
		out.SACCode = settings.DefaultSACCode
		out.GSTRatePct = settings.GSTRatePct
		totalTax := decimalx.Round2(baseFee.Mul(settings.GSTRatePct).Div(hundred))
		if customerStateCode != "" && customerStateCode == settings.CompanyStateCode {
			halfTax := decimalx.Round2(totalTax.Div(two))
			out.CGSTINR = halfTax
			out.SGSTINR = totalTax.Sub(halfTax)
		} else {
			out.IGSTINR = totalTax
		}
		out.TotalGSTINR = totalTax
		out.TotalFeeINR = baseFee.Add(totalTax)
	}

	return out, nil
}

// VerifyRazorpaySignature validates Razorpay HMAC-SHA256 signature on payment checkout or webhook payloads.
func VerifyRazorpaySignature(payload string, signature string, secret string) bool {
	if secret == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
