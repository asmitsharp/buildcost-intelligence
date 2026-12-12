package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/jobs"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// Store implements PostgreSQL 16 persistence over pgxpool.
type Store struct {
	pool *pgxpool.Pool
}

// New constructs a PostgreSQL store wrapping a healthy pgxpool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) ListLocations(ctx context.Context) ([]store.Location, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, city, state, state_code, COALESCE(pin_prefix,''), governing_sor, seismic_zone, cpwd_cost_index::text, is_active_launch
		FROM locations
		WHERE is_active_launch = TRUE
		ORDER BY city ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.Location
	for rows.Next() {
		var l store.Location
		var idxStr string
		if err := rows.Scan(&l.ID, &l.City, &l.State, &l.StateCode, &l.PinPrefix, &l.GoverningSOR, &l.SeismicZone, &idxStr, &l.IsActiveLaunch); err != nil {
			return nil, err
		}
		l.CPWDCostIndex, err = decimal.NewFromString(idxStr)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) ListWBSCatalog(ctx context.Context) ([]store.WBSItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT code, division_code, division_name, standard_title, canonical_unit, COALESCE(is1200_part,''), COALESCE(rule_code,'')
		FROM wbs_catalog
		WHERE is_active = TRUE
		ORDER BY code ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.WBSItem
	for rows.Next() {
		var w store.WBSItem
		if err := rows.Scan(&w.Code, &w.DivisionCode, &w.DivisionName, &w.StandardTitle, &w.CanonicalUnit, &w.IS1200Part, &w.RuleCode); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Store) ListCityRates(ctx context.Context, city string) ([]store.RateBenchmark, error) {
	return s.ListAllRates(ctx, city)
}

func (s *Store) ListAllRates(ctx context.Context, city string) ([]store.RateBenchmark, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id::text, l.city, COALESCE(r.wbs_code,''), r.item_name, r.specification, r.unit, r.rate_inr::text, r.source_detail, r.effective_date::text
		FROM rate_references r
		JOIN locations l ON l.id = r.location_id
		WHERE ($1 = '' OR lower(l.city) = lower($1)) AND r.is_active = TRUE
		ORDER BY l.city, r.wbs_code
	`, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.RateBenchmark
	for rows.Next() {
		var rb store.RateBenchmark
		var rateStr string
		if err := rows.Scan(&rb.ID, &rb.City, &rb.WBSCode, &rb.ItemName, &rb.Specification, &rb.Unit, &rateStr, &rb.SourceDetail, &rb.EffectiveDate); err != nil {
			return nil, err
		}
		rb.RateINR, err = decimal.NewFromString(rateStr)
		if err != nil {
			return nil, err
		}
		out = append(out, rb)
	}
	return out, rows.Err()
}

func (s *Store) GetBillingSettings(ctx context.Context) (billing.Settings, error) {
	var cfg billing.Settings
	var gstRateStr string
	var slabsRaw []byte
	var gstin *string
	err := s.pool.QueryRow(ctx, `
		SELECT gst_enabled, company_legal_name, company_gstin, company_state_code, default_sac_code, gst_rate_pct::text, pricing_slabs_json
		FROM billing_settings
		WHERE is_active = TRUE
		LIMIT 1
	`).Scan(&cfg.GSTEnabled, &cfg.CompanyLegalName, &gstin, &cfg.CompanyStateCode, &cfg.DefaultSACCode, &gstRateStr, &slabsRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return billing.Settings{}, store.ErrNotFound
		}
		return billing.Settings{}, err
	}
	if gstin != nil {
		cfg.CompanyGSTIN = *gstin
	}
	cfg.GSTRatePct, err = decimal.NewFromString(gstRateStr)
	if err != nil {
		return billing.Settings{}, err
	}
	defaults := billing.DefaultSettings()
	cfg.TierFees = defaults.TierFees
	cfg.Above5000PerSqFt = defaults.Above5000PerSqFt
	_ = slabsRaw
	return cfg, nil
}

func (s *Store) UpdateBillingSettings(ctx context.Context, cfg billing.Settings) error {
	slabsBytes, err := json.Marshal(cfg.TierFees)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE billing_settings
		SET gst_enabled = $1,
		    company_legal_name = $2,
		    company_gstin = NULLIF($3, ''),
		    company_state_code = $4,
		    default_sac_code = $5,
		    gst_rate_pct = $6,
		    pricing_slabs_json = $7::jsonb,
		    updated_at = now()
		WHERE is_active = TRUE
	`, cfg.GSTEnabled, cfg.CompanyLegalName, cfg.CompanyGSTIN, cfg.CompanyStateCode, cfg.DefaultSACCode, cfg.GSTRatePct.String(), string(slabsBytes))
	return err
}

