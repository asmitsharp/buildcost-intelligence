package qa_test

import (
	"strings"
	"testing"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/qa"
	"github.com/shopspring/decimal"
)

func TestVerifyNarrativeNumbersRejectsHallucination(t *testing.T) {
	allowed := []decimal.Decimal{decimalx.D("9200.00"), decimalx.D("6665.40")}
	fallback := "RCC M25 rate requires verification."

	okDraft := "Contractor quoted ₹9,200.00/m3 vs city benchmark ₹6,665.40/m3."
	txt, ok := qa.VerifyNarrativeNumbers(okDraft, allowed, fallback)
	if !ok || txt != okDraft {
		t.Fatalf("expected valid AI narrative accepted, got ok=%v txt=%q", ok, txt)
	}

	hallucinated := "Contractor quoted ₹12,500.00/m3 vs city benchmark ₹6,665.40/m3."
	txt2, ok2 := qa.VerifyNarrativeNumbers(hallucinated, allowed, fallback)
	if ok2 || txt2 != fallback {
		t.Fatalf("expected hallucinated number rejected and fallback returned, got ok=%v txt=%q", ok2, txt2)
	}
}

func TestAutomatedGateBlocksProhibitedPhrasesAndPendingStaging(t *testing.T) {
	res, err := qa.EvaluateAutomatedGate(qa.GateInput{
		ProjectCode:          "BC-TEST-01",
		Service:              "SERVICE_1_AUDIT",
		AssignedTier:         "TIER_1_RATE_SCOPE",
		ReviewMode:           "AUTOMATED",
		City:                 "Varanasi",
		State:                "Uttar Pradesh",
		BuiltUpAreaSqFt:      decimalx.D("1200"),
		Staging:              qa.StagingSummary{PendingCount: 2},
		AbstractTotalExclGST: decimalx.D("5000.00"),
		AssessedItems: []audit.AssessedItem{
			{ItemID: "A1", Quantity: decimalx.D("1"), RateINR: decimalx.D("5000.00"), AmountINR: decimalx.D("5000.00")},
		},
		DisclaimerText: "We offer guaranteed savings on construction!",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Passed {
		t.Fatalf("expected QA gate to block pending staging and prohibited phrase")
	}
	joined := strings.Join(res.Blockers, "; ")
	if !strings.Contains(joined, "unresolved staging") || !strings.Contains(joined, "prohibited phrase") {
		t.Fatalf("expected both staging and prohibited phrase blockers, got: %s", joined)
	}
}
