// Package takeoff turns a simple description of a house (floors, rooms, wall lengths,
// doors and windows) into independent quantities per WBS code, using the existing
// IS 1200 calc modules.
//
// Decision: BuildCost computes its own quantities instead of copying the contractor's.
// Reason: before this, the live flow multiplied the contractor's own quantity by the city
// rate, so an overbilled quantity could never be caught; quantity checks (QTY-OVER and
// QTY-UNDER) only ran in unit tests. A customer can describe a house in a few minutes from
// any floor plan (room sizes are printed on almost every plan), and DXF uploads can fill
// the same structure automatically.
//
// Items are tagged with a TradeGroup. Measured items (masonry, plaster, flooring, painting,
// openings) use the normal IS 1200 tolerances. Items that can only be estimated from typical
// ranges without structural drawings (slab concrete, reinforcement steel) use the
// INDICATIVE group, which the audit treats with a wide tolerance and plain wording.
package takeoff

import (
	"errors"
	"fmt"
	"sort"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/flooring"
	"github.com/buildcost/api/internal/calc/masonry"
	"github.com/buildcost/api/internal/calc/plaster"
	"github.com/shopspring/decimal"
)

// WallSide says which walls an opening sits in.
type WallSide string

const (
	ExternalWall WallSide = "EXTERNAL"
	InternalWall WallSide = "INTERNAL"
)

// Opening is a group of identical doors or windows.
type Opening struct {
	Tag     string          `json:"tag"`
	Count   int             `json:"count"`
	WidthM  decimal.Decimal `json:"width_m"`
	HeightM decimal.Decimal `json:"height_m"`
	Wall    WallSide        `json:"wall"` // EXTERNAL or INTERNAL; defaults to INTERNAL for doors, EXTERNAL for windows
}

// Room is a room's clear inside size, as printed on a floor plan.
type Room struct {
	Name     string          `json:"name"`
	LengthM  decimal.Decimal `json:"length_m"`
	BreadthM decimal.Decimal `json:"breadth_m"`
	// DoorWidthsM lists the doors into this room, so skirting is not booked across them.
	DoorWidthsM []decimal.Decimal `json:"door_widths_m,omitempty"`
}

// Floor describes one storey.
type Floor struct {
	Label               string          `json:"label"`
	FloorToFloorHeightM decimal.Decimal `json:"floor_to_floor_height_m"` // default 3.10
	SlabThicknessM      decimal.Decimal `json:"slab_thickness_m"`        // default 0.125
	// FootprintAreaSqM is the covered area of the slab over this floor (outside wall to outside wall).
	FootprintAreaSqM decimal.Decimal `json:"footprint_area_sqm"`
	// ExternalWallCentreLineM is the total centre-line length of the outer walls.
	ExternalWallCentreLineM decimal.Decimal `json:"external_wall_centre_line_m"`
	// InternalWallLengthM is the total length of inside walls. For full-brick inside walls
	// give centre-line length; for half-brick partitions give clear length between walls.
	InternalWallLengthM    decimal.Decimal `json:"internal_wall_length_m"`
	InternalWallThicknessM decimal.Decimal `json:"internal_wall_thickness_m"` // default 0.115
	// TJunctions and CrossJunctions count where full-brick walls meet (centre-line method).
	TJunctions     int       `json:"t_junctions"`
	CrossJunctions int       `json:"cross_junctions"`
	Rooms          []Room    `json:"rooms"`
	Doors          []Opening `json:"doors"`
	Windows        []Opening `json:"windows"`
}

// HouseGeometry is the whole building.
type HouseGeometry struct {
	ExternalWallThicknessM decimal.Decimal `json:"external_wall_thickness_m"` // default 0.23
	ParapetHeightM         decimal.Decimal `json:"parapet_height_m"`          // default 0 (no parapet)
	ParapetThicknessM      decimal.Decimal `json:"parapet_thickness_m"`       // default 0.115
	Floors                 []Floor         `json:"floors"`
}

