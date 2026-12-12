package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/staging"
	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func (s *Store) UpsertRate(ctx context.Context, rb store.RateBenchmark) (store.RateBenchmark, error) {
	var locID string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM locations WHERE lower(city) = lower($1) LIMIT 1`, rb.City).Scan(&locID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return rb, fmt.Errorf("unknown city %q", rb.City)
		}
		return rb, err
	}
	if rb.EffectiveDate == "" {
		rb.EffectiveDate = time.Now().UTC().Format("2006-01-02")
	}
	if rb.Specification == "" {
		rb.Specification = rb.ItemName
	}
	if rb.SourceDetail == "" {
		rb.SourceDetail = "Admin SOR Update"
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO rate_references (location_id, wbs_code, item_name, specification, unit, rate_inr, source_detail, effective_date, is_active)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8::date, TRUE)
		RETURNING id::text
	`, locID, rb.WBSCode, rb.ItemName, rb.Specification, rb.Unit, rb.RateINR.StringFixed(2), rb.SourceDetail, rb.EffectiveDate).Scan(&rb.ID)
	return rb, err
}

func (s *Store) ensureCustomerForOwner(ctx context.Context, ownerUserID string) (string, string, error) {
	if ownerUserID != "" {
		var custID string
		err := s.pool.QueryRow(ctx, `SELECT id::text FROM customers WHERE user_id = $1::uuid`, ownerUserID).Scan(&custID)
		if err == nil {
			return custID, ownerUserID, nil
		}
		if errors.Is(err, pgx.ErrNoRows) {
			var fullName string
			if uErr := s.pool.QueryRow(ctx, `SELECT full_name FROM users WHERE id = $1::uuid`, ownerUserID).Scan(&fullName); uErr != nil {
				return "", "", uErr
			}
			err = s.pool.QueryRow(ctx, `
				INSERT INTO customers (user_id, billing_name)
				VALUES ($1::uuid, $2)
				RETURNING id::text
			`, ownerUserID, fullName).Scan(&custID)
			return custID, ownerUserID, err
		}
		return "", "", err
	}

	// Fallback system guest account for unauthenticated CLI/test usage
	var uid, custID string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (email, full_name, role)
		VALUES ('guest@buildcost.local', 'Guest Homeowner', 'CUSTOMER')
		ON CONFLICT (email) DO UPDATE SET updated_at = now()
		RETURNING id::text
	`).Scan(&uid)
	if err != nil {
		return "", "", err
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO customers (user_id, billing_name)
		VALUES ($1::uuid, 'Guest Homeowner')
		ON CONFLICT (user_id) DO UPDATE SET billing_name = EXCLUDED.billing_name
		RETURNING id::text
	`, uid).Scan(&custID)
	return custID, uid, err
}

