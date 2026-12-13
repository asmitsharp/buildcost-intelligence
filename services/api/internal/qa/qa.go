package qa

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/concrete"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

var (
	// numTokenRe matches numbers/currencies including Indian Lakhs grouping (e.g. 1,38,327.78 or 38.03%).
	numTokenRe = regexp.MustCompile(`(?:\d{1,3}(?:,\d{2,3})*|\d+)(?:\.\d+)?`)
	// unitExpRe strips unit superscripts (m2, m3) and BIS code identifiers (IS 1200, IS 456, Fe 500D)
	// before numeric verification so they are not misread as standalone quantities or prices.
	unitExpRe = regexp.MustCompile(`(?i)(?:\bm[23]\b|\bIS\s*(?:1200|456|10262|2502|2)(?::\d{4})?\b|\bFe\s*(?:415|500|550)D?\b)`)

	prohibitedPhrases = []string{
		"guaranteed savings",
		"guaranteed contractor savings",
		"structurally safe",
		"licensed structural design certification",
	}
)

// StagingSummary provides staging confirmation checks for Automated QA Gate.
type StagingSummary struct {
	PendingCount int `json:"pending_count"`
}

// NarrativeDraft pairs AI or template text with canonical allowed numbers.
type NarrativeDraft struct {
	FindingCode    string            `json:"finding_code"`
	Text           string            `json:"text"`
	AllowedNumbers []decimal.Decimal `json:"allowed_numbers"`
	FallbackText   string            `json:"fallback_text"`
}

// GateInput holds the complete pre-snapshot candidate payload for Automated QA verification.
type GateInput struct {
	ProjectCode          string                     `json:"project_code"`
	Service              string                     `json:"service"`
	AssignedTier         string                     `json:"assigned_tier"`
	ReviewMode           string                     `json:"review_mode"`
	City                 string                     `json:"city"`
	State                string                     `json:"state"`
	BuiltUpAreaSqFt      decimal.Decimal            `json:"built_up_area_sqft"`
	Staging              StagingSummary             `json:"staging"`
	AbstractTotalExclGST decimal.Decimal            `json:"abstract_total_excl_gst"`
	ContractorItems      []audit.ContractorItem     `json:"contractor_items"`
	AssessedItems        []audit.AssessedItem       `json:"assessed_items"`
	MeasurementTotals    map[string]decimal.Decimal `json:"measurement_totals"` // item_id -> net qty
	Narratives           []NarrativeDraft           `json:"narratives"`
	Findings             []audit.AuditFinding       `json:"findings"`
	HasStaleRates        bool                       `json:"has_stale_rates"`
	StaleRateDisclosed   bool                       `json:"stale_rate_disclosed"`
	DisclaimerText       string                     `json:"disclaimer_text"`
	// QuantityCoverage says how much of the quote's money had its quantity checked
	// independently (measured from the house description, or against a typical range).
	QuantityCoverage any `json:"quantity_coverage,omitempty"`
}

// GateResult reports individual QA check outcomes and the immutable frozen snapshot JSON.
type GateResult struct {
	Passed          bool            `json:"passed"`
	ChecksPassed    map[string]bool `json:"checks_passed"`
	Blockers        []string        `json:"blockers,omitempty"`
	SnapshotPayload json.RawMessage `json:"snapshot_payload,omitempty"`
	SHA256Checksum  string          `json:"sha256_checksum,omitempty"`
}

// VerifyNarrativeNumbers extracts every numeric token from AI narrative prose and asserts exact match
// against canonical decimal figures (tolerance 0.01). Returns verified text or fallback template.
func VerifyNarrativeNumbers(draft string, allowed []decimal.Decimal, fallback string) (verifiedText string, aiAccepted bool) {
	if strings.TrimSpace(draft) == "" {
		return fallback, false
	}
	sanitized := unitExpRe.ReplaceAllString(draft, "")
	matches := numTokenRe.FindAllString(sanitized, -1)
	tol := decimalx.D("0.01")

	for _, rawTok := range matches {
		clean := strings.ReplaceAll(rawTok, ",", "")
		val, err := decimal.NewFromString(clean)
		if err != nil {
			return fallback, false
		}
		matched := false
		for _, okVal := range allowed {
			if val.Sub(okVal).Abs().LessThanOrEqual(tol) {
				matched = true
				break
			}
		}
		if !matched {
			return fallback, false
		}
	}
	return draft, true
}

