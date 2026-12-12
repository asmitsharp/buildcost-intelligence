package market

import (
	"errors"
	"sort"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// BandResult represents an estimated retail market price band computed from raw observations.
// Always displayed to users as "Estimated Market Reference — Not a Binding Dealer Quote".
type BandResult struct {
	LowINR          decimal.Decimal `json:"low_inr"`
	MedianINR       decimal.Decimal `json:"median_inr"`
	HighINR         decimal.Decimal `json:"high_inr"`
	Prev7dINR       decimal.Decimal `json:"prev_7d_inr"`
	Delta7dPct      decimal.Decimal `json:"delta_7d_pct"`
	AcceptedCount   int             `json:"accepted_count"`
	RejectedCount   int             `json:"rejected_count"`
}

// ComputeEstimatedBand filters out observations deviating more than ±25% from the initial median
// (to prevent scraped garbage or dealer spam from skewing the board) and returns pure-decimal
// Low, Median, High, and 7-day percentage change.
func ComputeEstimatedBand(samples []decimal.Decimal, prev7dINR decimal.Decimal) (BandResult, error) {
	valid := make([]decimal.Decimal, 0, len(samples))
	for _, s := range samples {
		if s.GreaterThan(decimal.Zero) {
			valid = append(valid, decimalx.Round2(s))
		}
	}
	if len(valid) == 0 {
		return BandResult{}, errors.New("at least one positive price observation is required")
	}

	sortDecimals(valid)
	rawMedian := calcMedian(valid)

	// Outlier guard: accept observations within [0.75 * rawMedian, 1.25 * rawMedian].
	lowerBound := rawMedian.Mul(decimalx.D("0.75"))
	upperBound := rawMedian.Mul(decimalx.D("1.25"))

	filtered := make([]decimal.Decimal, 0, len(valid))
	rejected := 0
	for _, v := range valid {
		if v.GreaterThanOrEqual(lowerBound) && v.LessThanOrEqual(upperBound) {
			filtered = append(filtered, v)
		} else {
			rejected++
		}
	}
	if len(filtered) == 0 {
		filtered = valid
		rejected = 0
	}

	sortDecimals(filtered)
	med := decimalx.Round2(calcMedian(filtered))
	low := decimalx.Round2(filtered[0])
	high := decimalx.Round2(filtered[len(filtered)-1])

	prev := prev7dINR
	if prev.LessThanOrEqual(decimal.Zero) {
		prev = med
	}
	deltaPct := decimal.Zero
	if prev.GreaterThan(decimal.Zero) {
		hundred := decimal.NewFromInt(100)
		deltaPct = decimalx.Round2(med.Sub(prev).Mul(hundred).Div(prev))
	}

	return BandResult{
		LowINR:        low,
		MedianINR:     med,
		HighINR:       high,
		Prev7dINR:     decimalx.Round2(prev),
		Delta7dPct:    deltaPct,
		AcceptedCount: len(filtered),
		RejectedCount: rejected,
	}, nil
}

func sortDecimals(vals []decimal.Decimal) {
	sort.Slice(vals, func(i, j int) bool {
		return vals[i].LessThan(vals[j])
	})
}

func calcMedian(sorted []decimal.Decimal) decimal.Decimal {
	n := len(sorted)
	mid := n / 2
	if n%2 == 1 {
		return sorted[mid]
	}
	two := decimal.NewFromInt(2)
	return sorted[mid-1].Add(sorted[mid]).Div(two)
}