// Line is one computed quantity, with its basis spelled out for the report.
type Line struct {
	WBSCode     string          `json:"wbs_code"`
	Description string          `json:"description"`
	Unit        string          `json:"unit"`
	TradeGroup  string          `json:"trade_group"`
	Quantity    decimal.Decimal `json:"quantity"`
	Basis       string          `json:"basis"`
	Provenance  string          `json:"provenance"` // DRAWING_TAKEOFF | TYPICAL_RANGE
}

// Result is the full takeoff.
type Result struct {
	Lines          []Line          `json:"lines"`
	BuiltUpSqM     decimal.Decimal `json:"built_up_sqm"`
	BuiltUpSqFt    decimal.Decimal `json:"built_up_sqft"`
	Assumptions    []string        `json:"assumptions"`
	FloorsMeasured int             `json:"floors_measured"`
}

// WBS codes produced (they match infra/migrations/0002_seed_v1.up.sql).
const (
	WBSFullBrick    = "WBS-07.01"
	WBSHalfBrick    = "WBS-07.02"
	WBSIntPlaster   = "WBS-09.01"
	WBSExtPlaster   = "WBS-09.02"
	WBSFlooring     = "WBS-10.02"
	WBSSkirting     = "WBS-10.03"
	WBSOpenings     = "WBS-11.01"
	WBSIntPaint     = "WBS-12.02"
	WBSExtPaint     = "WBS-12.03"
	WBSSlab         = "WBS-04.05"
	WBSSteel        = "WBS-06.01"
	TradeIndicative = "INDICATIVE"
)

var (
	defaultFFH        = decimalx.D("3.10")
	defaultSlab       = decimalx.D("0.125")
	defaultExtWall    = decimalx.D("0.23")
	defaultIntWall    = decimalx.D("0.115")
	defaultParapetT   = decimalx.D("0.115")
	sqmToSqft         = decimalx.D("10.7639")
	beamAllowance     = decimalx.D("1.15")
	halfBrickBoundary = decimalx.D("0.15")
)

// SteelKgPerSqFt is the typical reinforcement for load-bearing-frame houses by storeys
// (midpoints of published residential ranges: 1 storey 3.5–4.5, 2 storeys 4.0–5.0,
// 3+ storeys 4.5–6.0 kg per sq ft).
func SteelKgPerSqFt(floors int) decimal.Decimal {
	switch {
	case floors <= 1:
		return decimalx.D("4.0")
	case floors == 2:
		return decimalx.D("4.5")
	default:
		return decimalx.D("5.25")
	}
}

func orDefault(v, d decimal.Decimal) decimal.Decimal {
	if v.LessThanOrEqual(decimal.Zero) {
		return d
	}
	return v
}

func sideOf(o Opening, fallback WallSide) WallSide {
	if o.Wall == ExternalWall || o.Wall == InternalWall {
		return o.Wall
	}
	return fallback
}

// Validate reports the first problem that would make the takeoff meaningless.
func (g HouseGeometry) Validate() error {
	if len(g.Floors) == 0 {
		return errors.New("add at least one floor")
	}
	for i, f := range g.Floors {
		name := f.Label
		if name == "" {
			name = fmt.Sprintf("floor %d", i+1)
		}
		if f.ExternalWallCentreLineM.LessThanOrEqual(decimal.Zero) {
			return fmt.Errorf("%s: outer wall length is missing", name)
		}
		if len(f.Rooms) == 0 {
			return fmt.Errorf("%s: add the rooms with their sizes", name)
		}
		for _, rm := range f.Rooms {
			if rm.LengthM.LessThanOrEqual(decimal.Zero) || rm.BreadthM.LessThanOrEqual(decimal.Zero) {
				return fmt.Errorf("%s: room %q needs a length and breadth", name, rm.Name)
			}
		}
		for _, o := range append(append([]Opening{}, f.Doors...), f.Windows...) {
			if o.Count <= 0 || o.WidthM.LessThanOrEqual(decimal.Zero) || o.HeightM.LessThanOrEqual(decimal.Zero) {
				return fmt.Errorf("%s: opening %q needs a count, width and height", name, o.Tag)
			}
		}
		if f.FloorToFloorHeightM.GreaterThan(decimal.Zero) && f.FloorToFloorHeightM.LessThan(decimalx.D("2.4")) {
			return fmt.Errorf("%s: floor height %s m is too low for a house", name, f.FloorToFloorHeightM)
		}
	}
	return nil
}