func (s *Store) CreateProject(ctx context.Context, in store.CreateProjectInput) (store.ProjectRecord, error) {
	custID, ownerUID, err := s.ensureCustomerForOwner(ctx, in.OwnerUserID)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	sqm, _, err := decimalx.ConvertToCanonical(in.BuiltUpAreaSqFt, "sqft", decimalx.BrassUnknown)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	code := fmt.Sprintf("BC-%d-%s", time.Now().UTC().Year(), strings.ToUpper(uuid.NewString()[:6]))
	stateCode := in.StateCode
	if stateCode == "" {
		stateCode = "09"
	}
	service := in.Service
	if service == "" {
		service = "SERVICE_1_AUDIT"
	}
	buildingType := in.BuildingType
	if buildingType == "" {
		buildingType = "Independent House"
	}
	floors := in.FloorsLabel
	if floors == "" {
		floors = "G+1"
	}

	var id string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO projects (
			project_code, customer_id, owner_user_id, city_name, state_name, state_code, pin_code,
			title, service, assigned_tier, mode, status, building_type, floors_label,
			built_up_area_sqft, built_up_area_sqm
		)
		VALUES (
			$1, $2::uuid, NULLIF($3,'')::uuid, $4, $5, $6, $7,
			$8, $9::service_type, NULLIF($10,'')::audit_tier, 'AUTOMATED', 'DRAFT', $11, $12,
			$13, $14
		)
		RETURNING id::text
	`, code, custID, ownerUID, in.CityName, in.StateName, stateCode, in.PinCode,
		in.Title, service, in.AssignedTier, buildingType, floors,
		decimalx.Round4(in.BuiltUpAreaSqFt).String(), decimalx.Round4(sqm).String(),
	).Scan(&id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	return s.GetProject(ctx, id)
}

func (s *Store) ListProjectsByOwner(ctx context.Context, ownerUserID string) ([]store.ProjectRecord, error) {
	return s.queryProjects(ctx, `WHERE owner_user_id = $1::uuid`, ownerUserID)
}

func (s *Store) SaveProjectQuote(ctx context.Context, id string, q billing.QuoteBreakdown) (store.ProjectRecord, error) {
	cur, err := s.GetProject(ctx, id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	nextStatus := cur.Status
	if nextStatus == project.StatusDraft || nextStatus == project.StatusFailedNeedsReupload {
		if nextStatus, err = project.Transition(nextStatus, project.StatusAutoPrecheck); err != nil {
			return store.ProjectRecord{}, err
		}
	}
	if nextStatus, err = project.Transition(nextStatus, project.StatusQuoted); err != nil {
		return store.ProjectRecord{}, err
	}
	qBytes, _ := json.Marshal(q)
	_, err = s.pool.Exec(ctx, `
		UPDATE projects
		SET status = $1::project_status,
		    assigned_tier = COALESCE(NULLIF($2,'')::audit_tier, assigned_tier),
		    latest_quote_json = $3::jsonb,
		    updated_at = now()
		WHERE id = $4::uuid
	`, string(nextStatus), q.Tier, string(qBytes), id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	return s.GetProject(ctx, id)
}

func (s *Store) SaveProjectPrecheck(ctx context.Context, id string, pre document.PrecheckResult, q *billing.QuoteBreakdown) (store.ProjectRecord, error) {
	cur, err := s.GetProject(ctx, id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	nextStatus := cur.Status
	if nextStatus == project.StatusDraft || nextStatus == project.StatusFailedNeedsReupload {
		if nextStatus, err = project.Transition(nextStatus, project.StatusAutoPrecheck); err != nil {
			return store.ProjectRecord{}, err
		}
	}
	target := project.StatusFailedNeedsReupload
	if pre.Passed {
		target = project.StatusQuoted
	}
	if nextStatus, err = project.Transition(nextStatus, target); err != nil {
		return store.ProjectRecord{}, err
	}
	preBytes, _ := json.Marshal(pre)
	var qJSON *string
	if q != nil {
		b, _ := json.Marshal(q)
		sVal := string(b)
		qJSON = &sVal
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE projects
		SET status = $1::project_status,
		    assigned_tier = COALESCE(NULLIF($2,'')::audit_tier, assigned_tier),
		    precheck_result_json = $3::jsonb,
		    latest_quote_json = COALESCE($4::jsonb, latest_quote_json),
		    updated_at = now()
		WHERE id = $5::uuid
	`, string(nextStatus), pre.AssignedTier, string(preBytes), qJSON, id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	return s.GetProject(ctx, id)
}

