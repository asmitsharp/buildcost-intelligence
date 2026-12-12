package jobs

import (
	"encoding/json"
	"time"
)

// JobType enumerates asynchronous worker operations backed by PostgreSQL background_jobs.
type JobType string

const (
	JobPrecheck        JobType = "PRECHECK"
	JobParseDoc        JobType = "PARSE_DOC"
	JobCalcAndAudit    JobType = "CALC_AND_AUDIT"
	JobGenerateReports JobType = "GENERATE_REPORTS"
	JobAIExtract       JobType = "AI_EXTRACT"
)

// Status mirrors PostgreSQL enum job_status.
type Status string

const (
	StatusQueued     Status = "QUEUED"
	StatusRunning    Status = "RUNNING"
	StatusSucceeded  Status = "SUCCEEDED"
	StatusFailed     Status = "FAILED"
	StatusDeadLetter Status = "DEAD_LETTER"
)

// DefaultMaxAttempts bounds automatic retry attempts before DEAD_LETTER escalation.
const DefaultMaxAttempts = 3

// DefaultLeaseDuration prevents stuck RUNNING jobs after a worker crash.
const DefaultLeaseDuration = 5 * time.Minute

// ClaimNextJobSQL is the canonical PostgreSQL FOR UPDATE SKIP LOCKED dequeue statement shared by Go and Python workers.
const ClaimNextJobSQL = `
WITH next_job AS (
    SELECT id
    FROM background_jobs
    WHERE status = 'QUEUED'
      AND run_after <= now()
    ORDER BY run_after ASC, created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE background_jobs j
SET status = 'RUNNING',
    attempts = j.attempts + 1,
    locked_by = $1,
    locked_until = now() + ($2 || ' seconds')::interval,
    updated_at = now()
FROM next_job
WHERE j.id = next_job.id
RETURNING j.id::text, j.job_type, COALESCE(j.project_id::text,''), COALESCE(j.document_revision_id::text,''), j.payload, j.status::text, j.attempts, j.max_attempts, j.run_after, j.created_at, j.updated_at;
`

// BackgroundJob models a transactional queue item.
type BackgroundJob struct {
	ID                 string          `json:"id"`
	JobType            JobType         `json:"job_type"`
	ProjectID          string          `json:"project_id,omitempty"`
	DocumentRevisionID string          `json:"document_revision_id,omitempty"`
	Payload            json.RawMessage `json:"payload"`
	Status             Status          `json:"status"`
	Attempts           int             `json:"attempts"`
	MaxAttempts        int             `json:"max_attempts"`
	RunAfter           time.Time       `json:"run_after"`
	LockedBy           string          `json:"locked_by,omitempty"`
	LockedUntil        *time.Time      `json:"locked_until,omitempty"`
	LastError          string          `json:"last_error,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// NextRetryDelay computes exponential backoff (15s, 60s, 240s) for failed jobs.
func NextRetryDelay(attempt int) time.Duration {
	if attempt <= 1 {
		return 15 * time.Second
	}
	if attempt == 2 {
		return 60 * time.Second
	}
	return 240 * time.Second
}
