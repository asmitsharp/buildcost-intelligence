package painting

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/plaster"
	"github.com/shopspring/decimal"
)

// OpeningPaintKind identifies IS 1200 Part 15 multiplying factor categories.
type OpeningPaintKind string

const (
	PaneledOrFlushDoor  OpeningPaintKind = "PANELED_FLUSH_DOOR"
	FullyGlazedWindow   OpeningPaintKind = "FULLY_GLAZED"
	PartlyPaneledGlazed OpeningPaintKind = "PARTLY_PANELED_GLAZED"
	MSGrillOrGate       OpeningPaintKind = "MS_GRILL_GATE"
)

// CalculateWallPaint reuses IS 1200 Part 13/12 wall opening deduction rules.
func CalculateWallPaint(internalGrossSqM, externalGrossSqM decimal.Decimal, openings []plaster.PlasterOpening) (plaster.PlasterResult, error) {
	return plaster.CalculateWallPlaster(internalGrossSqM, externalGrossSqM, openings)
}

// OpeningPaintArea multiplies flat one-side W*H area by the exact IS 1200 Part 15 coefficient.
func OpeningPaintArea(kind OpeningPaintKind, count decimal.Decimal, widthM, heightM decimal.Decimal) (decimal.Decimal, error) {
	if count.LessThanOrEqual(decimal.Zero) || widthM.LessThanOrEqual(decimal.Zero) || heightM.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("opening dimensions and count must be positive")
	}
	var factor decimal.Decimal
	switch kind {
	case PaneledOrFlushDoor:
		factor = decimalx.D("2.25")
	case FullyGlazedWindow:
		factor = decimalx.D("1.00")
	case PartlyPaneledGlazed:
		factor = decimalx.D("2.00")
	case MSGrillOrGate:
		factor = decimalx.D("1.00")
	default:
		return decimal.Zero, errors.New("unsupported IS 1200 Part 15 painting category")
	}
	return decimalx.Round2(count.Mul(widthM).Mul(heightM).Mul(factor)), nil
}
