package staging_test

import (
	"testing"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/staging"
)

func TestCalibrateScaleFromPointsPureDecimal(t *testing.T) {
	// Horizontal 300px span representing 3.00m -> exact 100.0000 px/m
	pxPerM, err := staging.CalibrateScaleFromPoints(
		decimalx.D("100"), decimalx.D("200"),
		decimalx.D("400"), decimalx.D("200"),
		decimalx.D("3.00"), "m",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !pxPerM.Equal(decimalx.D("100.0000")) {
		t.Fatalf("want 100.0000 px/m, got %s", pxPerM.String())
	}

	// Diagonal 3-4-5 triangle (300, 400 -> 500 px) over 10 ft (3.048 m)
	diagPxPerM, err := staging.CalibrateScaleFromPoints(
		decimalx.D("0"), decimalx.D("0"),
		decimalx.D("300"), decimalx.D("400"),
		decimalx.D("10"), "ft",
	)
	if err != nil {
		t.Fatal(err)
	}
	// 500 / 3.048 = 164.0420
	if !diagPxPerM.Equal(decimalx.D("164.0420")) {
		t.Fatalf("want 164.0420 px/m, got %s", diagPxPerM.String())
	}
}

func TestConfidenceRouterAndCustomerConfirmation(t *testing.T) {
	recs := []staging.StagingRecord{
		{
			ID: "r1", RecordKind: "BOQ_ROW", ItemCode: "1", WBSCode: "WBS-04.01",
			Description: "RCC M25 Footing", RawUnit: "m3",
			Quantity: decimalx.D("1.74"), RateINR: decimalx.D("9200.00"), StatedAmountINR: decimalx.D("16008.00"),
			ConfidenceScore: decimalx.D("0.9600"),
		},
		{
			ID: "r2", RecordKind: "BOQ_ROW", ItemCode: "2", WBSCode: "WBS-07.01",
			Description: "Sand Supply", RawUnit: "Brass",
			Quantity: decimalx.D("2"), RateINR: decimalx.D("5000.00"), StatedAmountINR: decimalx.D("10000.00"),
			ConfidenceScore: decimalx.D("0.9200"),
		},
		{
			ID: "r3", RecordKind: "BOQ_ROW", ItemCode: "3", WBSCode: "WBS-09.01",
			Description: "12mm Plaster OCR", RawUnit: "m2",
			Quantity: decimalx.D("89.52"), RateINR: decimalx.D("325.00"), StatedAmountINR: decimalx.D("29094.00"),
			ConfidenceScore: decimalx.D("0.7200"),
		},
	}

	res := staging.RouteStagingRecords(recs, true, false)
	if !res.NeedsUserConfirmation || res.AutoPromotedCount != 1 || res.PendingConfirmCount != 2 {
		t.Fatalf("unexpected routing summary: %+v", res)
	}
	if res.ReasonCounts["SCALE_MISSING"] != 1 || res.ReasonCounts["UNIT_AMBIGUOUS"] != 1 || res.ReasonCounts["LOW_CONFIDENCE"] != 1 {
		t.Fatalf("unexpected reason counts: %+v", res.ReasonCounts)
	}

	// Incomplete confirmation must fail
	if _, _, err := staging.ApplyCustomerConfirmations(res.Records, nil); err == nil {
		t.Fatalf("expected error when PENDING records remain unconfirmed")
	}

	// Confirm Brass as VOLUME (2 brass = 5.66 m3) and confirm OCR plaster row
	updated, items, err := staging.ApplyCustomerConfirmations(res.Records, []staging.ConfirmationDecision{
		{RecordID: "r2", BrassMode: decimalx.BrassVolume},
		{RecordID: "r3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated[1].ReviewStatus != staging.StatusCustomerConfirmed || len(items) != 3 {
		t.Fatalf("unexpected confirmed output: len=%d status=%s", len(items), updated[1].ReviewStatus)
	}
	if items[1].Unit != "m3" || !items[1].Quantity.Equal(decimalx.D("5.66")) {
		t.Fatalf("expected 2 brass volume -> 5.66 m3, got %s %s", items[1].Quantity.String(), items[1].Unit)
	}
}
