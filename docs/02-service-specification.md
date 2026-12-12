# BuildCost Intelligence — Service Specification

**Version:** 1.1 (Milestone M0 Locked Baseline — Full Automation V1)  
**Purpose:** Operational, commercial, and quality contract governing BuildCost Intelligence's automated self-serve assessments, customer confirmation gates, 5-file deliverable schemas, automated QA blockers, SLAs, disclaimers, and area-slab pricing.  
**Related Specs:** [01-prd.md](file:///Users/asmitsingh/Documents/project/docs/01-prd.md) | [03-construction-domain-specification.md](file:///Users/asmitsingh/Documents/project/docs/03-construction-domain-specification.md) | [04-technical-architecture.md](file:///Users/asmitsingh/Documents/project/docs/04-technical-architecture.md)

---

## 1. Service Catalog, Automated Scope & Optional Future Expert Tier

BuildCost Intelligence launches in V1 as a **100% Automated Self-Serve Software Platform** (`review_mode = 'AUTOMATED'`) covering **two core commercial offerings** across 5 Northern India launch markets (**Varanasi, Patna, Lucknow, Delhi, Gurgaon**). Services 3 and 4 remain off the commercial storefront in V1.

*(Architecture preserves `review_mode = 'EXPERT_VERIFIED'` as an optional paid add-on for post-revenue rollout, disabled at V1 launch per `DEC-06`.)*

### 1.1 Service 1: Automated Contractor Estimate & BOQ Audit (*Core Launch Service*)
An automated `IS 1200` and market-rate audit of a contractor's quotation/BOQ generated in minutes after document upload and customer confirmation of any flagged extractions.

The automated pre-check inspects uploaded files and assigns one of **three Audit Depth Tiers** transparently displayed on checkout and on Cover Page of every report:

| Audit Tier | Automated Trigger Criteria | What Automated Engine Verifies | Explicit Scope Limitation |
| :--- | :--- | :--- | :--- |
| **Tier 1: Rate, Arithmetic & Scope Audit** | Contractor quotation / BOQ + city + built-up area (**No drawings uploaded**) | Line-by-line arithmetic (`Qty × Rate`), unit conversion traps (`Brass`/`sq ft`/`cft`), duplicate/overlapping charges, unit rates vs dated city benchmarks (**Varanasi / Patna / Lucknow / Delhi / Gurgaon**), GST ambiguity, and 20-item Residential Scope Completeness Checklist. | **Cannot compute geometric quantities** from drawings; quantities flagged `UNVERIFIED_NO_DRAWINGS` (sanity-checked against `per sq ft` cost bands only). |
| **Tier 2: Architectural Quantity, Rate & Scope Audit** | Contractor quotation + **Architectural Floor Plans** (PDF/DXF/Image) after user scale confirmation (No structural BBS) | Full Tier 1 checks **plus** deterministic `IS 1200` QTO for excavation (nominal), concrete envelope, brickwork/AAC masonry, plastering (3-tier opening deduction), flooring, doors/windows, and painting, reconciled against contractor quantities. | **Reinforcement steel (`kg`/`MT`) & footing/beam sizing** use indicative regional structural allowances (`kg/m³` band, e.g., Seismic Zone IV adjustment for Patna) tagged `INDICATIVE_ALLOWANCE`. |
| **Tier 3: Full Architectural + Structural BBS Audit** | Contractor quotation + Architectural Plans + **Structural Drawings / Footing, Column, Beam, Slab & Rebar Schedules** | Full Tier 2 checks **plus** deterministic footing/column/beam/slab concrete & formwork volumes (`IS 1200 Parts 2 & 5`) and Bar Bending Schedule (`BBS`) steel mass (`IS 1200 Part 8`) reconciled against contractor claims. | Checks *quantities and rates* of designed members; does **not** certify structural load safety. |

### 1.2 Service 2: Automated Drawing-to-BOQ & Construction Cost Estimation (*Core Launch Service*)
Automated quantity takeoff and baseline cost estimate prepared directly from customer drawings before soliciting contractor bids:
- **Variant 2A — Architectural Preliminary Estimate (No Structural Drawings):** Automated `IS 1200` architectural QTO, nominal/envelope concrete volumes from customer-confirmed floor heights, indicative steel allowance range (`kg/m³`) flagged `INDICATIVE_ALLOWANCE`, and city-specific baseline cost estimate.
- **Variant 2B — Complete Drawing-to-BOQ & Cost Estimate (Architectural + Structural Schedules):** Full 15-division WBS takeoff, measurement sheets, BBS steel summary, material procurement schedule (cement bags, TMT steel by diameter, sand, aggregates, bricks/blocks), detailed rate build-up, and tender-ready `.xlsx` BOQ.

### 1.3 Service 3 & Service 4 Status in V1
- **Service 3 (Rate Intelligence DB):** Internal engine asset seeded for **Varanasi, Patna, Lucknow, Delhi, and Gurgaon**; not sold standalone in V1.
- **Service 4 (Monthly Construction Cost Monitoring):** Deferred post-V1.

---

## 2. Client Input Matrix, Automated Pre-Check & Guided Confirmation

### 2.1 Accepted Formats & Automated Pre-Check Rules

| Format | Accepted Use Cases | Automated Pre-Check Requirement |
| :--- | :--- | :--- |
| **PDF** | Quotes, BOQs, architectural & structural plans | Unencrypted, non-corrupt PDF; scanned pages `>= 150 DPI` equivalent legibility (blurry/blank pages auto-rejected at pre-check). |
| **DWG / DXF** | 2D CAD floor plans & structural layouts | Valid DXF/DWG header; closed boundaries or text dimension labels present. |
| **XLSX / XLS / CSV** | Contractor BOQs, schedules | Unencrypted, non-password-protected; at least 1 populated tabular sheet. |
| **DOCX** | Specifications & contract terms | Valid `.docx` archive. |
| **JPG / PNG** | Clear scans or screenshots of quotes/plans | Min width `>= 1000 px`, non-corrupt image; low-OCR-readability images trigger immediate re-upload prompt before payment. |

### 2.2 Mandatory vs Optional Inputs by Service

| Input Artifact / Data Field | Service 1 (Tier 1) | Service 1 (Tier 2) | Service 1 (Tier 3) | Service 2A | Service 2B |
| :--- | :---: | :---: | :---: | :---: | :---: |
| City (`Varanasi`, `Patna`, `Lucknow`, `Delhi`, `Gurgaon` or custom PIN), State & Built-Up Area | Mandatory | Mandatory | Mandatory | Mandatory | Mandatory |
| Floor Count (`G+0` to `G+3`) & Building Type | Mandatory | Mandatory | Mandatory | Mandatory | Mandatory |
| Contractor Quotation / BOQ File (or Per-Sq-Ft Lump Sum Input) | Mandatory | Mandatory | Mandatory | Optional | Optional |
| Architectural Floor Plans (with Room Dimensions / Door-Window Sizes) | — | Mandatory | Mandatory | Mandatory | Mandatory |
| Structural Drawings / Schedules (Footing, Column, Beam, Slab, Rebar) | — | — | Mandatory | — | Mandatory |
| Floor-to-Floor Height & Finish Grade (Standard / Mid / Premium) | Optional* | Optional* | Optional* | Optional* | Optional* |

*\*If floor height or finish tier is omitted, customer confirms default residential values (`3.05 m / 10 ft` floor-to-floor height, Standard mid-range finishes) during the Guided Confirmation step; logged explicitly in `Assumptions_and_Exclusions.pdf`.*

### 2.3 Confidence Gating & Customer Guided Confirmation (`NEEDS_USER_CONFIRMATION`)
Instead of paying human analysts to clean messy inputs, the automated pipeline routes uncertainty directly to a quick, intuitive **Guided Confirmation Screen** for the homeowner:
1. **High Confidence (`confidence >= 0.85`):** Clean Excel BOQs, vector PDFs with clear scale/text, and passing arithmetic auto-promote immediately with zero user friction (`AUTO_HIGH_CONFIDENCE`).
2. **Guided Confirmation Triggers (Pauses Automation Until Customer Confirms):**
   - **Uncalibrated Plan Scale:** User clicks two ends of a known wall/room dimension on their plan preview and enters the real length (`e.g. 12 ft` or `3.60 m`), OR verifies extracted room dimensions table.
   - **Low-Confidence OCR Rows (`confidence < 0.85`):** Displays a side-by-side image crop of the contractor row next to editable `Description / Qty / Unit / Rate / Amount` inputs.
   - **Ambiguous Units (`Brass`, `LS`, missing unit):** User selects exact unit meaning (`Brass = 100 cu ft volume` vs `100 sq ft surface`).
   - **Turnkey Per-Sq-Ft Quotes:** User confirms what scope is stated as included/excluded (e.g., compound wall, sump, OHT, GST) so the checklist runs accurately.

---

## 3. Complete Deliverable Package Specification

### 3.1 File Naming & Data Provenance Badges
Every delivered file uses: `BC-{PROJECT_CODE}-R{REV}-{DELIVERABLE_NAME}.{ext}`  
*(Example: `BC-2026-0042-R1-Final_Assessment_Report.pdf`)*

Because V1 is fully automated, **every quantity, rate, and finding displays an explicit Provenance Badge** so homeowners know exactly what was measured vs confirmed vs benchmarked:
- `AUTO_PARSED`: Extracted automatically from digital file (`confidence >= 0.85`).
- `USER_CONFIRMED`: Verified or calibrated by customer during Guided Confirmation.
- `IS1200_CALC`: Deterministically calculated by Go `IS 1200` engine (`IS1200_V1`).
- `INDICATIVE_ALLOWANCE`: Parametric allowance where structural drawings or MEP schedules were not provided.
- `UNVERIFIED_NO_DRAWINGS`: Tier 1 contractor quantity not cross-checked against architectural plans.

### 3.2 Deliverable Bundle Matrix (5 Core Deliverables)

| # | Deliverable File | Format | Included in Service 1 | Included in Service 2 | Engine Generator |
| :- | :--- | :---: | :---: | :---: | :--- |
| **1** | `Final_Assessment_Report.pdf` | PDF (A4) | Yes | Yes | Frozen `ReportSnapshot` -> Python `WeasyPrint` |
| **2** | `Detailed_BOQ.xlsx` | Excel (`.xlsx`) | Yes | Yes | Frozen `ReportSnapshot` -> Go `excelize` |
| **3** | `Measurement_Sheet.xlsx` | Excel (`.xlsx`) | Tier 2 & Tier 3 *(N/A notice in Tier 1)* | Yes | Frozen `ReportSnapshot` -> Go `excelize` |
| **4** | `Rate_Analysis.xlsx` | Excel (`.xlsx`) | Yes | Yes | Frozen `ReportSnapshot` -> Go `excelize` |
| **5** | `Assumptions_and_Exclusions.pdf` | PDF (A4) | Yes | Yes | Frozen `ReportSnapshot` -> Python `WeasyPrint` |

---

### 3.3 Blueprint: `Final_Assessment_Report.pdf` (A4 Publication Standard)

- **Cover & Document Control Page:**
  - BuildCost Intelligence branding, Report Title (`AUTOMATED CONSTRUCTION ESTIMATE & BOQ AUDIT REPORT` or `AUTOMATED CONSTRUCTION QUANTITY TAKEOFF & COST ESTIMATE REPORT`).
  - Project Code, Revision (`R1`), Generated Timestamp (`IST`), City (`Varanasi / Patna / Lucknow / Delhi / Gurgaon`), Building Type & Floors, Built-Up Area (`sq ft` & `sq m`), **Assigned Audit Depth Tier**, **Assessment Mode: `Automated Software Assessment (Engine IS1200_V1)`** *(or `Expert QS Verified` when future paid add-on is used)*, **Automated QA Gate Pass Stamp**, and `SHA-256` Snapshot Checksum.
- **Section 01 — Executive Assessment:**
  - Headline Summary Card (Service 1: **Contractor Quoted Amount** vs **Engine Assessed Amount** vs **Variance Requiring Reconciliation**; Service 2: **Assessed Total Cost**, **`₹/sq ft`** & **`₹/sq m`**, Structure/Finishes/MEP split).
  - Visual notice box: *"This automated assessment identifies technical and rate variances requiring reconciliation with your contractor prior to contract signing; it does not represent guaranteed savings or licensed structural engineering."*
  - Top 5 Findings & Overall Risk Rating (`LOW`, `MODERATE`, `ELEVATED`, `HIGH`).
- **Section 02 — Category Cost Breakdown (15-Division WBS Roll-Up):**
  - Quoted vs Engine Assessed costs across all WBS divisions (`DIV-01` to `DIV-15`), showing `₹` variance, `%` variance, provenance mix, and explicit GST line separation.
- **Section 03 — Detailed Audit Findings & Discrepancy Register:**
  - Table of all flagged items (`CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `VERIFIED`) showing Finding Code, Impact (`₹`), Source Reference, Provenance Badge, and plain-English explanation.
- **Section 04 — Missing Scope, Duplicate Items & Arithmetic Errors:**
  - Missing items from the 20-item Residential Scope Checklist, overlapping/duplicate line items, and exact arithmetic errors (`Qty × Rate != Stated Amount`).
- **Section 05 — City Rate Benchmark & Material Requirement Analysis:**
  - Contractor unit rates vs city benchmark (`Varanasi` / `Patna` / `Lucknow` / `Delhi` / `Gurgaon`) with benchmark source (`Local Market` / `State PWD SOR` / `CPWD DAR`) and effective date.
  - Project-wide **Material Requirement Summary** (Cement bags, TMT steel by diameter, Sand `m³`, Aggregates `m³`, Bricks/Blocks Nos).
- **Section 06 — Risk Register & Pre-Contract Contractor Clarification Playbook:**
  - Ready-to-send numbered questions for the contractor before signing (covering missing scope, rate variance, mix compliance `IS 456`, brand clarity, payment milestones, and GST).
- **Section 07 — Methodology, Standards Applied & File Manifest:**
  - Summary of `IS 1200` parts applied, `IS 456:2000` mix rules, `IS 2` rounding, uploaded document revisions + checksums, and manifest of `.xlsx` / `.pdf` deliverables.

---

### 3.4 Blueprint: Excel Workbooks (`.xlsx` Formula-Verified Schemas)

All Excel workbooks use Indian numbering (`#,##,##0.00`), zero `#REF!` / `#VALUE!` / `#DIV/0!` errors, and live Excel formulas (`SUM`, `SUMIF`, `SUMIFS`, `ROUND`, `=Qty*Rate`) identical to Go outputs:

- **`Detailed_BOQ.xlsx`:**
  - `Abstract_of_Cost`: Dynamic `SUMIF` division summary + GST line + `₹/sq ft` & `₹/sq m`.
  - `Detailed_BOQ`: `Item_No | WBS_Code | Division | Description | Spec | Unit | Contractor_Qty | Contractor_Rate | Contractor_Stated_Amt | Contractor_Calc_Amt (=G*H) | Assessed_Qty | Assessed_Rate | Assessed_Amt (=K*L) | Qty_Var | Rate_Var | Cost_Var | Provenance_Badge | Audit_Status | Finding_IDs`.
  - `Material_Summary`: Deterministic material totals (`Cement Bags & kg`, `TMT Steel by Dia`, `Sand`, `Aggregates`, `Bricks/AAC`).
  - `Scope_Checklist`: Automated 20-item Residential Completeness matrix.
- **`Measurement_Sheet.xlsx`:**
  - `Measurement_Summary` (`SUMIFS`), `Takeoff_Lines` (with `ADD`/`DEDUCT`, `IS1200_Rule`, `Provenance_Badge`, `Drawing_Ref`, live `ROUND(...)` formula), `Opening_Schedule` (IS 1200 Part 3 & Part 12 tier flags), and `BBS_Schedule` (when Tier 3 / 2B).
- **`Rate_Analysis.xlsx`:**
  - `Rate_Summary`, `Unit_Rate_BuildUps` (Material + Labour + Plant + Water/Sundries + OH&P `15%`), and `Resource_Master` (city-dated basic rates & staleness indicator).
- **`Assumptions_and_Exclusions.pdf`:**
  - Uploaded files & revision hashes, customer-confirmed parameters & scale calibration factor, regional defaults applied, and explicit service exclusions.

---

## 4. Audit Finding Taxonomy & Automated Evidence Rules

Standardized finding codes (`ARITH-ERR`, `DUP-ITEM`, `UNIT-MISMATCH`, `QTY-OVER`, `QTY-UNDER`, `RATE-HIGH`, `RATE-LOW`, `MAT-SPEC-MISMATCH`, `MISSING-SCOPE`, `TAX-SCOPE-AMBIGUITY`) and severity tiers (`CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `VERIFIED`) follow the exact definitions in [03-construction-domain-specification.md](file:///Users/asmitsingh/Documents/project/docs/03-construction-domain-specification.md#section-6).

Every finding emitted into `ReportSnapshot` must carry:
1. Finding Code & Severity (`CRITICAL`/`HIGH`/`MEDIUM`/`LOW`/`VERIFIED`).
2. Linked Entity IDs (`contractor_item_id`, `assessed_item_id`, `calculation_id`, or `rate_reference_id`).
3. Financial Impact (`INR`, exact `Decimal`).
4. Numerically Verified Narrative + Contractor Clarification Question (validated by Go's **AI Numeric Verifier** or deterministic template fallback).

---

## 5. Automated Zero-Defect QA Gate (Replaces Manual Human QA in V1)

Before any V1 automated project can freeze `report_snapshots`, Go's `AUTOMATED_GATE` enforces six programmatic checks:
1. **Staging Completeness:** Zero unresolved `PENDING` rows in `extracted_staging_records` (all rows either `AUTO_HIGH_CONFIDENCE`, `CUSTOMER_CONFIRMED`, or explicitly `REJECTED`).
2. **Exact Arithmetic Reconciliation:** `ABS(Abstract_Total - SUM(Detailed_BOQ_Items)) == ₹0.00` and `ABS(BOQ_Qty - Measurement_Summary_Qty) <= 0.01`.
3. **Zero Formula / Domain Errors:** Zero negative net quantities, zero division-by-zero rates, and zero `M25+` items marked as nominal mixes (`IS 456:2000` guard).
4. **AI Numeric Verifier Pass:** Every number/percentage/currency figure appearing in AI-drafted `ai_draft_text` matches canonical structured JSON fields; any failing draft is automatically replaced with deterministic template text.
5. **Rate Staleness Disclosure:** Any benchmark rate older than its staleness threshold (`> 60/90/180d`) triggers an automatic disclosure note in `Assumptions_and_Exclusions.pdf`.
6. **Mandatory Automated Assessment Badge:** Report metadata and disclaimer fields verify `review_mode = 'AUTOMATED'` and absence of prohibited phrasing ("guaranteed savings", "structural safety certified").

*(When optional `EXPERT_VERIFIED` tier is launched post-V1, a human `EXPERT_QS` review stage runs after `AUTOMATED_GATE` enforcing `reviewer_id != prepared_by_id` before freezing.)*

---

## 6. SLAs, Turnaround Times & Revision Policy

| Event / Stage | V1 Automated Target SLA | Notes |
| :--- | :---: | :--- |
| **Automated File Pre-Check & Tier/Price Quote** | **Instant (`< 15 seconds`)** | Immediate validation upon upload; corrupt/blank scans blocked before payment. |
| **Document Parsing & Staging Extraction** | **`<= 2 min`** (Digital) / **`<= 6 min`** (OCR Scans) | Runs asynchronously post-Razorpay payment via Python 3.11+ workers. |
| **Guided Confirmation Loop** | Customer-paced (Email/WhatsApp alert sent) | Only triggered if confidence `< 0.85`, missing scale, or ambiguous unit. |
| **Deterministic Calc, Audit & 5-File Bundle Build** | **`<= 60 seconds`** post-confirmation | Instant download links unlocked in Customer Portal + email delivery. |
| **Post-Delivery Clarification & Self-Serve Re-Run** | Built-in Playbook + **1 Free Re-Calibration within 48h** | Customer can fix an incorrectly entered scale/floor-height once free (`R2`); support email ticket handles parser bugs (`<= 24h` Admin resolution). |

---

## 7. Legal Disclaimers & Locked Area-Slab Commercial Pricing

### 7.1 Mandatory Automated Assessment Legal Disclaimer
> *"This Independent Construction Cost Assessment was generated automatically by BuildCost Intelligence's deterministic engineering software (`IS1200_V1`) using the documents, confirmations, and scale calibrations provided by the User, measured in general accordance with relevant parts of IS 1200 and benchmarked against dated reference rates for the selected city. Unless explicitly badged `Expert QS Verified`, this report has not been manually reviewed by a licensed human quantity surveyor. BuildCost Intelligence provides independent cost and quantity analysis only and does not provide structural design, architectural certification, contractor guarantees, or site supervision. Identified variances represent technical and pricing differences requiring direct reconciliation with your contractor prior to signing."*

### 7.2 Locked Area-Slab Pricing Matrix (`DEC-01`, `DEC-04`, `DEC-03` Toggle)
Payments execute via **Razorpay** (UPI / Cards / NetBanking in INR). Fees scale strictly by **Built-Up Area Slab** and **Service Tier** (configured in `billing_settings`):

| Total Built-Up Area Slab | Service 1 — Tier 1 (Quote Audit) | Service 1 — Tier 2 (Arch + Quote) | Service 1 — Tier 3 (Full Arch + BBS) | Service 2A / 2B (Drawing-to-BOQ) |
| :--- | :---: | :---: | :---: | :---: |
| **Up to `1,500 sq ft`** | `[TBD - INR]` *(Anchor: ₹999–₹1,499)* | `[TBD - INR]` *(Anchor: ₹1,999–₹2,999)* | `[TBD - INR]` *(Anchor: ₹2,999–₹3,999)* | `[TBD - INR]` *(Anchor: ₹2,499–₹3,999)* |
| **`1,501 – 3,000 sq ft`** | `[TBD - INR]` *(Anchor: ₹1,499–₹1,999)* | `[TBD - INR]` *(Anchor: ₹2,999–₹3,999)* | `[TBD - INR]` *(Anchor: ₹3,999–₹5,499)* | `[TBD - INR]` *(Anchor: ₹3,499–₹5,499)* |
| **`3,001 – 5,000 sq ft`** | `[TBD - INR]` *(Anchor: ₹1,999–₹2,999)* | `[TBD - INR]` *(Anchor: ₹3,999–₹5,499)* | `[TBD - INR]` *(Anchor: ₹5,499–₹7,499)* | `[TBD - INR]` *(Anchor: ₹4,999–₹7,499)* |
| **`> 5,000 sq ft` (Custom Slab)** | Base slab + per-`sq ft` formula or Custom Admin quote | Base slab + per-`sq ft` formula or Custom Admin quote | Base slab + per-`sq ft` formula or Custom Admin quote | Base slab + per-`sq ft` formula or Custom Admin quote |

*Tax Display Rule (`DEC-03`): While `billing_settings.gst_enabled = FALSE` (unregistered startup phase `< ₹20L` turnover), checkout displays `Tax: ₹0.00 (Unregistered Supply)` and issues a `Bill of Supply / Receipt`. Once `gst_enabled = TRUE` with company GSTIN configured, checkout automatically adds `18% GST` (SAC `998349`) and issues a GST `Tax Invoice`.*
*(Note: Automated self-serve anchor pricing is lower than human-QS pricing to drive high-volume self-serve adoption at near-zero marginal compute cost; exact INR values are Admin-configurable in `billing_settings` without code changes.)*