// EvaluateAutomatedGate runs all 6 Zero-Defect QA assertions and seals ReportSnapshot JSON on pass.
func EvaluateAutomatedGate(in GateInput) (GateResult, error) {
	checks := map[string]bool{
		"staging_exhausted":       false,
		"reconciliation_exact":    false,
		"domain_is456_compliant":  false,
		"ai_numeric_verified":     false,
		"stale_rate_disclosed":    false,
		"disclaimer_and_language": false,
	}
	var blockers []string

	// 1. Staging exhaustion
	if in.Staging.PendingCount == 0 {
		checks["staging_exhausted"] = true
	} else {
		blockers = append(blockers, fmt.Sprintf("unresolved staging records remaining: %d", in.Staging.PendingCount))
	}

	// 2. Exact reconciliation & Measurement-to-BOQ parity
	sumAssessed := decimal.Zero
	reconciledQty := true
	for _, it := range in.AssessedItems {
		if it.Quantity.IsNegative() || it.RateINR.IsNegative() {
			reconciledQty = false
			blockers = append(blockers, fmt.Sprintf("negative quantity or rate on item %s", it.ItemID))
		}
		lineAmt := decimalx.Round2(it.Quantity.Mul(it.RateINR))
		if lineAmt.Sub(it.AmountINR).Abs().GreaterThan(decimal.Zero) {
			reconciledQty = false
			blockers = append(blockers, fmt.Sprintf("item %s amount mismatch (%s vs %s)", it.ItemID, lineAmt.StringFixed(2), it.AmountINR.StringFixed(2)))
		}
		if mQty, exists := in.MeasurementTotals[it.ItemID]; exists {
			if mQty.Sub(it.Quantity).Abs().GreaterThan(decimalx.D("0.01")) {
				reconciledQty = false
				blockers = append(blockers, fmt.Sprintf("measurement sheet mismatch on %s", it.ItemID))
			}
		}
		sumAssessed = sumAssessed.Add(it.AmountINR)
	}
	if reconciledQty && sumAssessed.Sub(in.AbstractTotalExclGST).Abs().Equal(decimal.Zero) {
		checks["reconciliation_exact"] = true
	} else if sumAssessed.Sub(in.AbstractTotalExclGST).Abs().GreaterThan(decimal.Zero) {
		blockers = append(blockers, fmt.Sprintf("abstract total ₹%s != sum of BOQ items ₹%s", in.AbstractTotalExclGST.StringFixed(2), sumAssessed.StringFixed(2)))
	}

	// 3. Domain IS 456 M25 mix rule check on assessed specs
	is456OK := true
	for _, it := range in.AssessedItems {
		upper := strings.ToUpper(it.Description)
		if strings.Contains(upper, "M25") && (strings.Contains(upper, "1:1:2") || strings.Contains(upper, "NOMINAL")) {
			mv := concrete.ValidateConcreteMix("M25", true, nil)
			if !mv.Valid {
				is456OK = false
				blockers = append(blockers, mv.Message)
			}
		}
	}
	checks["domain_is456_compliant"] = is456OK

	// 4. AI Numeric Verifier across all narratives
	resolvedNarratives := make([]string, 0, len(in.Narratives))
	for _, nd := range in.Narratives {
		txt, _ := VerifyNarrativeNumbers(nd.Text, nd.AllowedNumbers, nd.FallbackText)
		if strings.TrimSpace(txt) == "" {
			blockers = append(blockers, fmt.Sprintf("narrative missing both verified AI text and deterministic fallback for %s", nd.FindingCode))
		}
		resolvedNarratives = append(resolvedNarratives, txt)
	}
	if len(blockers) == 0 || len(resolvedNarratives) == len(in.Narratives) {
		checks["ai_numeric_verified"] = true
	}

	// 5. Stale rate disclosure check
	if !in.HasStaleRates || in.StaleRateDisclosed {
		checks["stale_rate_disclosed"] = true
	} else {
		blockers = append(blockers, "stale benchmark rates used without disclosure in Assumptions")
	}

	// 6. Prohibited phrase & automated disclaimer check
	langOK := strings.TrimSpace(in.DisclaimerText) != ""
	if !langOK {
		blockers = append(blockers, "mandatory automated assessment disclaimer is empty")
	}
	lowerJoined := strings.ToLower(in.DisclaimerText + " " + strings.Join(resolvedNarratives, " "))
	for _, bad := range prohibitedPhrases {
		if strings.Contains(lowerJoined, bad) {
			langOK = false
			blockers = append(blockers, fmt.Sprintf("prohibited phrase detected in deliverable text: %q", bad))
		}
	}
	checks["disclaimer_and_language"] = langOK

	for _, ok := range checks {
		if !ok {
			return GateResult{Passed: false, ChecksPassed: checks, Blockers: blockers}, nil
		}
	}
	if len(blockers) > 0 {
		return GateResult{Passed: false, ChecksPassed: checks, Blockers: blockers}, nil
	}

	contractorTotal := decimal.Zero
	for _, c := range in.ContractorItems {
		contractorTotal = contractorTotal.Add(c.StatedAmountINR)
	}
	variance := contractorTotal.Sub(in.AbstractTotalExclGST)

	payloadStruct := map[string]any{
		"snapshot_version":              "1.0",
		"project_code":                  in.ProjectCode,
		"service":                       in.Service,
		"assigned_tier":                 in.AssignedTier,
		"review_mode":                   in.ReviewMode,
		"rule_version":                  decimalx.RuleVersionV1,
		"city":                          in.City,
		"state":                         in.State,
		"built_up_area_sqft":            in.BuiltUpAreaSqFt.StringFixed(2),
		"contractor_total_excl_gst_inr": contractorTotal.StringFixed(2),
		"assessed_total_excl_gst_inr":   in.AbstractTotalExclGST.StringFixed(2),
		"variance_inr":                  variance.StringFixed(2),
		"assessed_items":                in.AssessedItems,
		"findings":                      in.Findings,
		"verified_narratives":           resolvedNarratives,
		"disclaimer_text":               in.DisclaimerText,
	}
	// The report page shows the customer how much of the quote's money had its quantity checked,
	// so the coverage travels with the frozen snapshot.
	if in.QuantityCoverage != nil {
		payloadStruct["quantity_coverage"] = in.QuantityCoverage
	}
	rawJSON, err := json.Marshal(payloadStruct)
	if err != nil {
		return GateResult{}, err
	}
	sum := sha256.Sum256(rawJSON)
	checksum := hex.EncodeToString(sum[:])

	return GateResult{
		Passed:          true,
		ChecksPassed:    checks,
		SnapshotPayload: rawJSON,
		SHA256Checksum:  checksum,
	}, nil
}

// VerifySnapshotChecksum verifies an immutable ReportSnapshot digest.
func VerifySnapshotChecksum(payload []byte, expectedHex string) error {
	if len(payload) == 0 {
		return errors.New("empty snapshot payload")
	}
	sum := sha256.Sum256(payload)
	if hex.EncodeToString(sum[:]) != expectedHex {
		return errors.New("report snapshot checksum mismatch")
	}
	return nil
}
