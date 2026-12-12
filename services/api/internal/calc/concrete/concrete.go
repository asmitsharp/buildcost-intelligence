package concrete

import (
	"errors"
	"fmt"
	"strings"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// OpeningDeductThresholdSqM implements IS 1200 Part 2 rule: openings <= 0.10 m2 are not deducted.
	OpeningDeductThresholdSqM = decimalx.D("0.10")
	// EmbeddedEndThresholdSqM implements IS 1200 Part 2 rule: ends of dissimilar materials <= 0.05 m2 ignored.
	EmbeddedEndThresholdSqM = decimalx.D("0.05")
	// MinCementM25ModerateKg implements IS 456:2000 Table 5 minimum cement content (300 kg/m3) for M25.
	MinCementM25ModerateKg = decimalx.D("300")
	// CPWDDARCementM25Kg implements CPWD DAR baseline cement content (330 kg/m3) for M25 Design Mix.
	CPWDDARCementM25Kg = decimalx.D("330")
	three              = decimal.NewFromInt(3)
)

// MixValidationResult checks IS 456:2000 Clause 9.3 compliance for a concrete line.
type MixValidationResult struct {
	Grade                  string          `json:"grade"`
	Valid                  bool            `json:"valid"`
	ViolationCode          string          `json:"violation_code,omitempty"`
	Message                string          `json:"message"`
	BaselineCementKgPerCum decimal.Decimal `json:"baseline_cement_kg_per_cum"`
}

// ValidateConcreteMix enforces IS 456:2000 Clause 9.3: nominal mix capped at M20; M25+ strictly Design Mix.
func ValidateConcreteMix(grade string, claimedNominal bool, cementKgPerCum *decimal.Decimal) MixValidationResult {
	g := strings.ToUpper(strings.TrimSpace(grade))
	switch g {
	case "PCC 1:4:8", "1:4:8", "M7.5":
		return MixValidationResult{Grade: g, Valid: true, Message: "PCC nominal mix valid", BaselineCementKgPerCum: decimalx.D("170")}
	case "M15", "1:2:4":
		return MixValidationResult{Grade: g, Valid: true, Message: "Nominal M15 valid under IS 456", BaselineCementKgPerCum: decimalx.D("320")}
	case "M20", "1:1.5:3":
		return MixValidationResult{Grade: "M20", Valid: true, Message: "M20 is highest nominal mix grade permitted per IS 456:2000 Cl 9.3", BaselineCementKgPerCum: decimalx.D("400")}
	case "M25", "M30", "M35", "M40":
		if claimedNominal {
			return MixValidationResult{
				Grade:                  g,
				Valid:                  false,
				ViolationCode:          "MAT-SPEC-MISMATCH",
				Message:                fmt.Sprintf("IS 456:2000 Clause 9.3 prohibits nominal mixes (e.g. 1:1:2) for %s; Design Mix per IS 10262 required", g),
				BaselineCementKgPerCum: CPWDDARCementM25Kg,
			}
		}
		baseline := CPWDDARCementM25Kg
		if cementKgPerCum != nil {
			if cementKgPerCum.LessThan(MinCementM25ModerateKg) {
				return MixValidationResult{
					Grade:                  g,
					Valid:                  false,
					ViolationCode:          "MAT-SPEC-MISMATCH",
					Message:                fmt.Sprintf("Cement content %s kg/m3 below IS 456 moderate exposure minimum 300 kg/m3 for %s", cementKgPerCum.String(), g),
					BaselineCementKgPerCum: CPWDDARCementM25Kg,
				}
			}
			baseline = *cementKgPerCum
		}
		return MixValidationResult{Grade: g, Valid: true, Message: "Design Mix compliant with IS 456 / IS 10262", BaselineCementKgPerCum: baseline}
	default:
		return MixValidationResult{Grade: g, Valid: false, ViolationCode: "MAT-SPEC-MISMATCH", Message: "Unrecognized concrete grade"}
	}
}

