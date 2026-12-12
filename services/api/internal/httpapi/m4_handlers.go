package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/buildcost/api/internal/config"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/market"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/storage"
	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	defaultAdminAPIKey    = "buildcost-dev-admin"
	defaultRazorpaySecret = "rzp_webhook_dev_secret"
	marketBoardDisclaimer = "Estimated Market Reference — Not a Binding Dealer Quote. Indicative retail bands aggregated across multiple city observations; actual dealer billing varies by brand, lead distance, unloading, and GST."
)

func adminAPIKey() string {
	if v := os.Getenv("ADMIN_API_KEY"); v != "" {
		return v
	}
	return defaultAdminAPIKey
}

func razorpayWebhookSecret() string {
	if v := os.Getenv("RAZORPAY_WEBHOOK_SECRET"); v != "" {
		return v
	}
	return defaultRazorpaySecret
}

// requireAdmin enforces X-Admin-Key authentication on all /api/v1/admin/* endpoints.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := adminAPIKey()
		supplied := r.Header.Get("X-Admin-Key")
		if subtle.ConstantTimeCompare([]byte(supplied), []byte(expected)) != 1 {
			writeProblem(w, http.StatusUnauthorized, "Admin Authentication Required", "valid X-Admin-Key header is required for internal admin endpoints")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleListMarketQuotes(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	quotes, err := s.repo.ListMarketQuotes(r.Context(), city)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Market Index Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"disclaimer": marketBoardDisclaimer,
		"cities":     []string{"Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon"},
		"quotes":     quotes,
	})
}

type marketObservationInput struct {
	City           string            `json:"city"`
	MaterialCode   string            `json:"material_code"`
	MaterialName   string            `json:"material_name"`
	Specification  string            `json:"specification"`
	Unit           string            `json:"unit"`
	VolatilityTier string            `json:"volatility_tier"`
	SourceSummary  string            `json:"source_summary"`
	SamplesINR     []decimal.Decimal `json:"samples_inr"`
}

type marketIngestRequest struct {
	Observations []marketObservationInput `json:"observations"`
}

func (s *Server) handleAdminIngestMarket(w http.ResponseWriter, r *http.Request) {
	var req marketIngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Ingest Payload", err.Error())
		return
	}
	if len(req.Observations) == 0 {
		writeProblem(w, http.StatusUnprocessableEntity, "Empty Observations", "at least one observation batch is required")
		return
	}

	existing, _ := s.repo.ListMarketQuotes(r.Context(), "")
	prevByKey := make(map[string]decimal.Decimal, len(existing))
	for _, eq := range existing {
		prevByKey[strings.ToLower(eq.City)+"|"+strings.ToLower(eq.MaterialCode)] = eq.MedianINR
	}

	updated := make([]store.MarketQuote, 0, len(req.Observations))
	totalRejected := 0
	for _, obs := range req.Observations {
		if obs.City == "" || obs.MaterialCode == "" || len(obs.SamplesINR) == 0 {
			continue
		}
		key := strings.ToLower(obs.City) + "|" + strings.ToLower(obs.MaterialCode)
		prev := prevByKey[key]
		band, err := market.ComputeEstimatedBand(obs.SamplesINR, prev)
		if err != nil {
			continue
		}
		totalRejected += band.RejectedCount
		vol := strings.ToUpper(obs.VolatilityTier)
		if vol == "" {
			vol = "MEDIUM"
		}
		saved, err := s.repo.UpsertMarketQuote(r.Context(), store.MarketQuote{
			City:           obs.City,
			MaterialCode:   obs.MaterialCode,
			MaterialName:   obs.MaterialName,
			Specification:  obs.Specification,
			Unit:           obs.Unit,
			LowINR:         band.LowINR,
			MedianINR:      band.MedianINR,
			HighINR:        band.HighINR,
			Prev7dINR:      band.Prev7dINR,
			Delta7dPct:     band.Delta7dPct,
			VolatilityTier: vol,
			SampleCount:    band.AcceptedCount,
			SourceSummary:  obs.SourceSummary,
			CapturedAt:     time.Now().UTC(),
		})
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Market Ingest Save Failed", err.Error())
			return
		}
		updated = append(updated, saved)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ingested_count":   len(updated),
		"outliers_dropped": totalRejected,
		"quotes":           updated,
	})
}

