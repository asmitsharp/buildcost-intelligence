package rebar

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	steelDivisor = decimalx.D("162.2")
	thousand     = decimal.NewFromInt(1000)
	two          = decimal.NewFromInt(2)
)

// UnitWeightPerMeter computes IS 1200 Part 8 theoretical rebar unit weight w = d^2 / 162.2 kg/m.
func UnitWeightPerMeter(diaMM decimal.Decimal) (decimal.Decimal, error) {
	if diaMM.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("bar diameter must be positive")
	}
	return diaMM.Mul(diaMM).DivRound(steelDivisor, 8), nil
}

// BendDeductionM computes bend deduction in meters for bend angles 45, 90, 135, 180 degrees.
func BendDeductionM(diaMM decimal.Decimal, angleDeg int, count int) (decimal.Decimal, error) {
	if count < 0 || diaMM.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("invalid bend deduction parameters")
	}
	var factor int64
	switch angleDeg {
	case 45:
		factor = 1
	case 90:
		factor = 2
	case 135:
		factor = 3
	case 180:
		factor = 4
	default:
		return decimal.Zero, errors.New("unsupported bend angle; expected 45, 90, 135, or 180")
	}
	diaM := diaMM.Div(thousand)
	return diaM.Mul(decimal.NewFromInt(factor)).Mul(decimal.NewFromInt(int64(count))), nil
}

// BarGroupInput defines a uniform BBS bar group.
type BarGroupInput struct {
	Tag              string          `json:"tag"`
	DiaMM            decimal.Decimal `json:"dia_mm"`
	Count            int             `json:"count"`
	CuttingLengthM   decimal.Decimal `json:"cutting_length_m"`
}

// BarGroupResult returns theoretical mass per IS 1200 Part 8.
type BarGroupResult struct {
	Tag          string                    `json:"tag"`
	UnitWeightKg decimal.Decimal           `json:"unit_weight_kg_per_m"`
	TotalLenM    decimal.Decimal           `json:"total_len_m"`
	RawMassKg    decimal.Decimal           `json:"raw_mass_kg"`
	BookedMassKg decimal.Decimal           `json:"booked_mass_kg"`
	Trace        decimalx.CalculationTrace `json:"trace"`
}

// CalculateBarGroup computes theoretical steel mass for a BBS line item.
func CalculateBarGroup(in BarGroupInput) (BarGroupResult, error) {
	if in.Count <= 0 || in.CuttingLengthM.LessThanOrEqual(decimal.Zero) {
		return BarGroupResult{}, errors.New("bar count and cutting length must be positive")
	}
	uw, err := UnitWeightPerMeter(in.DiaMM)
	if err != nil {
		return BarGroupResult{}, err
	}
	totalLen := decimal.NewFromInt(int64(in.Count)).Mul(in.CuttingLengthM)
	rawMass := totalLen.Mul(uw)
	booked := decimalx.Round2(rawMass)
	trace, err := decimalx.NewTrace("IS1200.P8.BBS_BAR_GROUP", in, rawMass, booked, "kg")
	if err != nil {
		return BarGroupResult{}, err
	}
	return BarGroupResult{
		Tag:          in.Tag,
		UnitWeightKg: uw.Round(4),
		TotalLenM:    totalLen,
		RawMassKg:    rawMass,
		BookedMassKg: booked,
		Trace:        trace,
	}, nil
}

// FootingMeshCuttingLength computes L_bar = (L - 2*cover + 2*upstand) - 2*(2d for 90 deg bends).
func FootingMeshCuttingLength(dimM, coverM, upstandM, diaMM decimal.Decimal) (decimal.Decimal, error) {
	ded, err := BendDeductionM(diaMM, 90, 2)
	if err != nil {
		return decimal.Zero, err
	}
	cut := dimM.Sub(two.Mul(coverM)).Add(two.Mul(upstandM)).Sub(ded)
	if cut.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("computed cutting length is non-positive")
	}
	return cut, nil
}

// StirrupCuttingLength computes closed rectangular stirrup cutting length: 2*(a+b) + 2*(10d) - 3*(2d) - 2*(3d) = 2*(a+b) + 8d.
func StirrupCuttingLength(coreAM, coreBM, diaMM decimal.Decimal) (decimal.Decimal, error) {
	if coreAM.LessThanOrEqual(decimal.Zero) || coreBM.LessThanOrEqual(decimal.Zero) || diaMM.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("invalid stirrup core dimensions")
	}
	diaM := diaMM.Div(thousand)
	return two.Mul(coreAM.Add(coreBM)).Add(decimal.NewFromInt(8).Mul(diaM)), nil
}

// BarCountFromSpan computes floor(clearSpan / spacing) + 1.
func BarCountFromSpan(clearSpanM, spacingM decimal.Decimal) (int, error) {
	if clearSpanM.IsNegative() || spacingM.LessThanOrEqual(decimal.Zero) {
		return 0, errors.New("invalid span or spacing")
	}
	n := clearSpanM.Div(spacingM).Floor().IntPart() + 1
	return int(n), nil
}

// IndicativeBand represents residential steel consumption estimates when structural BBS drawings are absent.
type IndicativeBand struct {
	SeismicZone    string          `json:"seismic_zone"`
	LowKgPerCum    decimal.Decimal `json:"low_kg_per_cum"`
	MidKgPerCum    decimal.Decimal `json:"mid_kg_per_cum"`
	HighKgPerCum   decimal.Decimal `json:"high_kg_per_cum"`
	LowTotalKg     decimal.Decimal `json:"low_total_kg"`
	MidTotalKg     decimal.Decimal `json:"mid_total_kg"`
	HighTotalKg    decimal.Decimal `json:"high_total_kg"`
}

// IndicativeSteelAllowance provides regional Seismic Zone III (Varanasi/Lucknow) vs Zone IV (Patna/Delhi/Gurgaon) bands.
func IndicativeSteelAllowance(seismicZone string, concreteVolCum decimal.Decimal) IndicativeBand {
	low, mid, high := decimalx.D("75"), decimalx.D("85"), decimalx.D("95")
	if seismicZone == "ZONE_IV" {
		low, mid, high = decimalx.D("90"), decimalx.D("102"), decimalx.D("115")
	}
	return IndicativeBand{
		SeismicZone:  seismicZone,
		LowKgPerCum:  low,
		MidKgPerCum:  mid,
		HighKgPerCum: high,
		LowTotalKg:   decimalx.Round2(concreteVolCum.Mul(low)),
		MidTotalKg:   decimalx.Round2(concreteVolCum.Mul(mid)),
		HighTotalKg:  decimalx.Round2(concreteVolCum.Mul(high)),
	}
}
