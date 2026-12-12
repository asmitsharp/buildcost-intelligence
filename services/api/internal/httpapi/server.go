package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/buildcost/api/internal/config"
	"github.com/buildcost/api/internal/takeoff"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/buildcost/api/internal/auth"
	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/jobs"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/reportpdf"
	"github.com/buildcost/api/internal/reportxlsx"
	"github.com/buildcost/api/internal/staging"
	"github.com/buildcost/api/internal/storage"
	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Server wires HTTP routes for BuildCost Intelligence V1 API.
type Server struct {
	repo           store.Repository
	blobs          storage.BlobStore
	logger         *slog.Logger
	mux            *http.ServeMux
	googleVerifier auth.TokenVerifier
}

// New constructs an HTTP handler implementing /healthz and /api/v1 endpoints.
func New(repo store.Repository, blobs storage.BlobStore, logger *slog.Logger) *Server {
	if blobs == nil {
		blobs, _ = storage.NewLocalBlobStore("", "http://localhost:8080", "")
	}
	s := &Server{
		repo:   repo,
		blobs:  blobs,
		logger: logger,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if origin := corsOrigin(r); origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Idempotency-Key, X-Admin-Key, X-Razorpay-Signature, X-Worker-Key")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/locations", s.handleListLocations)
	s.mux.HandleFunc("GET /api/v1/wbs-catalog", s.handleListWBS)
	s.mux.HandleFunc("GET /api/v1/market/quotes", s.handleListMarketQuotes)

	// Customer Google Sign-In & Session Auth
	s.mux.HandleFunc("GET /api/v1/auth/config", s.handleAuthConfig)
	s.mux.HandleFunc("POST /api/v1/auth/google", s.handleGoogleLogin)
	s.mux.HandleFunc("POST /api/v1/auth/dev-google", s.handleDevGoogleLogin)
	s.mux.HandleFunc("GET /api/v1/auth/me", s.handleAuthMe)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.handleAuthLogout)

	// Internal Founder Admin Endpoints (protected by X-Admin-Key)
	s.mux.HandleFunc("GET /api/v1/admin/billing-settings", s.requireAdmin(s.handleGetBillingSettings))
	s.mux.HandleFunc("PUT /api/v1/admin/billing-settings", s.requireAdmin(s.handleUpdateBillingSettings))
	s.mux.HandleFunc("GET /api/v1/admin/rates", s.requireAdmin(s.handleAdminListRates))
	s.mux.HandleFunc("POST /api/v1/admin/rates", s.requireAdmin(s.handleAdminUpsertRate))
	s.mux.HandleFunc("POST /api/v1/admin/market/ingest", s.requireAdmin(s.handleAdminIngestMarket))
	s.mux.HandleFunc("GET /api/v1/admin/jobs", s.requireAdmin(s.handleListJobs))
	s.mux.HandleFunc("POST /api/v1/admin/jobs/{id}/retry", s.requireAdmin(s.handleRetryJob))

	s.mux.HandleFunc("POST /api/v1/projects", s.requireSignInInProduction(s.handleCreateProject))
	s.mux.HandleFunc("GET /api/v1/projects", s.requireSignInInProduction(s.handleListProjects))
	s.mux.HandleFunc("GET /api/v1/projects/{id}", s.withProjectAccess(s.handleGetProject))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/quote", s.withProjectAccess(s.handleQuoteProject))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/checkout", s.withProjectAccess(s.handleDevCheckout))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/orders/razorpay", s.withProjectAccess(s.handleCreateRazorpayOrder))
	s.mux.HandleFunc("POST /api/v1/webhooks/razorpay", s.handleRazorpayWebhook)
	s.mux.HandleFunc("GET /api/v1/projects/{id}/invoice/download", s.withProjectAccess(s.handleDownloadInvoice))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/free-rerun", s.withProjectAccess(s.handleFreeRerun))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/tickets", s.withProjectAccess(s.handleCreateTicket))
	s.mux.HandleFunc("GET /api/v1/projects/{id}/tickets", s.withProjectAccess(s.handleListTickets))

	// Document Presign, Upload/Download, Commit, Precheck & Extraction
	s.mux.HandleFunc("POST /api/v1/projects/{id}/documents/presign", s.withProjectAccess(s.handlePresignDocumentUpload))
	s.mux.HandleFunc("PUT /api/v1/storage/upload/{token}", s.handleStorageUpload)
	s.mux.HandleFunc("GET /api/v1/storage/download/{token}", s.handleStorageDownload)
	s.mux.HandleFunc("POST /api/v1/projects/{id}/documents/commit", s.withProjectAccess(s.handleCommitDocument))
	s.mux.HandleFunc("GET /api/v1/projects/{id}/documents", s.withProjectAccess(s.handleListDocuments))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/precheck", s.withProjectAccess(s.handleRunPrecheck))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/extract", s.withProjectAccess(s.handleTriggerExtraction))

	// Python Worker Queue Bridge
	s.mux.HandleFunc("POST /api/v1/internal/worker/jobs/claim", s.requireWorker(s.handleWorkerClaimJob))
	s.mux.HandleFunc("POST /api/v1/internal/worker/jobs/{id}/complete", s.requireWorker(s.handleWorkerCompleteJob))
	s.mux.HandleFunc("POST /api/v1/internal/worker/jobs/{id}/fail", s.requireWorker(s.handleWorkerFailJob))

	// Customer Guided Confirmation & Scale Calibration
	s.mux.HandleFunc("GET /api/v1/projects/{id}/confirmation-tasks", s.withProjectAccess(s.handleGetConfirmationTasks))
	s.mux.HandleFunc("PATCH /api/v1/revisions/{id}/calibrate", s.withRevisionAccess(s.handleCalibrateRevision))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/confirm", s.withProjectAccess(s.handleConfirmProject))
	s.mux.HandleFunc("POST /api/v1/projects/{id}/takeoff/preview", s.withProjectAccess(s.handleTakeoffPreview))

	// Deliverable Report Generation & Signed Downloads (M3)
	s.mux.HandleFunc("POST /api/v1/projects/{id}/reports/generate", s.withProjectAccess(s.handleGenerateReports))
	s.mux.HandleFunc("GET /api/v1/projects/{id}/reports", s.withProjectAccess(s.handleListReports))
	s.mux.HandleFunc("GET /api/v1/projects/{id}/reports/{rid}/download", s.withProjectAccess(s.handleDownloadReport))

	s.mux.HandleFunc("POST /api/v1/calc/evaluate", s.handleCalcEvaluate)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "buildcost-api"})
}