func (s *Server) handleCreateRazorpayOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	proj, err := s.repo.GetProject(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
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
	var quote billing.QuoteBreakdown
	if proj.LatestQuote != nil {
		quote = *proj.LatestQuote
	} else {
		tier := proj.AssignedTier
		if tier == "" {
			tier = "TIER_1_RATE_SCOPE"
		}
		quote, err = billing.CalculateServiceQuote(cfg, proj.BuiltUpAreaSqFt, tier, proj.StateCode)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Quotation Error", err.Error())
			return
		}
		if proj, err = s.repo.SaveProjectQuote(r.Context(), id, quote); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Quote Save Error", err.Error())
			return
		}
	}

	if proj.Status == project.StatusQuoted {
		if _, err := s.repo.UpdateProjectStatus(r.Context(), id, project.StatusPaymentPending); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Payment Pending Transition Failed", err.Error())
			return
		}
	}

	rzp := billing.RazorpayClient{KeyID: os.Getenv("RAZORPAY_KEY_ID"), KeySecret: os.Getenv("RAZORPAY_KEY_SECRET"), BaseURL: os.Getenv("RAZORPAY_API_BASE")}
	orderID := "order_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:14]
	ord := billing.BuildRazorpayOrder(proj.ID, proj.ProjectCode, orderID, os.Getenv("RAZORPAY_KEY_ID"), quote, time.Now().UTC())
	if rzp.Configured() {
		realID, err := rzp.CreateOrder(r.Context(), ord)
		if err != nil {
			s.logger.Error("razorpay order creation failed", "project_id", proj.ID, "error", err)
			writeProblem(w, http.StatusBadGateway, "Payment Provider Error", "could not start checkout, please try again")
			return
		}
		ord.OrderID = realID
		if strings.HasPrefix(rzp.KeyID, "rzp_live_") {
			ord.Mode = "LIVE"
		} else {
			ord.Mode = "TEST"
		}
	} else if config.IsProduction() {
		writeProblem(w, http.StatusServiceUnavailable, "Payments Not Configured", "Razorpay keys are missing")
		return
	}
	if err := s.repo.SaveRazorpayOrder(r.Context(), ord); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Order Save Failed", err.Error())
		return
	}

	// Include a dev-mode simulated webhook helper signature when running in TEST_SIMULATED mode
	// so local sandbox/browser checkout can exercise the exact same HMAC-verified webhook path.
	resp := map[string]any{
		"order": ord,
	}
	if ord.Mode == "TEST_SIMULATED" && !config.IsProduction() {
		simPayload := fmt.Sprintf(`{"event":"payment.captured","order_id":"%s","payment_id":"pay_%s","project_id":"%s"}`, ord.OrderID, orderID[6:], proj.ID)
		resp["test_webhook_payload"] = simPayload
		resp["test_webhook_signature"] = billing.SignRazorpayPayload(simPayload, razorpayWebhookSecret())
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleRazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Read Error", err.Error())
		return
	}
	sig := r.Header.Get("X-Razorpay-Signature")
	if !billing.VerifyRazorpaySignature(string(rawBody), sig, razorpayWebhookSecret()) {
		writeProblem(w, http.StatusUnauthorized, "Invalid Webhook Signature", "HMAC-SHA256 verification failed")
		return
	}

	evt, err := billing.ParseRazorpayWebhook(rawBody)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Webhook JSON", err.Error())
		return
	}
	if evt.Event != "payment.captured" && evt.Event != "order.paid" {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ignored", "event": evt.Event})
		return
	}

	ord, err := s.repo.GetRazorpayOrder(r.Context(), evt.OrderID)
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Order Not Found", err.Error())
		return
	}
	// Decision: a payment only counts when its amount and currency match the order we created.
	// Reason: a captured payment for a smaller amount on the same order must not unlock the report.
	if evt.AmountPaise > 0 && (evt.AmountPaise != ord.AmountPaise || (evt.Currency != "" && evt.Currency != "INR")) {
		s.logger.Warn("razorpay webhook amount mismatch", "order_id", ord.OrderID, "paid", evt.AmountPaise, "expected", ord.AmountPaise)
		writeProblem(w, http.StatusUnprocessableEntity, "Amount Mismatch", "paid amount does not match the order")
		return
	}
	proj, err := s.repo.GetProject(r.Context(), ord.ProjectID)
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
		return
	}

	// Idempotent: if already PAID or past PAID, return existing invoice.
	if existingInv, err := s.repo.GetProjectInvoice(r.Context(), proj.ID); err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "already_processed", "project": proj, "invoice": existingInv})
		return
	}

	if proj.Status == project.StatusQuoted {
		_, _ = s.repo.UpdateProjectStatus(r.Context(), proj.ID, project.StatusPaymentPending)
	}
	if proj.Status == project.StatusQuoted || proj.Status == project.StatusPaymentPending {
		proj, err = s.repo.UpdateProjectStatus(r.Context(), proj.ID, project.StatusPaid)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Payment State Error", err.Error())
			return
		}
	}

	cfg, _ := s.repo.GetBillingSettings(r.Context())
	now := time.Now().UTC()
	invNo := billing.FormatInvoiceNumber(ord.Quote.DocumentKind, s.repo.NextInvoiceSeq(r.Context()), now)
	inv := billing.InvoiceRecord{
		ProjectID:       proj.ID,
		ProjectCode:     proj.ProjectCode,
		InvoiceNumber:   invNo,
		DocumentKind:    ord.Quote.DocumentKind,
		CompanyName:     cfg.CompanyLegalName,
		CompanyGSTIN:    cfg.CompanyGSTIN,
		CompanyState:    cfg.CompanyStateCode,
		CustomerTitle:   proj.Title,
		CustomerCity:    proj.CityName,
		CustomerState:   proj.StateCode,
		RazorpayOrderID: ord.OrderID,
		RazorpayPayID:   evt.PaymentID,
		Quote:           ord.Quote,
		IssuedAt:        now,
	}
	pdfBytes := billing.RenderInvoicePDF(inv)
	key := fmt.Sprintf("projects/%s/invoices/%s.pdf", proj.ID, invNo)
	sum, err := s.blobs.PutObject(r.Context(), key, pdfBytes)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Invoice Storage Failed", err.Error())
		return
	}
	inv.S3ObjectKey = key
	inv.SHA256Checksum = sum
	savedInv, err := s.repo.SaveInvoice(r.Context(), inv)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Invoice Save Failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "captured",
		"project": proj,
		"invoice": savedInv,
	})
}