func (s *Store) ListProjects(ctx context.Context) ([]store.ProjectRecord, error) {
	return s.queryProjects(ctx, "")
}

func (s *Store) queryProjects(ctx context.Context, whereClause string, args ...any) ([]store.ProjectRecord, error) {
	q := `
		SELECT id::text, COALESCE(owner_user_id::text,''), project_code, city_name, state_name, COALESCE(state_code,'09'), pin_code,
		       title, service::text, COALESCE(assigned_tier::text,''), mode::text, status::text, building_type, floors_label,
		       built_up_area_sqft::text, built_up_area_sqm::text, latest_quote_json, precheck_result_json, latest_gate_json,
		       contractor_items_json, free_rerun_used, delivered_at, created_at, updated_at
		FROM projects ` + whereClause + ` ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.ProjectRecord
	for rows.Next() {
		var p store.ProjectRecord
		var statusStr, sqftStr, sqmStr string
		var quoteRaw, preRaw, gateRaw, ciRaw []byte
		if err := rows.Scan(
			&p.ID, &p.OwnerUserID, &p.ProjectCode, &p.CityName, &p.StateName, &p.StateCode, &p.PinCode,
			&p.Title, &p.Service, &p.AssignedTier, &p.ReviewMode, &statusStr, &p.BuildingType, &p.FloorsLabel,
			&sqftStr, &sqmStr, &quoteRaw, &preRaw, &gateRaw, &ciRaw, &p.FreeRerunUsed, &p.DeliveredAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.Status = project.Status(statusStr)
		p.BuiltUpAreaSqFt = decimalx.D(sqftStr)
		p.BuiltUpAreaSqM = decimalx.D(sqmStr)
		if len(quoteRaw) > 0 {
			var qb billing.QuoteBreakdown
			if json.Unmarshal(quoteRaw, &qb) == nil {
				p.LatestQuote = &qb
			}
		}
		if len(preRaw) > 0 {
			var pr document.PrecheckResult
			if json.Unmarshal(preRaw, &pr) == nil {
				p.PrecheckResult = &pr
			}
		}
		if len(gateRaw) > 0 {
			if err := json.Unmarshal(gateRaw, &p.LatestGate); err != nil {
				p.LatestGate = nil
			}
		}
		if len(ciRaw) > 0 {
			_ = json.Unmarshal(ciRaw, &p.ContractorItems)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProject(ctx context.Context, id string) (store.ProjectRecord, error) {
	list, err := s.queryProjects(ctx, `WHERE id = $1::uuid`, id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	if len(list) == 0 {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	return list[0], nil
}

func (s *Store) UpdateProjectStatus(ctx context.Context, id string, to project.Status) (store.ProjectRecord, error) {
	cur, err := s.GetProject(ctx, id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	next, err := project.Transition(cur.Status, to)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	_, err = s.pool.Exec(ctx, `UPDATE projects SET status = $1::project_status, updated_at = now() WHERE id = $2::uuid`, string(next), id)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	cur.Status = next
	return cur, nil
}

func (s *Store) ListProjectDocuments(ctx context.Context, projectID string) ([]store.DocumentRevisionRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id::text, r.document_id::text, d.project_id::text, r.revision_no, d.doc_category, r.original_filename, r.mime_type, r.file_size_bytes, r.sha256_checksum, r.s3_object_key, r.calibration_px_per_m::text, COALESCE(r.scale_confirmed_by::text,''), r.created_at
		FROM document_revisions r
		JOIN documents d ON d.id = r.document_id
		WHERE d.project_id = $1::uuid
		ORDER BY r.created_at ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []store.DocumentRevisionRecord
	for rows.Next() {
		var rec store.DocumentRevisionRecord
		var catStr string
		var pxStr *string
		if err := rows.Scan(&rec.ID, &rec.DocumentID, &rec.ProjectID, &rec.RevisionNo, &catStr, &rec.OriginalFilename, &rec.MimeType, &rec.FileSizeBytes, &rec.SHA256Checksum, &rec.S3ObjectKey, &pxStr, &rec.ScaleConfirmedBy, &rec.CreatedAt); err != nil {
			return nil, err
		}
		rec.Category = document.Category(catStr)
		rec.IsReadable = true
		if pxStr != nil {
			v := decimalx.D(*pxStr)
			rec.CalibrationPxPerM = &v
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (s *Store) GetRevision(ctx context.Context, revID string) (store.DocumentRevisionRecord, error) {
	var rec store.DocumentRevisionRecord
	var catStr string
	var pxStr *string
	err := s.pool.QueryRow(ctx, `
		SELECT r.id::text, r.document_id::text, d.project_id::text, r.revision_no, d.doc_category, r.original_filename, r.mime_type, r.file_size_bytes, r.sha256_checksum, r.s3_object_key, r.calibration_px_per_m::text, COALESCE(r.scale_confirmed_by::text,''), r.created_at
		FROM document_revisions r
		JOIN documents d ON d.id = r.document_id
		WHERE r.id = $1::uuid
	`, revID).Scan(&rec.ID, &rec.DocumentID, &rec.ProjectID, &rec.RevisionNo, &catStr, &rec.OriginalFilename, &rec.MimeType, &rec.FileSizeBytes, &rec.SHA256Checksum, &rec.S3ObjectKey, &pxStr, &rec.ScaleConfirmedBy, &rec.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.DocumentRevisionRecord{}, store.ErrNotFound
		}
		return store.DocumentRevisionRecord{}, err
	}
	rec.Category = document.Category(catStr)
	rec.IsReadable = true
	if pxStr != nil {
		v := decimalx.D(*pxStr)
		rec.CalibrationPxPerM = &v
	}
	return rec, nil
}

func (s *Store) UpdateRevisionCalibration(ctx context.Context, revID string, pxPerMeter decimal.Decimal, actor string) (store.DocumentRevisionRecord, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE document_revisions
		SET calibration_px_per_m = $1, scale_confirmed_by = $2::actor_kind
		WHERE id = $3::uuid
	`, pxPerMeter.StringFixed(4), actor, revID)
	if err != nil {
		return store.DocumentRevisionRecord{}, err
	}
	return s.GetRevision(ctx, revID)
}

