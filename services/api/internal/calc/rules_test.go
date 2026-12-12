package calc_test

import (
	"testing"
	"time"

	"github.com/buildcost/api/internal/calc/concrete"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/earthwork"
	"github.com/buildcost/api/internal/calc/flooring"
	"github.com/buildcost/api/internal/calc/formwork"
	"github.com/buildcost/api/internal/calc/masonry"
	"github.com/buildcost/api/internal/calc/painting"
	"github.com/buildcost/api/internal/calc/plaster"
	"github.com/buildcost/api/internal/calc/rates"
	"github.com/buildcost/api/internal/calc/rebar"
	"github.com/shopspring/decimal"
)

func TestDecimalxConversionsAndBrassGuard(t *testing.T) {
	_, _, err := decimalx.ConvertToCanonical(decimalx.D("5"), "brass", decimalx.BrassUnknown)
	if err != decimalx.ErrAmbiguousBrassUnit {
		t.Fatalf("expected ErrAmbiguousBrassUnit, got %v", err)
	}
	m3, u, err := decimalx.ConvertToCanonical(decimalx.D("2"), "brass", decimalx.BrassVolume)
	if err != nil || u != "m3" {
		t.Fatalf("unexpected brass volume result: %v %s", err, u)
	}
	assertDecEq(t, "2 brass volume m3", "5.66", decimalx.Round2(m3))

	sqft, u2, err := decimalx.ConvertToCanonical(decimalx.D("1000"), "sq ft", decimalx.BrassUnknown)
	if err != nil || u2 != "m2" {
		t.Fatalf("unexpected sqft result: %v %s", err, u2)
	}
	assertDecEq(t, "1000 sqft in m2", "92.90", decimalx.Round2(sqft))
}