// TrapezoidalFootingInput defines an isolated sloped/trapezoidal footing.
type TrapezoidalFootingInput struct {
	Count     decimal.Decimal `json:"count"`
	BaseLenM  decimal.Decimal `json:"base_len_m"`
	BaseBrdM  decimal.Decimal `json:"base_brd_m"`
	TopLenM   decimal.Decimal `json:"top_len_m"`
	TopBrdM   decimal.Decimal `json:"top_brd_m"`
	RectHtM   decimal.Decimal `json:"rect_ht_m"`
	TrapHtM   decimal.Decimal `json:"trap_ht_m"`
}

// FootingResult holds rectangular base + sloped frustum concrete volumes.
type FootingResult struct {
	A1SqM     decimal.Decimal           `json:"a1_sqm"`
	A2SqM     decimal.Decimal           `json:"a2_sqm"`
	RectVolM3 decimal.Decimal           `json:"rect_vol_m3"`
	TrapVolM3 decimal.Decimal           `json:"trap_vol_m3"`
	RawVolM3  decimal.Decimal           `json:"raw_vol_m3"`
	BookedM3  decimal.Decimal           `json:"booked_m3"`
	Trace     decimalx.CalculationTrace `json:"trace"`
}

// CalculateTrapezoidalFooting implements exact frustum volume V = A1*h_rect + (h_trap/3)*(A1 + A2 + sqrt(A1*A2)).
func CalculateTrapezoidalFooting(in TrapezoidalFootingInput) (FootingResult, error) {
	if in.Count.LessThanOrEqual(decimal.Zero) || in.BaseLenM.LessThanOrEqual(decimal.Zero) ||
		in.BaseBrdM.LessThanOrEqual(decimal.Zero) || in.TopLenM.LessThanOrEqual(decimal.Zero) ||
		in.TopBrdM.LessThanOrEqual(decimal.Zero) || in.RectHtM.IsNegative() || in.TrapHtM.IsNegative() {
		return FootingResult{}, errors.New("invalid footing dimensions")
	}

	a1 := in.BaseLenM.Mul(in.BaseBrdM)
	a2 := in.TopLenM.Mul(in.TopBrdM)
	sqrtProd, err := decimalx.Sqrt(a1.Mul(a2), 8)
	if err != nil {
		return FootingResult{}, err
	}

	vRect := a1.Mul(in.RectHtM)
	vTrap := in.TrapHtM.Mul(a1.Add(a2).Add(sqrtProd)).DivRound(three, 8)
	raw := in.Count.Mul(vRect.Add(vTrap))
	booked := decimalx.Round2(raw)

	trace, err := decimalx.NewTrace("IS1200.P2.TRAPEZOIDAL_FOOTING", in, raw, booked, "m3")
	if err != nil {
		return FootingResult{}, err
	}

	return FootingResult{
		A1SqM:     a1,
		A2SqM:     a2,
		RectVolM3: in.Count.Mul(vRect),
		TrapVolM3: in.Count.Mul(vTrap),
		RawVolM3:  raw,
		BookedM3:  booked,
		Trace:     trace,
	}, nil
}

// VoidOpening defines a cutout or embedded end inside a concrete member.
type VoidOpening struct {
	AreaSqM   decimal.Decimal `json:"area_sqm"`
	ThicknessM decimal.Decimal `json:"thickness_m"`
	IsEmbeddedEnd bool        `json:"is_embedded_end"`
}

// RectangularInput defines a PCC bed, column, beam, or slab element.
type RectangularInput struct {
	Count    decimal.Decimal `json:"count"`
	LengthM  decimal.Decimal `json:"length_m"`
	BreadthM decimal.Decimal `json:"breadth_m"`
	HeightM  decimal.Decimal `json:"height_m"`
	Voids    []VoidOpening   `json:"voids,omitempty"`
}

// RectangularResult holds gross, deducted, and net IS 1200 Part 2 concrete volume.
type RectangularResult struct {
	GrossRawM3 decimal.Decimal           `json:"gross_raw_m3"`
	DeductRawM3 decimal.Decimal          `json:"deduct_raw_m3"`
	NetRawM3   decimal.Decimal           `json:"net_raw_m3"`
	BookedM3   decimal.Decimal           `json:"booked_m3"`
	Trace      decimalx.CalculationTrace `json:"trace"`
}