func (s *Server) handleListLocations(w http.ResponseWriter, r *http.Request) {
	locs, err := s.repo.ListLocations(r.Context())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locations": locs})
}

func (s *Server) handleListWBS(w http.ResponseWriter, r *http.Request) {
	items, err := s.repo.ListWBSCatalog(r.Context())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"wbs_catalog": items})
}

func (s *Server) handleGetBillingSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.repo.GetBillingSettings(r.Context())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleUpdateBillingSettings(w http.ResponseWriter, r *http.Request) {
	var cfg billing.Settings
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Payload", err.Error())
		return
	}
	if err := s.repo.UpdateBillingSettings(r.Context(), cfg); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleAdminListRates(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	list, err := s.repo.ListAllRates(r.Context(), city)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Rates Query Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rates": list})
}

func (s *Server) handleAdminUpsertRate(w http.ResponseWriter, r *http.Request) {
	var rb store.RateBenchmark
	if err := json.NewDecoder(r.Body).Decode(&rb); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Rate Payload", err.Error())
		return
	}
	if rb.City == "" || rb.WBSCode == "" || rb.RateINR.IsNegative() {
		writeProblem(w, http.StatusUnprocessableEntity, "Invalid Rate", "city, wbs_code, and non-negative rate_inr required")
		return
	}
	saved, err := s.repo.UpsertRate(r.Context(), rb)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Save Rate Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	list, err := s.repo.ListJobs(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Jobs Query Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": list})
}

