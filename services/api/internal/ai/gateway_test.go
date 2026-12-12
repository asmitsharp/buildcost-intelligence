package ai_test

import (
	"context"
	"errors"
	"testing"

	"github.com/buildcost/api/internal/ai"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/shopspring/decimal"
)

type stubGateway struct {
	out ai.NarrativeOutput
	err error
}

func (s stubGateway) DraftFindingNarrative(_ context.Context, _ audit.AuditFinding) (ai.NarrativeOutput, error) {
	return s.out, s.err
}

func TestGuardedDrafterNumericVerificationAndFallback(t *testing.T) {
	finding := audit.AuditFinding{
		RuleID:             "RULE-RATE-001",
		FindingCode:        "RATE-HIGH",
		Severity:           "HIGH",
		FinancialImpactINR: decimalx.D("4410.20"),
		Explanation:        "RCC M25 rate ₹9,200.00 exceeds benchmark ₹6,665.40.",
		ContractorQuestion: "Justify RCC M25 rate ₹9,200.00 against benchmark ₹6,665.40.",
	}
	allowed := []decimal.Decimal{decimalx.D("25"), decimalx.D("9200.00"), decimalx.D("6665.40")}

	// 1. Grounded AI output passes
	good := ai.GuardedDrafter{
		Provider: stubGateway{
			out: ai.NarrativeOutput{
				HomeownerExplanation: "Your contractor's M25 concrete price of ₹9,200.00 is higher than the ₹6,665.40 reference.",
				ContractorQuestion:   "Please justify ₹9,200.00 vs ₹6,665.40 for M25 concrete.",
			},
		},
	}
	res1 := good.DraftAndVerify(context.Background(), finding, allowed)
	if !res1.NumericCheckPassed || res1.UsedFallback {
		t.Fatalf("expected grounded narrative accepted, got %+v", res1)
	}

	// 2. Hallucinated AI number triggers deterministic fallback
	bad := ai.GuardedDrafter{
		Provider: stubGateway{
			out: ai.NarrativeOutput{
				HomeownerExplanation: "Your contractor is overcharging ₹15,000.00 per cum!",
				ContractorQuestion:   "Please reduce rate to ₹5,000.00.",
			},
		},
	}
	res2 := bad.DraftAndVerify(context.Background(), finding, allowed)
	if res2.NumericCheckPassed || !res2.UsedFallback || res2.HomeownerExplanation != finding.Explanation {
		t.Fatalf("expected hallucinated narrative rejected and replaced with deterministic fallback, got %+v", res2)
	}

	// 3. Provider error triggers deterministic fallback cleanly
	errProv := ai.GuardedDrafter{Provider: stubGateway{err: errors.New("timeout")}}
	res3 := errProv.DraftAndVerify(context.Background(), finding, allowed)
	if !res3.UsedFallback || res3.HomeownerExplanation != finding.Explanation {
		t.Fatalf("expected fallback on provider outage, got %+v", res3)
	}
}
