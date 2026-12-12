package calc_test

import (
	"testing"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/concrete"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/earthwork"
	"github.com/buildcost/api/internal/calc/formwork"
	"github.com/buildcost/api/internal/calc/masonry"
	"github.com/buildcost/api/internal/calc/plaster"
	"github.com/buildcost/api/internal/calc/rates"
	"github.com/buildcost/api/internal/calc/rebar"
	"github.com/buildcost/api/internal/qa"
	"github.com/shopspring/decimal"
)

func assertDecEq(t *testing.T, label, wantStr string, got decimal.Decimal) {
	t.Helper()
	want := decimalx.D(wantStr)
	if !got.Equal(want) {
		t.Fatalf("%s: want %s, got %s", label, want.String(), got.String())
	}
}

// TestGoldenNumericalVerificationFixture verifies 100% parity against Section 7 of
// docs/03-construction-domain-specification.md.
func TestGoldenNumericalVerificationFixture(t *testing.T) {
	// 1. Earthwork Excavation (F1 PCC 2.00x2.00 + default 0.60m working space, depth 1.50m)
	exc, err := earthwork.CalculateExcavation(earthwork.ExcavationInput{
		Count:        decimalx.D("1"),
		BaseLengthM:  decimalx.D("2.00"),
		BaseBreadthM: decimalx.D("2.00"),
		DepthM:       decimalx.D("1.50"),
	})
	if err != nil {
		t.Fatalf("excavation failed: %v", err)
	}
	assertDecEq(t, "Excavation Booked m3", "15.36", exc.BookedTotalM3)
	assertDecEq(t, "Initial Lift m3", "15.36", exc.InitialLiftM3)
	assertDecEq(t, "Extra Lift m3", "0", exc.ExtraLiftM3)

	// 2. PCC 1:4:8 Bed (2.00 x 2.00 x 0.10)
	pcc, err := concrete.CalculateRectangularConcrete("IS1200.P2.PCC", concrete.RectangularInput{
		Count: decimalx.D("1"), LengthM: decimalx.D("2.00"), BreadthM: decimalx.D("2.00"), HeightM: decimalx.D("0.10"),
	})
	if err != nil {
		t.Fatalf("pcc failed: %v", err)
	}
	assertDecEq(t, "PCC Booked m3", "0.40", pcc.BookedM3)

	// 3. Trapezoidal RCC Footing F1 (M25)
	ft, err := concrete.CalculateTrapezoidalFooting(concrete.TrapezoidalFootingInput{
		Count: decimalx.D("1"),
		BaseLenM: decimalx.D("1.80"), BaseBrdM: decimalx.D("1.80"),
		TopLenM: decimalx.D("0.60"), TopBrdM: decimalx.D("0.60"),
		RectHtM: decimalx.D("0.25"), TrapHtM: decimalx.D("0.35"),
	})
	if err != nil {
		t.Fatalf("footing failed: %v", err)
	}
	assertDecEq(t, "Footing Exact m3", "1.356", ft.RawVolM3)
	assertDecEq(t, "Footing Booked m3", "1.36", ft.BookedM3)

	// 4. Neck Column (0.30x0.30x1.25) & Superstructure Column (0.30x0.30x3.00)
	neckCol, err := concrete.CalculateRectangularConcrete("IS1200.P2.COLUMN_NECK", concrete.RectangularInput{
		Count: decimalx.D("1"), LengthM: decimalx.D("0.30"), BreadthM: decimalx.D("0.30"), HeightM: decimalx.D("1.25"),
	})
	if err != nil {
		t.Fatalf("neck column failed: %v", err)
	}
	assertDecEq(t, "Neck Column Booked m3", "0.11", neckCol.BookedM3)

	superCol, err := concrete.CalculateRectangularConcrete("IS1200.P2.COLUMN_SUPER", concrete.RectangularInput{
		Count: decimalx.D("1"), LengthM: decimalx.D("0.30"), BreadthM: decimalx.D("0.30"), HeightM: decimalx.D("3.00"),
	})
	if err != nil {
		t.Fatalf("super column failed: %v", err)
	}
	assertDecEq(t, "Super Column Booked m3", "0.27", superCol.BookedM3)

	totalRCCRaw := ft.RawVolM3.Add(neckCol.NetRawM3).Add(superCol.NetRawM3)
	totalRCCBooked := decimalx.Round2(totalRCCRaw)
	assertDecEq(t, "Total RCC M25 Booked m3", "1.74", totalRCCBooked)

	// Backfilling & Disposal (buried neck col below NGL = 0.80m -> 0.072 m3)
	bf, err := earthwork.CalculateBackfillAndDisposal(earthwork.BackfillInput{
		ExcavatedRawM3:     exc.RawTotalM3,
		BuriedPCCRawM3:     pcc.NetRawM3,
		BuriedFootingRawM3: ft.RawVolM3,
		BuriedNeckColRawM3: decimalx.D("0.30").Mul(decimalx.D("0.30")).Mul(decimalx.D("0.80")),
	})
	if err != nil {
		t.Fatalf("backfill failed: %v", err)
	}
	assertDecEq(t, "Backfill Booked m3", "13.53", bf.BackfillBookedM3)
	assertDecEq(t, "Disposal Booked m3", "1.83", bf.DisposalBookedM3)

	// 5. Formwork (Footing sides + Neck + Super column)
	fwFt, err := formwork.FootingSides(decimalx.D("1"), decimalx.D("1.80"), decimalx.D("1.80"), decimalx.D("0.25"))
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Formwork Footing m2", "1.80", fwFt.BookedSqM)
	fwCol, err := formwork.ColumnSides(decimalx.D("1"), decimalx.D("0.30"), decimalx.D("0.30"), decimalx.D("4.25"))
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Formwork Column m2", "5.10", fwCol.BookedSqM)
	totalFWBooked := fwFt.BookedSqM.Add(fwCol.BookedSqM)
	assertDecEq(t, "Total Formwork m2", "6.90", totalFWBooked)

	// 6. Reinforcement Steel BBS (IS 1200 Part 8)
	cut12, err := rebar.FootingMeshCuttingLength(decimalx.D("1.80"), decimalx.D("0.05"), decimalx.D("0.15"), decimalx.D("12"))
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "12mm Footing Cut Len m", "1.952", cut12)
	mesh12, err := rebar.CalculateBarGroup(rebar.BarGroupInput{
		Tag: "F1-12MM", DiaMM: decimalx.D("12"), Count: 24, CuttingLengthM: cut12,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "F1 12mm Mass kg", "41.59", mesh12.BookedMassKg)

	bend90Col, err := rebar.BendDeductionM(decimalx.D("16"), 90, 1)
	if err != nil {
		t.Fatal(err)
	}
	cut16 := decimalx.D("4.25").Add(decimalx.D("0.45")).Sub(bend90Col)
	assertDecEq(t, "16mm Col Cut Len m", "4.668", cut16)
	col16, err := rebar.CalculateBarGroup(rebar.BarGroupInput{
		Tag: "C1-16MM", DiaMM: decimalx.D("16"), Count: 4, CuttingLengthM: cut16,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "C1 16mm Mass kg", "29.47", col16.BookedMassKg)

	nStirrups, err := rebar.BarCountFromSpan(decimalx.D("4.25"), decimalx.D("0.15"))
	if err != nil {
		t.Fatal(err)
	}
	if nStirrups != 29 {
		t.Fatalf("expected 29 stirrups, got %d", nStirrups)
	}
	cut8, err := rebar.StirrupCuttingLength(decimalx.D("0.22"), decimalx.D("0.22"), decimalx.D("8"))
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "8mm Stirrup Cut Len m", "0.944", cut8)
	stirr8, err := rebar.CalculateBarGroup(rebar.BarGroupInput{
		Tag: "C1-8MM-STIRR", DiaMM: decimalx.D("8"), Count: nStirrups, CuttingLengthM: cut8,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "C1 8mm Stirrups Mass kg", "10.80", stirr8.BookedMassKg)
	totalSteel := mesh12.BookedMassKg.Add(col16.BookedMassKg).Add(stirr8.BookedMassKg)
	assertDecEq(t, "Total Steel kg", "81.86", totalSteel)

	// 7. Brick Masonry 230mm CM 1:6 (IS 1200 Part 3)
	bwOpenings := []masonry.MasonryOpening{
		{Tag: "V1", WidthM: decimalx.D("0.60"), HeightM: decimalx.D("0.60")},
		{Tag: "D1", WidthM: decimalx.D("0.90"), HeightM: decimalx.D("2.10")},
		{Tag: "W1", WidthM: decimalx.D("2.40"), HeightM: decimalx.D("1.50")},
	}
	bwCL, err := masonry.CalculateCentreLine(masonry.CentreLineInput{
		GrossCentreLineM: decimalx.D("14.92"),
		WallThicknessM:   decimalx.D("0.23"),
		WallHeightM:      decimalx.D("3.00"),
		Openings:         bwOpenings,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Brickwork Net m3", "8.95", bwCL.Booked)

	// Cross-check Long-Wall / Short-Wall parity
	bwLS, err := masonry.CalculateLongShortWall(masonry.LongShortWallInput{
		LongWallCentreLengthsM:  []decimal.Decimal{decimalx.D("4.23"), decimalx.D("4.23")},
		ShortWallCentreLengthsM: []decimal.Decimal{decimalx.D("3.23"), decimalx.D("3.23")},
		WallThicknessM:          decimalx.D("0.23"),
		WallHeightM:             decimalx.D("3.00"),
		Openings:                bwOpenings,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Long/Short Wall Parity", bwCL.Booked.String(), bwLS.Booked)

	// 8. Plastering 12mm CM 1:6 Both Faces (IS 1200 Part 12 - all 3 tiers)
	pl, err := plaster.CalculateWallPlaster(decimalx.D("42.00"), decimalx.D("47.52"), []plaster.PlasterOpening{
		{Tag: "V1", WidthM: decimalx.D("0.60"), HeightM: decimalx.D("0.60"), RevealDepthM: decimalx.D("0.23"), HasSill: true, PlasteredFaces: 2},
		{Tag: "D1", WidthM: decimalx.D("0.90"), HeightM: decimalx.D("2.10"), RevealDepthM: decimalx.D("0.23"), HasSill: false, PlasteredFaces: 2},
		{Tag: "W1", WidthM: decimalx.D("2.40"), HeightM: decimalx.D("1.50"), RevealDepthM: decimalx.D("0.23"), HasSill: true, PlasteredFaces: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Plaster Net m2", "82.22", pl.BookedSqM)

	// 9. Material Consumption Check (Cement bags = 29.95)
	matSum, err := rates.ComputeMaterialRequirements([]rates.WorkQuantityInput{
		{CoeffKey: "WBS-03.01", NetQty: pcc.BookedM3},
		{CoeffKey: "WBS-04.01", NetQty: totalRCCBooked},
		{CoeffKey: "WBS-07.01", NetQty: bwCL.Booked},
		{CoeffKey: "WBS-09.01", NetQty: pl.BookedSqM},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "Total Cement Bags", "29.95", matSum.TotalCementBags)

	// 10. Illustrative M25 Unit Rate Build-Up (Rs 6,665.40 / m3)
	m25Rate, err := rates.BuildUnitRate(rates.RateBuildUpInput{
		Components: []rates.RateComponent{
			{ResourceType: "MATERIAL", ResourceName: "Cement", Coefficient: decimalx.D("330"), UnitRateINR: decimalx.D("7.60")},
			{ResourceType: "MATERIAL", ResourceName: "Sand", Coefficient: decimalx.D("0.43"), UnitRateINR: decimalx.D("1800")},
			{ResourceType: "MATERIAL", ResourceName: "20mm Aggregate", Coefficient: decimalx.D("0.86"), UnitRateINR: decimalx.D("1400")},
			{ResourceType: "MATERIAL", ResourceName: "Admixture/Water", Coefficient: decimalx.D("1"), UnitRateINR: decimalx.D("140")},
			{ResourceType: "LABOUR", ResourceName: "Concrete Crew", Coefficient: decimalx.D("1"), UnitRateINR: decimalx.D("950")},
			{ResourceType: "PLANT", ResourceName: "Mixer/Vibrator", Coefficient: decimalx.D("1"), UnitRateINR: decimalx.D("220")},
		},
		WaterSundriesPct: decimalx.D("0"),
		OHPPct:           decimalx.D("15"),
		GSTRatePct:       decimalx.D("18"),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertDecEq(t, "M25 Unit Rate Excl GST", "6665.40", m25Rate.RateExclGSTINR)

	// 11. Full Quote vs Assessed Reconciliation + Audit Rules + Automated QA Gate
	assessedItems := []audit.AssessedItem{
		{ItemID: "A1", WBSCode: "WBS-02.01", Description: "Excavation", Unit: "m3", TradeGroup: "EARTHWORK", Quantity: exc.BookedTotalM3, RateINR: decimalx.D("280.00"), AmountINR: decimalx.Round2(exc.BookedTotalM3.Mul(decimalx.D("280.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A2", WBSCode: "WBS-02.03", Description: "Backfilling", Unit: "m3", TradeGroup: "EARTHWORK", Quantity: bf.BackfillBookedM3, RateINR: decimalx.D("140.00"), AmountINR: decimalx.Round2(bf.BackfillBookedM3.Mul(decimalx.D("140.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A3", WBSCode: "WBS-02.04", Description: "Disposal", Unit: "m3", TradeGroup: "EARTHWORK", Quantity: bf.DisposalBookedM3, RateINR: decimalx.D("220.00"), AmountINR: decimalx.Round2(bf.DisposalBookedM3.Mul(decimalx.D("220.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A4", WBSCode: "WBS-03.01", Description: "PCC 1:4:8", Unit: "m3", TradeGroup: "RCC", Quantity: pcc.BookedM3, RateINR: decimalx.D("4850.00"), AmountINR: decimalx.Round2(pcc.BookedM3.Mul(decimalx.D("4850.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A5", WBSCode: "WBS-04.01", Description: "RCC M25 Design Mix", Unit: "m3", TradeGroup: "RCC", Quantity: totalRCCBooked, RateINR: m25Rate.RateExclGSTINR, AmountINR: decimalx.Round2(totalRCCBooked.Mul(m25Rate.RateExclGSTINR)), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A6", WBSCode: "WBS-05.01", Description: "Formwork", Unit: "m2", TradeGroup: "FORMWORK", Quantity: totalFWBooked, RateINR: decimalx.D("480.00"), AmountINR: decimalx.Round2(totalFWBooked.Mul(decimalx.D("480.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A7", WBSCode: "WBS-06.01", Description: "TMT Steel", Unit: "kg", TradeGroup: "REBAR", Quantity: totalSteel, RateINR: decimalx.D("84.00"), AmountINR: decimalx.Round2(totalSteel.Mul(decimalx.D("84.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A8", WBSCode: "WBS-07.01", Description: "230mm Brick Masonry 1:6", Unit: "m3", TradeGroup: "MASONRY", Quantity: bwCL.Booked, RateINR: decimalx.D("6200.00"), AmountINR: decimalx.Round2(bwCL.Booked.Mul(decimalx.D("6200.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
		{ItemID: "A9", WBSCode: "WBS-09.01", Description: "12mm Cement Plaster 1:6", Unit: "m2", TradeGroup: "PLASTER", Quantity: pl.BookedSqM, RateINR: decimalx.D("310.00"), AmountINR: decimalx.Round2(pl.BookedSqM.Mul(decimalx.D("310.00"))), ProvenanceBadge: "DETERMINISTIC_IS1200"},
	}
	assessedTotal := decimal.Zero
	for _, a := range assessedItems {
		assessedTotal = assessedTotal.Add(a.AmountINR)
	}
	assertDecEq(t, "Fixture Assessed Total INR", "111301.84", assessedTotal)

	contractorItems := []audit.ContractorItem{
		{ItemID: "C1", WBSCode: "WBS-02.01", Description: "Excavation", Unit: "m3", Quantity: decimalx.D("15.36"), RateINR: decimalx.D("300.00"), StatedAmountINR: decimalx.D("4608.00")},
		{ItemID: "C2", WBSCode: "WBS-02.03", Description: "Backfilling", Unit: "m3", Quantity: decimalx.D("13.53"), RateINR: decimalx.D("150.00"), StatedAmountINR: decimalx.D("2029.50")},
		{ItemID: "C3", WBSCode: "WBS-02.04", Description: "Disposal", Unit: "m3", Quantity: decimalx.D("1.83"), RateINR: decimalx.D("220.00"), StatedAmountINR: decimalx.D("402.60")},
		{ItemID: "C4", WBSCode: "WBS-03.01", Description: "PCC 1:4:8", Unit: "m3", Quantity: decimalx.D("0.40"), RateINR: decimalx.D("5200.00"), StatedAmountINR: decimalx.D("2080.00")},
		{ItemID: "C5", WBSCode: "WBS-04.01", Description: "RCC M25", Unit: "m3", Quantity: decimalx.D("1.74"), RateINR: decimalx.D("9200.00"), StatedAmountINR: decimalx.D("16008.00")},
		{ItemID: "C6", WBSCode: "WBS-05.01", Description: "Formwork", Unit: "m2", Quantity: decimalx.D("6.90"), RateINR: decimalx.D("500.00"), StatedAmountINR: decimalx.D("3450.00")},
		{ItemID: "C7", WBSCode: "WBS-06.01", Description: "TMT Steel", Unit: "kg", Quantity: decimalx.D("81.86"), RateINR: decimalx.D("88.00"), StatedAmountINR: decimalx.D("7203.68")},
		{ItemID: "C8", WBSCode: "WBS-06.01", Description: "Steel Wastage & Binding Wire LS", Unit: "LS", Quantity: decimalx.D("1.00"), RateINR: decimalx.D("2500.00"), StatedAmountINR: decimalx.D("2500.00"), IsOverlappingLS: true},
		{ItemID: "C9", WBSCode: "WBS-07.01", Description: "Brickwork 230mm", Unit: "m3", Quantity: decimalx.D("10.93"), RateINR: decimalx.D("6400.00"), StatedAmountINR: decimalx.D("70952.00")},
		{ItemID: "C10", WBSCode: "WBS-09.01", Description: "12mm Plaster", Unit: "m2", Quantity: decimalx.D("89.52"), RateINR: decimalx.D("325.00"), StatedAmountINR: decimalx.D("29094.00")},
	}
	quotedTotal := decimal.Zero
	for _, c := range contractorItems {
		quotedTotal = quotedTotal.Add(c.StatedAmountINR)
	}
	assertDecEq(t, "Fixture Contractor Quoted Total INR", "138327.78", quotedTotal)
	assertDecEq(t, "Fixture Variance INR", "27025.94", quotedTotal.Sub(assessedTotal))

	checklistPresent := map[string]bool{"CHK-03": true, "CHK-04": true, "CHK-07": true}
	findings := audit.RunAudit(contractorItems, assessedItems, checklistPresent)

	seenCodes := map[string]bool{}
	for _, f := range findings {
		seenCodes[f.FindingCode] = true
	}
	for _, reqCode := range []string{"RATE-HIGH", "DUP-ITEM", "QTY-OVER", "ARITH-ERR", "MISSING-SCOPE"} {
		if !seenCodes[reqCode] {
			t.Fatalf("expected audit rule finding %s was not triggered; got %+v", reqCode, seenCodes)
		}
	}

	gateRes, err := qa.EvaluateAutomatedGate(qa.GateInput{
		ProjectCode:          "BC-GOLDEN-001",
		Service:              "SERVICE_1_AUDIT",
		AssignedTier:         "TIER_3_FULL_BBS",
		ReviewMode:           "AUTOMATED",
		City:                 "Delhi",
		State:                "Delhi",
		BuiltUpAreaSqFt:      decimalx.D("1500"),
		Staging:              qa.StagingSummary{PendingCount: 0},
		AbstractTotalExclGST: assessedTotal,
		ContractorItems:      contractorItems,
		AssessedItems:        assessedItems,
		MeasurementTotals: map[string]decimal.Decimal{
			"A5": totalRCCBooked,
			"A8": bwCL.Booked,
			"A9": pl.BookedSqM,
		},
		Findings: findings,
		Narratives: []qa.NarrativeDraft{
			{
				FindingCode:    "RATE-HIGH",
				Text:           "RCC M25 rate ₹9,200.00/m3 exceeds benchmark ₹6,665.40/m3.",
				AllowedNumbers: []decimal.Decimal{decimalx.D("25"), decimalx.D("9200.00"), decimalx.D("6665.40")},
				FallbackText:   "RCC M25 rate requires reconciliation.",
			},
		},
		DisclaimerText: "Automated Software Cost Assessment generated by BuildCost Intelligence (IS1200_V1).",
	})
	if err != nil {
		t.Fatalf("QA gate error: %v", err)
	}
	if !gateRes.Passed {
		t.Fatalf("expected QA gate pass, got blockers: %v", gateRes.Blockers)
	}
	if err := qa.VerifySnapshotChecksum(gateRes.SnapshotPayload, gateRes.SHA256Checksum); err != nil {
		t.Fatalf("snapshot checksum invalid: %v", err)
	}
}
