-- 0004_google_auth_and_pg_parity.up.sql
-- Adds Google Sign-In user columns, revocable sessions, and full PostgreSQL parity tables
-- for staging records, generated reports, Razorpay orders, and payment receipts/invoices.

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS google_sub TEXT UNIQUE,
    ADD COLUMN IF NOT EXISTS avatar_url TEXT;

CREATE TABLE IF NOT EXISTS user_sessions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  CHAR(64) NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_user_sessions_user ON user_sessions (user_id, expires_at DESC);

ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS owner_user_id         UUID REFERENCES users(id),
    ADD COLUMN IF NOT EXISTS state_code            CHAR(2) NOT NULL DEFAULT '09',
    ADD COLUMN IF NOT EXISTS latest_quote_json     JSONB,
    ADD COLUMN IF NOT EXISTS precheck_result_json  JSONB,
    ADD COLUMN IF NOT EXISTS latest_gate_json      JSONB,
    ADD COLUMN IF NOT EXISTS contractor_items_json JSONB,
    ADD COLUMN IF NOT EXISTS delivered_at          TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_projects_owner_user ON projects (owner_user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS project_staging_records (
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    record_id       TEXT NOT NULL,
    payload_json    JSONB NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, record_id)
);

CREATE TABLE IF NOT EXISTS project_reports (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    revision_no      INT NOT NULL DEFAULT 1,
    deliverable_type TEXT NOT NULL,
    filename         TEXT NOT NULL,
    s3_object_key    TEXT NOT NULL,
    sha256_checksum  CHAR(64) NOT NULL,
    size_bytes       BIGINT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_project_reports_project ON project_reports (project_id, created_at DESC);

CREATE TABLE IF NOT EXISTS razorpay_orders (
    order_id      TEXT PRIMARY KEY,
    project_id    UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    receipt       TEXT NOT NULL,
    currency      CHAR(3) NOT NULL DEFAULT 'INR',
    amount_paise  BIGINT NOT NULL,
    amount_inr    NUMERIC(14,2) NOT NULL,
    key_id        TEXT NOT NULL,
    mode          TEXT NOT NULL,
    quote_json    JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE SEQUENCE IF NOT EXISTS project_invoice_seq START 1;

CREATE TABLE IF NOT EXISTS project_invoices (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
    project_code        TEXT NOT NULL,
    invoice_number      TEXT NOT NULL UNIQUE,
    document_kind       TEXT NOT NULL CHECK (document_kind IN ('BILL_OF_SUPPLY', 'TAX_INVOICE')),
    company_name        TEXT NOT NULL,
    company_gstin       TEXT,
    company_state_code  CHAR(2) NOT NULL,
    customer_title      TEXT NOT NULL,
    customer_city       TEXT NOT NULL,
    customer_state_code CHAR(2) NOT NULL,
    razorpay_order_id   TEXT NOT NULL,
    razorpay_payment_id TEXT NOT NULL,
    quote_json          JSONB NOT NULL,
    s3_object_key       TEXT NOT NULL,
    sha256_checksum     CHAR(64) NOT NULL,
    issued_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
