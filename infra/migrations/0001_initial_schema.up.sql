CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ==========================================
-- ENUMS
-- ==========================================
CREATE TYPE user_role AS ENUM (
    'CUSTOMER', 'ADMIN', 'EXPERT_QS'
);

CREATE TYPE service_type AS ENUM (
    'SERVICE_1_AUDIT', 'SERVICE_2_ESTIMATE'
);

CREATE TYPE audit_tier AS ENUM (
    'TIER_1_RATE_SCOPE', 'TIER_2_ARCH_QTY', 'TIER_3_FULL_BBS', 'SERVICE_2A_ARCH', 'SERVICE_2B_FULL'
);

CREATE TYPE review_mode AS ENUM (
    'AUTOMATED', 'EXPERT_VERIFIED'
);

CREATE TYPE approval_kind AS ENUM (
    'AUTOMATED_GATE', 'HUMAN_EXPERT'
);

CREATE TYPE actor_kind AS ENUM (
    'SYSTEM', 'CUSTOMER', 'ADMIN', 'EXPERT_QS'
);

CREATE TYPE project_status AS ENUM (
    'DRAFT', 'AUTO_PRECHECK', 'FAILED_NEEDS_REUPLOAD', 'QUOTED', 'PAYMENT_PENDING', 'PAID',
    'EXTRACTING', 'NEEDS_USER_CONFIRMATION', 'CALCULATING_AND_AUDITING', 'AUTO_QA_GATE',
    'EXPERT_REVIEW_PENDING', 'SNAPSHOT_FROZEN', 'DELIVERED', 'CLOSED', 'CANCELLED'
);

CREATE TYPE boq_version_kind AS ENUM (
    'CONTRACTOR_QUOTED', 'ASSESSED_INDEPENDENT'
);

CREATE TYPE measure_mode AS ENUM ('ADD', 'DEDUCT');

CREATE TYPE staging_status AS ENUM (
    'PENDING', 'AUTO_HIGH_CONFIDENCE', 'CUSTOMER_CONFIRMED', 'ADMIN_EDITED', 'REJECTED'
);

CREATE TYPE finding_severity AS ENUM ('CRITICAL', 'HIGH', 'MEDIUM', 'LOW', 'VERIFIED');

CREATE TYPE finding_status AS ENUM ('OPEN', 'CONFIRMED', 'DISMISSED');

CREATE TYPE approval_decision AS ENUM ('PENDING', 'APPROVED', 'CHANGES_REQUESTED');

CREATE TYPE job_status AS ENUM ('QUEUED', 'RUNNING', 'SUCCEEDED', 'FAILED', 'DEAD_LETTER');

-- ==========================================
-- 1. USERS, CUSTOMERS, LOCATIONS & BILLING SETTINGS
-- ==========================================
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           TEXT NOT NULL UNIQUE,
    phone           TEXT,
    full_name       TEXT NOT NULL,
    role            user_role NOT NULL DEFAULT 'CUSTOMER',
    password_hash   TEXT,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE customers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL UNIQUE REFERENCES users(id),
    billing_name    TEXT NOT NULL,
    billing_address TEXT,
    city            TEXT,
    state           TEXT,
    state_code      CHAR(2),
    pin_code        TEXT,
    gstin           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE locations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city                TEXT NOT NULL,
    state               TEXT NOT NULL,
    state_code          CHAR(2) NOT NULL,
    pin_prefix          TEXT,
    governing_sor       TEXT NOT NULL,
    seismic_zone        TEXT NOT NULL,
    cpwd_cost_index     NUMERIC(8,4) NOT NULL DEFAULT 1.0000,
    is_active_launch    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (city, state)
);