func (s *Store) SaveProjectEvaluation(ctx context.Context, id string, contractorItems []audit.ContractorItem, gate qa.GateResult) (store.ProjectRecord, error) {
	ciBytes, _ := json.Marshal(contractorItems)
	gBytes, _ := json.Marshal(gate)
	_, err := s.pool.Exec(ctx, `
		UPDATE projects
		SET contractor_items_json = $1::jsonb,
		    latest_gate_json = $2::jsonb,
		    updated_at = now()
		WHERE id = $3::uuid
	`, string(ciBytes), string(gBytes), id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	return s.GetProject(ctx, id)
}

func (s *Store) CreateDocumentRevision(ctx context.Context, projectID string, in store.CommitDocumentInput) (store.DocumentRevisionRecord, error) {
	proj, err := s.GetProject(ctx, projectID)
	if err != nil {
		return store.DocumentRevisionRecord{}, err
	}
	_, uploaderID, err := s.ensureCustomerForOwner(ctx, proj.OwnerUserID)
	if err != nil {
		return store.DocumentRevisionRecord{}, err
	}
	var docID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO documents (project_id, doc_category, logical_name, uploaded_by_id)
		VALUES ($1::uuid, $2, $3, $4::uuid)
		RETURNING id::text
	`, projectID, string(in.Category), in.OriginalFilename, uploaderID).Scan(&docID)
	if err != nil {
		return store.DocumentRevisionRecord{}, err
	}
	var revID string
	var createdAt time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO document_revisions (
			document_id, revision_no, original_filename, mime_type,
			file_size_bytes, sha256_checksum, s3_object_key, uploaded_by_id
		)
		VALUES ($1::uuid, 1, $2, $3, $4, $5, $6, $7::uuid)
		RETURNING id::text, created_at
	`, docID, in.OriginalFilename, in.MimeType, in.FileSizeBytes, in.SHA256Checksum, in.S3ObjectKey, uploaderID).Scan(&revID, &createdAt)
	if err != nil {
		return store.DocumentRevisionRecord{}, err
	}
	return store.DocumentRevisionRecord{
		ID:               revID,
		DocumentID:       docID,
		ProjectID:        projectID,
		RevisionNo:       1,
		Category:         in.Category,
		OriginalFilename: in.OriginalFilename,
		MimeType:         in.MimeType,
		FileSizeBytes:    in.FileSizeBytes,
		SHA256Checksum:   in.SHA256Checksum,
		S3ObjectKey:      in.S3ObjectKey,
		IsReadable:       in.IsReadable,
		CorruptReason:    in.CorruptReason,
		HasVectorScale:   in.HasVectorScale,
		CreatedAt:        createdAt,
	}, nil
}