// Compute runs the takeoff.
func Compute(g HouseGeometry) (Result, error) {
	if err := g.Validate(); err != nil {
		return Result{}, err
	}
	extT := orDefault(g.ExternalWallThicknessM, defaultExtWall)
	totals := map[string]decimal.Decimal{}
	add := func(code string, q decimal.Decimal) { totals[code] = totals[code].Add(q) }

	var res Result
	res.Assumptions = append(res.Assumptions,
		"Room sizes are clear inside dimensions from the floor plan.",
		"Wall height is floor-to-floor height less slab thickness; beam depth is not deducted from masonry.",
		"Internal plaster and paint cover room walls; paint also covers ceilings.",
	)
	totalHeight := decimal.Zero
	outerPerimeterTop := decimal.Zero

	for _, f := range g.Floors {
		ffh := orDefault(f.FloorToFloorHeightM, defaultFFH)
		slab := orDefault(f.SlabThicknessM, defaultSlab)
		wallH := ffh.Sub(slab)
		intT := orDefault(f.InternalWallThicknessM, defaultIntWall)
		totalHeight = totalHeight.Add(ffh)

		var extOpen, intOpen []masonry.MasonryOpening
		var intPlasterOpen, extPlasterOpen []plaster.PlasterOpening
		openingArea := decimal.Zero
		collect := func(list []Opening, fallback WallSide, window bool) {
			for _, o := range list {
				side := sideOf(o, fallback)
				for k := 0; k < o.Count; k++ {
					tag := fmt.Sprintf("%s-%d", o.Tag, k+1)
					mo := masonry.MasonryOpening{Tag: tag, WidthM: o.WidthM, HeightM: o.HeightM}
					depth := intT
					faces := 2
					if side == ExternalWall {
						depth = extT
						faces = 1
						extOpen = append(extOpen, mo)
						extPlasterOpen = append(extPlasterOpen, plaster.PlasterOpening{Tag: tag, WidthM: o.WidthM, HeightM: o.HeightM, RevealDepthM: extT, HasSill: window, PlasteredFaces: 1, BothFacesSameSpec: true})
					} else {
						intOpen = append(intOpen, mo)
					}
					intPlasterOpen = append(intPlasterOpen, plaster.PlasterOpening{Tag: tag, WidthM: o.WidthM, HeightM: o.HeightM, RevealDepthM: depth, HasSill: window, PlasteredFaces: faces, BothFacesSameSpec: true})
				}
				openingArea = openingArea.Add(decimal.NewFromInt(int64(o.Count)).Mul(o.WidthM).Mul(o.HeightM))
			}
		}
		collect(f.Doors, InternalWall, false)
		collect(f.Windows, ExternalWall, true)

		// Masonry: outer walls (and full-brick inner walls) by the centre-line method.
		fullCL := f.ExternalWallCentreLineM
		fullOpen := extOpen
		halfLen := decimal.Zero
		if f.InternalWallLengthM.GreaterThan(decimal.Zero) {
			if intT.LessThan(halfBrickBoundary) {
				halfLen = f.InternalWallLengthM
			} else {
				fullCL = fullCL.Add(f.InternalWallLengthM)
				fullOpen = append(fullOpen, intOpen...)
			}
		}
		full, err := masonry.CalculateCentreLine(masonry.CentreLineInput{
			GrossCentreLineM: fullCL, WallThicknessM: extT, WallHeightM: wallH,
			TJunctionCount: f.TJunctions, CrossJunctionCnt: f.CrossJunctions, Openings: fullOpen,
		})
		if err != nil {
			return Result{}, fmt.Errorf("%s masonry: %w", f.Label, err)
		}
		add(WBSFullBrick, full.Booked)
		if halfLen.GreaterThan(decimal.Zero) {
			half, err := masonry.CalculateCentreLine(masonry.CentreLineInput{
				GrossCentreLineM: halfLen, WallThicknessM: intT, WallHeightM: wallH, Openings: intOpen,
			})
			if err != nil {
				return Result{}, fmt.Errorf("%s partitions: %w", f.Label, err)
			}
			add(WBSHalfBrick, half.Booked)
		}

		// Rooms: flooring, skirting, internal wall area, ceiling area.
		roomWallGross := decimal.Zero
		ceiling := decimal.Zero
		for _, rm := range f.Rooms {
			var th []flooring.ThresholdArea
			for _, dw := range rm.DoorWidthsM {
				th = append(th, flooring.ThresholdArea{DoorWidthM: dw, WallThicknessM: decimal.Zero})
			}
			fl, err := flooring.CalculateRoomFloor(flooring.RoomFloorInput{ClearLengthM: rm.LengthM, ClearBreadthM: rm.BreadthM, Thresholds: th})
			if err != nil {
				return Result{}, fmt.Errorf("%s room %q: %w", f.Label, rm.Name, err)
			}
			add(WBSFlooring, fl.NetFloorBooked)
			add(WBSSkirting, fl.SkirtingNetRM)
			perim := decimal.NewFromInt(2).Mul(rm.LengthM.Add(rm.BreadthM))
			roomWallGross = roomWallGross.Add(perim.Mul(wallH))
			ceiling = ceiling.Add(rm.LengthM.Mul(rm.BreadthM))
		}
		ip, err := plaster.CalculateWallPlaster(roomWallGross, decimal.Zero, intPlasterOpen)
		if err != nil {
			return Result{}, fmt.Errorf("%s internal plaster: %w", f.Label, err)
		}
		add(WBSIntPlaster, ip.BookedSqM)
		add(WBSIntPaint, ip.BookedSqM.Add(decimalx.Round2(ceiling)))
		add(WBSOpenings, decimalx.Round2(openingArea))

		// External face of this floor's outer walls.
		outerPerim := f.ExternalWallCentreLineM.Add(decimal.NewFromInt(4).Mul(extT))
		outerPerimeterTop = outerPerim
		ep, err := plaster.CalculateWallPlaster(decimal.Zero, outerPerim.Mul(ffh), extPlasterOpen)
		if err != nil {
			return Result{}, fmt.Errorf("%s external plaster: %w", f.Label, err)
		}
		add(WBSExtPlaster, ep.BookedSqM)
		add(WBSExtPaint, ep.BookedSqM)

		// Footprint for slab and steel: given, or estimated from rooms plus walls.
		fp := f.FootprintAreaSqM
		if fp.LessThanOrEqual(decimal.Zero) {
			fp = ceiling.Add(f.ExternalWallCentreLineM.Mul(extT)).Add(f.InternalWallLengthM.Mul(intT))
			res.Assumptions = append(res.Assumptions, fmt.Sprintf("%s footprint estimated from rooms and walls (%s m2).", labelOr(f.Label), decimalx.Round2(fp)))
		}
		res.BuiltUpSqM = res.BuiltUpSqM.Add(fp)
		add(WBSSlab, fp.Mul(slab).Mul(beamAllowance))
		res.FloorsMeasured++
	}

	// Parapet on the roof, both faces plastered and painted.
	if g.ParapetHeightM.GreaterThan(decimal.Zero) {
		pt := orDefault(g.ParapetThicknessM, defaultParapetT)
		pp, err := masonry.CalculateCentreLine(masonry.CentreLineInput{GrossCentreLineM: outerPerimeterTop, WallThicknessM: pt, WallHeightM: g.ParapetHeightM})
		if err == nil {
			if pt.LessThan(halfBrickBoundary) {
				add(WBSHalfBrick, pp.Booked)
			} else {
				add(WBSFullBrick, pp.Booked)
			}
		}
		face := decimalx.Round2(outerPerimeterTop.Mul(g.ParapetHeightM))
		add(WBSExtPlaster, face.Mul(decimal.NewFromInt(2)))
		add(WBSExtPaint, face.Mul(decimal.NewFromInt(2)))
	}

	res.BuiltUpSqM = decimalx.Round2(res.BuiltUpSqM)
	res.BuiltUpSqFt = decimalx.Round2(res.BuiltUpSqM.Mul(sqmToSqft))
	steel := decimalx.Round2(res.BuiltUpSqFt.Mul(SteelKgPerSqFt(len(g.Floors))))
	totals[WBSSteel] = steel
	res.Assumptions = append(res.Assumptions,
		"Slab concrete is slab area times thickness plus 15% for beams; footings and columns need structural drawings.",
		fmt.Sprintf("Steel is a typical-range figure of %s kg per sq ft for %d storey(s), not a bar bending schedule.", SteelKgPerSqFt(len(g.Floors)), len(g.Floors)),
	)

	meta := map[string]struct {
		desc, unit, trade, basis, prov string
	}{
		WBSFullBrick:  {"230mm brick masonry", "m3", "MASONRY", "Centre-line method with T and cross junction and opening deductions (IS 1200 Part 3)", "DRAWING_TAKEOFF"},
		WBSHalfBrick:  {"115mm half-brick partition", "m2", "MASONRY", "Partition length times height less openings over 0.1 m2 (IS 1200 Part 3)", "DRAWING_TAKEOFF"},
		WBSIntPlaster: {"Internal plaster", "m2", "PLASTER", "Room perimeters times wall height with IS 1200 Part 12 opening tiers", "DRAWING_TAKEOFF"},
		WBSExtPlaster: {"External plaster", "m2", "PLASTER", "Outer perimeter times building height with IS 1200 Part 12 opening tiers", "DRAWING_TAKEOFF"},
		WBSFlooring:   {"Floor tiling", "m2", "FLOORING", "Sum of room clear areas (IS 1200 Part 11)", "DRAWING_TAKEOFF"},
		WBSSkirting:   {"Skirting", "rm", "FLOORING", "Room perimeters less door widths", "DRAWING_TAKEOFF"},
		WBSOpenings:   {"Doors and windows", "m2", "OTHER", "Sum of opening sizes", "DRAWING_TAKEOFF"},
		WBSIntPaint:   {"Internal paint", "m2", "PLASTER", "Internal plaster area plus ceilings", "DRAWING_TAKEOFF"},
		WBSExtPaint:   {"External paint", "m2", "PLASTER", "Same as external plaster area", "DRAWING_TAKEOFF"},
		WBSSlab:       {"RCC slabs and beams", "m3", TradeIndicative, "Slab area times thickness plus 15% for beams", "TYPICAL_RANGE"},
		WBSSteel:      {"Reinforcement steel", "kg", TradeIndicative, "Typical kg per sq ft for the number of storeys", "TYPICAL_RANGE"},
	}
	codes := make([]string, 0, len(totals))
	for c := range totals {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		q := decimalx.Round2(totals[c])
		if q.LessThanOrEqual(decimal.Zero) {
			continue
		}
		m := meta[c]
		res.Lines = append(res.Lines, Line{WBSCode: c, Description: m.desc, Unit: m.unit, TradeGroup: m.trade, Quantity: q, Basis: m.basis, Provenance: m.prov})
	}
	return res, nil
}

