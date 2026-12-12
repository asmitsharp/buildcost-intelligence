package masonry

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// OpeningThresholdSqM implements IS 1200 Part 3: openings <= 0.10 m2 are NOT deducted.
	OpeningThresholdSqM = decimalx.D("0.10")
	// HalfBrickThresholdM distinguishes 115mm half-brick walls (m2) from >= 230mm full walls (m3).
	HalfBrickThresholdM = decimalx.D("0.15")
	half                = decimalx.D("0.5")
)

// MasonryOpening describes an opening inside a masonry wall.
type MasonryOpening struct {
	Tag     string          `json:"tag"`
	WidthM  decimal.Decimal `json:"width_m"`
	HeightM decimal.Decimal `json:"height_m"`
}

// MasonryResult captures gross, deducted, and net IS 1200 Part 3 masonry quantities.
type MasonryResult struct {
	NetLengthM decimal.Decimal           `json:"net_length_m"`
	GrossRaw   decimal.Decimal           `json:"gross_raw"`
	DeductRaw  decimal.Decimal           `json:"deduct_raw"`
	NetRaw     decimal.Decimal           `json:"net_raw"`
	Booked     decimal.Decimal           `json:"booked"`
	Unit       string                    `json:"unit"` // m3 for >= 230mm, m2 for half-brick
	Trace      decimalx.CalculationTrace `json:"trace"`
}

// CentreLineInput specifies inputs for the IS 1200 Centre-Line Method.
type CentreLineInput struct {
	GrossCentreLineM decimal.Decimal  `json:"gross_centre_line_m"`
	WallThicknessM   decimal.Decimal  `json:"wall_thickness_m"`
	WallHeightM      decimal.Decimal  `json:"wall_height_m"`
	TJunctionCount   int              `json:"t_junction_count"`
	CrossJunctionCnt int              `json:"cross_junction_count"`
	Openings         []MasonryOpening `json:"openings,omitempty"`
}

// CalculateCentreLine implements L_net = L_cl - 0.5*n_T*t - n_cross*t and deducts openings > 0.10 m2.
func CalculateCentreLine(in CentreLineInput) (MasonryResult, error) {
	if in.GrossCentreLineM.LessThanOrEqual(decimal.Zero) || in.WallThicknessM.LessThanOrEqual(decimal.Zero) ||
		in.WallHeightM.LessThanOrEqual(decimal.Zero) || in.TJunctionCount < 0 || in.CrossJunctionCnt < 0 {
		return MasonryResult{}, errors.New("invalid centre-line masonry dimensions")
	}
	tDed := half.Mul(decimal.NewFromInt(int64(in.TJunctionCount))).Mul(in.WallThicknessM)
	xDed := decimal.NewFromInt(int64(in.CrossJunctionCnt)).Mul(in.WallThicknessM)
	netLen := in.GrossCentreLineM.Sub(tDed).Sub(xDed)
	if netLen.LessThanOrEqual(decimal.Zero) {
		return MasonryResult{}, errors.New("net wall length must be positive")
	}

	return computeMasonryQuantities("IS1200.P3.CENTRE_LINE", in, netLen, in.WallThicknessM, in.WallHeightM, in.Openings)
}

// LongShortWallInput computes the exact Long-Wall / Short-Wall Method for orthogonal bays.
type LongShortWallInput struct {
	LongWallCentreLengthsM  []decimal.Decimal `json:"long_wall_centre_lengths_m"`
	ShortWallCentreLengthsM []decimal.Decimal `json:"short_wall_centre_lengths_m"`
	WallThicknessM          decimal.Decimal   `json:"wall_thickness_m"`
	WallHeightM             decimal.Decimal   `json:"wall_height_m"`
	Openings                []MasonryOpening  `json:"openings,omitempty"`
}

// CalculateLongShortWall sums (L_long_cc + t) + (L_short_cc - t) and reconciles identically with Centre-Line.
func CalculateLongShortWall(in LongShortWallInput) (MasonryResult, error) {
	if in.WallThicknessM.LessThanOrEqual(decimal.Zero) || in.WallHeightM.LessThanOrEqual(decimal.Zero) {
		return MasonryResult{}, errors.New("invalid wall thickness or height")
	}
	netLen := decimal.Zero
	for _, l := range in.LongWallCentreLengthsM {
		netLen = netLen.Add(l.Add(in.WallThicknessM))
	}
	for _, s := range in.ShortWallCentreLengthsM {
		inToIn := s.Sub(in.WallThicknessM)
		if inToIn.IsNegative() {
			return MasonryResult{}, errors.New("short wall in-to-in length negative")
		}
		netLen = netLen.Add(inToIn)
	}
	return computeMasonryQuantities("IS1200.P3.LONG_SHORT_WALL", in, netLen, in.WallThicknessM, in.WallHeightM, in.Openings)
}

func computeMasonryQuantities(formulaID string, rawInput any, netLen, thickness, height decimal.Decimal, openings []MasonryOpening) (MasonryResult, error) {
	isHalfBrick := thickness.LessThan(HalfBrickThresholdM)
	unit := "m3"
	gross := netLen.Mul(thickness).Mul(height)
	if isHalfBrick {
		unit = "m2"
		gross = netLen.Mul(height)
	}

	deduct := decimal.Zero
	for _, op := range openings {
		area := op.WidthM.Mul(op.HeightM)
		if area.GreaterThan(OpeningThresholdSqM) {
			if isHalfBrick {
				deduct = deduct.Add(area)
			} else {
				deduct = deduct.Add(area.Mul(thickness))
			}
		}
	}

	net := gross.Sub(deduct)
	if net.IsNegative() {
		return MasonryResult{}, errors.New("opening deductions exceed gross masonry")
	}
	booked := decimalx.Round2(net)
	trace, err := decimalx.NewTrace(formulaID, rawInput, net, booked, unit)
	if err != nil {
		return MasonryResult{}, err
	}

	return MasonryResult{
		NetLengthM: netLen,
		GrossRaw:   gross,
		DeductRaw:  deduct,
		NetRaw:     net,
		Booked:     booked,
		Unit:       unit,
		Trace:      trace,
	}, nil
}
