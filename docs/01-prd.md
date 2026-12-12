# BuildCost Intelligence — Product Requirements Document (PRD)

**Version:** 1.1 (Milestone M0 Locked Baseline — Full Automation V1)  
**Status:** Approved Baseline for M1 Engineering  
**Source Vision:** [project.md](file:///Users/asmitsingh/Documents/project/project.md)  
**Related Specs:** [02-service-specification.md](file:///Users/asmitsingh/Documents/project/docs/02-service-specification.md) | [03-construction-domain-specification.md](file:///Users/asmitsingh/Documents/project/docs/03-construction-domain-specification.md) | [04-technical-architecture.md](file:///Users/asmitsingh/Documents/project/docs/04-technical-architecture.md)

---

## 1. Product Definition, Core Promise & Launch Markets

### 1.1 Product Identity
**BuildCost Intelligence** is a **100% automated, self-serve Indian construction cost assessment platform** powered by a deterministic `IS 1200` engineering calculation engine, localized market rate database, and guarded AI document extraction/explanation layer. Customers upload contractor quotations, BOQs, and drawings online, confirm flagged ambiguous/low-confidence extractions in a guided UI, pay via **Razorpay**, and download an audit-grade PDF + Excel assessment package within minutes — with an optional **Expert QS Verified** tier preserved in architecture for post-revenue launch.

### 1.2 Core Promise
Before a homeowner commits ₹30–60+ lakh to house construction, BuildCost Intelligence automatically answers six critical financial and technical questions:
1. **What should the project reasonably cost** in their city given built-up area, floors, and standard residential benchmarks?
2. **Are the quoted quantities accurate** under `IS 1200` measurement rules?
3. **Are the quoted unit rates justified** against dated benchmark prices for their specific city?
4. **What mandatory scope items are missing** (waterproofing, anti-termite, lintels, curing, soil disposal, electrical/plumbing clarity)?
5. **Where could they be overcharged or double-billed** (arithmetic errors, un-deducted openings, corner double-counting, overlapping wastage charges)?
6. **What exact pre-contract questions** should they ask their contractor in writing before signing?

### 1.3 Launch Markets & Customer Segments
- **Initial Launch Cities (`DEC-02`):** **Varanasi (UP)**, **Patna (Bihar)**, **Lucknow (UP)**, **Delhi (NCT)**, and **Gurgaon (Haryana)**. Projects outside these 5 cities show a clear pre-checkout notice or fall back to state/CPWD Cost Index baselines if enabled by Admin.
- **Primary Customer Segment:** Individual homeowners constructing `G+0` to `G+2` independent houses (typically ₹30–60 lakh, `1,000–4,500 sq ft`) who need fast, affordable, zero-friction cost verification before paying a contractor.
- **Secondary Segments (Post-V1):** Small real estate developers and architects/consultants (plus optional paid Expert QS Review add-on) deferred until self-serve homeowner automation generates recurring revenue.

---

## 2. V1 Product Scope vs Explicit Non-Goals

### 2.1 In Scope for BuildCost V1 (M1–M4)
- **Automated Self-Serve Commercial Offerings:**
  1. **Service 1 — Automated Contractor Estimate & BOQ Audit** (`Tier 1`, `Tier 2`, or `Tier 3` auto-detected from uploaded documents).
  2. **Service 2 — Automated Drawing-to-BOQ & Construction Cost Estimation** (`2A` Architectural Preliminary or `2B` Complete Drawing Estimate).
- **Automated Production Pipeline:**
  - Instant automated file pre-check (format, readability, scale presence, tier detection, area-slab fee calculation).
  - Razorpay checkout (UPI, Cards, NetBanking) with configurable GST toggle (`BILL_OF_SUPPLY` vs `TAX_INVOICE`).
  - Asynchronous Python 3.11+ PDF/XLSX/DXF/OCR extraction into `extracted_staging_records`.
  - Confidence-gated routing: high-confidence items (`>= 0.85`) auto-promote; flagged low-confidence cells, ambiguous units (`Brass`, `LS`), and uncalibrated drawings trigger **Customer Self-Serve Guided Confirmation** in the portal.
  - Deterministic Go `IS 1200` calculation engine + 5-city Rate Reference DB + 10-rule discrepancy audit + AI explanation drafting + Go AI Numeric Verifier.
  - **Automated Zero-Defect QA Gate (`AUTOMATED_GATE`)** freezing immutable `report_snapshots` and generating the 5-file deliverable bundle (`.pdf` + live-formula `.xlsx`).
- **Admin Operations Console (Founder Only in V1):** Manage 5-city Rate Reference DB, toggle GST/pricing slabs, inspect failed extraction jobs, and monitor analytics.

### 2.2 Explicit Non-Goals (Deliberately Excluded from V1)

| Excluded Capability | Why Excluded in V1 | Revisit Trigger |
| :--- | :--- | :--- |
| **Mandatory paid human QS/Estimator review on every order** | Founder capital efficiency (`DEC-06`): human staff cannot be funded prior to revenue. Replaced by confidence gating, customer guided confirmation, and deterministic QA checks. | Re-enabled anytime as a higher-priced **Expert QS Verified** paid add-on (`review_mode = 'EXPERT_VERIFIED'`). |
| **Unbounded AI calculations or unverified LLM numbers** | LLMs hallucinate arithmetic. Go calculation engine owns 100% of math and validates all numbers inside AI text. | Never changed. |
| **Full BIM authoring / 3D modelling (Revit/IFC)** | Homeowners submit 2D PDFs/DWGs and Excel/image quotes. | Post-V1 B2B architect tier. |
| **Autonomous structural engineering design** | BuildCost checks quantities/rates, not structural load safety. Missing BBS triggers indicative residential steel bands (`kg/m³`). | Permanently out of scope. |
| **Contractor marketplace, material e-commerce, site ERP (`Service 4`), standalone Rate SaaS (`Service 3`)** | Violates independence or adds premature operational scope before pre-contract audit unit economics work. | Post-revenue expansion (Service 4 / Service 3). |
| **Native iOS/Android mobile apps** | Responsive web portal handles mobile photo/PDF uploads and desktop review cleanly. | Post-V1. |

---

## 3. User Personas & RBAC Role Matrix

### 3.1 Active V1 Personas (`DEC-06`)
1. **Homeowner (`CUSTOMER`):** Self-serves the entire workflow: uploads drawings/quotes, confirms flagged low-confidence tables or 2-point drawing scales in a guided UI, pays via Razorpay, downloads instant reports, and uses the built-in clarification guide / support ticket form.
2. **Founder / Platform Admin (`ADMIN`):** Maintains the 5-city Rate Reference DB (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`), toggles `billing_settings` (slab fees, Razorpay keys, `gst_enabled`), monitors failed parsing jobs, and views revenue/conversion analytics.
3. **Dormant Post-V1 Persona (`EXPERT_QS`):** Schema and RBAC hooks remain ready so future freelance/in-house QS reviewers can claim `EXPERT_VERIFIED` add-on orders without migrating the database.

### 3.2 V1 Role-Based Access Control (RBAC) Matrix

| Capability / Resource | `CUSTOMER` | `ADMIN` | `EXPERT_QS` *(Dormant Post-V1)* |
| :--- | :---: | :---: | :---: |
| Create project, upload docs, trigger auto pre-check | Own only | All | Read assigned |
| Confirm/edit own flagged staging rows & 2-point drawing scale | Own only | All | Assigned |
| Complete Razorpay checkout & download invoice/receipt | Own only | All | No |
| Download delivered 5-file report bundle (`DELIVERED`) | Own only | All | Assigned |
| Run manual re-extract / inspect raw system logs | No | Yes | Read assigned |
| Manage 5-city Rate Reference DB, WBS, `billing_settings` & GST toggle | No | Yes | Propose rates |
| Perform optional `HUMAN_EXPERT` approval (when enabled post-V1) | No | Audit only | Yes (`reviewer != preparer`) |
| View immutable `audit_logs` | No | Read | No |

---

## 4. Automated Project Lifecycle State Machine

Every V1 automated order flows smoothly through an explicit, audited state machine persisted on `projects.status`:

```mermaid
stateDiagram-v2
    [*] --> DRAFT: Customer starts intake
    DRAFT --> AUTO_PRECHECK: Customer submits files & metadata
    AUTO_PRECHECK --> FAILED_NEEDS_REUPLOAD: Corrupt / unreadable / non-supported files
    FAILED_NEEDS_REUPLOAD --> AUTO_PRECHECK: Customer uploads valid files

    AUTO_PRECHECK --> QUOTED: Auto-tier & area-slab fee computed
    QUOTED --> PAYMENT_PENDING: Customer initiates Razorpay checkout
    QUOTED --> CANCELLED: Abandoned > 30d or cancelled

    PAYMENT_PENDING --> PAID: Razorpay webhook signature verified
    PAYMENT_PENDING --> QUOTED: Payment failed / cancelled

    PAID --> EXTRACTING: Enqueue Python 3.11+ parse & AI assist jobs
    EXTRACTING --> NEEDS_USER_CONFIRMATION: Confidence < 0.85, ambiguous units, or uncalibrated scale
    EXTRACTING --> CALCULATING_AND_AUDITING: All extractions >= 0.85 confidence
    NEEDS_USER_CONFIRMATION --> CALCULATING_AND_AUDITING: Customer confirms staging & scale

    CALCULATING_AND_AUDITING --> AUTO_QA_GATE: Go IS 1200 calc + Audit + AI Narrative + Numeric Verifier
    AUTO_QA_GATE --> SNAPSHOT_FROZEN: Zero-Defect checks passed (AUTOMATED_GATE)
    AUTO_QA_GATE --> NEEDS_USER_CONFIRMATION: Residual data anomaly requires input

    SNAPSHOT_FROZEN --> DELIVERED: Go excelize + Python WeasyPrint build & upload 5 files
    DELIVERED --> CLOSED: Auto-close after 14d or user marks resolved
    DELIVERED --> EXTRACTING: Paid/errata re-run on new revision
    CLOSED --> [*]
    CANCELLED --> [*]
```

*(Dormant future state `EXPERT_REVIEW_PENDING` sits optionally between `AUTO_QA_GATE` and `SNAPSHOT_FROZEN` when `review_mode = 'EXPERT_VERIFIED'`.)*

---

## 5. Detailed Functional Requirements

### 5.1 Self-Serve Intake, Automated Pre-Check & Instant Pricing (`FR-001` – `FR-010`)
- **FR-001 (Frictionless Onboarding):** Email/OTP or phone/OTP registration (`+91`) with verification prior to Razorpay checkout.
- **FR-002 (Service Selector):** Customer chooses Service 1 (*Audit my contractor's estimate*) or Service 2 (*Prepare my construction estimate*) with clear visual examples of accepted inputs.
- **FR-003 (Structured Project Metadata):** Capture project title, launch city (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon` — with custom PIN fallback warning if outside initial 5 cities), building type, floor count (`G+0` to `G+3`), plot area, **total proposed built-up area** (`sq ft` or `sq m`), and construction stage.
- **FR-004 (Direct Resumable S3/MinIO Upload):** Presigned uploads (`PDF`, `DWG`, `DXF`, `XLSX`, `XLS`, `CSV`, `DOCX`, `JPG`, `PNG`; `<= 100 MB` per file) with magic-byte verification.
- **FR-005 (Automated Pre-Check Engine):** Immediately on submit, Python/Go inspect file readability, PDF vector vs scanned status, page count, spreadsheet integrity, and drawing presence to auto-assign the eligible Audit Depth Tier (`Tier 1`, `Tier 2`, or `Tier 3` / `2A` or `2B`) — zero human triage delay.
- **FR-006 (Corrupt/Illegible Rejection at Pre-Check):** Reject password-protected Excels, 0-byte files, or ultra-low-resolution unreadable images immediately (`FAILED_NEEDS_REUPLOAD`) with clear instructions before charging the customer.
- **FR-007 (Instant Area-Slab Fee Calculation):** Automatically match `built_up_area_sqft` against the 4 locked slabs (`<= 1,500`, `1,501–3,000`, `3,001–5,000`, `> 5,000 sq ft`) and Service/Tier pricing configured in `billing_settings`, displaying transparent pricing prior to payment.
- **FR-008 (Custom `> 5,000 sq ft` Self-Serve / Enterprise Handling):** For `> 5,000 sq ft`, `billing_settings` supports either an automated per-slab base + incremental `₹/sq ft` formula OR a "Request Custom Automated/Enterprise Unlock" link so large projects never get silently underpriced.
- **FR-009 (Multi-Revision Tracking):** Any supplemental upload creates an immutable `document_revisions` record without overwriting prior files.
- **FR-010 (Live Progress Stream):** Portal displays real-time pipeline steps (`Uploading` -> `Parsing Documents` -> `Needs Your Confirmation` -> `Running IS 1200 Engine` -> `Generating PDF & Excel` -> `Ready`).

### 5.2 Razorpay Checkout & Configurable Billing (`FR-011` – `FR-015`)
- **FR-011 (Razorpay Order Creation):** Create an idempotent `orders` row and Razorpay Order ID in `INR` supporting UPI (QR/Intent), Debit/Credit Cards, and NetBanking.
- **FR-012 (Cryptographic Webhook & Idempotency):** Verify `X-Razorpay-Signature` (HMAC-SHA256) on `payment.captured` webhook; enforce idempotency so duplicate webhooks never enqueue duplicate extraction jobs.
- **FR-013 (Configurable GST Toggle — `DEC-03`):** Read `billing_settings.gst_enabled` at invoice time:
  - When `gst_enabled = FALSE` (unregistered startup mode): issue a sequential `BILL_OF_SUPPLY` / Payment Receipt (`BC/RCPT/FY26-27/XXXX`) showing `0.00` tax and clean total paid.
  - When `gst_enabled = TRUE` (GSTIN configured): issue a GST-compliant `TAX_INVOICE` (`BC/INV/FY26-27/XXXX`) with company GSTIN, SAC `998349`, customer state vs company state auto-calculating `9% CGST + 9% SGST` (intra-state) or `18% IGST` (inter-state).
- **FR-014 (Admin Manual UTR / Coupon Override):** Allow Admin to apply promo/pilot discount codes (e.g., `100%` pilot test waive or ₹ off) or log manual UPI UTRs for early testing.
- **FR-015 (Auto-Refund / Credit Note Tracking):** If an automated extraction unrecoverably fails after payment and re-upload fails, Admin can trigger Razorpay refund API and record credit notes.

### 5.3 Automated Extraction & Customer Guided Confirmation (`FR-016` – `FR-022`)
- **FR-016 (Parallel Format-Aware Parsing):** Python 3.11+ worker extracts PDF tables/vectors (`PyMuPDF`, `pdfplumber`), Excel tabs & raw formulas (`openpyxl`), CAD entities (`ezdxf`, `Shapely`), DOCX specs, and scanned tables/plans (`PaddleOCR`/`Tesseract`) into `extracted_staging_records`.
- **FR-017 (AI-Assisted Extraction & WBS Normalization):** For unstructured contractor PDFs/images, AI Gateway returns strict JSON suggestions (`raw_desc`, `qty`, `unit`, `rate`, `suggested_wbs_code`, `confidence`) saved strictly to staging.
- **FR-018 (Confidence Gate Auto-Promotion):** Rows from clean digital spreadsheets/vector PDFs with `confidence >= 0.85`, recognized canonical/SI/standard units, and passing line-item arithmetic (`qty * rate == stated_amount`) auto-promote (`AUTO_HIGH_CONFIDENCE`).
- **FR-019 (Customer Guided Confirmation Screen):** Whenever any critical check triggers `NEEDS_USER_CONFIRMATION`:
  1. **Uncalibrated Plan Scale:** User clicks two ends of any known wall/room dimension on their drawing preview and types the real-world length (e.g., `12 ft` or `3.60 m`) to lock `calibration_px_per_m` — or confirms the room schedule table extracted by OCR.
  2. **Low-Confidence OCR / Handwritten Numbers (`confidence < 0.85`):** Side-by-side crop of the contractor PDF cell next to editable `Qty / Unit / Rate` fields highlighted for 1-click user confirmation.
  3. **Ambiguous Regional Units (e.g., `Brass`):** User clicks radio choice (*Volume `100 cu ft`* vs *Surface `100 sq ft`*) rather than the engine guessing silently.
  4. **Missing Floor-to-Floor Height / Spec:** User confirms or adjusts defaults (e.g., `10 ft / 3.05 m` floor height, `Brick` vs `AAC Block`, `Standard` vs `Premium` finish tier).
- **FR-020 (Safe Default Bypass Warning):** If a customer opts to "Proceed with Standard Residential Defaults" for an optional spec (like floor height), system logs an explicit `assumptions` record shown prominently on Page 1 of the delivered report.
- **FR-021 (Automated Building Element Assembly):** Promoted DXF/drawing/room schedule inputs populate `buildings`, `floors`, `building_elements`, and `measurement_lines` automatically.
- **FR-022 (Contractor Quote Ingestion):** Promoted contractor rows populate `CONTRACTOR_QUOTED` `boq_versions` preserving `stated_amount_inr` verbatim alongside normalized canonical quantities so arithmetic tampering or mistakes are caught cleanly.

### 5.4 Deterministic Go Calc Engine, 5-City Rates & Audit (`FR-023` – `FR-031`)
- **FR-023 (IS 1200 Deterministic Measurement Run):** Go executes Parts `1, 2, 3, 5, 8, 11, 12, 13, 15` formulas (`shopspring/decimal`) with junction deduction hierarchy and 3-tier plaster opening deductions, recording every trace in `calculations`.
- **FR-024 (IS 456:2000 Mix Guard):** Automatically flags any contractor line specifying `M25+` concrete as a nominal `1:1:2` mix (`MAT-SPEC-MISMATCH`) and prices `M25` using Design Mix `330 kg/m³` DAR baseline.
- **FR-025 (5-City Rate Reference Matching):** Match each assessed WBS item against active dated `rate_references` for the project's city (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`), checking staleness (`60/90/180d`) and computing rate build-ups with configurable OH&P (`15%` default).
- **FR-026 (Regional Material Norm Selection):** Auto-apply city defaults unless overridden by customer spec (e.g., traditional red clay brick + Morang/Sone sand in Varanasi/Lucknow/Patna vs AAC blocks/RMC/M-sand options in Delhi/Gurgaon; Patna Seismic Zone IV indicative steel intensity band).
- **FR-027 (Material Requirement Roll-Up):** Compute aggregate cement bags, TMT steel (`kg`/`MT`), bricks/blocks, sand, and aggregates deterministically.
- **FR-028 (Deterministic Audit Rules Execution):** Execute all 10 audit rules (`RULE-ARITH-001` through `RULE-SCOPE-001`) + 20-item Residential Scope Completeness Checklist, producing structured `validation_findings`.
- **FR-029 (AI Explanation & Contractor Question Drafting):** AI Gateway converts frozen `validation_findings` into plain-English explanations (in clear, jargon-free homeowner English) and numbered pre-contract questions for the contractor.
- **FR-030 (AI Numeric Consistency Verifier):** Go parses every number, percentage, and currency figure inside AI-drafted text and asserts exact alignment with canonical `validation_findings` / `boq_items` figures; any mismatch automatically regenerates once or falls back to deterministic template prose.
- **FR-031 (Deterministic Fallback Templates):** Guarantee every finding code has a crisp, deterministic fallback template so an AI outage or hallucination guard trip never stalls delivery.

### 5.5 Automated QA Gate, Report Generation & Delivery (`FR-032` – `FR-038`)
- **FR-032 (Automated Zero-Defect QA Gate):** Go runs final programmatic assertions (`SUM` reconciliation to `₹0.00`, zero `#DIV/0` / negative qty errors, all `CRITICAL` findings carrying evidence + questions, valid provenance tags on 100% of lines). Passes -> inserts `review_approvals` (`approval_kind = 'AUTOMATED_GATE'`, `status = 'APPROVED'`).
- **FR-033 (Immutable Snapshot Freezing):** Freezes `ReportSnapshot` JSON with SHA-256 checksum inside `report_snapshots`.
- **FR-034 (Parallel 5-File Artifact Generation):** Go `excelize` creates `Detailed_BOQ.xlsx`, `Measurement_Sheet.xlsx`, `Rate_Analysis.xlsx` (live Excel formulas); Python `WeasyPrint` creates `Final_Assessment_Report.pdf` and `Assumptions_and_Exclusions.pdf`.
- **FR-035 (Instant Download & Email Notification):** Portal unlocks time-limited signed download links (`15 min` expiry per click) and emails a clean summary + portal link.
- **FR-036 (Self-Serve Interactive Report Explorer):** In addition to downloading files, customer portal displays an interactive summary view of findings, contractor clarification checklist (copy/print-ready), and provenance badges (`AUTO_PARSED`, `CUSTOMER_CONFIRMED`, `DETERMINISTIC_IS1200`, `INDICATIVE_ALLOWANCE`).
- **FR-037 (Free Automated Re-Run on Confirmed Data Fix):** If a customer discovers they entered a wrong 2-point calibration scale or room height in the confirmation step, allow `1` free self-serve re-calibration & re-generation within `48 hours` (creating revision `R2` while preserving `R1`).
- **FR-038 (Admin Operations & 5-City Rate Console):** Admin portal enables CSV/UI bulk import & updating of city rates (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`), toggling `gst_enabled`, adjusting area-slab fees, viewing failed `background_jobs`, and monitoring unit economics (AI token cost + compute cost per paid order).

---

## 6. Non-Functional Requirements (NFRs)

| ID | Category | Requirement | Verification Target |
| :--- | :--- | :--- | :--- |
| **NFR-001** | **Numerical Precision** | Zero `float32`/`float64` in Go calc/audit/billing code (`shopspring/decimal` only); PostgreSQL `NUMERIC(14,4)` / `NUMERIC(14,2)`. | Static lint (`forbidigo`) + Golden Fixture parity (`₹0.00`). |
| **NFR-002** | **End-to-End Automated Turnaround** | Digital inputs (`XLSX`/`Vector PDF`/`DXF`) complete full pipeline (`EXTRACT` -> `CALC` -> `PDF/XLSX`) in **`<= 3 minutes`**; OCR scanned PDFs in **`<= 8 minutes`** (excluding user confirmation pause). | End-to-end timed integration benchmarks. |
| **NFR-003** | **AI Guardrail & Hallucination Zero** | Unvalidated LLM output never enters `boq_items`, `calculations`, or final PDFs. Numeric Verifier rejects any AI narrative containing unverified numbers. | Automated adversarial numeric mismatch test suite. |
| **NFR-004** | **Auditability & Immutability** | Append-only `audit_logs` and immutable `report_snapshots` protected by DB triggers (`BEFORE UPDATE OR DELETE`). | PostgreSQL trigger unit tests. |
| **NFR-005** | **Indian Locale (`en-IN`)** | Lakhs/Crores formatting (`₹42,00,000`), IST (`Asia/Kolkata`) timestamps, and metric SI primary units (with optional `sq ft` secondary display). | Snapshot & PDF/Excel output assertions. |
| **NFR-006** | **Security & Privacy** | TLS 1.3, private S3 buckets (no public read), magic-byte validation, Razorpay HMAC webhook validation, 8-year tax/snapshot retention. | Security audit & S3 ACL checks. |
| **NFR-007** | **Crash Recovery** | PostgreSQL `background_jobs` (`FOR UPDATE SKIP LOCKED`) recovers cleanly from worker restarts with 3 automatic retries and zero lost paid orders. | Worker restart fault-injection test. |

---

## 7. Automated Pilot Success Criteria (Pre-Scale Gate)

> **V1 Launch Gate:** Complete end-to-end automated execution across **at least 5 real residential quotes/drawings spanning the 5 launch cities (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon`)** via the self-serve portal + Razorpay checkout + Automated QA Gate, delivering 5-file report bundles within `< 5 minutes` active compute time and achieving `₹0.00` numerical reconciliation errors and `>= 85%` extraction accuracy after guided user confirmation.
