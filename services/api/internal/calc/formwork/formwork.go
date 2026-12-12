package formwork

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// OpeningThresholdSqM implements IS 1200 Part 5 rule: openings <= 0.40 m2 are NOT deducted.
	OpeningThresholdSqM = decimalx.D("0.40")
	two                 = decimal.NewFromInt(2)
)

// FormworkResult holds deterministic IS 1200 Part 5 shuttering contact area.
type FormworkResult struct {
	GrossRawSqM decimal.Decimal           `json:"gross_raw_sqm"`
	DeductSqM   decimal.Decimal           `json:"deduct_sqm"`
	NetRawSqM   decimal.Decimal           `json:"net_raw_sqm"`
	BookedSqM   decimal.Decimal           `json:"booked_sqm"`
	Trace       decimalx.CalculationTrace `json:"trace"`
}

// FootingSides calculates vertical base shuttering area 2*(L+B)*h_rect per footing.
func FootingSides(count, lengthM, breadthM, rectHeightM decimal.Decimal) (FormworkResult, error) {
	if count.LessThanOrEqual(decimal.Zero) || lengthM.LessThanOrEqual(decimal.Zero) ||
		breadthM.LessThanOrEqual(decimal.Zero) || rectHeightM.IsNegative() {
		return FormworkResult{}, errors.New("invalid footing formwork dimensions")
	}
	raw := count.Mul(two).Mul(lengthM.Add(breadthM)).Mul(rectHeightM)
	booked := decimalx.Round2(raw)
	trace, err := decimalx.NewTrace("IS1200.P5.FOOTING_SIDES", map[string]any{
		"count": count, "length_m": lengthM, "breadth_m": breadthM, "rect_height_m": rectHeightM,
	}, raw, booked, "m2")
	if err != nil {
		return FormworkResult{}, err
	}
	return FormworkResult{GrossRawSqM: raw, DeductSqM: decimal.Zero, NetRawSqM: raw, BookedSqM: booked, Trace: trace}, nil
}

// ColumnSides calculates perimeter contact shuttering 2*(b+d)*height per column.
func ColumnSides(count, bM, dM, heightM decimal.Decimal) (FormworkResult, error) {
	if count.LessThanOrEqual(decimal.Zero) || bM.LessThanOrEqual(decimal.Zero) ||
		dM.LessThanOrEqual(decimal.Zero) || heightM.LessThanOrEqual(decimal.Zero) {
		return FormworkResult{}, errors.New("invalid column formwork dimensions")
	}
	raw := count.Mul(two).Mul(bM.Add(dM)).Mul(heightM)
	booked := decimalx.Round2(raw)
	trace, err := decimalx.NewTrace("IS1200.P5.COLUMN", map[string]any{
		"count": count, "b_m": bM, "d_m": dM, "height_m": heightM,
	}, raw, booked, "m2")
	if err != nil {
		return FormworkResult{}, err
	}
	return FormworkResult{GrossRawSqM: raw, DeductSqM: decimal.Zero, NetRawSqM: raw, BookedSqM: booked, Trace: trace}, nil
}

// BeamDropRib calculates soffit + two vertical drop sides below slab thickness: [b + 2*(D - t_slab)] * L_clear.
func BeamDropRib(count, clearSpanM, widthM, totalDepthM, slabThicknessM decimal.Decimal) (FormworkResult, error) {
	rib := totalDepthM.Sub(slabThicknessM)
	if count.LessThanOrEqual(decimal.Zero) || clearSpanM.LessThanOrEqual(decimal.Zero) ||
		widthM.LessThanOrEqual(decimal.Zero) || rib.IsNegative() {
		return FormworkResult{}, errors.New("invalid beam drop formwork dimensions")
	}
	raw := count.Mul(widthM.Add(two.Mul(rib))).Mul(clearSpanM)
	booked := decimalx.Round2(raw)
	trace, err := decimalx.NewTrace("IS1200.P5.BEAM_RIB", map[string]any{
		"count": count, "clear_span_m": clearSpanM, "width_m": widthM, "total_depth_m": totalDepthM, "slab_thickness_m": slabThicknessM,
	}, raw, booked, "m2")
	if err != nil {
		return FormworkResult{}, err
	}
	return FormworkResult{GrossRawSqM: raw, DeductSqM: decimal.Zero, NetRawSqM: raw, BookedSqM: booked, Trace: trace}, nil
}

// SlabSoffit calculates clear soffit shuttering deducting ONLY openings > 0.40 m2 (IS 1200 Part 5).
func SlabSoffit(clearSoffitSqM decimal.Decimal, openingsSqM []decimal.Decimal) (FormworkResult, error) {
	if clearSoffitSqM.IsNegative() {
		return FormworkResult{}, errors.New("slab soffit area cannot be negative")
	}
	deduct := decimal.Zero
	for _, op := range openingsSqM {
		if op.GreaterThan(OpeningThresholdSqM) {
			deduct = deduct.Add(op)
		}
	}
	net := clearSoffitSqM.Sub(deduct)
	if net.IsNegative() {
		return FormworkResult{}, errors.New("openings exceed slab soffit area")
	}
	booked := decimalx.Round2(net)
	trace, err := decimalx.NewTrace("IS1200.P5.SLAB_SOFFIT", map[string]any{
		"clear_soffit_sqm": clearSoffitSqM, "openings_sqm": openingsSqM,
	}, net, booked, "m2")
	if err != nil {
		return FormworkResult{}, err
	}
	return FormworkResult{GrossRawSqM: clearSoffitSqM, DeductSqM: deduct, NetRawSqM: net, BookedSqM: booked, Trace: trace}, nil
}