func (s *Server) handleRetryJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	j, err := s.repo.RetryJob(r.Context(), jobID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Job Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Retry Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var in store.CreateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Project Input", err.Error())
		return
	}
	if in.Title == "" || in.CityName == "" || in.BuiltUpAreaSqFt.IsNegative() || in.BuiltUpAreaSqFt.IsZero() {
		writeProblem(w, http.StatusUnprocessableEntity, "Validation Error", "title, city_name, and positive built_up_area_sqft are required")
		return
	}
	if claims := s.authenticateOptional(r); claims != nil {
		in.OwnerUserID = claims.UserID
	}
	rec, err := s.repo.CreateProject(r.Context(), in)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Project Creation Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	if claims := s.authenticateOptional(r); claims != nil {
		items, err := s.repo.ListProjectsByOwner(r.Context(), claims.UserID)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"projects": items})
		return
	}
	items, err := s.repo.ListProjects(r.Context())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	unowned := make([]store.ProjectRecord, 0, len(items))
	for _, p := range items {
		if p.OwnerUserID == "" {
			unowned = append(unowned, p)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": unowned})
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, err := s.repo.GetProject(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", "no project exists for supplied id")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	if !s.enforceProjectOwnership(w, r, rec) {
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleQuoteProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, err := s.repo.GetProject(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", "no project exists for supplied id")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	cfg, err := s.repo.GetBillingSettings(r.Context())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Billing Settings Error", err.Error())
		return
	}
	tier := rec.AssignedTier
	if tier == "" {
		tier = "TIER_1_RATE_SCOPE"
	}
	quote, err := billing.CalculateServiceQuote(cfg, rec.BuiltUpAreaSqFt, tier, rec.StateCode)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Quotation Error", err.Error())
		return
	}
	updated, err := s.repo.SaveProjectQuote(r.Context(), id, quote)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "State Transition Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDevCheckout(w http.ResponseWriter, r *http.Request) {
	// Decision: the free "mark as paid" shortcut only exists outside production.
	// Reason: it moved any project to PAID with no payment, so a customer could skip Razorpay.
	if !config.DevShortcutsAllowed("ALLOW_DEV_CHECKOUT") {
		writeProblem(w, http.StatusForbidden, "Dev Checkout Disabled", "pay through Razorpay checkout")
		return
	}
	id := r.PathValue("id")
	rec, err := s.repo.GetProject(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", "no project exists for supplied id")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	if rec.Status == project.StatusQuoted {
		if _, err := s.repo.UpdateProjectStatus(r.Context(), id, project.StatusPaymentPending); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Checkout Transition Failed", err.Error())
			return
		}
	}
	paid, err := s.repo.UpdateProjectStatus(r.Context(), id, project.StatusPaid)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Payment Transition Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, paid)
}

type presignRequest struct {
	Filename      string `json:"filename"`
	ContentType   string `json:"content_type"`
	FileSizeBytes int64  `json:"file_size_bytes"`
}

func (s *Server) handlePresignDocumentUpload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.repo.GetProject(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	var req presignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if req.Filename == "" || req.FileSizeBytes <= 0 || req.FileSizeBytes > storage.MaxUploadBytes {
		writeProblem(w, http.StatusUnprocessableEntity, "Invalid File Size", "filename required and size must be 1 byte .. 100 MB")
		return
	}
	objectKey := fmt.Sprintf("projects/%s/uploads/%s-%s", id, uuid.NewString(), sanitizeFilename(req.Filename))
	signed, err := s.blobs.PresignPut(r.Context(), objectKey, req.ContentType, storage.MaxDownloadPresignTTL)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Presign Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, signed)
}

