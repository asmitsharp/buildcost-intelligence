package takeoff

import (
	"testing"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

func d(s string) decimal.Decimal { return decimalx.D(s) }

// One room, 5 m x 4 m clear, 30 m of 230 mm outer wall, one 1.2 x 1.2 m window.
// Every expected value below is worked out by hand in the comments.
func singleRoom() HouseGeometry {
	return HouseGeometry{Floors: []Floor{{
		Label:                   "Ground",
		ExternalWallCentreLineM: d("30"),
		Rooms:                   []Room{{Name: "Hall", LengthM: d("5"), BreadthM: d("4")}},
		Windows:                 []Opening{{Tag: "W1", Count: 1, WidthM: d("1.2"), HeightM: d("1.2")}},
	}}}
}

func TestComputeSingleRoomByHand(t *testing.T) {
	res, err := Compute(singleRoom())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]decimal.Decimal{}
	for _, l := range res.Lines {
		got[l.WBSCode] = l.Quantity
	}
	want := map[string]string{
		// 30 x 0.23 x (3.10 - 0.125) = 20.5275, less window 1.44 x 0.23 = 0.3312 -> 20.1963
		WBSFullBrick: "20.2",
		// perimeter 18 x 2.975 = 53.55, window 1.44 m2 is tier 2 (one face) -> 52.11
		WBSIntPlaster: "52.11",
		WBSFlooring:   "20",
		WBSSkirting:   "18",
		// 52.11 walls + 20 ceiling
		WBSIntPaint: "72.11",
		WBSOpenings: "1.44",
		// outer perimeter 30 + 4 x 0.23 = 30.92, x 3.10 = 95.852, less 1.44 -> 94.412
		WBSExtPlaster: "94.41",
		WBSExtPaint:   "94.41",
		// footprint 20 + 30 x 0.23 = 26.9; 26.9 x 0.125 x 1.15 = 3.866875
		WBSSlab: "3.87",
		// 26.9 m2 = 289.55 sq ft x 4.0 kg
		WBSSteel: "1158.2",
	}
	for code, w := range want {
		if !got[code].Equal(d(w)) {
			t.Errorf("%s: got %s want %s", code, got[code], w)
		}
	}
	if _, ok := got[WBSHalfBrick]; ok {
		t.Errorf("no partitions were given, so no half-brick line expected")
	}
}

func TestValidateGivesPlainReasons(t *testing.T) {
	g := singleRoom()
	g.Floors[0].Rooms[0].BreadthM = decimal.Zero
	if err := g.Validate(); err == nil || err.Error() != `Ground: room "Hall" needs a length and breadth` {
		t.Fatalf("unexpected validation result: %v", err)
	}
	if err := (HouseGeometry{}).Validate(); err == nil {
		t.Fatal("empty geometry must fail")
	}
}

func TestAssessmentCatchesOverbilledMasonry(t *testing.T) {
	res, err := Compute(singleRoom())
	if err != nil {
		t.Fatal(err)
	}
	// Contractor bills 26 m3 of brickwork (about 29% more than 20.20 m3) at Rs 5,650.
	contractor := []audit.ContractorItem{{
		ItemID: "C-1", WBSCode: WBSFullBrick, Description: "230mm brick masonry", Unit: "m3",
		Quantity: d("26"), RateINR: d("5650"), StatedAmountINR: d("146900"),
	}, {
		ItemID: "C-2", WBSCode: "WBS-13.01", Description: "Plumbing points", Unit: "Point",
		Quantity: d("20"), RateINR: d("2500"), StatedAmountINR: d("50000"),
	}}
	rates := map[string]decimal.Decimal{WBSFullBrick: d("5650")}
	assessed, cov := AssessContractorItems(contractor, rates, &res)
	if !assessed[0].Quantity.Equal(d("20.2")) || assessed[0].ProvenanceBadge != "DRAWING_TAKEOFF" {
		t.Fatalf("masonry should use BuildCost's own quantity, got %+v", assessed[0])
	}
	if !assessed[1].Quantity.Equal(d("20")) || assessed[1].ProvenanceBadge != "USER_CONFIRMED" {
		t.Fatalf("plumbing has no takeoff and should fall back, got %+v", assessed[1])
	}
	findings := audit.RunAudit(contractor, assessed, nil)
	found := false
	for _, f := range findings {
		if f.FindingCode == "QTY-OVER" && f.ContractorItemID == "C-1" {
			found = true
			// (26 - 20.20) x 5650 = 32,770
			if !f.FinancialImpactINR.Equal(d("32770")) {
				t.Errorf("impact got %s want 32770", f.FinancialImpactINR)
			}
		}
	}
	if !found {
		t.Fatal("expected QTY-OVER on overbilled brickwork")
	}
	// 146,900 of 196,900 measured = 74.6%
	if !cov.MeasuredPct.Equal(d("74.6")) || cov.Level != "HIGH" {
		t.Fatalf("coverage got %+v", cov)
	}
}

func TestIndicativeSteelUsesWideTolerance(t *testing.T) {
	res, _ := Compute(singleRoom())
	// 1,300 kg is 12% above the 1,158 kg estimate: inside the 25% indicative band, so no flag.
	contractor := []audit.ContractorItem{{
		ItemID: "C-1", WBSCode: WBSSteel, Description: "TMT steel", Unit: "kg",
		Quantity: d("1300"), RateINR: d("75"), StatedAmountINR: d("97500"),
	}}
	assessed, cov := AssessContractorItems(contractor, map[string]decimal.Decimal{WBSSteel: d("75")}, &res)
	for _, f := range audit.RunAudit(contractor, assessed, nil) {
		if f.FindingCode == "QTY-OVER" {
			t.Fatalf("steel within typical range must not be flagged: %+v", f)
		}
	}
	if cov.Level != "MEDIUM" || !cov.RangeCheckedPct.Equal(d("100")) {
		t.Fatalf("coverage got %+v", cov)
	}
}

func TestPartitionsAndParapet(t *testing.T) {
	g := singleRoom()
	g.ParapetHeightM = d("1")
	g.Floors[0].InternalWallLengthM = d("4")
	g.Floors[0].Doors = []Opening{{Tag: "D1", Count: 1, WidthM: d("0.9"), HeightM: d("2.1")}}
	res, err := Compute(g)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]decimal.Decimal{}
	for _, l := range res.Lines {
		got[l.WBSCode] = l.Quantity
	}
	// partition 4 x 2.975 = 11.9 less door 1.89 = 10.01; parapet 30.92 x 1 = 30.92 -> 40.93
	if !got[WBSHalfBrick].Equal(d("40.93")) {
		t.Fatalf("half brick got %s", got[WBSHalfBrick])
	}
}
