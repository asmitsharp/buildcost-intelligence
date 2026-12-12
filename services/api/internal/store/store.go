package store

import (
	"context"
	"errors"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/jobs"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/staging"
	"github.com/shopspring/decimal"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("record not found")

// Location represents one of the 5 seeded Northern India launch cities (DEC-02).
type Location struct {
	ID             string          `json:"id"`
	City           string          `json:"city"`
	State          string          `json:"state"`
	StateCode      string          `json:"state_code"`
	PinPrefix      string          `json:"pin_prefix"`
	GoverningSOR   string          `json:"governing_sor"`
	SeismicZone    string          `json:"seismic_zone"`
	CPWDCostIndex  decimal.Decimal `json:"cpwd_cost_index"`
	IsActiveLaunch bool            `json:"is_active_launch"`
}

// WBSItem represents an entry in wbs_catalog.
type WBSItem struct {
	Code          string `json:"code"`
	DivisionCode  string `json:"division_code"`
	DivisionName  string `json:"division_name"`
	StandardTitle string `json:"standard_title"`
	CanonicalUnit string `json:"canonical_unit"`
	IS1200Part    string `json:"is1200_part"`
	RuleCode      string `json:"rule_code"`
}

// RateBenchmark represents a city-dated rate_references entry.
type RateBenchmark struct {
	ID             string          `json:"id"`
	City           string          `json:"city"`
	WBSCode        string          `json:"wbs_code"`
	ItemName       string          `json:"item_name"`
	Specification  string          `json:"specification"`
	Unit           string          `json:"unit"`
	RateINR        decimal.Decimal `json:"rate_inr"`
	VolatilityTier string          `json:"volatility_tier"` // HIGH | MEDIUM | LOW
	SourceDetail   string          `json:"source_detail"`
	EffectiveDate  string          `json:"effective_date"`
	Staleness      string          `json:"staleness,omitempty"`
}

// ReportRecord models one generated deliverable artifact (PDF or XLSX).
type ReportRecord struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id"`
	RevisionNo      int       `json:"revision_no"`
	DeliverableType string    `json:"deliverable_type"` // FINAL_ASSESSMENT_PDF | ASSUMPTIONS_PDF | DETAILED_BOQ_XLSX | MEASUREMENT_SHEET_XLSX | RATE_ANALYSIS_XLSX
	Filename        string    `json:"filename"`
	S3ObjectKey     string    `json:"s3_object_key"`
	SHA256Checksum  string    `json:"sha256_checksum"`
	SizeBytes       int64     `json:"size_bytes"`
	CreatedAt       time.Time `json:"created_at"`
}

