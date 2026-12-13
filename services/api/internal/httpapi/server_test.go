package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/httpapi"
	"github.com/buildcost/api/internal/jobs"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/staging"
	"github.com/buildcost/api/internal/storage"
	"github.com/buildcost/api/internal/store"
	"github.com/buildcost/api/internal/store/memory"
)

func TestHTTPAPIEndToEndM1M2M3Workflow(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	repo := memory.NewSeeded()
	blobs, err := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	srv := httpapi.New(repo, blobs, logger)

	// 1. Health check & 5 launch cities
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz want 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/locations", nil))
	var locResp struct {
		Locations []store.Location `json:"locations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &locResp); err != nil || len(locResp.Locations) != 5 {
		t.Fatalf("expected 5 launch cities, got %d (%v)", len(locResp.Locations), err)
	}

	// 2. Create project in Patna (1850 sq ft)
	body, _ := json.Marshal(store.CreateProjectInput{
		CityName: "Patna", StateName: "Bihar", StateCode: "10", PinCode: "800001",
		Title: "Patna G+1 Residence", Service: "SERVICE_1_AUDIT",
		BuildingType: "Independent House", FloorsLabel: "G+1", BuiltUpAreaSqFt: decimalx.D("1850"),
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create project want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created store.ProjectRecord
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// 3. Presign, upload, and commit Contractor CSV + Architectural DXF
	uploadDoc := func(filename, category string, content []byte) store.DocumentRevisionRecord {
		preReq, _ := json.Marshal(map[string]any{
			"filename": filename, "content_type": "application/octet-stream", "file_size_bytes": len(content),
		})
		r1 := httptest.NewRecorder()
		srv.ServeHTTP(r1, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/documents/presign", bytes.NewReader(preReq)))
		if r1.Code != http.StatusOK {
			t.Fatalf("presign %s failed: %d %s", filename, r1.Code, r1.Body.String())
		}
		var signed storage.PresignedURL
		_ = json.Unmarshal(r1.Body.Bytes(), &signed)

		putReq := httptest.NewRequest(http.MethodPut, signed.URL, bytes.NewReader(content))
		rPut := httptest.NewRecorder()
		srv.ServeHTTP(rPut, putReq)
		if rPut.Code != http.StatusOK {
			t.Fatalf("upload %s failed: %d %s", filename, rPut.Code, rPut.Body.String())
		}

		commitReq, _ := json.Marshal(store.CommitDocumentInput{
			Category:         document.Category(category),
			OriginalFilename: filename,
			S3ObjectKey:      signed.ObjectKey,
		})
		rCommit := httptest.NewRecorder()
		srv.ServeHTTP(rCommit, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/documents/commit", bytes.NewReader(commitReq)))
		if rCommit.Code != http.StatusCreated {
			t.Fatalf("commit %s failed: %d %s", filename, rCommit.Code, rCommit.Body.String())
		}
		var rev store.DocumentRevisionRecord
		_ = json.Unmarshal(rCommit.Body.Bytes(), &rev)
		return rev
	}

	boqRev := uploadDoc("boq.csv", "CONTRACTOR_BOQ", []byte("Item,Description,Qty,Unit,Rate,Amount\n1,RCC M25,1.74,m3,9200,16008\n"))
	archRev := uploadDoc("floor_plan.dxf", "ARCH_DRAWING", []byte("0\nSECTION\n2\nENTITIES\n0\nENDSEC\n0\nEOF\n"))

	// 4. Automated Precheck assigns TIER_2_ARCH_QTY + Patna slab quote
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/precheck", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("precheck failed: %d %s", rec.Code, rec.Body.String())
	}
	var preProj store.ProjectRecord
	_ = json.Unmarshal(rec.Body.Bytes(), &preProj)
	if preProj.Status != project.StatusQuoted || preProj.AssignedTier != "TIER_2_ARCH_QTY" || preProj.LatestQuote.AreaSlab != billing.Slab1501To3000 {
		t.Fatalf("unexpected precheck result: status=%s tier=%s quote=%+v", preProj.Status, preProj.AssignedTier, preProj.LatestQuote)
	}

	// 5. Checkout & enqueue extraction jobs
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/checkout", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("checkout failed: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/extract", nil))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("extract trigger failed: %d %s", rec.Code, rec.Body.String())
	}

	// 6. Python worker bridge claims job and posts staging output (1 high-conf + 1 Brass ambiguous row)
	claimBody, _ := json.Marshal(map[string]any{"worker_id": "test-py", "lease_seconds": 60})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/internal/worker/jobs/claim", bytes.NewReader(claimBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("claim failed: %d", rec.Code)
	}
	var claimed jobs.BackgroundJob
	_ = json.Unmarshal(rec.Body.Bytes(), &claimed)

	compBody, _ := json.Marshal(map[string]any{
		"records": []staging.StagingRecord{
			{
				ID: "s1", DocumentRevisionID: boqRev.ID, RecordKind: "BOQ_ROW", ItemCode: "1",
				WBSCode: "WBS-04.01", Description: "RCC M25 Footing", RawUnit: "m3",
				Quantity: decimalx.D("1.74"), RateINR: decimalx.D("9200.00"), StatedAmountINR: decimalx.D("16008.00"),
				ConfidenceScore: decimalx.D("0.9600"),
			},
			{
				ID: "s2", DocumentRevisionID: boqRev.ID, RecordKind: "BOQ_ROW", ItemCode: "2",
				WBSCode: "WBS-07.01", Description: "230mm Brick Masonry", RawUnit: "Brass",
				Quantity: decimalx.D("3"), RateINR: decimalx.D("18000.00"), StatedAmountINR: decimalx.D("54000.00"),
				ConfidenceScore: decimalx.D("0.9000"),
			},
		},
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/internal/worker/jobs/"+claimed.ID+"/complete", bytes.NewReader(compBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("complete failed: %d %s", rec.Code, rec.Body.String())
	}
	var compResp struct {
		Project store.ProjectRecord   `json:"project"`
		Routing staging.RoutingResult `json:"routing"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &compResp)
	if compResp.Project.Status != project.StatusNeedsUserConfirmation || !compResp.Routing.NeedsUserConfirmation {
		t.Fatalf("expected NEEDS_USER_CONFIRMATION, got %s", compResp.Project.Status)
	}

	// 7. Calibrate arch drawing 2-point scale & submit customer confirmations -> Automated QA Gate freezes Snapshot
	calBody, _ := json.Marshal(map[string]any{
		"x1": "100", "y1": "180", "x2": "460", "y2": "180", "real_length": "3.60", "unit": "m",
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/v1/revisions/"+archRev.ID+"/calibrate", bytes.NewReader(calBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("calibrate failed: %d %s", rec.Code, rec.Body.String())
	}

	confirmBody, _ := json.Marshal(map[string]any{
		"decisions": []staging.ConfirmationDecision{
			{RecordID: "s2", BrassMode: decimalx.BrassVolume},
		},
		"present_checklist_codes": map[string]bool{"CHK-03": true},
		"house_geometry": map[string]any{
			"floors": []map[string]any{{
				"label":                       "Ground",
				"external_wall_centre_line_m": "30",
				"rooms":                       []map[string]any{{"name": "Hall", "length_m": "5", "breadth_m": "4"}},
				"windows":                     []map[string]any{{"tag": "W1", "count": 1, "width_m": "1.2", "height_m": "1.2"}},
			}},
		},
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/confirm", bytes.NewReader(confirmBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm failed: %d %s", rec.Code, rec.Body.String())
	}
	var confResp struct {
		Project    store.ProjectRecord  `json:"project"`
		GateResult qa.GateResult        `json:"gate_result"`
		Findings   []audit.AuditFinding `json:"findings"`
		Assessed   []audit.AssessedItem `json:"assessed_items"`
		Coverage   struct {
			Level string `json:"level"`
		} `json:"coverage"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &confResp)
	// Brickwork is now measured by BuildCost (20.2 m3 from the house details), not copied from the quote.
	measured := false
	for _, a := range confResp.Assessed {
		if a.WBSCode == "WBS-07.01" && a.ProvenanceBadge == "DRAWING_TAKEOFF" && a.Quantity.Equal(decimalx.D("20.2")) {
			measured = true
		}
	}
	if !measured || confResp.Coverage.Level == "" {
		t.Fatalf("expected brickwork measured from house details and a coverage level, got %+v / %q", confResp.Assessed, confResp.Coverage.Level)
	}
	if !confResp.GateResult.Passed || confResp.Project.Status != project.StatusSnapshotFrozen || len(confResp.Findings) == 0 {
		t.Fatalf("expected SNAPSHOT_FROZEN with audit findings, got status=%s gate=%+v findings=%d", confResp.Project.Status, confResp.GateResult, len(confResp.Findings))
	}
	// The frozen snapshot carries the coverage so the report page can show it.
	var snapCoverage struct {
		QuantityCoverage struct {
			Level string `json:"level"`
		} `json:"quantity_coverage"`
	}
	if err := json.Unmarshal(confResp.GateResult.SnapshotPayload, &snapCoverage); err != nil || snapCoverage.QuantityCoverage.Level != confResp.Coverage.Level {
		t.Fatalf("expected quantity_coverage level %q in the frozen snapshot, got %q (err %v)", confResp.Coverage.Level, snapCoverage.QuantityCoverage.Level, err)
	}

	// 8. M3: Generate 5-file deliverable bundle -> DELIVERED -> Signed download + magic byte & SHA-256 verification
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/reports/generate", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("reports generate failed: %d %s", rec.Code, rec.Body.String())
	}
	var genResp struct {
		Project store.ProjectRecord  `json:"project"`
		Reports []store.ReportRecord `json:"reports"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &genResp)
	if genResp.Project.Status != project.StatusDelivered || len(genResp.Reports) != 5 {
		t.Fatalf("expected DELIVERED with 5 reports, got status=%s count=%d", genResp.Project.Status, len(genResp.Reports))
	}

	for _, rep := range genResp.Reports {
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+created.ID+"/reports/"+rep.ID+"/download", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("download presign for %s failed: %d %s", rep.Filename, rec.Code, rec.Body.String())
		}
		var dlResp struct {
			Download storage.PresignedURL `json:"download"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &dlResp)

		recFile := httptest.NewRecorder()
		srv.ServeHTTP(recFile, httptest.NewRequest(http.MethodGet, dlResp.Download.URL, nil))
		if recFile.Code != http.StatusOK {
			t.Fatalf("signed download GET for %s failed: %d", rep.Filename, recFile.Code)
		}
		rawBytes := recFile.Body.Bytes()
		if storage.SHA256Hex(rawBytes) != rep.SHA256Checksum {
			t.Fatalf("downloaded SHA-256 mismatch for %s", rep.Filename)
		}
		if rep.DeliverableType == "FINAL_ASSESSMENT_PDF" || rep.DeliverableType == "ASSUMPTIONS_PDF" {
			if !bytes.HasPrefix(rawBytes, []byte("%PDF-")) {
				t.Fatalf("expected %%PDF- header on %s", rep.Filename)
			}
		} else {
			if !bytes.HasPrefix(rawBytes, []byte{'P', 'K', 0x03, 0x04}) {
				t.Fatalf("expected XLSX PK zip header on %s", rep.Filename)
			}
		}
	}

	// 9. M3: Admin 5-city rates list & upsert + jobs query (now guarded by X-Admin-Key)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/rates?city=Varanasi", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-Admin-Key, got %d", rec.Code)
	}

	reqRates := httptest.NewRequest(http.MethodGet, "/api/v1/admin/rates?city=Varanasi", nil)
	reqRates.Header.Set("X-Admin-Key", "buildcost-dev-admin")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqRates)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin rates failed: %d", rec.Code)
	}
	upsertBody, _ := json.Marshal(map[string]any{
		"city": "Varanasi", "wbs_code": "WBS-04.01", "item_name": "RCC M25 Design Mix",
		"specification": "Verified Update", "unit": "m3", "rate_inr": "6350.00",
		"volatility_tier": "MEDIUM", "source_detail": "Admin Test", "effective_date": "2026-11-21",
	})
	reqUpsert := httptest.NewRequest(http.MethodPost, "/api/v1/admin/rates", bytes.NewReader(upsertBody))
	reqUpsert.Header.Set("X-Admin-Key", "buildcost-dev-admin")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqUpsert)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin upsert rate failed: %d %s", rec.Code, rec.Body.String())
	}

	reqJobs := httptest.NewRequest(http.MethodGet, "/api/v1/admin/jobs", nil)
	reqJobs.Header.Set("X-Admin-Key", "buildcost-dev-admin")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqJobs)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin jobs failed: %d", rec.Code)
	}

	// 10. M4: Self-serve support ticket & 1 complimentary 48h re-run (FR-037)
	tickBody, _ := json.Marshal(map[string]any{
		"category": "REPORT_CLARIFICATION",
		"subject":  "Question on brick rate",
		"message":  "Please explain the Patna brick masonry benchmark.",
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/tickets", bytes.NewReader(tickBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create ticket failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+created.ID+"/tickets", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list tickets failed: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/free-rerun", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("first free-rerun failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+created.ID+"/free-rerun", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on second free-rerun, got %d", rec.Code)
	}
}

func TestHTTPAPIM4MarketIndexAndRazorpayInvoice(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	repo := memory.NewSeeded()
	blobs, err := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	srv := httpapi.New(repo, blobs, logger)

	// 1. Public 5-city market quotes (35 seeded entries)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/market/quotes", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("market quotes failed: %d", rec.Code)
	}
	var mqResp struct {
		Disclaimer string              `json:"disclaimer"`
		Quotes     []store.MarketQuote `json:"quotes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mqResp); err != nil || len(mqResp.Quotes) != 35 {
		t.Fatalf("expected 35 seeded market quotes, got %d (%v)", len(mqResp.Quotes), err)
	}

	// 2. Admin market ingest with outlier rejection
	ingestBody, _ := json.Marshal(map[string]any{
		"observations": []map[string]any{
			{
				"city": "Varanasi", "material_code": "MAT-CEM-50", "material_name": "OPC 43 / PPC Cement",
				"specification": "50 kg bag", "unit": "Bag", "volatility_tier": "HIGH",
				"source_summary": "Collector batch", "samples_inr": []string{"380", "390", "400", "999"},
			},
		},
	})
	reqIngest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/market/ingest", bytes.NewReader(ingestBody))
	reqIngest.Header.Set("X-Admin-Key", "buildcost-dev-admin")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqIngest)
	if rec.Code != http.StatusOK {
		t.Fatalf("market ingest failed: %d %s", rec.Code, rec.Body.String())
	}
	var ingResp struct {
		IngestedCount   int `json:"ingested_count"`
		OutliersDropped int `json:"outliers_dropped"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ingResp)
	if ingResp.IngestedCount != 1 || ingResp.OutliersDropped != 1 {
		t.Fatalf("expected 1 ingested / 1 outlier dropped, got %+v", ingResp)
	}

	// 3. Create project -> Razorpay Order -> Bad sig rejected -> Valid HMAC Webhook -> Invoice PDF download
	pBody, _ := json.Marshal(store.CreateProjectInput{
		CityName: "Gurgaon", StateName: "Haryana", StateCode: "06", PinCode: "122001",
		Title: "Gurgaon DLF Plot", Service: "SERVICE_1_AUDIT", AssignedTier: "TIER_1_RATE_SCOPE",
		BuildingType: "Independent House", FloorsLabel: "G+2", BuiltUpAreaSqFt: decimalx.D("2400"),
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(pBody)))
	var proj store.ProjectRecord
	_ = json.Unmarshal(rec.Body.Bytes(), &proj)

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+proj.ID+"/orders/razorpay", nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create razorpay order failed: %d %s", rec.Code, rec.Body.String())
	}
	var ordResp struct {
		Order                billing.RazorpayOrder `json:"order"`
		TestWebhookPayload   string                `json:"test_webhook_payload"`
		TestWebhookSignature string                `json:"test_webhook_signature"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ordResp)
	if ordResp.Order.AmountPaise != 179900 {
		t.Fatalf("expected 179900 paise for 1501-3000 TIER_1, got %d", ordResp.Order.AmountPaise)
	}

	// Reject bad signature
	badWh := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/razorpay", bytes.NewBufferString(ordResp.TestWebhookPayload))
	badWh.Header.Set("X-Razorpay-Signature", "invalid")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, badWh)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad webhook signature, got %d", rec.Code)
	}

	// Accept valid HMAC signature
	goodWh := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/razorpay", bytes.NewBufferString(ordResp.TestWebhookPayload))
	goodWh.Header.Set("X-Razorpay-Signature", ordResp.TestWebhookSignature)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, goodWh)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook failed: %d %s", rec.Code, rec.Body.String())
	}

	// Download generated Payment Receipt PDF
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/invoice/download", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("invoice download presign failed: %d %s", rec.Code, rec.Body.String())
	}
	var invDl struct {
		Download storage.PresignedURL `json:"download"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &invDl)
	recPDF := httptest.NewRecorder()
	srv.ServeHTTP(recPDF, httptest.NewRequest(http.MethodGet, invDl.Download.URL, nil))
	if recPDF.Code != http.StatusOK || !bytes.HasPrefix(recPDF.Body.Bytes(), []byte("%PDF-1.4")) {
		t.Fatalf("expected valid %%PDF-1.4 invoice download, got %d", recPDF.Code)
	}
}