func (s *Server) handleStorageUpload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	objectKey, err := s.blobs.VerifyToken("PUT", token)
	if err != nil {
		writeProblem(w, http.StatusForbidden, "Invalid Storage Token", err.Error())
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, storage.MaxUploadBytes+1))
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Read Error", err.Error())
		return
	}
	if int64(len(body)) > storage.MaxUploadBytes {
		writeProblem(w, http.StatusRequestEntityTooLarge, "File Too Large", "upload exceeds 100 MB")
		return
	}
	sum, err := s.blobs.PutObject(r.Context(), objectKey, body)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Storage Write Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"object_key": objectKey, "sha256_checksum": sum, "size_bytes": len(body)})
}

func (s *Server) handleStorageDownload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	objectKey, err := s.blobs.VerifyToken("GET", token)
	if err != nil {
		writeProblem(w, http.StatusForbidden, "Invalid Download Token", err.Error())
		return
	}
	data, err := s.blobs.GetObject(r.Context(), objectKey)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotFound) {
			writeProblem(w, http.StatusNotFound, "Object Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Storage Read Failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleCommitDocument(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	var in store.CommitDocumentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Commit Payload", err.Error())
		return
	}
	data, err := s.blobs.GetObject(r.Context(), in.S3ObjectKey)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Uploaded Object Missing", err.Error())
		return
	}
	detectedMIME, magicErr := storage.ValidateMagicBytes(in.OriginalFilename, data)
	if magicErr != nil {
		in.IsReadable = false
		in.CorruptReason = magicErr.Error()
		in.MimeType = "application/octet-stream"
	} else {
		in.IsReadable = true
		in.MimeType = detectedMIME
	}
	in.FileSizeBytes = int64(len(data))
	in.SHA256Checksum = storage.SHA256Hex(data)

	rev, err := s.repo.CreateDocumentRevision(r.Context(), projectID, in)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Commit Failed", err.Error())
		return
	}
	status := http.StatusCreated
	if !rev.IsReadable {
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, rev)
}

func (s *Server) handleListDocuments(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	docs, err := s.repo.ListProjectDocuments(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"documents": docs})
}

func (s *Server) handleRunPrecheck(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	proj, err := s.repo.GetProject(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	revs, err := s.repo.ListProjectDocuments(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Documents Query Error", err.Error())
		return
	}

	inputs := make([]document.DocumentInput, 0, len(revs))
	for _, rv := range revs {
		inputs = append(inputs, document.DocumentInput{
			RevisionID:     rv.ID,
			Filename:       rv.OriginalFilename,
			Category:       rv.Category,
			MimeType:       rv.MimeType,
			FileSizeBytes:  rv.FileSizeBytes,
			IsReadable:     rv.IsReadable,
			CorruptReason:  rv.CorruptReason,
			HasVectorScale: rv.HasVectorScale || rv.CalibrationPxPerM != nil,
		})
	}
	pre := document.RunAutomatedPrecheck(proj.Service, inputs)
	var quotePtr *billing.QuoteBreakdown
	if pre.Passed {
		cfg, err := s.repo.GetBillingSettings(r.Context())
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Billing Settings Error", err.Error())
			return
		}
		q, err := billing.CalculateServiceQuote(cfg, proj.BuiltUpAreaSqFt, pre.AssignedTier, proj.StateCode)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Quotation Error", err.Error())
			return
		}
		quotePtr = &q
	}

	updated, err := s.repo.SaveProjectPrecheck(r.Context(), projectID, pre, quotePtr)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Precheck State Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleTriggerExtraction(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	revs, err := s.repo.ListProjectDocuments(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	updated, err := s.repo.UpdateProjectStatus(r.Context(), projectID, project.StatusExtracting)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Extraction State Error", err.Error())
		return
	}

	enqueued := make([]jobs.BackgroundJob, 0, len(revs))
	for _, rv := range revs {
		payload, _ := json.Marshal(map[string]any{
			"project_id":           projectID,
			"document_revision_id": rv.ID,
			"s3_object_key":        rv.S3ObjectKey,
			"filename":             rv.OriginalFilename,
			"category":             rv.Category,
			"mime_type":            rv.MimeType,
		})
		j, err := s.repo.EnqueueJob(r.Context(), jobs.BackgroundJob{
			JobType:            jobs.JobParseDoc,
			ProjectID:          projectID,
			DocumentRevisionID: rv.ID,
			Payload:            payload,
		})
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Queue Enqueue Failed", err.Error())
			return
		}
		enqueued = append(enqueued, j)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"project": updated, "jobs": enqueued})
}

