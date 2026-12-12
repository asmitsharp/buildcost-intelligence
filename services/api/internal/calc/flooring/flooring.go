package flooring

import (
	"errors"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// VoidThresholdSqM implements IS 1200 Part 11 rule: column bases/voids <= 0.10 m2 are not deducted.
var VoidThresholdSqM = decimalx.D("0.10")

// ThresholdArea defines door sill projection finished with matching flooring.
type ThresholdArea struct {
	DoorWidthM     decimal.Decimal `json:"door_width_m"`
	WallThicknessM decimal.Decimal `json:"wall_thickness_m"`
}

// RoomFloorInput models a room floor finish calculation.
type RoomFloorInput struct {
	ClearLengthM decimal.Decimal   `json:"clear_length_m"`
	ClearBreadthM decimal.Decimal  `json:"clear_breadth_m"`
	Thresholds   []ThresholdArea   `json:"thresholds,omitempty"`
	VoidAreasSqM []decimal.Decimal `json:"void_areas_sqm,omitempty"`
}

// RoomFloorResult captures net IS 1200 Part 11 floor area and skirting running meters.
type RoomFloorResult struct {
	NetFloorRawSqM  decimal.Decimal           `json:"net_floor_raw_sqm"`
	NetFloorBooked  decimal.Decimal           `json:"net_floor_booked_sqm"`
	SkirtingNetRM   decimal.Decimal           `json:"skirting_net_rm"`
	Trace           decimalx.CalculationTrace `json:"trace"`
}

// CalculateRoomFloor computes net tiled/paved area plus thresholds and skirting perimeter minus door widths.
func CalculateRoomFloor(in RoomFloorInput) (RoomFloorResult, error) {
	if in.ClearLengthM.LessThanOrEqual(decimal.Zero) || in.ClearBreadthM.LessThanOrEqual(decimal.Zero) {
		return RoomFloorResult{}, errors.New("room dimensions must be positive")
	}
	area := in.ClearLengthM.Mul(in.ClearBreadthM)
	doorWidthSum := decimal.Zero
	for _, th := range in.Thresholds {
		area = area.Add(th.DoorWidthM.Mul(th.WallThicknessM))
		doorWidthSum = doorWidthSum.Add(th.DoorWidthM)
	}
	for _, v := range in.VoidAreasSqM {
		if v.GreaterThan(VoidThresholdSqM) {
			area = area.Sub(v)
		}
	}
	if area.IsNegative() {
		return RoomFloorResult{}, errors.New("void deductions exceed room floor area")
	}
	perim := decimal.NewFromInt(2).Mul(in.ClearLengthM.Add(in.ClearBreadthM)).Sub(doorWidthSum)
	if perim.IsNegative() {
		perim = decimal.Zero
	}
	booked := decimalx.Round2(area)
	trace, err := decimalx.NewTrace("IS1200.P11.ROOM_FLOOR", in, area, booked, "m2")
	if err != nil {
		return RoomFloorResult{}, err
	}
	return RoomFloorResult{
		NetFloorRawSqM: area,
		NetFloorBooked: booked,
		SkirtingNetRM:  decimalx.Round2(perim),
		Trace:          trace,
	}, nil
}