CREATE TABLE billing_settings (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    gst_enabled         BOOLEAN NOT NULL DEFAULT FALSE,
    company_legal_name  TEXT NOT NULL,
    company_gstin       TEXT,
    company_state_code  CHAR(2) NOT NULL DEFAULT '09',
    default_sac_code    TEXT NOT NULL DEFAULT '998349',
    gst_rate_pct        NUMERIC(5,2) NOT NULL DEFAULT 18.00,
    pricing_slabs_json  JSONB NOT NULL,
    updated_by_id       UUID REFERENCES users(id),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 2. PROJECTS, ORDERS, QUOTATIONS, PAYMENTS & INVOICES
-- ==========================================
CREATE TABLE projects (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_code            TEXT NOT NULL UNIQUE,
    customer_id             UUID NOT NULL REFERENCES customers(id),
    location_id             UUID REFERENCES locations(id),
    city_name               TEXT NOT NULL,
    state_name              TEXT NOT NULL,
    pin_code                TEXT NOT NULL,
    title                   TEXT NOT NULL,
    service                 service_type NOT NULL,
    assigned_tier           audit_tier,
    mode                    review_mode NOT NULL DEFAULT 'AUTOMATED',
    status                  project_status NOT NULL DEFAULT 'DRAFT',
    building_type           TEXT NOT NULL,
    floors_label            TEXT NOT NULL,
    built_up_area_sqft      NUMERIC(14,4) NOT NULL CHECK (built_up_area_sqft > 0),
    built_up_area_sqm       NUMERIC(14,4) NOT NULL CHECK (built_up_area_sqm > 0),
    construction_stage      TEXT NOT NULL DEFAULT 'PRE_CONTRACT',
    auto_confidence_score   NUMERIC(5,4),
    assigned_expert_id      UUID REFERENCES users(id),
    free_rerun_used         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number    TEXT NOT NULL UNIQUE,
    project_id      UUID NOT NULL REFERENCES projects(id),
    customer_id     UUID NOT NULL REFERENCES customers(id),
    status          TEXT NOT NULL CHECK (status IN ('CREATED','QUOTED','AWAITING_PAYMENT','PAID','CANCELLED','REFUNDED')),
    currency        CHAR(3) NOT NULL DEFAULT 'INR',
    subtotal_inr    NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    gst_inr         NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    total_inr       NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE service_quotations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    order_id            UUID NOT NULL REFERENCES orders(id),
    quote_version       INT NOT NULL DEFAULT 1,
    assigned_tier       audit_tier NOT NULL,
    area_slab_code      TEXT NOT NULL,
    base_fee_inr        NUMERIC(14,2) NOT NULL CHECK (base_fee_inr >= 0),
    gst_applied         BOOLEAN NOT NULL DEFAULT FALSE,
    gst_rate_pct        NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    gst_amount_inr      NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    total_fee_inr       NUMERIC(14,2) NOT NULL,
    scope_notes         TEXT NOT NULL,
    issued_by_actor     actor_kind NOT NULL DEFAULT 'SYSTEM',
    valid_until         TIMESTAMPTZ NOT NULL,
    accepted_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, quote_version)
);

CREATE TABLE payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id            UUID NOT NULL REFERENCES orders(id),
    provider            TEXT NOT NULL DEFAULT 'RAZORPAY' CHECK (provider IN ('RAZORPAY','MANUAL_UTR','PROMO_WAIVE')),
    razorpay_order_id   TEXT,
    razorpay_payment_id TEXT UNIQUE,
    idempotency_key     TEXT NOT NULL UNIQUE,
    amount_inr          NUMERIC(14,2) NOT NULL CHECK (amount_inr >= 0),
    status              TEXT NOT NULL CHECK (status IN ('INITIATED','CAPTURED','FAILED','REFUNDED')),
    raw_webhook_payload JSONB,
    paid_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_number  TEXT NOT NULL UNIQUE,
    document_kind   TEXT NOT NULL CHECK (document_kind IN ('BILL_OF_SUPPLY','TAX_INVOICE')),
    order_id        UUID NOT NULL REFERENCES orders(id),
    payment_id      UUID NOT NULL REFERENCES payments(id),
    sac_code        TEXT,
    taxable_inr     NUMERIC(14,2) NOT NULL,
    cgst_inr        NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    sgst_inr        NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    igst_inr        NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    total_inr       NUMERIC(14,2) NOT NULL,
    pdf_object_key  TEXT,
    issued_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 3. DOCUMENTS, REVISIONS & EXTRACTION STAGING