func (s *Store) ReplaceProjectStagingRecords(ctx context.Context, projectID string, recs []staging.StagingRecord) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM project_staging_records WHERE project_id = $1::uuid`, projectID); err != nil {
		return err
	}
	for _, r := range recs {
		raw, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO project_staging_records (project_id, record_id, payload_json, updated_at)
			VALUES ($1::uuid, $2, $3::jsonb, now())
		`, projectID, r.ID, string(raw)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) ListProjectStagingRecords(ctx context.Context, projectID string) ([]staging.StagingRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT payload_json FROM project_staging_records WHERE project_id = $1::uuid ORDER BY record_id ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []staging.StagingRecord
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var rec staging.StagingRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *Store) SaveProjectReports(ctx context.Context, projectID string, reps []store.ReportRecord) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM project_reports WHERE project_id = $1::uuid`, projectID); err != nil {
		return err
	}
	for _, rep := range reps {
		if rep.ID == "" {
			rep.ID = uuid.NewString()
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO project_reports (id, project_id, revision_no, deliverable_type, filename, s3_object_key, sha256_checksum, size_bytes, created_at)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
		`, rep.ID, projectID, rep.RevisionNo, rep.DeliverableType, rep.Filename, rep.S3ObjectKey, rep.SHA256Checksum, rep.SizeBytes, rep.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) ListProjectReports(ctx context.Context, projectID string) ([]store.ReportRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, project_id::text, revision_no, deliverable_type, filename, s3_object_key, sha256_checksum, size_bytes, created_at
		FROM project_reports
		WHERE project_id = $1::uuid
		ORDER BY created_at ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ReportRecord
	for rows.Next() {
		var r store.ReportRecord
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.RevisionNo, &r.DeliverableType, &r.Filename, &r.S3ObjectKey, &r.SHA256Checksum, &r.SizeBytes, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetProjectReport(ctx context.Context, projectID, reportID string) (store.ReportRecord, error) {
	var r store.ReportRecord
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, project_id::text, revision_no, deliverable_type, filename, s3_object_key, sha256_checksum, size_bytes, created_at
		FROM project_reports
		WHERE project_id = $1::uuid AND id = $2::uuid
	`, projectID, reportID).Scan(&r.ID, &r.ProjectID, &r.RevisionNo, &r.DeliverableType, &r.Filename, &r.S3ObjectKey, &r.SHA256Checksum, &r.SizeBytes, &r.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.ReportRecord{}, store.ErrNotFound
		}
		return store.ReportRecord{}, err
	}
	return r, nil
}

func (s *Store) SaveRazorpayOrder(ctx context.Context, ord billing.RazorpayOrder) error {
	qBytes, _ := json.Marshal(ord.Quote)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO razorpay_orders (order_id, project_id, receipt, currency, amount_paise, amount_inr, key_id, mode, quote_json, created_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7, $8, $9::jsonb, $10)
		ON CONFLICT (order_id) DO NOTHING
	`, ord.OrderID, ord.ProjectID, ord.Receipt, ord.Currency, ord.AmountPaise, ord.AmountINR.StringFixed(2), ord.KeyID, ord.Mode, string(qBytes), ord.CreatedAt)
	return err
}

func (s *Store) GetRazorpayOrder(ctx context.Context, orderID string) (billing.RazorpayOrder, error) {
	var ord billing.RazorpayOrder
	var amtStr string
	var qRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT order_id, project_id::text, receipt, currency, amount_paise, amount_inr::text, key_id, mode, quote_json, created_at
		FROM razorpay_orders
		WHERE order_id = $1
	`, orderID).Scan(&ord.OrderID, &ord.ProjectID, &ord.Receipt, &ord.Currency, &ord.AmountPaise, &amtStr, &ord.KeyID, &ord.Mode, &qRaw, &ord.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return billing.RazorpayOrder{}, store.ErrNotFound
		}
		return billing.RazorpayOrder{}, err
	}
	ord.AmountINR, _ = decimal.NewFromString(amtStr)
	_ = json.Unmarshal(qRaw, &ord.Quote)
	return ord, nil
}

func (s *Store) SaveInvoice(ctx context.Context, inv billing.InvoiceRecord) (billing.InvoiceRecord, error) {
	qBytes, _ := json.Marshal(inv.Quote)
	err := s.pool.QueryRow(ctx, `
		INSERT INTO project_invoices (
			project_id, project_code, invoice_number, document_kind, company_name, company_gstin,
			company_state_code, customer_title, customer_city, customer_state_code,
			razorpay_order_id, razorpay_payment_id, quote_json, s3_object_key, sha256_checksum, issued_at
		)
		VALUES ($1::uuid,$2,$3,$4,$5,NULLIF($6,''),$7,$8,$9,$10,$11,$12,$13::jsonb,$14,$15,$16)
		RETURNING id::text
	`, inv.ProjectID, inv.ProjectCode, inv.InvoiceNumber, inv.DocumentKind, inv.CompanyName, inv.CompanyGSTIN,
		inv.CompanyState, inv.CustomerTitle, inv.CustomerCity, inv.CustomerState,
		inv.RazorpayOrderID, inv.RazorpayPayID, string(qBytes), inv.S3ObjectKey, inv.SHA256Checksum, inv.IssuedAt,
	).Scan(&inv.ID)
	return inv, err
}

func (s *Store) GetProjectInvoice(ctx context.Context, projectID string) (billing.InvoiceRecord, error) {
	var inv billing.InvoiceRecord
	var qRaw []byte
	var gstin *string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, project_id::text, project_code, invoice_number, document_kind, company_name, company_gstin,
		       company_state_code, customer_title, customer_city, customer_state_code,
		       razorpay_order_id, razorpay_payment_id, quote_json, s3_object_key, sha256_checksum, issued_at
		FROM project_invoices
		WHERE project_id = $1::uuid
	`, projectID).Scan(
		&inv.ID, &inv.ProjectID, &inv.ProjectCode, &inv.InvoiceNumber, &inv.DocumentKind, &inv.CompanyName, &gstin,
		&inv.CompanyState, &inv.CustomerTitle, &inv.CustomerCity, &inv.CustomerState,
		&inv.RazorpayOrderID, &inv.RazorpayPayID, &qRaw, &inv.S3ObjectKey, &inv.SHA256Checksum, &inv.IssuedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return billing.InvoiceRecord{}, store.ErrNotFound
		}
		return billing.InvoiceRecord{}, err
	}
	if gstin != nil {
		inv.CompanyGSTIN = *gstin
	}
	_ = json.Unmarshal(qRaw, &inv.Quote)
	return inv, nil
}

