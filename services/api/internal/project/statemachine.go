package project

import "fmt"

// Status represents the automated V1 project lifecycle state machine.
type Status string

const (
	StatusDraft                  Status = "DRAFT"
	StatusAutoPrecheck           Status = "AUTO_PRECHECK"
	StatusFailedNeedsReupload    Status = "FAILED_NEEDS_REUPLOAD"
	StatusQuoted                 Status = "QUOTED"
	StatusPaymentPending         Status = "PAYMENT_PENDING"
	StatusPaid                   Status = "PAID"
	StatusExtracting             Status = "EXTRACTING"
	StatusNeedsUserConfirmation  Status = "NEEDS_USER_CONFIRMATION"
	StatusCalculatingAndAuditing Status = "CALCULATING_AND_AUDITING"
	StatusAutoQAGate             Status = "AUTO_QA_GATE"
	StatusExpertReviewPending    Status = "EXPERT_REVIEW_PENDING"
	StatusSnapshotFrozen         Status = "SNAPSHOT_FROZEN"
	StatusDelivered              Status = "DELIVERED"
	StatusClosed                 Status = "CLOSED"
	StatusCancelled              Status = "CANCELLED"
)

var allowedTransitions = map[Status]map[Status]bool{
	StatusDraft: {
		StatusAutoPrecheck: true,
		StatusCancelled:    true,
	},
	StatusAutoPrecheck: {
		StatusFailedNeedsReupload: true,
		StatusQuoted:              true,
	},
	StatusFailedNeedsReupload: {
		StatusAutoPrecheck: true,
		StatusCancelled:    true,
	},
	StatusQuoted: {
		StatusPaymentPending: true,
		StatusCancelled:      true,
	},
	StatusPaymentPending: {
		StatusPaid:   true,
		StatusQuoted: true,
	},
	StatusPaid: {
		StatusExtracting: true,
	},
	StatusExtracting: {
		StatusNeedsUserConfirmation:  true,
		StatusCalculatingAndAuditing: true,
		StatusFailedNeedsReupload:    true,
	},
	StatusNeedsUserConfirmation: {
		StatusCalculatingAndAuditing: true,
		StatusCancelled:              true,
	},
	StatusCalculatingAndAuditing: {
		StatusAutoQAGate: true,
	},
	StatusAutoQAGate: {
		StatusSnapshotFrozen:        true,
		StatusExpertReviewPending:   true,
		StatusNeedsUserConfirmation: true,
	},
	StatusExpertReviewPending: {
		StatusSnapshotFrozen:        true,
		StatusNeedsUserConfirmation: true,
	},
	StatusSnapshotFrozen: {
		StatusDelivered: true,
	},
	StatusDelivered: {
		StatusClosed:     true,
		StatusExtracting: true,
	},
}

// CanTransition returns true if transitioning from -> to obeys the V1 automated state machine.
func CanTransition(from, to Status) bool {
	next, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	return next[to]
}

// Transition validates and returns the target state or an explicit error.
func Transition(from, to Status) (Status, error) {
	if !CanTransition(from, to) {
		return from, fmt.Errorf("illegal project status transition %s -> %s", from, to)
	}
	return to, nil
}