type claimJobRequest struct {
	WorkerID     string `json:"worker_id"`
	LeaseSeconds int    `json:"lease_seconds"`
}

func (s *Server) handleWorkerClaimJob(w http.ResponseWriter, r *http.Request) {
	var req claimJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Claim Payload", err.Error())
		return
	}
	if req.WorkerID == "" {
		req.WorkerID = "worker-python-local"
	}
	if req.LeaseSeconds <= 0 {
		req.LeaseSeconds = 300
	}
	j, err := s.repo.ClaimNextJob(r.Context(), req.WorkerID, req.LeaseSeconds)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Claim Failed", err.Error())
		return
	}
	if j == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, claimedJobResponse{BackgroundJob: *j, DownloadURL: s.jobDownloadURL(r, j)})
}

// claimedJobResponse adds a short-lived download link for the job's file, so a worker that
// does not share a disk with the API (bucket storage) can fetch it.
type claimedJobResponse struct {
	jobs.BackgroundJob
	DownloadURL string `json:"download_url,omitempty"`
}

func (s *Server) jobDownloadURL(r *http.Request, j *jobs.BackgroundJob) string {
	var payload struct {
		ObjectKey string `json:"s3_object_key"`
	}
	if len(j.Payload) == 0 || json.Unmarshal(j.Payload, &payload) != nil || payload.ObjectKey == "" {
		return ""
	}
	signed, err := s.blobs.PresignGet(r.Context(), payload.ObjectKey, storage.MaxDownloadPresignTTL)
	if err != nil {
		s.logger.Warn("could not sign job download", "job_id", j.ID, "error", err)
		return ""
	}
	return signed.URL
}

type completeJobRequest struct {
	Records []staging.StagingRecord `json:"records"`
}

func (s *Server) handleWorkerCompleteJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	var req completeJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Job Output", err.Error())
		return
	}
	allJobs, err := s.repo.ListJobs(r.Context(), "")
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	var targetJob *jobs.BackgroundJob
	for i := range allJobs {
		if allJobs[i].ID == jobID {
			targetJob = &allJobs[i]
			break
		}
	}
	if targetJob == nil {
		writeProblem(w, http.StatusNotFound, "Job Not Found", "no background job matches id")
		return
	}
	if err := s.repo.CompleteJob(r.Context(), jobID); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Job Complete Error", err.Error())
		return
	}

	existing, err := s.repo.ListProjectStagingRecords(r.Context(), targetJob.ProjectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Staging Query Error", err.Error())
		return
	}
	combined := append(existing, req.Records...)

	revs, err := s.repo.ListProjectDocuments(r.Context(), targetJob.ProjectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Docs Query Error", err.Error())
		return
	}
	scaleReq, scaleDone := drawingCalibrationState(revs)
	routed := staging.RouteStagingRecords(combined, scaleReq, scaleDone)
	if err := s.repo.ReplaceProjectStagingRecords(r.Context(), targetJob.ProjectID, routed.Records); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Save Staging Error", err.Error())
		return
	}

	var proj store.ProjectRecord
	if routed.NeedsUserConfirmation {
		proj, err = s.repo.UpdateProjectStatus(r.Context(), targetJob.ProjectID, project.StatusNeedsUserConfirmation)
	} else {
		proj, err = s.repo.UpdateProjectStatus(r.Context(), targetJob.ProjectID, project.StatusCalculatingAndAuditing)
	}
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Project Transition Error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"project": proj, "routing": routed})
}

type failJobRequest struct {
	ErrorMessage string `json:"error_message"`
}