func labelOr(l string) string {
	if l == "" {
		return "Floor"
	}
	return l
}

// AssessContractorItems builds the assessed side of the audit.
//
// For each contractor item: when the takeoff has the same WBS code and unit, the assessed
// quantity is BuildCost's own figure; otherwise it falls back to the contractor's quantity
// (rate and scope checks still run). The returned coverage is the share of the contractor's
// stated amount whose quantity was checked independently, so the report can say plainly
// how much of the quote was verified.
func AssessContractorItems(contractor []audit.ContractorItem, rateByWBS map[string]decimal.Decimal, tk *Result) ([]audit.AssessedItem, Coverage) {
	byCode := map[string]Line{}
	if tk != nil {
		for _, l := range tk.Lines {
			byCode[l.WBSCode] = l
		}
	}
	var cov Coverage
	out := make([]audit.AssessedItem, 0, len(contractor))
	for i, c := range contractor {
		rate := c.RateINR
		if br, ok := rateByWBS[c.WBSCode]; ok {
			rate = br
		}
		item := audit.AssessedItem{
			ItemID:          fmt.Sprintf("A-%d", i+1),
			WBSCode:         c.WBSCode,
			Description:     c.Description,
			Unit:            c.Unit,
			TradeGroup:      "OTHER",
			Quantity:        c.Quantity,
			RateINR:         rate,
			ProvenanceBadge: "USER_CONFIRMED",
		}
		cov.TotalAmountINR = cov.TotalAmountINR.Add(c.StatedAmountINR)
		if l, ok := byCode[c.WBSCode]; ok && unitsMatch(l.Unit, c.Unit) {
			item.Quantity = l.Quantity
			item.TradeGroup = l.TradeGroup
			item.ProvenanceBadge = l.Provenance
			if l.Provenance == "TYPICAL_RANGE" {
				cov.RangeCheckedAmountINR = cov.RangeCheckedAmountINR.Add(c.StatedAmountINR)
			} else {
				cov.MeasuredAmountINR = cov.MeasuredAmountINR.Add(c.StatedAmountINR)
			}
		}
		item.AmountINR = decimalx.Round2(item.Quantity.Mul(rate))
		out = append(out, item)
	}
	cov.finish()
	return out, cov
}