func (s *Store) EnqueueJob(ctx context.Context, job jobs.BackgroundJob) (jobs.BackgroundJob, error) {
	var out jobs.BackgroundJob
	var statusStr string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO background_jobs (job_type, project_id, document_revision_id, payload)
		VALUES ($1, NULLIF($2,'')::uuid, NULLIF($3,'')::uuid, $4::jsonb)
		RETURNING id::text, job_type, COALESCE(project_id::text,''), COALESCE(document_revision_id::text,''), payload, status::text, attempts, max_attempts, run_after, created_at, updated_at
	`, string(job.JobType), job.ProjectID, job.DocumentRevisionID, job.Payload).Scan(
		&out.ID, &out.JobType, &out.ProjectID, &out.DocumentRevisionID, &out.Payload, &statusStr, &out.Attempts, &out.MaxAttempts, &out.RunAfter, &out.CreatedAt, &out.UpdatedAt,
	)
	out.Status = jobs.Status(statusStr)
	return out, err
}

func (s *Store) ClaimNextJob(ctx context.Context, workerID string, leaseSeconds int) (*jobs.BackgroundJob, error) {
	var out jobs.BackgroundJob
	var statusStr string
	err := s.pool.QueryRow(ctx, jobs.ClaimNextJobSQL, workerID, leaseSeconds).Scan(
		&out.ID, &out.JobType, &out.ProjectID, &out.DocumentRevisionID, &out.Payload, &statusStr, &out.Attempts, &out.MaxAttempts, &out.RunAfter, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	out.Status = jobs.Status(statusStr)
	return &out, nil
}

func (s *Store) CompleteJob(ctx context.Context, jobID string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE background_jobs SET status = 'SUCCEEDED', locked_until = NULL, updated_at = now() WHERE id = $1::uuid
	`, jobID)
	return err
}

func (s *Store) FailJob(ctx context.Context, jobID string, errMsg string) (jobs.BackgroundJob, error) {
	var out jobs.BackgroundJob
	var statusStr string
	err := s.pool.QueryRow(ctx, `
		UPDATE background_jobs
		SET status = CASE WHEN attempts >= max_attempts THEN 'DEAD_LETTER'::job_status ELSE 'QUEUED'::job_status END,
		    run_after = CASE WHEN attempts >= max_attempts THEN run_after ELSE now() + interval '30 seconds' END,
		    locked_by = NULL,
		    locked_until = NULL,
		    last_error = $2,
		    updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, job_type, COALESCE(project_id::text,''), COALESCE(document_revision_id::text,''), payload, status::text, attempts, max_attempts, run_after, created_at, updated_at
	`, jobID, errMsg).Scan(
		&out.ID, &out.JobType, &out.ProjectID, &out.DocumentRevisionID, &out.Payload, &statusStr, &out.Attempts, &out.MaxAttempts, &out.RunAfter, &out.CreatedAt, &out.UpdatedAt,
	)
	out.Status = jobs.Status(statusStr)
	return out, err
}