func (s *Server) handleWorkerFailJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	var req failJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Payload", err.Error())
		return
	}
	j, err := s.repo.FailJob(r.Context(), jobID, req.ErrorMessage)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Job Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "FailJob Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) handleGetConfirmationTasks(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	proj, err := s.repo.GetProject(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	revs, err := s.repo.ListProjectDocuments(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Docs Query Error", err.Error())
		return
	}
	recs, err := s.repo.ListProjectStagingRecords(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Staging Query Error", err.Error())
		return
	}
	scaleReq, scaleDone := drawingCalibrationState(revs)
	writeJSON(w, http.StatusOK, map[string]any{
		"project":                proj,
		"revisions":              revs,
		"staging_records":        recs,
		"drawing_scale_required": scaleReq,
		"drawing_scale_ready":    scaleDone,
	})
}

type calibrateRequest struct {
	X1         decimal.Decimal `json:"x1"`
	Y1         decimal.Decimal `json:"y1"`
	X2         decimal.Decimal `json:"x2"`
	Y2         decimal.Decimal `json:"y2"`
	RealLength decimal.Decimal `json:"real_length"`
	Unit       string          `json:"unit"`
}

func (s *Server) handleCalibrateRevision(w http.ResponseWriter, r *http.Request) {
	revID := r.PathValue("id")
	var req calibrateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Calibration Payload", err.Error())
		return
	}
	pxPerM, err := staging.CalibrateScaleFromPoints(req.X1, req.Y1, req.X2, req.Y2, req.RealLength, req.Unit)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Calibration Error", err.Error())
		return
	}
	updated, err := s.repo.UpdateRevisionCalibration(r.Context(), revID, pxPerM, "CUSTOMER")
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Revision Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Calibration Save Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

type confirmProjectRequest struct {
	Decisions             []staging.ConfirmationDecision `json:"decisions"`
	PresentChecklistCodes map[string]bool                `json:"present_checklist_codes"`
	// HouseGeometry lets BuildCost measure quantities itself. Without it, only rates and
	// scope are checked and the report says so.
	HouseGeometry *takeoff.HouseGeometry `json:"house_geometry,omitempty"`
}

func (s *Server) handleConfirmProject(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	var req confirmProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Confirmation Payload", err.Error())
		return
	}
	proj, err := s.repo.GetProject(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	revs, err := s.repo.ListProjectDocuments(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Docs Query Error", err.Error())
		return
	}
	scaleReq, scaleDone := drawingCalibrationState(revs)
	if scaleReq && !scaleDone {
		writeProblem(w, http.StatusUnprocessableEntity, "Drawing Scale Uncalibrated", "complete 2-point scale calibration before submitting confirmation")
		return
	}

	recs, err := s.repo.ListProjectStagingRecords(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Staging Query Error", err.Error())
		return
	}
	updatedRecs, contractorItems, err := staging.ApplyCustomerConfirmations(recs, req.Decisions)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Incomplete Confirmation", err.Error())
		return
	}
	if err := s.repo.ReplaceProjectStagingRecords(r.Context(), projectID, updatedRecs); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Staging Save Error", err.Error())
		return
	}

	if proj.Status == project.StatusNeedsUserConfirmation {
		if _, err := s.repo.UpdateProjectStatus(r.Context(), projectID, project.StatusCalculatingAndAuditing); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Transition Failed", err.Error())
			return
		}
	}

	var tk *takeoff.Result
	if req.HouseGeometry != nil {
		res, err := takeoff.Compute(*req.HouseGeometry)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "House Details Incomplete", err.Error())
			return
		}
		tk = &res
	}
	assessedItems, coverage := takeoff.AssessContractorItems(contractorItems, s.cityRateMap(r, proj.CityName), tk)
	abstractTotal := decimal.Zero
	for _, a := range assessedItems {
		abstractTotal = abstractTotal.Add(a.AmountINR)
	}

	findings := audit.RunAudit(contractorItems, assessedItems, req.PresentChecklistCodes)
	if _, err := s.repo.UpdateProjectStatus(r.Context(), projectID, project.StatusAutoQAGate); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "QA Transition Failed", err.Error())
		return
	}

	gateRes, err := qa.EvaluateAutomatedGate(qa.GateInput{
		ProjectCode:          proj.ProjectCode,
		Service:              proj.Service,
		AssignedTier:         proj.AssignedTier,
		ReviewMode:           "AUTOMATED",
		City:                 proj.CityName,
		State:                proj.StateName,
		BuiltUpAreaSqFt:      proj.BuiltUpAreaSqFt,
		Staging:              qa.StagingSummary{PendingCount: 0},
		AbstractTotalExclGST: abstractTotal,
		ContractorItems:      contractorItems,
		AssessedItems:        assessedItems,
		Findings:             findings,
		DisclaimerText:       "Automated Software Cost Assessment generated by BuildCost Intelligence (IS1200_V1).",
		QuantityCoverage:     coverage,
	})
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "QA Gate Error", err.Error())
		return
	}
	if gateRes.Passed {
		if _, err := s.repo.UpdateProjectStatus(r.Context(), projectID, project.StatusSnapshotFrozen); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Snapshot Transition Failed", err.Error())
			return
		}
	}
	finalProj, err := s.repo.SaveProjectEvaluation(r.Context(), projectID, contractorItems, gateRes)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Save Snapshot Failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"project":          finalProj,
		"gate_result":      gateRes,
		"findings":         findings,
		"contractor_items": contractorItems,
		"assessed_items":   assessedItems,
		"takeoff":          tk,
		"coverage":         coverage,
	})
}

