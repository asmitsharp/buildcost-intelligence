package project_test

import (
	"testing"

	"github.com/buildcost/api/internal/project"
)

func TestAutomatedLifecycleStateMachine(t *testing.T) {
	happyPath := []project.Status{
		project.StatusDraft,
		project.StatusAutoPrecheck,
		project.StatusQuoted,
		project.StatusPaymentPending,
		project.StatusPaid,
		project.StatusExtracting,
		project.StatusNeedsUserConfirmation,
		project.StatusCalculatingAndAuditing,
		project.StatusAutoQAGate,
		project.StatusSnapshotFrozen,
		project.StatusDelivered,
		project.StatusClosed,
	}
	for i := 0; i < len(happyPath)-1; i++ {
		if _, err := project.Transition(happyPath[i], happyPath[i+1]); err != nil {
			t.Fatalf("expected transition %s -> %s valid, got %v", happyPath[i], happyPath[i+1], err)
		}
	}

	if project.CanTransition(project.StatusDraft, project.StatusDelivered) {
		t.Fatalf("illegal jump DRAFT -> DELIVERED must be rejected")
	}
	if project.CanTransition(project.StatusAutoQAGate, project.StatusClosed) {
		t.Fatalf("illegal jump AUTO_QA_GATE -> CLOSED must be rejected")
	}
}
