package audit

import (
	"fmt"
	"strings"

	"github.com/buildcost/api/internal/calc/concrete"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

// ContractorItem represents one normalized line from a contractor's quotation/BOQ.
type ContractorItem struct {
	ItemID           string          `json:"item_id"`
	WBSCode          string          `json:"wbs_code"`
	Description      string          `json:"description"`
	Unit             string          `json:"unit"`
	Quantity         decimal.Decimal `json:"quantity"`
	RateINR          decimal.Decimal `json:"rate_inr"`
	StatedAmountINR  decimal.Decimal `json:"stated_amount_inr"`
	ConcreteGrade    string          `json:"concrete_grade,omitempty"`
	ClaimedNominal   bool            `json:"claimed_nominal,omitempty"`
	IsComposite      bool            `json:"is_composite,omitempty"`
	IsOverlappingLS  bool            `json:"is_overlapping_ls,omitempty"`
	HasGSTTag        bool            `json:"has_gst_tag,omitempty"`
	AdvancePct       decimal.Decimal `json:"advance_pct,omitempty"`
}

// AssessedItem represents an independent Go-calculated BOQ item for comparison.
type AssessedItem struct {
	ItemID             string          `json:"item_id"`
	WBSCode            string          `json:"wbs_code"`
	Description        string          `json:"description"`
	Unit               string          `json:"unit"`
	TradeGroup         string          `json:"trade_group"` // RCC | FORMWORK | FLOORING | MASONRY | PLASTER | EARTHWORK | REBAR | OTHER
	IsMinorItem        bool            `json:"is_minor_item"`
	Quantity           decimal.Decimal `json:"quantity"`
	RateINR            decimal.Decimal `json:"rate_inr"`
	AmountINR          decimal.Decimal `json:"amount_inr"`
	ProvenanceBadge    string          `json:"provenance_badge"`
}

// AuditFinding captures a deterministic discrepancy or verification entry.
type AuditFinding struct {
	RuleID             string          `json:"rule_id"`
	FindingCode        string          `json:"finding_code"`
	Severity           string          `json:"severity"` // CRITICAL | HIGH | MEDIUM | LOW | VERIFIED
	ContractorItemID   string          `json:"contractor_item_id,omitempty"`
	AssessedItemID     string          `json:"assessed_item_id,omitempty"`
	FinancialImpactINR decimal.Decimal `json:"financial_impact_inr"`
	Explanation        string          `json:"explanation"`
	ContractorQuestion string          `json:"contractor_question"`
}

// MandatoryScopeChecklist defines the 20 essential Indian residential construction items (RULE-SCOPE-001).
var MandatoryScopeChecklist = []struct {
	ID    int
	Code  string
	Label string
}{
	{1, "CHK-01", "Site clearing & layout marking"},
	{2, "CHK-02", "Anti-termite treatment (foundation & plinth)"},
	{3, "CHK-03", "PCC leveling course under footings & plinth beams"},
	{4, "CHK-04", "Earth backfilling, compaction & surplus soil disposal"},
	{5, "CHK-05", "Plinth beam & Damp Proof Course (DPC)"},
	{6, "CHK-06", "Concrete curing & grade/cube specification (IS 456)"},
	{7, "CHK-07", "TMT steel cutting, bending, tying & cover blocks"},
	{8, "CHK-08", "Lintels & weather shades (Chajjas) over openings"},
	{9, "CHK-09", "Staircase RCC waist slab & steps"},
	{10, "CHK-10", "Overhead tank staging & underground sump waterproofing"},
	{11, "CHK-11", "Sunken toilet waterproofing & screed protection"},
	{12, "CHK-12", "Terrace waterproofing & parapet vata"},
	{13, "CHK-13", "Chicken-mesh / fibre-mesh at RCC-masonry junctions"},
	{14, "CHK-14", "External weatherproof plaster & exterior emulsion"},
	{15, "CHK-15", "Window sills, granite thresholds & coping"},
	{16, "CHK-16", "Doors, windows, MS safety grills & hardware"},
	{17, "CHK-17", "Concealed plumbing, SWR drainage & inspection chambers"},
	{18, "CHK-18", "Concealed electrical conduits, FRLS wiring, DB & earthing"},
	{19, "CHK-19", "Plinth protection apron around house perimeter"},
	{20, "CHK-20", "Explicit GST treatment, debris clearing & Defect Liability Period"},
}

// RunAudit executes all 10 deterministic rules + 20-item checklist across contractor vs assessed BOQs.
func RunAudit(contractor []ContractorItem, assessed []AssessedItem, presentChecklistCodes map[string]bool) []AuditFinding {
	var findings []AuditFinding
	assessedByWBS := make(map[string]AssessedItem, len(assessed))
	for _, a := range assessed {
		assessedByWBS[a.WBSCode] = a
	}

	hundred := decimal.NewFromInt(100)
	one := decimal.NewFromInt(1)
	anyGSTTagged := false

	for _, c := range contractor {
		if c.HasGSTTag {
			anyGSTTagged = true
		}

		// RULE-ARITH-001: Line amount == ROUND(qty * rate, 2)
		calcAmt := decimalx.Round2(c.Quantity.Mul(c.RateINR))
		arithDiff := c.StatedAmountINR.Sub(calcAmt)
		if arithDiff.Abs().GreaterThan(one) {
			sev := severityByImpact(arithDiff.Abs(), "HIGH")
			findings = append(findings, AuditFinding{
				RuleID:             "RULE-ARITH-001",
				FindingCode:        "ARITH-ERR",
				Severity:           sev,
				ContractorItemID:   c.ItemID,
				FinancialImpactINR: arithDiff,
				Explanation:        fmt.Sprintf("%s: Qty %s x Rate ₹%s = ₹%s, but contractor stated ₹%s (difference ₹%s).", c.Description, c.Quantity.String(), c.RateINR.String(), calcAmt.StringFixed(2), c.StatedAmountINR.StringFixed(2), arithDiff.StringFixed(2)),
				ContractorQuestion: fmt.Sprintf("Please correct the multiplication error on '%s' where Qty x Rate equals ₹%s instead of ₹%s.", c.Description, calcAmt.StringFixed(2), c.StatedAmountINR.StringFixed(2)),
			})
		}

		// RULE-DUP-001: Overlapping separate wastage / binding wire LS items
		if c.IsOverlappingLS {
			findings = append(findings, AuditFinding{
				RuleID:             "RULE-DUP-001",
				FindingCode:        "DUP-ITEM",
				Severity:           "HIGH",
				ContractorItemID:   c.ItemID,
				FinancialImpactINR: c.StatedAmountINR,
				Explanation:        fmt.Sprintf("%s (₹%s) duplicates work already included in composite unit rates.", c.Description, c.StatedAmountINR.StringFixed(2)),
				ContractorQuestion: fmt.Sprintf("Confirm removal of separate '%s' charge (₹%s) since composite supply/fixing rates already cover binding wire and rolling margin.", c.Description, c.StatedAmountINR.StringFixed(2)),
			})
		}

		// RULE-MAT-001: IS 456 M25 nominal mix guard
		if c.ConcreteGrade != "" {
			mv := concrete.ValidateConcreteMix(c.ConcreteGrade, c.ClaimedNominal, nil)
			if !mv.Valid {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-MAT-001",
					FindingCode:        "MAT-SPEC-MISMATCH",
					Severity:           "CRITICAL",
					ContractorItemID:   c.ItemID,
					FinancialImpactINR: decimal.Zero,
					Explanation:        mv.Message,
					ContractorQuestion: fmt.Sprintf("Confirm %s concrete will follow an IS 10262 laboratory Design Mix (min 300-330 kg/m3 cement) rather than a nominal ratio.", c.ConcreteGrade),
				})
			}
		}

		// RULE-TAX-001: High front-loaded advance
		if c.AdvancePct.GreaterThan(decimal.NewFromInt(20)) {
			findings = append(findings, AuditFinding{
				RuleID:             "RULE-TAX-001",
				FindingCode:        "TAX-SCOPE-AMBIGUITY",
				Severity:           "HIGH",
				ContractorItemID:   c.ItemID,
				FinancialImpactINR: decimal.Zero,
				Explanation:        fmt.Sprintf("Advance milestone of %s%% exceeds safe residential ceiling of 20%%.", c.AdvancePct.String()),
				ContractorQuestion: "Revise payment milestones so mobilization advance does not exceed 10-15% against verified site mobilization.",
			})
		}

		a, hasMatch := assessedByWBS[c.WBSCode]
		if !hasMatch {
			continue
		}

		// RULE-UNIT-001: Incompatible units
		if !strings.EqualFold(strings.TrimSpace(c.Unit), strings.TrimSpace(a.Unit)) {
			findings = append(findings, AuditFinding{
				RuleID:             "RULE-UNIT-001",
				FindingCode:        "UNIT-MISMATCH",
				Severity:           "CRITICAL",
				ContractorItemID:   c.ItemID,
				AssessedItemID:     a.ItemID,
				FinancialImpactINR: c.StatedAmountINR.Sub(a.AmountINR),
				Explanation:        fmt.Sprintf("%s billed in '%s' while IS 1200 specifies '%s'.", c.Description, c.Unit, a.Unit),
				ContractorQuestion: fmt.Sprintf("Restate '%s' in standard unit '%s' with transparent conversion basis.", c.Description, a.Unit),
			})
			continue
		}

		// RULE-QTY-001 & RULE-QTY-002: Quantity variance check
		if a.Quantity.GreaterThan(decimal.Zero) {
			tolPct := qtyTolerancePct(a.TradeGroup)
			qtyDiff := c.Quantity.Sub(a.Quantity)
			qtyVarPct := qtyDiff.Div(a.Quantity).Mul(hundred)
			qtyImpact := decimalx.Round2(qtyDiff.Mul(a.RateINR))

			if qtyVarPct.GreaterThan(tolPct) && qtyImpact.Abs().GreaterThan(decimalx.D("2500")) {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-QTY-001",
					FindingCode:        "QTY-OVER",
					Severity:           severityByImpact(qtyImpact.Abs(), "MEDIUM"),
					ContractorItemID:   c.ItemID,
					AssessedItemID:     a.ItemID,
					FinancialImpactINR: qtyImpact,
					Explanation:        fmt.Sprintf("%s quoted qty %s %s exceeds %s %s %s by %s%%.", c.Description, c.Quantity.String(), c.Unit, qtyBasis(a.TradeGroup), a.Quantity.String(), a.Unit, qtyVarPct.Round(2).String()),
					ContractorQuestion: fmt.Sprintf("Provide measurement sheets for '%s' reconciling %s %s vs IS 1200 takeoff %s %s (check corner overlaps and opening deductions).", c.Description, c.Quantity.String(), c.Unit, a.Quantity.String(), a.Unit),
				})
			} else if qtyVarPct.LessThan(tolPct.Neg()) && qtyImpact.Abs().GreaterThan(decimalx.D("2500")) {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-QTY-002",
					FindingCode:        "QTY-UNDER",
					Severity:           "HIGH",
					ContractorItemID:   c.ItemID,
					AssessedItemID:     a.ItemID,
					FinancialImpactINR: qtyImpact,
					Explanation:        fmt.Sprintf("%s quoted qty %s %s is %s%% below drawing takeoff (%s %s), creating mid-project extra-claim risk.", c.Description, c.Quantity.String(), c.Unit, qtyVarPct.Abs().Round(2).String(), a.Quantity.String(), a.Unit),
					ContractorQuestion: fmt.Sprintf("Confirm '%s' quantity is locked for full drawing scope (%s %s) without hidden extra variation billing.", c.Description, a.Quantity.String(), a.Unit),
				})
			}
		}

		// RULE-RATE-001 & RULE-RATE-002: Rate variance check
		if a.RateINR.GreaterThan(decimal.Zero) {
			rateDiff := c.RateINR.Sub(a.RateINR)
			rateVarPct := rateDiff.Div(a.RateINR).Mul(hundred)
			highThresh := decimal.NewFromInt(15)
			if a.IsMinorItem {
				highThresh = decimal.NewFromInt(25)
			}
			rateImpact := decimalx.Round2(rateDiff.Mul(a.Quantity))

			if rateVarPct.GreaterThan(highThresh) {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-RATE-001",
					FindingCode:        "RATE-HIGH",
					Severity:           severityByImpact(rateImpact.Abs(), "MEDIUM"),
					ContractorItemID:   c.ItemID,
					AssessedItemID:     a.ItemID,
					FinancialImpactINR: rateImpact,
					Explanation:        fmt.Sprintf("%s quoted rate ₹%s/%s is %s%% above city benchmark ₹%s/%s.", c.Description, c.RateINR.StringFixed(2), c.Unit, rateVarPct.Round(2).String(), a.RateINR.StringFixed(2), a.Unit),
					ContractorQuestion: fmt.Sprintf("Justify the ₹%s/%s rate on '%s' against local market benchmark ₹%s/%s or specify superior material brands included.", c.RateINR.StringFixed(2), c.Unit, c.Description, a.RateINR.StringFixed(2), a.Unit),
				})
			} else if rateVarPct.LessThan(decimal.NewFromInt(-20)) {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-RATE-002",
					FindingCode:        "RATE-LOW",
					Severity:           "HIGH",
					ContractorItemID:   c.ItemID,
					AssessedItemID:     a.ItemID,
					FinancialImpactINR: rateImpact,
					Explanation:        fmt.Sprintf("%s quoted rate ₹%s/%s is %s%% below benchmark, posing material grade or thickness dilution risk.", c.Description, c.RateINR.StringFixed(2), c.Unit, rateVarPct.Abs().Round(2).String()),
					ContractorQuestion: fmt.Sprintf("Lock exact material brands, grade, and thickness in writing for '%s' given the unusually low ₹%s/%s rate.", c.Description, c.RateINR.StringFixed(2), c.Unit),
				})
			}
		}
	}

	// RULE-TAX-001: Missing GST clarity across quote
	if len(contractor) > 0 && !anyGSTTagged {
		findings = append(findings, AuditFinding{
			RuleID:             "RULE-TAX-001",
			FindingCode:        "TAX-SCOPE-AMBIGUITY",
			Severity:           "HIGH",
			FinancialImpactINR: decimal.Zero,
			Explanation:        "Contractor quotation does not explicitly clarify whether quoted rates are inclusive or exclusive of 18% GST.",
			ContractorQuestion: "Confirm in writing whether all quoted rates include or exclude GST, and state applicable GST percentage on labour/materials.",
		})
	}

	// RULE-SCOPE-001: Mandatory 20-Item Residential Completeness Checklist
	if presentChecklistCodes != nil {
		for _, chk := range MandatoryScopeChecklist {
			if !presentChecklistCodes[chk.Code] {
				findings = append(findings, AuditFinding{
					RuleID:             "RULE-SCOPE-001",
					FindingCode:        "MISSING-SCOPE",
					Severity:           "HIGH",
					FinancialImpactINR: decimal.Zero,
					Explanation:        fmt.Sprintf("Mandatory residential item omitted from contractor scope (%s): %s.", chk.Code, chk.Label),
					ContractorQuestion: fmt.Sprintf("Clarify whether '%s' is included in your quoted price or will be billed separately as an extra.", chk.Label),
				})
			}
		}
	}

	return findings
}

// qtyBasis names where the assessed quantity came from, in plain words for the report.
func qtyBasis(tradeGroup string) string {
	if strings.EqualFold(tradeGroup, "INDICATIVE") {
		return "the typical-range estimate of"
	}
	return "the IS 1200 takeoff of"
}

func qtyTolerancePct(tradeGroup string) decimal.Decimal {
	switch strings.ToUpper(tradeGroup) {
	case "RCC", "FORMWORK", "FLOORING":
		return decimal.NewFromInt(5)
	case "MASONRY", "PLASTER":
		return decimal.NewFromInt(7)
	case "EARTHWORK", "REBAR":
		return decimal.NewFromInt(10)
	case "INDICATIVE":
		// Typical-range estimates (slab concrete and steel without structural drawings).
		return decimal.NewFromInt(25)
	default:
		return decimal.NewFromInt(7)
	}
}

func severityByImpact(absImpact decimal.Decimal, minSev string) string {
	if absImpact.GreaterThanOrEqual(decimal.NewFromInt(50000)) {
		return "CRITICAL"
	}
	if absImpact.GreaterThanOrEqual(decimal.NewFromInt(15000)) {
		return "HIGH"
	}
	return minSev
}