// CalculateRectangularConcrete computes IS 1200 Part 2 volume ignoring reinforcement and small openings <= 0.10 m2.
func CalculateRectangularConcrete(formulaID string, in RectangularInput) (RectangularResult, error) {
	if in.Count.LessThanOrEqual(decimal.Zero) || in.LengthM.LessThanOrEqual(decimal.Zero) ||
		in.BreadthM.LessThanOrEqual(decimal.Zero) || in.HeightM.LessThanOrEqual(decimal.Zero) {
		return RectangularResult{}, errors.New("rectangular concrete dimensions must be positive")
	}

	gross := in.Count.Mul(in.LengthM).Mul(in.BreadthM).Mul(in.HeightM)
	deduct := decimal.Zero
	for _, v := range in.Voids {
		threshold := OpeningDeductThresholdSqM
		if v.IsEmbeddedEnd {
			threshold = EmbeddedEndThresholdSqM
		}
		if v.AreaSqM.GreaterThan(threshold) {
			deduct = deduct.Add(v.AreaSqM.Mul(v.ThicknessM))
		}
	}
	net := gross.Sub(deduct)
	if net.IsNegative() {
		return RectangularResult{}, errors.New("deductions exceed gross concrete volume")
	}
	booked := decimalx.Round2(net)
	trace, err := decimalx.NewTrace(formulaID, in, net, booked, "m3")
	if err != nil {
		return RectangularResult{}, err
	}

	return RectangularResult{
		GrossRawM3:  gross,
		DeductRawM3: deduct,
		NetRawM3:    net,
		BookedM3:    booked,
		Trace:       trace,
	}, nil
}

// BeamDropSpec describes a beam intersecting a continuous slab under RULE-CONC-JUNC.
type BeamDropSpec struct {
	Count         decimal.Decimal `json:"count"`
	ClearSpanM    decimal.Decimal `json:"clear_span_m"`
	WidthM        decimal.Decimal `json:"width_m"`
	TotalDepthM   decimal.Decimal `json:"total_depth_m"`
}

// JunctionInput enforces Slab-Continuous + Rib-Beam + Clear-Column deduction hierarchy.
type JunctionInput struct {
	SlabGrossAreaSqM decimal.Decimal  `json:"slab_gross_area_sqm"`
	SlabThicknessM   decimal.Decimal  `json:"slab_thickness_m"`
	Beams            []BeamDropSpec   `json:"beams"`
	Columns          []RectangularInput `json:"columns"` // clear height up to upper slab soffit
}

// JunctionResult returns zero-overlap structural concrete volumes.
type JunctionResult struct {
	SlabRawM3    decimal.Decimal `json:"slab_raw_m3"`
	BeamsRawM3   decimal.Decimal `json:"beams_raw_m3"`
	ColumnsRawM3 decimal.Decimal `json:"columns_raw_m3"`
	TotalBookedM3 decimal.Decimal `json:"total_booked_m3"`
}

// CalculateJunctionHierarchy executes RULE-CONC-JUNC preventing column-beam-slab double counting.
func CalculateJunctionHierarchy(in JunctionInput) (JunctionResult, error) {
	if in.SlabGrossAreaSqM.IsNegative() || in.SlabThicknessM.IsNegative() {
		return JunctionResult{}, errors.New("slab dimensions cannot be negative")
	}
	slabVol := in.SlabGrossAreaSqM.Mul(in.SlabThicknessM)
	beamsVol := decimal.Zero
	for _, b := range in.Beams {
		ribDepth := b.TotalDepthM.Sub(in.SlabThicknessM)
		if ribDepth.IsNegative() {
			return JunctionResult{}, errors.New("beam total depth cannot be less than slab thickness")
		}
		beamsVol = beamsVol.Add(b.Count.Mul(b.ClearSpanM).Mul(b.WidthM).Mul(ribDepth))
	}
	colsVol := decimal.Zero
	for _, c := range in.Columns {
		res, err := CalculateRectangularConcrete("IS1200.P2.COLUMN_CLEAR", c)
		if err != nil {
			return JunctionResult{}, err
		}
		colsVol = colsVol.Add(res.NetRawM3)
	}
	totalRaw := slabVol.Add(beamsVol).Add(colsVol)
	return JunctionResult{
		SlabRawM3:     slabVol,
		BeamsRawM3:    beamsVol,
		ColumnsRawM3:  colsVol,
		TotalBookedM3: decimalx.Round2(totalRaw),
	}, nil
}