// Coverage tells the customer how much of the quote's money had its quantity checked.
type Coverage struct {
	TotalAmountINR        decimal.Decimal `json:"total_amount_inr"`
	MeasuredAmountINR     decimal.Decimal `json:"measured_amount_inr"`
	RangeCheckedAmountINR decimal.Decimal `json:"range_checked_amount_inr"`
	MeasuredPct           decimal.Decimal `json:"measured_pct"`
	RangeCheckedPct       decimal.Decimal `json:"range_checked_pct"`
	RateOnlyPct           decimal.Decimal `json:"rate_only_pct"`
	Level                 string          `json:"level"` // HIGH | MEDIUM | LOW
}

func (c *Coverage) finish() {
	if c.TotalAmountINR.LessThanOrEqual(decimal.Zero) {
		c.Level = "LOW"
		return
	}
	h := decimal.NewFromInt(100)
	c.MeasuredPct = c.MeasuredAmountINR.Div(c.TotalAmountINR).Mul(h).Round(1)
	c.RangeCheckedPct = c.RangeCheckedAmountINR.Div(c.TotalAmountINR).Mul(h).Round(1)
	c.RateOnlyPct = h.Sub(c.MeasuredPct).Sub(c.RangeCheckedPct).Round(1)
	checked := c.MeasuredPct.Add(c.RangeCheckedPct)
	switch {
	case c.MeasuredPct.GreaterThanOrEqual(decimal.NewFromInt(40)) && checked.GreaterThanOrEqual(decimal.NewFromInt(60)):
		c.Level = "HIGH"
	case checked.GreaterThanOrEqual(decimal.NewFromInt(30)):
		c.Level = "MEDIUM"
	default:
		c.Level = "LOW"
	}
}

func unitsMatch(a, b string) bool {
	norm := func(s string) string {
		switch s {
		case "m3", "M3", "cum", "CUM", "cu.m", "Cum":
			return "m3"
		case "m2", "M2", "sqm", "SQM", "sq.m", "Sqm":
			return "m2"
		case "rm", "RM", "rmt", "RMT", "m", "Rm":
			return "rm"
		case "kg", "KG", "Kg":
			return "kg"
		}
		return s
	}
	return norm(a) == norm(b)
}
