package market_test

import (
	"testing"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/market"
	"github.com/shopspring/decimal"
)

func TestComputeEstimatedBandRejectsOutliers(t *testing.T) {
	samples := []decimal.Decimal{
		decimalx.D("375"),
		decimalx.D("385"),
		decimalx.D("395"),
		decimalx.D("400"),
		decimalx.D("999"), // scraped outlier > +25%
		decimalx.D("120"), // scraped outlier < -25%
	}
	res, err := market.ComputeEstimatedBand(samples, decimalx.D("380"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.AcceptedCount != 4 || res.RejectedCount != 2 {
		t.Fatalf("expected 4 accepted / 2 rejected, got %d / %d", res.AcceptedCount, res.RejectedCount)
	}
	if !res.LowINR.Equal(decimalx.D("375.00")) {
		t.Errorf("expected low 375.00, got %s", res.LowINR)
	}
	if !res.MedianINR.Equal(decimalx.D("390.00")) {
		t.Errorf("expected median 390.00, got %s", res.MedianINR)
	}
	if !res.HighINR.Equal(decimalx.D("400.00")) {
		t.Errorf("expected high 400.00, got %s", res.HighINR)
	}
	if !res.Delta7dPct.Equal(decimalx.D("2.63")) {
		t.Errorf("expected delta +2.63%%, got %s", res.Delta7dPct)
	}
}

func TestComputeEstimatedBandEmptyRejected(t *testing.T) {
	if _, err := market.ComputeEstimatedBand(nil, decimal.Zero); err == nil {
		t.Fatal("expected error for empty samples")
	}
}