func TestEarthworkExtraLiftStages(t *testing.T) {
	customWS := decimalx.D("0.30")
	res, err := earthwork.CalculateExcavation(earthwork.ExcavationInput{
		Count:                  decimalx.D("1"),
		BaseLengthM:            decimalx.D("2.00"),
		BaseBreadthM:           decimalx.D("2.00"),
		DepthM:                 decimalx.D("2.40"),
		SpecifiedWorkingSpaceM: &customWS,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Effective pit = 2.60 x 2.60 = 6.76 m2. Initial 1.50m = 10.14 m3; Extra 0.90m = 6.084 -> 6.08 m3
	assertDecEq(t, "Initial lift <= 1.5m", "10.14", res.InitialLiftM3)
	assertDecEq(t, "Extra lift > 1.5m", "6.08", res.ExtraLiftM3)
	assertDecEq(t, "Total excavation", "16.22", res.BookedTotalM3)
}

func TestConcreteIS456MixGuardAndJunctions(t *testing.T) {
	bad := concrete.ValidateConcreteMix("M25", true, nil)
	if bad.Valid || bad.ViolationCode != "MAT-SPEC-MISMATCH" {
		t.Fatalf("expected IS 456 M25 nominal rejection, got %+v", bad)
	}
	goodM20 := concrete.ValidateConcreteMix("M20", true, nil)
	if !goodM20.Valid {
		t.Fatalf("expected M20 nominal mix allowed per Cl 9.3, got %+v", goodM20)
	}

	// IS 1200 Part 2 void threshold <= 0.10 m2 ignored, > 0.10 m2 deducted
	slab, err := concrete.CalculateRectangularConcrete("IS1200.P2.SLAB", concrete.RectangularInput{
		Count: decimalx.D("1"), LengthM: decimalx.D("5.00"), BreadthM: decimalx.D("4.00"), HeightM: decimalx.D("0.15"),
		Voids: []concrete.VoidOpening{
			{AreaSqM: decimalx.D("0.10"), ThicknessM: decimalx.D("0.15")}, // NOT deducted
			{AreaSqM: decimalx.D("0.50"), ThicknessM: decimalx.D("0.15")}, // Deducted (0.075 m3)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Slab net m3", "2.93", slab.BookedM3)

	// Junction hierarchy: slab 20*0.15=3.00, beam 4.0*0.23*(0.45-0.15)=0.276, col 0.30*0.30*2.85=0.2565 -> 3.5325 -> 3.53
	j, err := concrete.CalculateJunctionHierarchy(concrete.JunctionInput{
		SlabGrossAreaSqM: decimalx.D("20.00"),
		SlabThicknessM:   decimalx.D("0.15"),
		Beams:            []concrete.BeamDropSpec{{Count: decimalx.D("1"), ClearSpanM: decimalx.D("4.00"), WidthM: decimalx.D("0.23"), TotalDepthM: decimalx.D("0.45")}},
		Columns:          []concrete.RectangularInput{{Count: decimalx.D("1"), LengthM: decimalx.D("0.30"), BreadthM: decimalx.D("0.30"), HeightM: decimalx.D("2.85")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Junction zero-overlap m3", "3.53", j.TotalBookedM3)
}

func TestFormworkOpeningThresholdZeroPointFour(t *testing.T) {
	fw, err := formwork.SlabSoffit(decimalx.D("20.00"), []decimal.Decimal{
		decimalx.D("0.40"), // MUST NOT deduct (IS 1200 Part 5 threshold is <= 0.40 m2)
		decimalx.D("0.41"), // MUST deduct
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Formwork 0.40m2 threshold", "19.59", fw.BookedSqM)
}

func TestRebarIndicativeZonesAndHalfBrick(t *testing.T) {
	patna := rebar.IndicativeSteelAllowance("ZONE_IV", decimalx.D("10"))
	varanasi := rebar.IndicativeSteelAllowance("ZONE_III", decimalx.D("10"))
	if !patna.MidTotalKg.GreaterThan(varanasi.MidTotalKg) {
		t.Fatalf("expected Patna Zone IV indicative steel > Varanasi Zone III")
	}

	hb, err := masonry.CalculateCentreLine(masonry.CentreLineInput{
		GrossCentreLineM: decimalx.D("4.00"),
		WallThicknessM:   decimalx.D("0.115"),
		WallHeightM:      decimalx.D("3.00"),
		Openings: []masonry.MasonryOpening{
			{Tag: "V", WidthM: decimalx.D("0.25"), HeightM: decimalx.D("0.40")}, // 0.10 m2 -> NOT deducted
			{Tag: "D", WidthM: decimalx.D("0.90"), HeightM: decimalx.D("2.00")}, // 1.80 m2 -> deducted
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if hb.Unit != "m2" {
		t.Fatalf("half-brick unit must be m2, got %s", hb.Unit)
	}
	assertDecEq(t, "Half brick net m2", "10.20", hb.Booked)
}

func TestPlasterBoundaryValuesFlooringPaintingAndRates(t *testing.T) {
	pl, err := plaster.CalculateWallPlaster(decimalx.D("50.00"), decimalx.D("0"), []plaster.PlasterOpening{
		{Tag: "BOUNDARY_0.5", WidthM: decimalx.D("1.00"), HeightM: decimalx.D("0.50"), PlasteredFaces: 2}, // exactly 0.50 -> Tier 1 (0 ded)
		{Tag: "BOUNDARY_3.0", WidthM: decimalx.D("1.50"), HeightM: decimalx.D("2.00"), PlasteredFaces: 2}, // exactly 3.00 -> Tier 2 (ded 1 face = 3.00)
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Plaster exact boundaries", "47.00", pl.BookedSqM)

	fl, err := flooring.CalculateRoomFloor(flooring.RoomFloorInput{
		ClearLengthM:  decimalx.D("4.00"),
		ClearBreadthM: decimalx.D("3.00"),
		Thresholds:    []flooring.ThresholdArea{{DoorWidthM: decimalx.D("0.90"), WallThicknessM: decimalx.D("0.23")}},
		VoidAreasSqM:  []decimal.Decimal{decimalx.D("0.09"), decimalx.D("0.25")},
	})
	if err != nil {
		t.Fatal(err)
	}
	// 12.00 + 0.207 - 0.25 = 11.957 -> 11.96 m2; skirting = 14.00 - 0.90 = 13.10 rm
	assertDecEq(t, "Floor net m2", "11.96", fl.NetFloorBooked)
	assertDecEq(t, "Skirting net rm", "13.10", fl.SkirtingNetRM)

	doorPaint, err := painting.OpeningPaintArea(painting.PaneledOrFlushDoor, decimalx.D("1"), decimalx.D("0.90"), decimalx.D("2.10"))
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Door paint IS 1200 Part 15 (x2.25)", "4.25", doorPaint)

	// Double-wastage guard
	_, dwErr := rates.BuildUnitRate(rates.RateBuildUpInput{
		Components: []rates.RateComponent{
			{ResourceType: "MATERIAL", ResourceName: "Tiles", Coefficient: decimalx.D("1.05"), CoefficientHasWastage: true, WastagePct: decimalx.D("5"), UnitRateINR: decimalx.D("600")},
		},
	})
	if dwErr == nil {
		t.Fatalf("expected double-wastage rejection error")
	}

	now := time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)
	if rates.CheckStaleness("HIGH", now.AddDate(0, 0, -61), now) != rates.RateStale {
		t.Fatalf("expected HIGH volatility >60d to be STALE")
	}
}
