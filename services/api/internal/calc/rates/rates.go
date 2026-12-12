package rates

import (
	"errors"
	"time"

	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// MaterialCoefficients stores CPWD DAR theoretical material consumptions per unit of work.
type MaterialCoefficients struct {
	WBSCode       string          `json:"wbs_code"`
	CementKg      decimal.Decimal `json:"cement_kg"`
	SandCum       decimal.Decimal `json:"sand_cum"`
	AggregateCum  decimal.Decimal `json:"aggregate_cum"`
	BricksOrAAC   decimal.Decimal `json:"bricks_or_aac_nos"`
}

// DARMaterialTable provides deterministic V1 CPWD DAR baseline material coefficients.
var DARMaterialTable = map[string]MaterialCoefficients{
	"WBS-03.01": {WBSCode: "WBS-03.01", CementKg: decimalx.D("170"), SandCum: decimalx.D("0.47"), AggregateCum: decimalx.D("0.94")},
	"WBS-04.M20": {WBSCode: "WBS-04.M20", CementKg: decimalx.D("400"), SandCum: decimalx.D("0.44"), AggregateCum: decimalx.D("0.88")},
	"WBS-04.01": {WBSCode: "WBS-04.01", CementKg: decimalx.D("330"), SandCum: decimalx.D("0.42"), AggregateCum: decimalx.D("0.84")},
	"WBS-04.02": {WBSCode: "WBS-04.02", CementKg: decimalx.D("330"), SandCum: decimalx.D("0.42"), AggregateCum: decimalx.D("0.84")},
	"WBS-07.01": {WBSCode: "WBS-07.01", CementKg: decimalx.D("62.5"), SandCum: decimalx.D("0.30"), BricksOrAAC: decimalx.D("500")},
	"WBS-07.02": {WBSCode: "WBS-07.02", CementKg: decimalx.D("10.5"), SandCum: decimalx.D("0.035"), BricksOrAAC: decimalx.D("57")},
	"WBS-09.01": {WBSCode: "WBS-09.01", CementKg: decimalx.D("3.60"), SandCum: decimalx.D("0.015")},
	"WBS-09.02": {WBSCode: "WBS-09.02", CementKg: decimalx.D("6.75"), SandCum: decimalx.D("0.019")},
}

// MaterialSummary aggregates project-wide theoretical cement, sand, aggregate, and brick requirements.
type MaterialSummary struct {
	TotalCementKg   decimal.Decimal `json:"total_cement_kg"`
	TotalCementBags decimal.Decimal `json:"total_cement_bags"`
	TotalSandCum    decimal.Decimal `json:"total_sand_cum"`
	TotalAggCum     decimal.Decimal `json:"total_agg_cum"`
	TotalBricksNos  decimal.Decimal `json:"total_bricks_nos"`
}

// WorkQuantityInput pairs a WBS/DAR key with a measured net quantity.
type WorkQuantityInput struct {
	CoeffKey string          `json:"coeff_key"`
	NetQty   decimal.Decimal `json:"net_qty"`
}

// ComputeMaterialRequirements extracts total material demands deterministically.
func ComputeMaterialRequirements(items []WorkQuantityInput) (MaterialSummary, error) {
	var out MaterialSummary
	bagWeight := decimalx.D("50")
	for _, it := range items {
		if it.NetQty.IsNegative() {
			return out, errors.New("negative work quantity not permitted")
		}
		c, ok := DARMaterialTable[it.CoeffKey]
		if !ok {
			continue
		}
		out.TotalCementKg = out.TotalCementKg.Add(it.NetQty.Mul(c.CementKg))
		out.TotalSandCum = out.TotalSandCum.Add(it.NetQty.Mul(c.SandCum))
		out.TotalAggCum = out.TotalAggCum.Add(it.NetQty.Mul(c.AggregateCum))
		out.TotalBricksNos = out.TotalBricksNos.Add(it.NetQty.Mul(c.BricksOrAAC))
	}
	out.TotalCementBags = decimalx.Round2(out.TotalCementKg.Div(bagWeight))
	out.TotalCementKg = decimalx.Round2(out.TotalCementKg)
	out.TotalSandCum = decimalx.Round2(out.TotalSandCum)
	out.TotalAggCum = decimalx.Round2(out.TotalAggCum)
	out.TotalBricksNos = out.TotalBricksNos.Round(0)
	return out, nil
}

// RateComponent is a single material, labour, or plant input inside a rate build-up.
type RateComponent struct {
	ResourceType     string          `json:"resource_type"` // MATERIAL | LABOUR | PLANT | CARRIAGE
	ResourceName     string          `json:"resource_name"`
	Coefficient      decimal.Decimal `json:"coefficient"`
	WastagePct       decimal.Decimal `json:"wastage_pct"`
	CoefficientHasWastage bool       `json:"coefficient_has_wastage"` // enforces no double-wastage rule
	UnitRateINR      decimal.Decimal `json:"unit_rate_inr"`
}

// RateBuildUpInput configures unit rate calculation.
type RateBuildUpInput struct {
	Components       []RateComponent `json:"components"`
	WaterSundriesPct decimal.Decimal `json:"water_sundries_pct"` // default 0 or 1.5
	OHPPct           decimal.Decimal `json:"ohp_pct"`            // default 15.0
	GSTRatePct       decimal.Decimal `json:"gst_rate_pct"`       // default 18.0
}

// RateBuildUpResult returns itemized direct cost, OH&P, and final excl/incl GST rates.
type RateBuildUpResult struct {
	MaterialCostINR   decimal.Decimal `json:"material_cost_inr"`
	LabourCostINR     decimal.Decimal `json:"labour_cost_inr"`
	PlantCostINR      decimal.Decimal `json:"plant_cost_inr"`
	DirectCostINR     decimal.Decimal `json:"direct_cost_inr"`
	SubtotalINR       decimal.Decimal `json:"subtotal_inr"`
	OHPAmountINR      decimal.Decimal `json:"ohp_amount_inr"`
	RateExclGSTINR    decimal.Decimal `json:"rate_excl_gst_inr"`
	RateInclGSTINR    decimal.Decimal `json:"rate_incl_gst_inr"`
}

// BuildUnitRate deterministically calculates unit rate build-up while blocking double wastage.
func BuildUnitRate(in RateBuildUpInput) (RateBuildUpResult, error) {
	hundred := decimal.NewFromInt(100)
	one := decimal.NewFromInt(1)
	var out RateBuildUpResult

	for _, c := range in.Components {
		if c.Coefficient.IsNegative() || c.UnitRateINR.IsNegative() || c.WastagePct.IsNegative() {
			return out, errors.New("negative coefficient, rate, or wastage not permitted")
		}
		if c.CoefficientHasWastage && c.WastagePct.GreaterThan(decimal.Zero) {
			return out, errors.New("double-wastage violation: coefficient already includes wastage")
		}
		effQty := c.Coefficient.Mul(one.Add(c.WastagePct.Div(hundred)))
		cost := effQty.Mul(c.UnitRateINR)
		switch c.ResourceType {
		case "MATERIAL":
			out.MaterialCostINR = out.MaterialCostINR.Add(cost)
		case "LABOUR":
			out.LabourCostINR = out.LabourCostINR.Add(cost)
		default:
			out.PlantCostINR = out.PlantCostINR.Add(cost)
		}
		out.DirectCostINR = out.DirectCostINR.Add(cost)
	}

	out.SubtotalINR = out.DirectCostINR.Mul(one.Add(in.WaterSundriesPct.Div(hundred)))
	out.OHPAmountINR = decimalx.Round2(out.SubtotalINR.Mul(in.OHPPct.Div(hundred)))
	out.RateExclGSTINR = decimalx.Round2(out.SubtotalINR.Add(out.OHPAmountINR))
	out.RateInclGSTINR = decimalx.Round2(out.RateExclGSTINR.Mul(one.Add(in.GSTRatePct.Div(hundred))))

	out.MaterialCostINR = decimalx.Round2(out.MaterialCostINR)
	out.LabourCostINR = decimalx.Round2(out.LabourCostINR)
	out.PlantCostINR = decimalx.Round2(out.PlantCostINR)
	out.DirectCostINR = decimalx.Round2(out.DirectCostINR)
	out.SubtotalINR = decimalx.Round2(out.SubtotalINR)
	return out, nil
}

// StalenessLevel classifies rate freshness per material volatility tier.
type StalenessLevel string

const (
	RateFresh   StalenessLevel = "FRESH"
	RateCaution StalenessLevel = "CAUTION"
	RateStale   StalenessLevel = "STALE"
)

// CheckStaleness evaluates age thresholds: HIGH (30/60d), MEDIUM (60/90d), LOW/SOR (180d).
func CheckStaleness(volatilityTier string, effectiveDate, asOf time.Time) StalenessLevel {
	days := int(asOf.Sub(effectiveDate).Hours() / 24)
	if days < 0 {
		days = 0
	}
	switch volatilityTier {
	case "HIGH":
		if days > 60 {
			return RateStale
		}
		if days > 30 {
			return RateCaution
		}
		return RateFresh
	case "MEDIUM":
		if days > 90 {
			return RateStale
		}
		if days > 60 {
			return RateCaution
		}
		return RateFresh
	default:
		if days > 180 {
			return RateStale
		}
		return RateFresh
	}
}
