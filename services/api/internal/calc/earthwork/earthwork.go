package earthwork

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// DefaultWorkingSpaceM implements IS 1200 Part 1 default 600mm clearance when unspecified.
	DefaultWorkingSpaceM = decimalx.D("0.60")
	// InitialLiftM defines IS 1200 Part 1 base excavation lift height (1.50 m).
	InitialLiftM = decimalx.D("1.50")
	two          = decimal.NewFromInt(2)
)

// ExcavationInput describes a foundation pit or trench under IS 1200 Part 1.
type ExcavationInput struct {
	Count                  decimal.Decimal  `json:"count"`
	BaseLengthM            decimal.Decimal  `json:"base_length_m"`
	BaseBreadthM           decimal.Decimal  `json:"base_breadth_m"`
	DepthM                 decimal.Decimal  `json:"depth_m"`
	SpecifiedWorkingSpaceM *decimal.Decimal `json:"specified_working_space_m,omitempty"`
}

// LiftSlice represents volume broken into IS 1200 Part 1 1.5m vertical lift bands.
type LiftSlice struct {
	StageIndex int             `json:"stage_index"` // 0 = initial <=1.5m; 1 = 1.5-3.0m, etc.
	DepthM     decimal.Decimal `json:"depth_m"`
	RawVolM3   decimal.Decimal `json:"raw_vol_m3"`
	BookedM3   decimal.Decimal `json:"booked_m3"`
}

// ExcavationResult holds deterministic excavation volumes and audit trace.
type ExcavationResult struct {
	WorkingSpaceUsedM decimal.Decimal           `json:"working_space_used_m"`
	EffectiveLengthM  decimal.Decimal           `json:"effective_length_m"`
	EffectiveBreadthM decimal.Decimal           `json:"effective_breadth_m"`
	RawTotalM3        decimal.Decimal           `json:"raw_total_m3"`
	BookedTotalM3     decimal.Decimal           `json:"booked_total_m3"`
	InitialLiftM3     decimal.Decimal           `json:"initial_lift_m3"`
	ExtraLiftM3       decimal.Decimal           `json:"extra_lift_m3"`
	LiftSlices        []LiftSlice               `json:"lift_slices"`
	Trace             decimalx.CalculationTrace `json:"trace"`
}

// CalculateExcavation computes IS 1200 Part 1 net pit/trench volume and 1.5m lift slices.
func CalculateExcavation(in ExcavationInput) (ExcavationResult, error) {
	if in.Count.LessThanOrEqual(decimal.Zero) || in.BaseLengthM.LessThanOrEqual(decimal.Zero) ||
		in.BaseBreadthM.LessThanOrEqual(decimal.Zero) || in.DepthM.LessThanOrEqual(decimal.Zero) {
		return ExcavationResult{}, errors.New("excavation dimensions and count must be positive")
	}

	w := DefaultWorkingSpaceM
	if in.SpecifiedWorkingSpaceM != nil {
		if in.SpecifiedWorkingSpaceM.IsNegative() {
			return ExcavationResult{}, errors.New("working space cannot be negative")
		}
		w = *in.SpecifiedWorkingSpaceM
	}

	effL := in.BaseLengthM.Add(two.Mul(w))
	effB := in.BaseBreadthM.Add(two.Mul(w))
	planArea := in.Count.Mul(effL).Mul(effB)

	remaining := in.DepthM
	stage := 0
	var slices []LiftSlice
	rawTotal := decimal.Zero
	initialLift := decimal.Zero
	extraLift := decimal.Zero

	for remaining.GreaterThan(decimal.Zero) {
		sliceDepth := remaining
		if sliceDepth.GreaterThan(InitialLiftM) {
			sliceDepth = InitialLiftM
		}
		vol := planArea.Mul(sliceDepth)
		slices = append(slices, LiftSlice{
			StageIndex: stage,
			DepthM:     sliceDepth,
			RawVolM3:   vol,
			BookedM3:   decimalx.Round2(vol),
		})
		rawTotal = rawTotal.Add(vol)
		if stage == 0 {
			initialLift = initialLift.Add(vol)
		} else {
			extraLift = extraLift.Add(vol)
		}
		remaining = remaining.Sub(sliceDepth)
		stage++
	}

	booked := decimalx.Round2(rawTotal)
	trace, err := decimalx.NewTrace("IS1200.P1.EXCAVATION", in, rawTotal, booked, "m3")
	if err != nil {
		return ExcavationResult{}, err
	}

	return ExcavationResult{
		WorkingSpaceUsedM: w,
		EffectiveLengthM:  effL,
		EffectiveBreadthM: effB,
		RawTotalM3:        rawTotal,
		BookedTotalM3:     booked,
		InitialLiftM3:     decimalx.Round2(initialLift),
		ExtraLiftM3:       decimalx.Round2(extraLift),
		LiftSlices:        slices,
		Trace:             trace,
	}, nil
}

// BackfillInput defines buried substructure volumes to deduct from total excavated volume.
type BackfillInput struct {
	ExcavatedRawM3      decimal.Decimal `json:"excavated_raw_m3"`
	BuriedPCCRawM3      decimal.Decimal `json:"buried_pcc_raw_m3"`
	BuriedFootingRawM3  decimal.Decimal `json:"buried_footing_raw_m3"`
	BuriedNeckColRawM3  decimal.Decimal `json:"buried_neck_col_raw_m3"`
	BuriedMasonryRawM3  decimal.Decimal `json:"buried_masonry_raw_m3"`
	PlinthReuseTargetM3 decimal.Decimal `json:"plinth_reuse_target_m3"`
}

// BackfillResult returns IS 1200 Part 1 backfilling and surplus disposal volumes.
type BackfillResult struct {
	BuriedTotalRawM3  decimal.Decimal           `json:"buried_total_raw_m3"`
	BackfillRawM3     decimal.Decimal           `json:"backfill_raw_m3"`
	BackfillBookedM3  decimal.Decimal           `json:"backfill_booked_m3"`
	DisposalRawM3     decimal.Decimal           `json:"disposal_raw_m3"`
	DisposalBookedM3  decimal.Decimal           `json:"disposal_booked_m3"`
	Trace             decimalx.CalculationTrace `json:"trace"`
}

// CalculateBackfillAndDisposal computes net trench backfill and surplus earth disposal.
func CalculateBackfillAndDisposal(in BackfillInput) (BackfillResult, error) {
	buried := in.BuriedPCCRawM3.Add(in.BuriedFootingRawM3).Add(in.BuriedNeckColRawM3).Add(in.BuriedMasonryRawM3)
	if buried.GreaterThan(in.ExcavatedRawM3) {
		return BackfillResult{}, errors.New("buried substructure volume cannot exceed excavated volume")
	}
	backfillRaw := in.ExcavatedRawM3.Sub(buried)
	disposalRaw := in.ExcavatedRawM3.Sub(backfillRaw).Sub(in.PlinthReuseTargetM3)
	if disposalRaw.IsNegative() {
		disposalRaw = decimal.Zero
	}

	backfillBooked := decimalx.Round2(backfillRaw)
	disposalBooked := decimalx.Round2(disposalRaw)
	trace, err := decimalx.NewTrace("IS1200.P1.BACKFILL", in, backfillRaw, backfillBooked, "m3")
	if err != nil {
		return BackfillResult{}, err
	}

	return BackfillResult{
		BuriedTotalRawM3: buried,
		BackfillRawM3:    backfillRaw,
		BackfillBookedM3: backfillBooked,
		DisposalRawM3:    disposalRaw,
		DisposalBookedM3: disposalBooked,
		Trace:            trace,
	}, nil
}