func (s *Store) NextInvoiceSeq(ctx context.Context) int {
	var seq int
	if err := s.pool.QueryRow(ctx, `SELECT nextval('project_invoice_seq')::int`).Scan(&seq); err != nil {
		return int(time.Now().UTC().Unix() % 10000)
	}
	return seq
}

func (s *Store) MarkFreeRerunUsed(ctx context.Context, projectID string) (store.ProjectRecord, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE projects
		SET free_rerun_used = TRUE, status = 'NEEDS_USER_CONFIRMATION'::project_status, updated_at = now()
		WHERE id = $1::uuid
	`, projectID)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	return s.GetProject(ctx, projectID)
}

func (s *Store) UpsertGoogleUser(ctx context.Context, googleSub, email, fullName, avatarURL string) (store.UserRecord, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var u store.UserRecord
	var roleStr string
	var subPtr, avatarPtr *string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (google_sub, email, full_name, avatar_url, role)
		VALUES ($1, $2, $3, NULLIF($4,''), 'CUSTOMER')
		ON CONFLICT (email) DO UPDATE
		SET google_sub = COALESCE(users.google_sub, EXCLUDED.google_sub),
		    full_name = EXCLUDED.full_name,
		    avatar_url = COALESCE(EXCLUDED.avatar_url, users.avatar_url),
		    updated_at = now()
		RETURNING id::text, google_sub, email, full_name, avatar_url, role::text, created_at
	`, googleSub, email, fullName, avatarURL).Scan(&u.ID, &subPtr, &u.Email, &u.FullName, &avatarPtr, &roleStr, &u.CreatedAt)
	if err != nil {
		return store.UserRecord{}, err
	}
	if subPtr != nil {
		u.GoogleSub = *subPtr
	}
	if avatarPtr != nil {
		u.AvatarURL = *avatarPtr
	}
	u.Role = roleStr
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO customers (user_id, billing_name)
		VALUES ($1::uuid, $2)
		ON CONFLICT (user_id) DO NOTHING
	`, u.ID, u.FullName)
	return u, nil
}

func (s *Store) GetUserByID(ctx context.Context, userID string) (store.UserRecord, error) {
	var u store.UserRecord
	var roleStr string
	var subPtr, avatarPtr *string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, google_sub, email, full_name, avatar_url, role::text, created_at
		FROM users
		WHERE id = $1::uuid
	`, userID).Scan(&u.ID, &subPtr, &u.Email, &u.FullName, &avatarPtr, &roleStr, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.UserRecord{}, store.ErrNotFound
		}
		return store.UserRecord{}, err
	}
	if subPtr != nil {
		u.GoogleSub = *subPtr
	}
	if avatarPtr != nil {
		u.AvatarURL = *avatarPtr
	}
	u.Role = roleStr
	return u, nil
}

func (s *Store) CreateSession(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_sessions (user_id, token_hash, expires_at)
		VALUES ($1::uuid, $2, $3)
	`, userID, tokenHash, expiresAt.UTC())
	return err
}

func (s *Store) IsSessionActive(ctx context.Context, tokenHash string) (bool, error) {
	var active bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM user_sessions
			WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
		)
	`, tokenHash).Scan(&active)
	return active, err
}

func (s *Store) RevokeSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE user_sessions SET revoked_at = now() WHERE token_hash = $1`, tokenHash)
	return err
}