func (s *Server) handleDownloadInvoice(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	inv, err := s.repo.GetProjectInvoice(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Invoice Not Found", "no payment receipt or GST invoice exists for this project yet")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	signed, err := s.blobs.PresignGet(r.Context(), inv.S3ObjectKey, storage.MaxDownloadPresignTTL)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Invoice Presign Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invoice": inv, "download": signed})
}

func (s *Server) handleFreeRerun(w http.ResponseWriter, r *http.Request) {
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
	if proj.FreeRerunUsed {
		writeProblem(w, http.StatusConflict, "Free Re-Run Already Used", "each project includes 1 complimentary re-run within 48 hours of delivery (FR-037)")
		return
	}
	if proj.Status != project.StatusDelivered {
		writeProblem(w, http.StatusUnprocessableEntity, "Not Eligible", "free 48-hour re-run is only available after initial DELIVERED report")
		return
	}
	updated, err := s.repo.MarkFreeRerunUsed(r.Context(), projectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Re-Run Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Complimentary 48-hour re-run activated. Update confirmations and regenerate deliverables.",
		"project": updated,
	})
}

type createTicketRequest struct {
	Category string `json:"category"`
	Subject  string `json:"subject"`
	Message  string `json:"message"`
}

func (s *Server) handleCreateTicket(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	var req createTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Ticket Payload", err.Error())
		return
	}
	if strings.TrimSpace(req.Subject) == "" || strings.TrimSpace(req.Message) == "" {
		writeProblem(w, http.StatusUnprocessableEntity, "Validation Error", "subject and message are required")
		return
	}
	if req.Category == "" {
		req.Category = "REPORT_CLARIFICATION"
	}
	saved, err := s.repo.CreateSupportTicket(r.Context(), store.SupportTicket{
		ProjectID: projectID,
		Category:  req.Category,
		Subject:   req.Subject,
		Message:   req.Message,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Ticket Save Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleListTickets(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	tickets, err := s.repo.ListSupportTickets(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "Project Not Found", err.Error())
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Tickets Query Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": tickets})
}