// cityRateMap returns the benchmark rate per WBS code for a city.
func (s *Server) cityRateMap(r *http.Request, city string) map[string]decimal.Decimal {
	cityRates, _ := s.repo.ListCityRates(r.Context(), city)
	out := make(map[string]decimal.Decimal, len(cityRates))
	for _, cr := range cityRates {
		if cr.WBSCode != "" {
			out[cr.WBSCode] = cr.RateINR
		}
	}
	return out
}

// handleTakeoffPreview measures a house description without changing the project, so the
// customer sees their quantities (and any missing details) while filling the form.
func (s *Server) handleTakeoffPreview(w http.ResponseWriter, r *http.Request) {
	var g takeoff.HouseGeometry
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&g); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid House Details", err.Error())
		return
	}
	res, err := takeoff.Compute(g)
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "House Details Incomplete", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGenerateReports(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	proj, err := s.repo.GetProject(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	if proj.LatestGate == nil || !proj.LatestGate.Passed || (proj.Status != project.StatusSnapshotFrozen && proj.Status != project.StatusDelivered) {
		writeProblem(w, http.StatusUnprocessableEntity, "Snapshot Not Approved", "project must pass AUTOMATED_GATE before generating deliverables")
		return
	}

	cityRates, _ := s.repo.ListCityRates(r.Context(), proj.CityName)
	xlsxBundle, err := reportxlsx.GenerateAll(proj.LatestGate.SnapshotPayload, proj.LatestGate.SHA256Checksum, proj.ContractorItems, cityRates)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Excel Generation Failed", err.Error())
		return
	}
	assPDF, exclPDF, err := reportpdf.RenderPDFPair(proj.LatestGate.SnapshotPayload, proj.LatestGate.SHA256Checksum)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "PDF Generation Failed", err.Error())
		return
	}

	artifacts := []struct {
		DeliverableType string
		Name            string
		Ext             string
		Bytes           []byte
	}{
		{"FINAL_ASSESSMENT_PDF", "Final_Assessment_Report", "pdf", assPDF},
		{"ASSUMPTIONS_PDF", "Assumptions_and_Exclusions", "pdf", exclPDF},
		{"DETAILED_BOQ_XLSX", "Detailed_BOQ", "xlsx", xlsxBundle.DetailedBOQ},
		{"MEASUREMENT_SHEET_XLSX", "Measurement_Sheet", "xlsx", xlsxBundle.MeasurementSheet},
		{"RATE_ANALYSIS_XLSX", "Rate_Analysis", "xlsx", xlsxBundle.RateAnalysis},
	}

	now := time.Now().UTC()
	recs := make([]store.ReportRecord, 0, len(artifacts))
	for _, a := range artifacts {
		fname := reportpdf.DeliverableFilename(proj.ProjectCode, 1, a.Name, a.Ext)
		key := fmt.Sprintf("projects/%s/reports/R1/%s", proj.ID, fname)
		sum, err := s.blobs.PutObject(r.Context(), key, a.Bytes)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Report Storage Failed", err.Error())
			return
		}
		recs = append(recs, store.ReportRecord{
			ID:              uuid.NewString(),
			ProjectID:       proj.ID,
			RevisionNo:      1,
			DeliverableType: a.DeliverableType,
			Filename:        fname,
			S3ObjectKey:     key,
			SHA256Checksum:  sum,
			SizeBytes:       int64(len(a.Bytes)),
			CreatedAt:       now,
		})
	}

	if err := s.repo.SaveProjectReports(r.Context(), proj.ID, recs); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Report Save Failed", err.Error())
		return
	}
	if proj.Status == project.StatusSnapshotFrozen {
		proj, err = s.repo.UpdateProjectStatus(r.Context(), proj.ID, project.StatusDelivered)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Delivery Transition Failed", err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"project": proj, "reports": recs})
}

