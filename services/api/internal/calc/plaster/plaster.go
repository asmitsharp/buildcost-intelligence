package plaster

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// SmallOpeningLimitSqM implements IS 1200 Part 12 Tier 1 upper bound (<= 0.50 m2 -> zero deduction).
	SmallOpeningLimitSqM = decimalx.D("0.50")
	// LargeOpeningLimitSqM implements IS 1200 Part 12 Tier 2 upper bound (<= 3.00 m2 -> deduct 1 face only).
	LargeOpeningLimitSqM = decimalx.D("3.00")
	two                  = decimal.NewFromInt(2)
)

// PlasterOpening models an opening on plastered walls for exact 3-tier IS 1200 Part 12 evaluation.
type PlasterOpening struct {
	Tag               string          `json:"tag"`
	WidthM            decimal.Decimal `json:"width_m"`
	HeightM           decimal.Decimal `json:"height_m"`
	RevealDepthM      decimal.Decimal `json:"reveal_depth_m"`
	HasSill           bool            `json:"has_sill"`            // true = 4-sided window reveal, false = 3-sided door reveal
	PlasteredFaces    int             `json:"plastered_faces"`     // 1 or 2
	BothFacesSameSpec bool            `json:"both_faces_same_spec"`
}

// PlasterTierAction explains the exact deduction & reveal addition per opening.
type PlasterTierAction struct {
	Tag         string          `json:"tag"`
	AreaSqM     decimal.Decimal `json:"area_sqm"`
	TierApplied string          `json:"tier_applied"`
	DeductSqM   decimal.Decimal `json:"deduct_sqm"`
	RevealAddSqM decimal.Decimal `json:"reveal_add_sqm"`
}

// PlasterResult holds gross, tiered deductions, reveal additions, and net IS 1200 Part 12 area.
type PlasterResult struct {
	GrossSqM    decimal.Decimal           `json:"gross_sqm"`
	DeductSqM   decimal.Decimal           `json:"deduct_sqm"`
	RevealAddSqM decimal.Decimal          `json:"reveal_add_sqm"`
	NetRawSqM   decimal.Decimal           `json:"net_raw_sqm"`
	BookedSqM   decimal.Decimal           `json:"booked_sqm"`
	Actions     []PlasterTierAction       `json:"actions"`
	Trace       decimalx.CalculationTrace `json:"trace"`
}

// CalculateWallPlaster executes the exact 3-tier IS 1200 Part 12 rule.
func CalculateWallPlaster(internalGrossSqM, externalGrossSqM decimal.Decimal, openings []PlasterOpening) (PlasterResult, error) {
	if internalGrossSqM.IsNegative() || externalGrossSqM.IsNegative() {
		return PlasterResult{}, errors.New("gross plaster area cannot be negative")
	}

	gross := internalGrossSqM.Add(externalGrossSqM)
	totalDeduct := decimal.Zero
	totalReveal := decimal.Zero
	var actions []PlasterTierAction

	for _, op := range openings {
		if op.WidthM.LessThanOrEqual(decimal.Zero) || op.HeightM.LessThanOrEqual(decimal.Zero) {
			return PlasterResult{}, errors.New("opening width and height must be positive")
		}
		faces := op.PlasteredFaces
		if faces <= 0 {
			faces = 2
		}
		area := op.WidthM.Mul(op.HeightM)
		ded := decimal.Zero
		rev := decimal.Zero
		var tier string

		switch {
		case area.LessThanOrEqual(SmallOpeningLimitSqM):
			tier = "TIER_1_UP_TO_0.5_SQM"
		case area.LessThanOrEqual(LargeOpeningLimitSqM):
			tier = "TIER_2_0.5_TO_3.0_SQM"
			ded = area
		default:
			tier = "TIER_3_OVER_3.0_SQM"
			ded = area.Mul(decimal.NewFromInt(int64(faces)))
			if op.RevealDepthM.GreaterThan(decimal.Zero) {
				perim := two.Mul(op.HeightM).Add(op.WidthM)
				if op.HasSill {
					perim = perim.Add(op.WidthM)
				}
				rev = perim.Mul(op.RevealDepthM)
			}
		}

		totalDeduct = totalDeduct.Add(ded)
		totalReveal = totalReveal.Add(rev)
		actions = append(actions, PlasterTierAction{
			Tag:          op.Tag,
			AreaSqM:      area,
			TierApplied:  tier,
			DeductSqM:    ded,
			RevealAddSqM: rev,
		})
	}

	net := gross.Sub(totalDeduct).Add(totalReveal)
	if net.IsNegative() {
		return PlasterResult{}, errors.New("net plaster area cannot be negative")
	}
	booked := decimalx.Round2(net)
	trace, err := decimalx.NewTrace("IS1200.P12.WALL_PLASTER", map[string]any{
		"internal_gross_sqm": internalGrossSqM,
		"external_gross_sqm": externalGrossSqM,
		"openings":           openings,
	}, net, booked, "m2")
	if err != nil {
		return PlasterResult{}, err
	}

	return PlasterResult{
		GrossSqM:     gross,
		DeductSqM:    totalDeduct,
		RevealAddSqM: totalReveal,
		NetRawSqM:    net,
		BookedSqM:    booked,
		Actions:      actions,
		Trace:        trace,
	}, nil
}
