# BuildCost Intelligence — Technical Architecture Document

**Version:** 1.1 (Milestone M0 Locked Baseline — Full Automation V1)  
**Architecture Style:** Modular Monolith with Asynchronous Workers & Transactional Database Queue  
**Target Stack:** Next.js 15 (TypeScript) | Go 1.26 API & Calculation Engine | PostgreSQL 16 | S3 / MinIO | Python 3.11+ Document/Geometry/PDF Workers | AI Gateway  
**Related Specs:** [01-prd.md](file:///Users/asmitsingh/Documents/project/docs/01-prd.md) | [02-service-specification.md](file:///Users/asmitsingh/Documents/project/docs/02-service-specification.md) | [03-construction-domain-specification.md](file:///Users/asmitsingh/Documents/project/docs/03-construction-domain-specification.md)

---

## 1. System Context & Architecture Overview

BuildCost Intelligence runs as a **100% automated self-serve platform** in V1 (`review_mode = 'AUTOMATED'`), pairing a frictionless customer portal and lightweight Admin operations console with a deterministic Go engineering core, PostgreSQL 16 transactional queue, S3/MinIO object storage, and Python 3.11+ document/PDF workers.

```mermaid
flowchart TD
    subgraph ClientTier ["Web Surfaces (Next.js 15)"]
        CP["Customer Self-Serve Portal (Upload, Guided Confirm, Razorpay, Reports)"]
        ADM["Admin Ops Console (5-City Rates, GST/Pricing Toggle, Job Health)"]
    end

    subgraph CoreAPI ["Go 1.26 Modular Monolith (cmd/api)"]
        REST["HTTP API / Auth / RBAC / Automated State Machine"]
        PAY["Razorpay Billing & Configurable GST / Bill-of-Supply Engine"]
        CALC["Deterministic Go Calc & Audit Engine (shopspring/decimal)"]
        QAGATE["Automated QA Gate & AI Numeric Verifier"]
        XLSX["Excel Deliverable Generator (excelize)"]
        AIGW["AI Gateway (Structured JSON Extraction & Narrative Drafting)"]
    end

    subgraph DataLayer ["Persistence & Storage"]
        PG["PostgreSQL 16 (Canonical Model + background_jobs Queue)"]
        S3["S3 / MinIO Object Storage (Private Buckets)"]
    end

    subgraph AsyncWorkers ["Python 3.11+ Container Workers"]
        PARSERS["Document & CAD Parsers (PyMuPDF, pdfplumber, ezdxf, Shapely, openpyxl, OCR)"]
        PDFGEN["PDF Renderer (WeasyPrint HTML/CSS Paged Media)"]
    end

    LLM["External LLM Provider API"]

    CP -->|HTTPS + Presigned Upload/Download| REST
    ADM -->|HTTPS + Rate/Billing Config| REST
    CP -->|Direct PutObject / GetObject| S3

    REST --> PAY
    REST --> CALC
    REST --> QAGATE
    REST --> XLSX
    REST --> AIGW
    REST -->|SQL + FOR UPDATE SKIP LOCKED| PG
    CALC --> PG
    QAGATE -->|Freezes ReportSnapshot| PG
    XLSX -->|Reads Immutable ReportSnapshot| PG
    XLSX -->|Uploads .xlsx| S3

    AIGW -->|Structured JSON Calls| LLM
    AIGW -->|Writes Staging/Drafts Only| PG

    PARSERS -->|Polls background_jobs| PG
    PARSERS -->|Reads Raw Docs| S3
    PARSERS -->|Writes extracted_staging_records| PG

    PDFGEN -->|Polls report jobs| PG
    PDFGEN -->|Reads Immutable ReportSnapshot| PG
    PDFGEN -->|Uploads .pdf| S3
```

### Key V1 Architectural Choices
1. **100% Automated Critical Path (`DEC-06`):** No paid human estimator sits in the critical path. Confidence routing (`>= 0.85` auto-promote; `< 0.85` or uncalibrated drawing -> Customer Guided Confirmation) + Go's Automated QA Gate (`AUTOMATED_GATE`) power end-to-end delivery in minutes. Optional `HUMAN_EXPERT` review remains modeled in schema for future monetization.
2. **PostgreSQL Transactional Queue (`background_jobs`):** V1 avoids Redis/RabbitMQ/Kafka by using PostgreSQL `SELECT ... FOR UPDATE SKIP LOCKED` with lease timeouts, retries, and dead-letter visibility.
3. **Deterministic Firewall:** Go owns 100% of math, rounding, IS 1200 rules, audit rules, AI numeric verification, and `.xlsx` formulas. AI writes strictly to staging/draft fields.
4. **Configurable Billing & Tax (`DEC-03` / `DEC-04`):** `billing_settings` drives Razorpay order totals from the 4 area slabs and switches cleanly between `BILL_OF_SUPPLY` (unregistered startup mode, 0% tax) and GST `TAX_INVOICE` (`18%` GST, CGST+SGST/IGST).

---

## 2. Monorepo & Codebase Structure

```text
buildcost/
├── README.md
├── project.md
├── docs/
│   ├── 01-prd.md
│   ├── 02-service-specification.md
│   ├── 03-construction-domain-specification.md
│   └── 04-technical-architecture.md
├── infra/
│   ├── docker-compose.yml               # Postgres 16, MinIO, Go API, Python 3.11+ Worker, Web
│   ├── docker/
│   │   ├── api.Dockerfile               # Go 1.26 multi-stage build
│   │   ├── worker-python.Dockerfile     # Python 3.11+ with WeasyPrint, PyMuPDF, Tesseract/Paddle deps
│   │   └── web.Dockerfile               # Next.js 15 production image
│   └── migrations/                      # SQL migrations + 5-city & WBS seed data
├── packages/
│   └── schemas/                         # Shared JSON Schemas (ReportSnapshot, AI Extraction, API DTOs)
├── services/
│   ├── api/                             # Go 1.26 Modular Monolith
│   │   ├── cmd/api/main.go
│   │   ├── internal/
│   │   │   ├── auth/                    # OTP/JWT auth, RBAC middleware
│   │   │   ├── project/                 # Automated pre-check, state machine, staging confirmation
│   │   │   ├── billing/                 # Slab pricing, Razorpay orders/webhooks, configurable GST/Bill of Supply
│   │   │   ├── document/                # S3 presigned URLs, magic-byte validation, revisions
│   │   │   ├── staging/                 # Confidence auto-promoter + customer confirmation handler
│   │   │   ├── calc/                    # Pure deterministic engine (no DB/IO dependencies)
│   │   │   │   ├── decimalx/            # IS 2 rounding & unit conversions
│   │   │   │   ├── earthwork/           # IS 1200 Part 1
│   │   │   │   ├── concrete/            # IS 1200 Part 2 + IS 456 clause 9.3 guard
│   │   │   │   ├── formwork/            # IS 1200 Part 5
│   │   │   │   ├── rebar/               # IS 1200 Part 8
│   │   │   │   ├── masonry/             # IS 1200 Part 3
│   │   │   │   ├── plaster/             # IS 1200 Part 12
│   │   │   │   ├── flooring/            # IS 1200 Part 11
│   │   │   │   ├── painting/            # IS 1200 Part 13 & 15
│   │   │   │   ├── rates/               # 5-city rate lookup, build-up & staleness
│   │   │   │   └── audit/               # 10 discrepancy rules + 20-item checklist
│   │   │   ├── qa/                      # Automated QA Gate, AI Numeric Verifier, ReportSnapshot freezer
│   │   │   ├── reportxlsx/              # Go excelize generator for 3 .xlsx deliverables
│   │   │   ├── ai/                      # AI Gateway client & strict JSON schema parser
│   │   │   └── jobs/                    # background_jobs dispatcher & Go pipeline orchestrator
│   └── worker-python/                   # Python 3.11+ Async Worker Service
│       ├── pyproject.toml               # uv / Poetry lockfile (Python >= 3.11)
│       └── src/worker/
│           ├── queue.py                 # psycopg3 SKIP LOCKED consumer & heartbeat
│           ├── precheck.py              # Instant file readability & vector/scan check
│           ├── parsers/                 # pdf_parser.py, cad_dxf_parser.py, xlsx_parser.py, ocr.py
│           ├── ai_assist/               # Document classifier & structured table extraction helpers
│           └── pdfgen/                  # WeasyPrint templates for Final_Assessment & Assumptions PDFs
└── apps/
    └── web/                             # Next.js 15 App Router (Customer Portal + Admin Console)
```

---

## 3. Complete PostgreSQL 16 Database Schema

### 3.1 Core Entity Relationship Overview

```mermaid
erDiagram
    PROJECTS ||--o{ DOCUMENTS : "contains"
    DOCUMENTS ||--o{ DOCUMENT_REVISIONS : "versions"
    DOCUMENT_REVISIONS ||--o{ EXTRACTION_JOBS : "triggers"
    EXTRACTION_JOBS ||--o{ EXTRACTED_STAGING_RECORDS : "produces"
    PROJECTS ||--o{ BUILDINGS : "models"
    BUILDINGS ||--o{ FLOORS : "contains"
    FLOORS ||--o{ BUILDING_ELEMENTS : "hosts"
    PROJECTS ||--o{ MEASUREMENT_SHEETS : "tracks"
    MEASUREMENT_SHEETS ||--o{ MEASUREMENT_LINES : "contains"
    BUILDING_ELEMENTS ||--o{ MEASUREMENT_LINES : "measured_by"
    PROJECTS ||--o{ BOQ_VERSIONS : "versions"
    BOQ_VERSIONS ||--o{ BOQ_ITEMS : "lines"
    BOQ_ITEMS ||--o{ RATE_ANALYSES : "priced_by"
    RATE_ANALYSES ||--o{ RATE_ANALYSIS_COMPONENTS : "decomposed_into"
    RATE_REFERENCES ||--o{ RATE_ANALYSIS_COMPONENTS : "benchmarks"
    BOQ_VERSIONS ||--o{ CALCULATIONS : "audits"
    BOQ_VERSIONS ||--o{ VALIDATION_FINDINGS : "flags"
    BOQ_VERSIONS ||--o{ REVIEW_APPROVALS : "gated_by"
    REVIEW_APPROVALS ||--|| REPORT_SNAPSHOTS : "freezes"
    REPORT_SNAPSHOTS ||--o{ REPORTS : "renders"
```

### 3.2 Authoritative SQL DDL (PostgreSQL 16)

All tables below are declared in strict topological foreign-key dependency order supporting 100% automated execution (`SYSTEM` / `AUTOMATED_GATE`), customer guided confirmation, configurable GST billing, 5 launch cities, and optional future `EXPERT_QS` add-on without schema migration.

```sql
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
    state_code      CHAR(2), -- Indian GST 2-digit state code e.g. '09', '10', '07', '06'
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
    governing_sor       TEXT NOT NULL, -- UPPWD_SOR, BIHAR_BCD_SOR, CPWD_DSR, HARYANA_HSR
    seismic_zone        TEXT NOT NULL, -- ZONE_III, ZONE_IV
    cpwd_cost_index     NUMERIC(8,4) NOT NULL DEFAULT 1.0000,
    is_active_launch    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (city, state)
);

-- Single active configuration row controlling Razorpay slab pricing & GST toggle (DEC-01, DEC-03, DEC-04)
CREATE TABLE billing_settings (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    gst_enabled         BOOLEAN NOT NULL DEFAULT FALSE,
    company_legal_name  TEXT NOT NULL,
    company_gstin       TEXT,
    company_state_code  CHAR(2) NOT NULL DEFAULT '09',
    default_sac_code    TEXT NOT NULL DEFAULT '998349',
    gst_rate_pct        NUMERIC(5,2) NOT NULL DEFAULT 18.00,
    pricing_slabs_json  JSONB NOT NULL, -- <=1500, 1501-3000, 3001-5000, >5000 sq ft per service/tier
    updated_by_id       UUID REFERENCES users(id),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==========================================
-- 2. PROJECTS, ORDERS, QUOTATIONS, PAYMENTS & INVOICES
-- ==========================================
CREATE TABLE projects (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_code            TEXT NOT NULL UNIQUE, -- e.g. BC-2026-0001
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
    floors_label            TEXT NOT NULL, -- e.g. G+1, G+2
    built_up_area_sqft      NUMERIC(14,4) NOT NULL CHECK (built_up_area_sqft > 0),
    built_up_area_sqm       NUMERIC(14,4) NOT NULL CHECK (built_up_area_sqm > 0),
    construction_stage      TEXT NOT NULL DEFAULT 'PRE_CONTRACT',
    auto_confidence_score   NUMERIC(5,4),
    assigned_expert_id      UUID REFERENCES users(id), -- nullable; post-V1 EXPERT_VERIFIED add-on only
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
    area_slab_code      TEXT NOT NULL, -- UP_TO_1500 | 1501_TO_3000 | 3001_TO_5000 | ABOVE_5000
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
    invoice_number  TEXT NOT NULL UNIQUE, -- BC/RCPT/FY26-27/0001 or BC/INV/FY26-27/0001
    document_kind   TEXT NOT NULL CHECK (document_kind IN ('BILL_OF_SUPPLY','TAX_INVOICE')),
    order_id        UUID NOT NULL REFERENCES orders(id),
    payment_id      UUID NOT NULL REFERENCES payments(id),
    sac_code        TEXT, -- NULL when BILL_OF_SUPPLY (gst_enabled = false)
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
    processor_type          TEXT NOT NULL, -- PRECHECK | PDF_PARSE | DXF_PARSE | XLSX_PARSE | OCR | AI_ASSIST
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
    confirmation_reason     TEXT, -- LOW_CONFIDENCE | UNIT_AMBIGUOUS | ARITH_MISMATCH | SCALE_MISSING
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
    prepared_by_id  UUID REFERENCES users(id), -- NULL when fully automated SYSTEM run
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
    prepared_by_id  UUID REFERENCES users(id), -- NULL when fully automated SYSTEM run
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
    stated_amount_inr       NUMERIC(14,2), -- contractor printed amount before deterministic Go check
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
    job_type             TEXT NOT NULL, -- PRECHECK | PARSE_DOC | CALC_AND_AUDIT | GENERATE_REPORTS | AI_EXTRACT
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

-- Protect immutable report_snapshots and audit_logs at DB level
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
```

---

## 4. Deterministic Go Calculation Engine & Automated QA Gate

### 4.1 Pure Calculation Engine (`services/api/internal/calc/`)
- Compiled as a zero-DB, zero-network pure domain package using `github.com/shopspring/decimal` (`float64` rejected via CI `forbidigo`).
- Executes `IS 1200` Parts `1, 2, 3, 5, 8, 11, 12, 13, 15`, `IS 456:2000` Clause 9.3 mix validation, rate build-ups, and the 10 audit rules under `RuleVersion = "IS1200_V1"`, writing deterministic `SHA256Trace` records to `calculations`.

### 4.2 Automated QA Gate & AI Numeric Verifier (`services/api/internal/qa/`)
Because V1 operates with **no human reviewers in the loop**, `internal/qa` replaces manual sign-off with programmatic invariants before freezing `report_snapshots`:
1. **Staging Exhaustion Assert:** Every `extracted_staging_records` row for active revisions is in `AUTO_HIGH_CONFIDENCE`, `CUSTOMER_CONFIRMED`, `ADMIN_EDITED`, or `REJECTED`.
2. **Exact Reconciliation Assert:** `Abstract_Total == SUM(boq_items.computed_amount_inr)` to `₹0.00`, and every assessed quantity matches `SUM(measurement_lines.computed_qty)` within `0.01`.
3. **Domain Code Safety Assert:** Zero negative quantities, zero division-by-zero rates, and every `M25+` line validated against Design Mix rules.
4. **AI Numeric Verifier (`VerifyNarrativeNumbers`):** Regex + currency parser extracts every numerical token (`₹`, `%`, `m³`, `m²`, `kg`, quantities) inside `ai_draft_text` and confirms every number appears in the canonical structured finding/BOQ payload. Any unverified/hallucinated number fails `numeric_check_passed = false` and deterministically substitutes a verified template explanation.
5. **Snapshot Seal:** Inserts `review_approvals` (`kind = 'AUTOMATED_GATE'`, `status = 'APPROVED'`) and immutable `report_snapshots`.

---

## 5. Automated Document Ingestion & Guided Confirmation Pipeline

```mermaid
sequenceDiagram
    participant U as Homeowner Portal
    participant API as Go API
    participant PG as PostgreSQL (background_jobs)
    participant PY as Python 3.11+ Worker
    participant S3 as S3 / MinIO

    U->>API: Razorpay Webhook Verified (PAID)
    API->>PG: INSERT extraction_jobs + background_jobs (Tx)
    PY->>PG: Claim Job (FOR UPDATE SKIP LOCKED)
    PY->>S3: Download DocumentRevision (Verify SHA-256)
    PY->>PY: Parse PDF/DXF/XLSX/OCR -> JSON + BBoxes + Confidence
    PY->>PG: INSERT extracted_staging_records
    API->>API: Confidence Router (>=0.85 Auto-Promote vs <0.85/Missing Scale)
    alt Any Flagged Rows or Uncalibrated Scale
        API->>U: Status = NEEDS_USER_CONFIRMATION
        U->>API: Submit 2-Point Scale + Confirm Flagged Cells
    end
    API->>API: Run Go IS 1200 Calc + Audit + AI Draft + QA Gate
    API->>PG: Freeze ReportSnapshot (AUTOMATED_GATE)
    API->>S3: Go excelize uploads 3 .xlsx files
    PY->>S3: WeasyPrint uploads 2 .pdf files
    API->>U: Status = DELIVERED (Signed Links + Email)
```

### 5.1 Python 3.11+ Parsers
- **PDF (`PyMuPDF / fitz` + `pdfplumber`):** Separates vector PDFs from scans, extracts table grids with `(x0, y0, x1, y1)` bounding boxes, and renders PNG thumbnails for the customer 2-point scale calibration screen.
- **CAD (`ezdxf` + `Shapely`):** Parses room/footing polylines, block counts, and dimensions into staging; flags drawing unit ambiguity (`mm`/`ft`) for 1-click user confirmation if header units are unset.
- **Spreadsheets (`openpyxl`):** Reads formulas vs cached values, catches contractor arithmetic errors immediately, and auto-promotes high-confidence clean BOQs (`>= 0.85`).
- **OCR (`PaddleOCR` / `Tesseract`) & DOCX (`python-docx`):** Extracts image quotes/plans and spec notes; low-confidence fields automatically route to the customer confirmation grid.

---

## 6. AI Services Integration & Deterministic Firewall

| AI Task ID | Input | Structured JSON Output Contract | Target & Firewall Guard |
| :--- | :--- | :--- | :--- |
| `doc_classify` | First 2 pages text/thumbnail | `{ category, detected_scale, has_structural_schedule, confidence }` | Pre-check tier suggestion |
| `boq_extract_assist` | Unstructured PDF/OCR quote | `[{ item_no, raw_desc, qty, unit, rate, amount, page, bbox, confidence }]` | `extracted_staging_records` (`<0.85` -> User Confirm) |
| `boq_normalize_map` | Quote description + `wbs_catalog` | `{ suggested_wbs_code, suggested_unit, flags[], confidence }` | Staging WBS mapping suggestion |
| `drawing_assist` | Drawing crop + legend | `[{ element_tag, label, dimensions_text, bbox, confidence }]` | `extracted_staging_records` |
| `finding_narrative` | Frozen numeric finding JSON | `{ homeowner_explanation, contractor_question }` | `ai_draft_text` -> **Verified by Go AI Numeric Verifier** |

---

## 7. Go REST API Specification (`/api/v1`)

All endpoints enforce HTTPS, JWT/session auth, RBAC, `X-Idempotency-Key` on payment/confirmation commands, and RFC 7807 Problem Details errors.

| Group | Method & Path | Roles | Core Responsibility |
| :--- | :--- | :--- | :--- |
| **Auth** | `POST /api/v1/auth/otp/send`, `/otp/verify`, `GET /me` | All | OTP/password auth & profile claims |
| **Self-Serve Intake** | `POST /api/v1/projects`, `GET /projects`, `GET /projects/:id` | Customer, Admin | Create draft project & track automated pipeline status |
| | `POST /api/v1/projects/:id/documents/presign`, `POST /documents/commit` | Customer, Admin | S3 PutObject URL & SHA-256 commit |
| | `POST /api/v1/projects/:id/precheck` | Customer, Admin | Run instant pre-check -> assign Audit Tier & compute area-slab fee (`QUOTED`) |
| **Razorpay & Tax** | `POST /api/v1/orders/:id/razorpay`, `POST /webhooks/razorpay` | Customer / System | Create Razorpay order & verify payment signature -> trigger extraction |
| | `GET /api/v1/orders/:id/invoice/download` | Customer, Admin | Download `BILL_OF_SUPPLY` or GST `TAX_INVOICE` PDF |
| **Customer Confirm** | `GET /api/v1/projects/:id/confirmation-tasks` | Customer, Admin | Fetch flagged staging cells (`<0.85`), ambiguous units, & scale calibration image |
| | `PATCH /api/v1/revisions/:id/calibrate`, `POST /projects/:id/confirm` | Customer, Admin | Save 2-point scale + confirm staging rows -> immediately trigger Go Calc + QA Gate |
| | `POST /api/v1/projects/:id/free-rerun` | Customer | Single free scale/input re-confirmation within 48h (`R2`) |
| **Deliverables** | `GET /api/v1/projects/:id/summary`, `GET /reports/:rid/download` | Customer (Delivered) | Interactive findings view + 15-min signed download URLs for 5 deliverables |
| | `POST /api/v1/projects/:id/tickets` | Customer, Admin | Report clarification / parser error support ticket |
| **Admin Ops Console** | `GET/POST/PATCH /api/v1/admin/rates`, `POST /admin/rates/import` | Admin | Manage 5-city Rate Reference DB (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`) |
| | `GET/PUT /api/v1/admin/billing-settings` | Admin | Toggle `gst_enabled`, update GSTIN, adjust 4 area-slab fees |
| | `GET /api/v1/admin/jobs`, `POST /admin/jobs/:id/retry`, `GET /admin/analytics` | Admin | Monitor dead-letter queue, retry failed jobs, view unit economics |

---

## 8. Report Generation, Infrastructure & Local Dev Topology

- **Report Pipeline:** On `AUTOMATED_GATE` pass -> `report_snapshots` freezes -> Go (`excelize`) builds formula-verified `Detailed_BOQ.xlsx`, `Measurement_Sheet.xlsx`, `Rate_Analysis.xlsx` in `< 2 s` -> Python 3.11+ (`WeasyPrint` + Jinja2 CSS Paged Media) builds `Final_Assessment_Report.pdf` & `Assumptions_and_Exclusions.pdf` -> uploads to private S3 -> transitions to `DELIVERED`.
- **Local Dev Topology (`infra/docker-compose.yml`):** `postgres:16-alpine`, `minio/minio`, `golang:1.26` API, `python:3.11-slim` Worker (with WeasyPrint Cairo/Pango, PyMuPDF, ezdxf, Shapely, openpyxl, Tesseract), and `node:22-alpine` Next.js 15 app. *(Note: Local macOS host runs Python 3.8.0, so Python 3.11+ workers run inside Docker Compose.)*

---

## 9. Milestone M1 Kickoff Sequence

1. Initialize monorepo (`services/api`, `services/worker-python`, `apps/web`, `infra/docker-compose.yml`).
2. Apply Section 3 SQL DDL (`0001_initial_schema.up.sql`) + `0002_seed_v1.up.sql` seeding:
   - `billing_settings` (4 area slabs, Razorpay active, `gst_enabled = false`),
   - 5 launch `locations` (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`),
   - `wbs_catalog` (`DIV-01` to `DIV-15`), `materials`, and baseline CPWD DAR / city rate seeds.
3. Implement Go `services/api/internal/calc` (`shopspring/decimal`) + `internal/qa` (Automated QA Gate & AI Numeric Verifier).
4. Pass Go test suite proving **100% parity to `0.01`** against the Golden Numerical Verification Fixture in [03-construction-domain-specification.md](file:///Users/asmitsingh/Documents/project/docs/03-construction-domain-specification.md#section-7).