func (s *Server) handleListReports(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	reps, err := s.repo.ListProjectReports(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reps})
}

func (s *Server) handleDownloadReport(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	reportID := r.PathValue("rid")
	proj, err := s.repo.GetProject(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	if proj.Status != project.StatusDelivered && proj.Status != project.StatusClosed {
		writeProblem(w, http.StatusForbidden, "Not Delivered", "reports only downloadable after DELIVERED status")
		return
	}
	rep, err := s.repo.GetProjectReport(r.Context(), projectID, reportID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Report Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}

	raw, err := s.blobs.GetObject(r.Context(), rep.S3ObjectKey)
	if err != nil || storage.SHA256Hex(raw) != rep.SHA256Checksum {
		writeProblem(w, http.StatusInternalServerError, "Integrity Verification Failed", "stored deliverable checksum mismatch")
		return
	}
	signed, err := s.blobs.PresignGet(r.Context(), rep.S3ObjectKey, storage.MaxDownloadPresignTTL)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Presign Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": rep, "download": signed})
}

type evaluateRequest struct {
	GateInput             qa.GateInput    `json:"gate_input"`
	PresentChecklistCodes map[string]bool `json:"present_checklist_codes"`
}

func (s *Server) handleCalcEvaluate(w http.ResponseWriter, r *http.Request) {
	var req evaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Evaluation Payload", err.Error())
		return
	}
	req.GateInput.Findings = audit.RunAudit(req.GateInput.ContractorItems, req.GateInput.AssessedItems, req.PresentChecklistCodes)
	res, err := qa.EvaluateAutomatedGate(req.GateInput)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "QA Gate Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func drawingCalibrationState(revs []store.DocumentRevisionRecord) (required bool, ready bool) {
	hasDrawing := false
	allCalibrated := true
	for _, rv := range revs {
		if rv.Category == document.CatArchDrawing || rv.Category == document.CatStructDrawing {
			hasDrawing = true
			if !rv.HasVectorScale && rv.CalibrationPxPerM == nil {
				allCalibrated = false
			}
		}
	}
	if !hasDrawing {
		return false, true
	}
	return true, allCalibrated
}

func sanitizeFilename(name string) string {
	base := strings.ReplaceAll(name, "/", "_")
	base = strings.ReplaceAll(base, "\\", "_")
	base = strings.ReplaceAll(base, " ", "_")
	if len(base) > 80 {
		return base[len(base)-80:]
	}
	return base
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeProblem emits RFC 7807 Problem Details JSON.
func writeProblem(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":      "about:blank",
		"title":     title,
		"status":    status,
		"detail":    detail,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