func (s *Store) ListJobs(ctx context.Context, projectID string) ([]jobs.BackgroundJob, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, job_type, COALESCE(project_id::text,''), COALESCE(document_revision_id::text,''), payload, status::text, attempts, max_attempts, run_after, COALESCE(last_error,''), created_at, updated_at
		FROM background_jobs
		WHERE ($1 = '' OR project_id = NULLIF($1,'')::uuid)
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []jobs.BackgroundJob
	for rows.Next() {
		var j jobs.BackgroundJob
		var st string
		if err := rows.Scan(&j.ID, &j.JobType, &j.ProjectID, &j.DocumentRevisionID, &j.Payload, &st, &j.Attempts, &j.MaxAttempts, &j.RunAfter, &j.LastError, &j.CreatedAt, &j.UpdatedAt); err != nil {
			return nil, err
		}
		j.Status = jobs.Status(st)
		out = append(out, j)
	}
	return out, rows.Err()
}

func (s *Store) RetryJob(ctx context.Context, jobID string) (jobs.BackgroundJob, error) {
	var out jobs.BackgroundJob
	var statusStr string
	err := s.pool.QueryRow(ctx, `
		UPDATE background_jobs
		SET status = 'QUEUED', attempts = 0, run_after = now(), last_error = NULL, updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, job_type, COALESCE(project_id::text,''), COALESCE(document_revision_id::text,''), payload, status::text, attempts, max_attempts, run_after, created_at, updated_at
	`, jobID).Scan(
		&out.ID, &out.JobType, &out.ProjectID, &out.DocumentRevisionID, &out.Payload, &statusStr, &out.Attempts, &out.MaxAttempts, &out.RunAfter, &out.CreatedAt, &out.UpdatedAt,
	)
	out.Status = jobs.Status(statusStr)
	return out, err
}

func (s *Store) ListMarketQuotes(ctx context.Context, city string) ([]store.MarketQuote, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (city, material_code)
			id::text, city, material_code, material_name, specification, unit,
			low_inr, median_inr, high_inr, prev_7d_inr, delta_7d_pct,
			volatility_tier, sample_count, source_summary, captured_at
		FROM material_price_history
		WHERE ($1 = '' OR LOWER(city) = LOWER($1))
		ORDER BY city, material_code, captured_at DESC
	`, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.MarketQuote
	for rows.Next() {
		var q store.MarketQuote
		if err := rows.Scan(
			&q.ID, &q.City, &q.MaterialCode, &q.MaterialName, &q.Specification, &q.Unit,
			&q.LowINR, &q.MedianINR, &q.HighINR, &q.Prev7dINR, &q.Delta7dPct,
			&q.VolatilityTier, &q.SampleCount, &q.SourceSummary, &q.CapturedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *Store) UpsertMarketQuote(ctx context.Context, q store.MarketQuote) (store.MarketQuote, error) {
	sparkJSON, _ := json.Marshal(q.Sparkline)
	err := s.pool.QueryRow(ctx, `
		INSERT INTO material_price_history
			(city, material_code, material_name, specification, unit, low_inr, median_inr, high_inr, prev_7d_inr, delta_7d_pct, volatility_tier, sample_count, source_summary, sparkline_json)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id::text, captured_at
	`, q.City, q.MaterialCode, q.MaterialName, q.Specification, q.Unit,
		q.LowINR, q.MedianINR, q.HighINR, q.Prev7dINR, q.Delta7dPct,
		q.VolatilityTier, q.SampleCount, q.SourceSummary, sparkJSON,
	).Scan(&q.ID, &q.CapturedAt)
	return q, err
}

func (s *Store) CreateSupportTicket(ctx context.Context, t store.SupportTicket) (store.SupportTicket, error) {
	err := s.pool.QueryRow(ctx, `
		INSERT INTO support_tickets (project_id, category, subject, message, status)
		VALUES ($1::uuid, $2, $3, $4, 'OPEN')
		RETURNING id::text, status, created_at
	`, t.ProjectID, t.Category, t.Subject, t.Message).Scan(&t.ID, &t.Status, &t.CreatedAt)
	return t, err
}

func (s *Store) ListSupportTickets(ctx context.Context, projectID string) ([]store.SupportTicket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, project_id::text, category, subject, message, status, created_at
		FROM support_tickets
		WHERE project_id = $1::uuid
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SupportTicket
	for rows.Next() {
		var t store.SupportTicket
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Category, &t.Subject, &t.Message, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