// DocumentRevisionRecord models a committed file revision inside documents + document_revisions.
type DocumentRevisionRecord struct {
	ID                string            `json:"id"`
	DocumentID        string            `json:"document_id"`
	ProjectID         string            `json:"project_id"`
	RevisionNo        int               `json:"revision_no"`
	Category          document.Category `json:"category"`
	OriginalFilename  string            `json:"original_filename"`
	MimeType          string            `json:"mime_type"`
	FileSizeBytes     int64             `json:"file_size_bytes"`
	SHA256Checksum    string            `json:"sha256_checksum"`
	S3ObjectKey       string            `json:"s3_object_key"`
	IsReadable        bool              `json:"is_readable"`
	CorruptReason     string            `json:"corrupt_reason,omitempty"`
	HasVectorScale    bool              `json:"has_vector_scale"`
	CalibrationPxPerM *decimal.Decimal  `json:"calibration_px_per_m,omitempty"`
	ScaleConfirmedBy  string            `json:"scale_confirmed_by,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
}

// UserRecord represents an authenticated BuildCost customer or founder account.
type UserRecord struct {
	ID        string    `json:"id"`
	GoogleSub string    `json:"google_sub,omitempty"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// ProjectRecord models a persisted BuildCost project.
type ProjectRecord struct {
	ID              string                   `json:"id"`
	OwnerUserID     string                   `json:"owner_user_id,omitempty"`
	ProjectCode     string                   `json:"project_code"`
	CityName        string                   `json:"city_name"`
	StateName       string                   `json:"state_name"`
	StateCode       string                   `json:"state_code"`
	PinCode         string                   `json:"pin_code"`
	Title           string                   `json:"title"`
	Service         string                   `json:"service"`
	AssignedTier    string                   `json:"assigned_tier"`
	ReviewMode      string                   `json:"review_mode"`
	Status          project.Status           `json:"status"`
	BuildingType    string                   `json:"building_type"`
	FloorsLabel     string                   `json:"floors_label"`
	BuiltUpAreaSqFt decimal.Decimal          `json:"built_up_area_sqft"`
	BuiltUpAreaSqM  decimal.Decimal          `json:"built_up_area_sqm"`
	LatestQuote     *billing.QuoteBreakdown  `json:"latest_quote,omitempty"`
	PrecheckResult  *document.PrecheckResult `json:"precheck_result,omitempty"`
	LatestGate      *qa.GateResult           `json:"latest_gate,omitempty"`
	ContractorItems []audit.ContractorItem   `json:"contractor_items,omitempty"`
	FreeRerunUsed   bool                     `json:"free_rerun_used"`
	DeliveredAt     *time.Time               `json:"delivered_at,omitempty"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}

// MarketQuote represents an estimated retail material price band for one launch city.
// Always accompanied by the disclaimer: "Estimated Market Reference — Not a Binding Dealer Quote".
type MarketQuote struct {
	ID             string            `json:"id"`
	City           string            `json:"city"`
	MaterialCode   string            `json:"material_code"`
	MaterialName   string            `json:"material_name"`
	Specification  string            `json:"specification"`
	Unit           string            `json:"unit"`
	LowINR         decimal.Decimal   `json:"low_inr"`
	MedianINR      decimal.Decimal   `json:"median_inr"`
	HighINR        decimal.Decimal   `json:"high_inr"`
	Prev7dINR      decimal.Decimal   `json:"prev_7d_inr"`
	Delta7dPct     decimal.Decimal   `json:"delta_7d_pct"`
	VolatilityTier string            `json:"volatility_tier"` // HIGH | MEDIUM | LOW
	SampleCount    int               `json:"sample_count"`
	SourceSummary  string            `json:"source_summary"`
	Sparkline      []decimal.Decimal `json:"sparkline"`
	CapturedAt     time.Time         `json:"captured_at"`
}

// SupportTicket represents a customer self-serve support inquiry attached to a project.
type SupportTicket struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Category  string    `json:"category"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateProjectInput defines fields to create a new draft project.
type CreateProjectInput struct {
	OwnerUserID     string          `json:"owner_user_id,omitempty"`
	CityName        string          `json:"city_name"`
	StateName       string          `json:"state_name"`
	StateCode       string          `json:"state_code"`
	PinCode         string          `json:"pin_code"`
	Title           string          `json:"title"`
	Service         string          `json:"service"`
	AssignedTier    string          `json:"assigned_tier"`
	BuildingType    string          `json:"building_type"`
	FloorsLabel     string          `json:"floors_label"`
	BuiltUpAreaSqFt decimal.Decimal `json:"built_up_area_sqft"`
}

// CommitDocumentInput records a newly uploaded file revision after S3/blob upload.
type CommitDocumentInput struct {
	Category         document.Category `json:"category"`
	OriginalFilename string            `json:"original_filename"`
	MimeType         string            `json:"mime_type"`
	FileSizeBytes    int64             `json:"file_size_bytes"`
	SHA256Checksum   string            `json:"sha256_checksum"`
	S3ObjectKey      string            `json:"s3_object_key"`
	IsReadable       bool              `json:"is_readable"`
	CorruptReason    string            `json:"corrupt_reason,omitempty"`
	HasVectorScale   bool              `json:"has_vector_scale"`
}

// Repository defines storage operations shared by memory and PostgreSQL backends.
type Repository interface {
	ListLocations(ctx context.Context) ([]Location, error)
	ListWBSCatalog(ctx context.Context) ([]WBSItem, error)
	ListCityRates(ctx context.Context, city string) ([]RateBenchmark, error)
	ListAllRates(ctx context.Context, city string) ([]RateBenchmark, error)
	UpsertRate(ctx context.Context, rb RateBenchmark) (RateBenchmark, error)

	GetBillingSettings(ctx context.Context) (billing.Settings, error)
	UpdateBillingSettings(ctx context.Context, s billing.Settings) error

	CreateProject(ctx context.Context, in CreateProjectInput) (ProjectRecord, error)
	ListProjects(ctx context.Context) ([]ProjectRecord, error)
	GetProject(ctx context.Context, id string) (ProjectRecord, error)
	UpdateProjectStatus(ctx context.Context, id string, to project.Status) (ProjectRecord, error)
	SaveProjectQuote(ctx context.Context, id string, q billing.QuoteBreakdown) (ProjectRecord, error)
	SaveProjectPrecheck(ctx context.Context, id string, pre document.PrecheckResult, q *billing.QuoteBreakdown) (ProjectRecord, error)
	SaveProjectEvaluation(ctx context.Context, id string, contractorItems []audit.ContractorItem, gate qa.GateResult) (ProjectRecord, error)

	CreateDocumentRevision(ctx context.Context, projectID string, in CommitDocumentInput) (DocumentRevisionRecord, error)
	ListProjectDocuments(ctx context.Context, projectID string) ([]DocumentRevisionRecord, error)
	GetRevision(ctx context.Context, revID string) (DocumentRevisionRecord, error)
	UpdateRevisionCalibration(ctx context.Context, revID string, pxPerMeter decimal.Decimal, actor string) (DocumentRevisionRecord, error)

	EnqueueJob(ctx context.Context, job jobs.BackgroundJob) (jobs.BackgroundJob, error)
	ClaimNextJob(ctx context.Context, workerID string, leaseSeconds int) (*jobs.BackgroundJob, error)
	CompleteJob(ctx context.Context, jobID string) error
	FailJob(ctx context.Context, jobID string, errMsg string) (jobs.BackgroundJob, error)
	ListJobs(ctx context.Context, projectID string) ([]jobs.BackgroundJob, error)
	RetryJob(ctx context.Context, jobID string) (jobs.BackgroundJob, error)

	ReplaceProjectStagingRecords(ctx context.Context, projectID string, recs []staging.StagingRecord) error
	ListProjectStagingRecords(ctx context.Context, projectID string) ([]staging.StagingRecord, error)

	SaveProjectReports(ctx context.Context, projectID string, reps []ReportRecord) error
	ListProjectReports(ctx context.Context, projectID string) ([]ReportRecord, error)
	GetProjectReport(ctx context.Context, projectID, reportID string) (ReportRecord, error)

	ListMarketQuotes(ctx context.Context, city string) ([]MarketQuote, error)
	UpsertMarketQuote(ctx context.Context, q MarketQuote) (MarketQuote, error)

	SaveRazorpayOrder(ctx context.Context, ord billing.RazorpayOrder) error
	GetRazorpayOrder(ctx context.Context, orderID string) (billing.RazorpayOrder, error)
	SaveInvoice(ctx context.Context, inv billing.InvoiceRecord) (billing.InvoiceRecord, error)
	GetProjectInvoice(ctx context.Context, projectID string) (billing.InvoiceRecord, error)
	NextInvoiceSeq(ctx context.Context) int

	MarkFreeRerunUsed(ctx context.Context, projectID string) (ProjectRecord, error)
	CreateSupportTicket(ctx context.Context, t SupportTicket) (SupportTicket, error)
	ListSupportTickets(ctx context.Context, projectID string) ([]SupportTicket, error)

	UpsertGoogleUser(ctx context.Context, googleSub, email, fullName, avatarURL string) (UserRecord, error)
	GetUserByID(ctx context.Context, userID string) (UserRecord, error)
	CreateSession(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	IsSessionActive(ctx context.Context, tokenHash string) (bool, error)
	RevokeSession(ctx context.Context, tokenHash string) error
	ListProjectsByOwner(ctx context.Context, ownerUserID string) ([]ProjectRecord, error)
}