-- ==========================================
CREATE TABLE documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id),
    doc_category    TEXT NOT NULL CHECK (doc_category IN (
        'CONTRACTOR_QUOTE','CONTRACTOR_BOQ','ARCH_DRAWING','STRUCT_DRAWING','SPECIFICATION','OTHER'
    )),
    logical_name    TEXT NOT NULL,
    uploaded_by_id  UUID NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE document_revisions (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id          UUID NOT NULL REFERENCES documents(id),
    revision_no          INT NOT NULL CHECK (revision_no >= 1),
    original_filename    TEXT NOT NULL,
    mime_type            TEXT NOT NULL,
    file_size_bytes      BIGINT NOT NULL CHECK (file_size_bytes > 0),
    sha256_checksum      CHAR(64) NOT NULL,
    s3_object_key        TEXT NOT NULL UNIQUE,
    scale_ratio          TEXT,
    calibration_px_per_m NUMERIC(14,4),
    scale_confirmed_by   actor_kind,
    is_superseded        BOOLEAN NOT NULL DEFAULT FALSE,
    uploaded_by_id       UUID NOT NULL REFERENCES users(id),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (document_id, revision_no)
);

CREATE TABLE extraction_jobs (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id              UUID NOT NULL REFERENCES projects(id),
    document_revision_id    UUID NOT NULL REFERENCES document_revisions(id),
    processor_type          TEXT NOT NULL,
    status                  job_status NOT NULL DEFAULT 'QUEUED',
    page_count              INT,
    error_message           TEXT,
    started_at              TIMESTAMPTZ,
    completed_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE extracted_staging_records (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    extraction_job_id       UUID NOT NULL REFERENCES extraction_jobs(id),
    document_revision_id    UUID NOT NULL REFERENCES document_revisions(id),
    record_kind             TEXT NOT NULL CHECK (record_kind IN ('BOQ_ROW','DIMENSION','OPENING','ELEMENT','SPEC_NOTE')),
    page_number             INT,
    source_sheet            TEXT,
    bounding_box_json       JSONB,
    raw_payload             JSONB NOT NULL,
    normalized_payload      JSONB,
    confidence_score        NUMERIC(5,4) CHECK (confidence_score >= 0 AND confidence_score <= 1),
    confirmation_reason     TEXT,
    review_status           staging_status NOT NULL DEFAULT 'PENDING',
    review_actor            actor_kind,
    reviewed_by_id          UUID REFERENCES users(id),
    reviewed_at             TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 4. NORMALIZED CONSTRUCTION & WBS DOMAIN MODEL
-- ==========================================
CREATE TABLE buildings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id),
    name        TEXT NOT NULL DEFAULT 'Main Residence',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE floors (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id     UUID NOT NULL REFERENCES buildings(id),
    name            TEXT NOT NULL,
    level_order     INT NOT NULL,
    floor_height_m  NUMERIC(14,4) CHECK (floor_height_m IS NULL OR floor_height_m > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (building_id, level_order)
);

CREATE TABLE building_elements (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    building_id         UUID NOT NULL REFERENCES buildings(id),
    floor_id            UUID NOT NULL REFERENCES floors(id),
    element_tag         TEXT NOT NULL,
    element_type        TEXT NOT NULL CHECK (element_type IN (
        'EXCAVATION_PIT','FOOTING','COLUMN','BEAM','SLAB','STAIRCASE','WALL','OPENING','FLOOR_ROOM','ROOF_TERRACE','OTHER'
    )),
    concrete_grade      TEXT,
    geometry_params     JSONB NOT NULL,
    provenance_badge    TEXT NOT NULL CHECK (provenance_badge IN ('AUTO_PARSED','USER_CONFIRMED','DETERMINISTIC_IS1200','INDICATIVE_ALLOWANCE')),
    source_revision_id  UUID REFERENCES document_revisions(id),
    source_page         INT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE wbs_catalog (
    code                TEXT PRIMARY KEY,
    division_code       TEXT NOT NULL,
    division_name       TEXT NOT NULL,
    standard_title      TEXT NOT NULL,
    canonical_unit      TEXT NOT NULL,
    is1200_part         TEXT,
    rule_code           TEXT,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE materials (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            TEXT NOT NULL UNIQUE,
    name            TEXT NOT NULL,
    category        TEXT NOT NULL,
    canonical_unit  TEXT NOT NULL,
    volatility_tier TEXT NOT NULL CHECK (volatility_tier IN ('HIGH','MEDIUM','LOW')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE rate_references (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id     UUID NOT NULL REFERENCES locations(id),
    material_id     UUID REFERENCES materials(id),
    wbs_code        TEXT REFERENCES wbs_catalog(code),
    resource_type   TEXT NOT NULL CHECK (resource_type IN ('MATERIAL','LABOUR','PLANT','COMPOSITE_ITEM')),
    item_name       TEXT NOT NULL,
    specification   TEXT NOT NULL,
    unit            TEXT NOT NULL,
    rate_inr        NUMERIC(14,2) NOT NULL CHECK (rate_inr >= 0),
    gst_included    BOOLEAN NOT NULL DEFAULT FALSE,
    source_type     TEXT NOT NULL CHECK (source_type IN ('CPWD_DSR','STATE_PWD_SOR','VERIFIED_DEALER_QUOTE','HISTORICAL_PROJECT')),
    source_detail   TEXT NOT NULL,
    effective_date  DATE NOT NULL,
    verified_by_id  UUID REFERENCES users(id),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 5. MEASUREMENT SHEETS, BOQ VERSIONS & RATE ANALYSES
-- ==========================================
CREATE TABLE measurement_sheets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id),
    version_no      INT NOT NULL DEFAULT 1,
    rule_version    TEXT NOT NULL DEFAULT 'IS1200_V1',
    prepared_actor  actor_kind NOT NULL DEFAULT 'SYSTEM',
    prepared_by_id  UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, version_no)
);

CREATE TABLE measurement_lines (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    measurement_sheet_id    UUID NOT NULL REFERENCES measurement_sheets(id),
    building_element_id     UUID REFERENCES building_elements(id),
    wbs_code                TEXT NOT NULL REFERENCES wbs_catalog(code),
    description             TEXT NOT NULL,
    mode                    measure_mode NOT NULL DEFAULT 'ADD',
    is1200_rule_code        TEXT NOT NULL,
    nos                     NUMERIC(14,4) NOT NULL DEFAULT 1.0000 CHECK (nos >= 0),
    length_m                NUMERIC(14,4) NOT NULL DEFAULT 0.0000 CHECK (length_m >= 0),
    breadth_m               NUMERIC(14,4) NOT NULL DEFAULT 0.0000 CHECK (breadth_m >= 0),
    height_depth_m          NUMERIC(14,4) NOT NULL DEFAULT 0.0000 CHECK (height_depth_m >= 0),
    extra_params            JSONB,
    computed_qty            NUMERIC(14,4) NOT NULL,
    canonical_unit          TEXT NOT NULL,
    provenance_badge        TEXT NOT NULL CHECK (provenance_badge IN ('AUTO_PARSED','USER_CONFIRMED','DETERMINISTIC_IS1200','INDICATIVE_ALLOWANCE')),
    source_revision_id      UUID REFERENCES document_revisions(id),
    source_page             INT,
    notes                   TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE boq_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id),
    kind            boq_version_kind NOT NULL,
    version_no      INT NOT NULL DEFAULT 1,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    prepared_actor  actor_kind NOT NULL DEFAULT 'SYSTEM',
    prepared_by_id  UUID REFERENCES users(id),
    total_excl_gst  NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    gst_amount_inr  NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    total_incl_gst  NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, kind, version_no)
);

CREATE TABLE boq_items (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    boq_version_id          UUID NOT NULL REFERENCES boq_versions(id),
    item_code               TEXT NOT NULL,
    wbs_code                TEXT REFERENCES wbs_catalog(code),
    description             TEXT NOT NULL,
    specification           TEXT,
    canonical_unit          TEXT NOT NULL,
    quantity                NUMERIC(14,4) NOT NULL CHECK (quantity >= 0),
    unit_rate_inr           NUMERIC(14,2) NOT NULL CHECK (unit_rate_inr >= 0),
    stated_amount_inr       NUMERIC(14,2),
    computed_amount_inr     NUMERIC(14,2) NOT NULL,
    original_unit           TEXT,
    original_qty            NUMERIC(14,4),
    original_rate_inr       NUMERIC(14,2),
    gst_included_in_rate    BOOLEAN NOT NULL DEFAULT FALSE,
    is_indicative_allowance BOOLEAN NOT NULL DEFAULT FALSE,
    provenance_badge        TEXT NOT NULL CHECK (provenance_badge IN ('AUTO_PARSED','USER_CONFIRMED','DETERMINISTIC_IS1200','INDICATIVE_ALLOWANCE','UNVERIFIED_NO_DRAWINGS')),
    source_revision_id      UUID REFERENCES document_revisions(id),
    source_page             INT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE rate_analyses (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    boq_item_id         UUID NOT NULL UNIQUE REFERENCES boq_items(id),
    direct_cost_inr     NUMERIC(14,2) NOT NULL,
    water_sundries_pct  NUMERIC(5,2) NOT NULL DEFAULT 1.50,
    ohp_pct             NUMERIC(5,2) NOT NULL DEFAULT 15.00,
    analyzed_rate_inr   NUMERIC(14,2) NOT NULL,
    staleness_warning   BOOLEAN NOT NULL DEFAULT FALSE,
    reviewer_note       TEXT,
    prepared_actor      actor_kind NOT NULL DEFAULT 'SYSTEM',
    prepared_by_id      UUID REFERENCES users(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE rate_analysis_components (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rate_analysis_id    UUID NOT NULL REFERENCES rate_analyses(id),
    material_id         UUID REFERENCES materials(id),
    rate_reference_id   UUID REFERENCES rate_references(id),
    resource_type       TEXT NOT NULL CHECK (resource_type IN ('MATERIAL','LABOUR','PLANT','CARRIAGE')),
    resource_name       TEXT NOT NULL,
    coefficient         NUMERIC(14,4) NOT NULL,
    wastage_pct         NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    unit                TEXT NOT NULL,
    unit_rate_inr       NUMERIC(14,2) NOT NULL,
    line_cost_inr       NUMERIC(14,2) NOT NULL
);

-- ==========================================
-- 6. CALCULATIONS, ASSUMPTIONS, FINDINGS, APPROVALS & SNAPSHOTS
-- ==========================================
CREATE TABLE calculations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    boq_version_id      UUID REFERENCES boq_versions(id),
    boq_item_id         UUID REFERENCES boq_items(id),
    measurement_line_id UUID REFERENCES measurement_lines(id),
    rule_version        TEXT NOT NULL DEFAULT 'IS1200_V1',
    formula_id          TEXT NOT NULL,
    input_snapshot      JSONB NOT NULL,
    output_value        NUMERIC(14,4) NOT NULL,
    output_unit         TEXT NOT NULL,
    sha256_trace        CHAR(64) NOT NULL,
    executed_actor      actor_kind NOT NULL DEFAULT 'SYSTEM',
    executed_by_id      UUID REFERENCES users(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE assumptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id),
    boq_version_id  UUID REFERENCES boq_versions(id),
    category        TEXT NOT NULL CHECK (category IN ('TECHNICAL','SPECIFICATION','RATE','COMMERCIAL','EXCLUSION')),
    statement       TEXT NOT NULL,
    impact_note     TEXT,
    created_actor   actor_kind NOT NULL DEFAULT 'SYSTEM',
    created_by_id   UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE validation_findings (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id           UUID NOT NULL REFERENCES projects(id),
    boq_version_id       UUID NOT NULL REFERENCES boq_versions(id),
    finding_code         TEXT NOT NULL,
    severity             finding_severity NOT NULL,
    status               finding_status NOT NULL DEFAULT 'CONFIRMED',
    contractor_item_id   UUID REFERENCES boq_items(id),
    assessed_item_id     UUID REFERENCES boq_items(id),
    calculation_id       UUID REFERENCES calculations(id),
    source_revision_id   UUID REFERENCES document_revisions(id),
    financial_impact_inr NUMERIC(14,2) NOT NULL DEFAULT 0.00,
    rule_id              TEXT NOT NULL,
    evidence_json        JSONB NOT NULL,
    ai_draft_text        TEXT,
    numeric_check_passed BOOLEAN NOT NULL DEFAULT TRUE,
    final_text           TEXT NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE clarification_questions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    finding_id          UUID REFERENCES validation_findings(id),
    question_text       TEXT NOT NULL,
    priority_order      INT NOT NULL DEFAULT 1,
    created_actor       actor_kind NOT NULL DEFAULT 'SYSTEM',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE review_approvals (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    boq_version_id      UUID NOT NULL REFERENCES boq_versions(id),
    revision_no         INT NOT NULL DEFAULT 1,
    kind                approval_kind NOT NULL DEFAULT 'AUTOMATED_GATE',
    prepared_by_id      UUID REFERENCES users(id),
    reviewer_id         UUID REFERENCES users(id),
    status              approval_decision NOT NULL DEFAULT 'PENDING',
    qa_checks_passed    JSONB NOT NULL,
    reviewer_comments   TEXT,
    decided_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_approval_actor CHECK (
        (kind = 'AUTOMATED_GATE' AND reviewer_id IS NULL) OR
        (kind = 'HUMAN_EXPERT' AND reviewer_id IS NOT NULL AND (prepared_by_id IS NULL OR reviewer_id <> prepared_by_id))
    )
);

CREATE TABLE report_snapshots (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    boq_version_id      UUID NOT NULL REFERENCES boq_versions(id),
    approval_id         UUID NOT NULL UNIQUE REFERENCES review_approvals(id),
    revision_no         INT NOT NULL,
    mode                review_mode NOT NULL DEFAULT 'AUTOMATED',
    snapshot_payload    JSONB NOT NULL,
    sha256_checksum     CHAR(64) NOT NULL,
    frozen_actor        actor_kind NOT NULL DEFAULT 'SYSTEM',
    frozen_by_id        UUID REFERENCES users(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, revision_no)
);

CREATE TABLE reports (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id),
    snapshot_id         UUID NOT NULL REFERENCES report_snapshots(id),
    deliverable_type    TEXT NOT NULL CHECK (deliverable_type IN (
        'FINAL_ASSESSMENT_PDF','ASSUMPTIONS_PDF','DETAILED_BOQ_XLSX','MEASUREMENT_SHEET_XLSX','RATE_ANALYSIS_XLSX'
    )),
    filename            TEXT NOT NULL,
    s3_object_key       TEXT NOT NULL UNIQUE,
    sha256_checksum     CHAR(64) NOT NULL,
    delivered_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (snapshot_id, deliverable_type)
);

CREATE TABLE support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id),
    report_id       UUID REFERENCES reports(id),
    customer_id     UUID NOT NULL REFERENCES customers(id),
    category        TEXT NOT NULL CHECK (category IN ('SCALE_RERUN','PARSER_ERROR','REPORT_CLARIFICATION','BILLING')),
    message         TEXT NOT NULL,
    resolution_note TEXT,
    status          TEXT NOT NULL CHECK (status IN ('OPEN','IN_PROGRESS','RESOLVED','CLOSED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 7. BACKGROUND QUEUE & APPEND-ONLY AUDIT LOG
-- ==========================================
CREATE TABLE background_jobs (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_type             TEXT NOT NULL,
    project_id           UUID REFERENCES projects(id),
    document_revision_id UUID REFERENCES document_revisions(id),
    payload              JSONB NOT NULL,
    status               job_status NOT NULL DEFAULT 'QUEUED',
    attempts             INT NOT NULL DEFAULT 0,
    max_attempts         INT NOT NULL DEFAULT 3,
    run_after            TIMESTAMPTZ NOT NULL DEFAULT now(),
    locked_by            TEXT,
    locked_until         TIMESTAMPTZ,
    last_error           TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_background_jobs_poll
    ON background_jobs (run_after, created_at)
    WHERE status = 'QUEUED';

CREATE TABLE audit_logs (
    id              BIGSERIAL PRIMARY KEY,
    actor_kind      actor_kind NOT NULL DEFAULT 'SYSTEM',
    actor_user_id   UUID REFERENCES users(id),
    project_id      UUID REFERENCES projects(id),
    entity_type     TEXT NOT NULL,
    entity_id       UUID,
    action          TEXT NOT NULL,
    before_state    JSONB,
    after_state     JSONB,
    ip_address      INET,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION prevent_mutation_trigger() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'Immutable table % cannot be modified or deleted', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_report_snapshots
    BEFORE UPDATE OR DELETE ON report_snapshots
    FOR EACH ROW EXECUTE FUNCTION prevent_mutation_trigger();

CREATE TRIGGER trg_immutable_audit_logs
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION prevent_mutation_trigger();
