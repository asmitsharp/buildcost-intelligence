# BuildCost Intelligence — Construction Domain Specification

**Version:** 1.0 (Milestone M0 Baseline — Rule Version `IS1200_V1`)  
**Purpose:** Authoritative engineering specification defining measurement standards, WBS taxonomy, unit conversions, exact deterministic formulas, material coefficients, rate build-up math, discrepancy audit rules, and a mathematically verified Golden Verification Fixture for the Go calculation engine.  
**Related Specs:** [01-prd.md](file:///Users/asmitsingh/Documents/project/docs/01-prd.md) | [02-service-specification.md](file:///Users/asmitsingh/Documents/project/docs/02-service-specification.md) | [04-technical-architecture.md](file:///Users/asmitsingh/Documents/project/docs/04-technical-architecture.md)

---

## 1. Standards Hierarchy & Regulatory Applicability

BuildCost Intelligence enforces Indian civil engineering and quantity surveying standards in strict precedence:

1. **Measurement Rules:** Bureau of Indian Standards **IS 1200** (*Methods of Measurement of Building and Civil Engineering Works*, Parts 1–28).
2. **Concrete Design & Mix Rules:** **IS 456:2000** (*Plain and Reinforced Concrete — Code of Practice*) & **IS 10262** (*Concrete Mix Proportioning*).
3. **Rounding Protocol:** **IS 2:1960** / IS 1200 General Rules for rounding linear, area, volume, mass, and monetary values.
4. **Rate & Consumption Reference Hierarchy (in order of localization priority):**
   - Priority 1: **Verified Local Market Dealer / Contractor Benchmark Quotes** (dated within staleness window, city/PIN specific).
   - Priority 2: **State PWD Schedule of Rates (SOR)** adjusted for local market index.
   - Priority 3: **CPWD Delhi Schedule of Rates (DSR) & Detailed Analysis of Rates (DAR)** adjusted by location Cost Index.

### 1.1 IS 1200 Parts Applicability Matrix (V1 Residential Scope)

| IS 1200 Part | Scope | V1 Status | Canonical Unit |
| :--- | :--- | :---: | :---: |
| **Part 1** | Earthwork (excavation, backfilling, disposal, lift/lead) | **Core Engine** | `m³` (surface clearing `m²`) |
| **Part 2** | Concrete Works (PCC & RCC footings, columns, beams, slabs, stairs) | **Core Engine** | `m³` |
| **Part 3** | Brickwork (`>= 230 mm` full brick `m³`; `115 mm` half-brick `m²`; AAC/CLC blocks `m³`/`m²`) | **Core Engine** | `m³` / `m²` |
| **Part 4** | Stone Masonry (foundation rubble/courtyard stone walls) | Hybrid / Allowance | `m³` |
| **Part 5** | Formwork / Centering & Shuttering | **Core Engine** | `m²` |
| **Part 7** | Hardware (hinges, tower bolts, locks) | Allowance / Count | `Nos` / `Set` |
| **Part 8** | Steel Work & Reinforcement (TMT Rebar BBS, structural steel) | **Core Engine** | `kg` / `MT` |
| **Part 10** | Ceilings & Linings (Gypsum/POP false ceiling) | Hybrid / Area | `m²` |
| **Part 11** | Paving, Floor Finishes, Dado & Skirting | **Core Engine** | `m²` (`rm` for skirting option) |
| **Part 12** | Plastering & Pointing (Internal, external, ceiling plaster) | **Core Engine** | `m²` |
| **Part 13 & 15** | Whitewashing, Distempering, Painting, Polishing & Varnishing | **Core Engine** | `m²` |
| **Part 14 & 25** | Glazing & Aluminium/UPVC Window Work | Hybrid / Area-Weight | `m²` / `kg` |
| **Part 16, 18, 19** | Sanitary Installation, Water Supply, Plumbing & Drainage | Scope Checklist / Point-Count | `Nos` / `rm` / `Point` |
| **Part 21** | Demolition & Dismantling (if existing site structure) | Conditional Allowance | `m³` / `m²` / `LS` |
| **Part 6, 9, 17, 20, 22–24, 26–28** | Refractory, industrial roofs, withdrawn roadwork, piped gas, piles, wells, tunnels, acid lining, heavy earthmovers, acoustic | **Out of V1 Scope** | — |

### 1.2 Launch Market Localization Matrix (`DEC-02`: 5 Launch Cities)

V1 seeds localized rate references, regional material defaults, and state tax codes for five Northern India residential markets:

| Launch City | State & GST Code | Governing Schedule of Rates (SOR) | CPWD Cost Index Role | Dominant Residential Norms & Seismic / Soil Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Varanasi** | Uttar Pradesh (`09`) | UPPWD SOR (Varanasi Circle) + Local Market | Regional Index Multiplier | Traditional red clay kiln bricks (`230mm`/`115mm`), Morang/Son river sand, site-mixed M20/M25; Seismic Zone III (`80–95 kg/m³` indicative steel band). |
| **Lucknow** | Uttar Pradesh (`09`) | UPPWD SOR (Lucknow Circle) + Local Market | Regional Index Multiplier | Red clay bricks & emerging AAC blocks in outer zones, Morang sand, mix of site-mix & RMC; Seismic Zone III. |
| **Patna** | Bihar (`10`) | Bihar BCD SOR + Local Market | Regional Index Multiplier | Traditional red clay bricks (`10"`/`5"` nominal local convention -> normalized to `230mm`/`115mm`), Sone river sand, elevated foundation depth in alluvial soil; **Seismic Zone IV** (`90–115 kg/m³` higher indicative steel band when BBS absent). |
| **Delhi** | NCT Delhi (`07`) | CPWD DSR / DAR (Base `100` Reference) + Local Market | Base Reference (`1.0000`) | High adoption of AAC blocks (`200mm`/`100mm`), Ready-Mix Concrete (RMC M25+), crushed stone M-Sand, multi-storey stilt + G+2/G+3 configurations; **Seismic Zone IV**. |
| **Gurgaon** | Haryana (`06`) | Haryana PWD (HSR) + CPWD NCR Benchmark + Local Market | NCR Local Market | AAC blocks + clay brick hybrid, RMC M25/M30, stone dust / M-Sand, basement/stilt + G+3 builder-floor prevalence; **Seismic Zone IV**. |

---

## 2. Canonical 15-Division Residential WBS & BOQ Taxonomy

All normalized contractor items and BuildCost independent estimates map into a fixed 15-division residential Work Breakdown Structure (`WBS-XX.YY.ZZ`):

| Division Code | Division Name | Typical Residential Items (`WBS-XX.YY.ZZ`) | Unit | IS 1200 Ref | V1 Calculation Support |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **DIV-01** | Site Preparation & Anti-Termite | Site clearing (`01.01`), Layout/marking (`01.02`), Pre-construction Anti-Termite (`01.03`) | `m²` / `rm` | Part 1 | Deterministic Area/Perimeter |
| **DIV-02** | Earthwork | Pit/trench excavation `<=1.5m` (`02.01`), Extra lift `>1.5m` (`02.02`), Backfilling (`02.03`), Surplus disposal (`02.04`), Plinth earth filling (`02.05`) | `m³` | Part 1 | **Deterministic QTO** |
| **DIV-03** | Plain Cement Concrete (PCC) | PCC `1:4:8` / `1:5:10` footing bed (`03.01`), Plinth sub-base PCC (`03.02`) | `m³` | Part 2 | **Deterministic QTO** |
| **DIV-04** | Reinforced Cement Concrete (RCC) | Footings (`04.01`), Pedestals/Columns (`04.02`), Plinth/Tie Beams (`04.03`), Lintels & Chajjas (`04.04`), Roof Beams & Slabs (`04.05`), Staircase Waist Slab (`04.06`), Overhead/UG Sump (`04.07`) | `m³` | Part 2 | **Deterministic QTO** |
| **DIV-05** | Formwork / Centering & Shuttering | Footing sides (`05.01`), Columns (`05.02`), Beams sides/soffits (`05.03`), Slabs soffits (`05.04`), Staircase & Chajjas (`05.05`) | `m²` | Part 5 | **Deterministic QTO** |
| **DIV-06** | Reinforcement Steel (TMT) | Fe 500D/550D cut/bent/tied rebar (`06.01` 8–10mm, `06.02` 12–25mm, `06.03` Indicative structural allowance when BBS absent) | `kg` / `MT` | Part 8 | **Deterministic BBS** / Allowance |
| **DIV-07** | Masonry & Partition Walls | `230mm` Brick Masonry CM 1:6 (`07.01`), `115mm` Half-Brick Masonry CM 1:4 (`07.02`), `200mm`/`100mm` AAC Blockwork (`07.03`/`07.04`) | `m³` / `m²` | Part 3 | **Deterministic QTO** |
| **DIV-08** | Waterproofing & DPC | Damp Proof Course 40mm (`08.01`), Toilet/Sunken slab chemical waterproofing (`08.02`), Terrace brick-bat coba/elastomeric (`08.03`), UG Sump & OHT (`08.04`) | `m²` | Part 2/11 | Deterministic Area + Checklist |
| **DIV-09** | Plastering, Punning & Pointing | `12mm` Internal Plaster CM 1:6 (`09.01`), `15mm`/`20mm` Two-coat External Plaster CM 1:4 (`09.02`), `6mm` Ceiling Plaster CM 1:3 (`09.03`), Chicken mesh (`09.04`) | `m²` / `rm` | Part 12 | **Deterministic QTO** |
| **DIV-10** | Flooring, Skirting & Dado | Screed bed (`10.01`), Vitrified tile flooring (`10.02`), Skirting (`10.03`), Toilet wall dado (`10.04`), Granite staircase treads/risers (`10.05`) | `m²` / `rm` | Part 11 | **Deterministic QTO** |
| **DIV-11** | Doors, Windows, Grills & Hardware | Timber/WPC frames (`11.01`), Flush/Paneled shutters (`11.02`), UPVC/Aluminium glazed windows (`11.03`), MS safety grills (`11.04`), Hardware sets (`11.05`) | `m³`/`m²`/`kg`/`Nos` | Part 7/14/25 | Schedule Count & Area |
| **DIV-12** | Painting & Surface Finishes | Acrylic putty (`12.01`), Primer + Internal Emulsion (`12.02`), Weatherproof External Emulsion (`12.03`), Enamel on wood/steel (`12.04`) | `m²` | Part 13/15 | **Deterministic QTO** |
| **DIV-13** | Plumbing & Sanitary Works | CPVC/UPVC concealed piping (`13.01`), SWR drainage (`13.02`), Sanitary fixtures (`13.03`), Septic/Inspection chambers (`13.04`) | `Point`/`rm`/`Nos` | Part 16/18/19 | Point-Count / % Benchmark |
| **DIV-14** | Electrical Works | Concealed PVC conduit & FRLS wiring (`14.01`), DB/MCB/RCCB (`14.02`), Modular switches & earthing (`14.03`) | `Point`/`Nos` | Industry Std | Point-Count / % Benchmark |
| **DIV-15** | External Works & Misc Allowances | Compound wall & MS gate (`15.01`), Plinth protection apron (`15.02`), Rainwater harvesting (`15.03`), Escalation/Provisional Sums (`15.99`) | `rm`/`m²`/`LS` | Part 1–3 | Parametric / Allowance |

---

## 3. Canonical Units, Conversions & Precision Rules

### 3.1 Canonical Internal Storage Units vs Display Units
- **All internal engine computations and DB rows store canonical SI metric units:** `m`, `m²`, `m³`, `kg`, `MT`, `Nos`, `Point`, `Bag`, `Day`, `LS`.
- **Contractor Normalization Rule:** When an Indian contractor quotation uses imperial/regional units (`sq ft`, `cu ft`, `Brass`, `Rft`), the parser/staging layer stores `original_qty`, `original_unit`, `original_rate` verbatim and converts into canonical SI units using exact fixed constants:

| Source Unit | Target Canonical Unit | Exact Conversion Factor (Multiply Source Qty by) |
| :--- | :---: | :--- |
| `ft` / `Rft` (Running Foot) | `m` | `0.3048` (exact, or divide by `3.280839895`) |
| `sq ft` (`sft`) | `m²` | `0.09290304` (`1 m² = 10.76391042 sq ft`) |
| `cu ft` (`cft`) | `m³` | `0.0283168466` (`1 m³ = 35.31466672 cu ft`) |
| `Brass` (Maharashtra/West India, `100 cu ft` or `100 sq ft` surface*) | `m³` / `m²` | **`2.83168466 m³`** (volume) or **`9.290304 m²`** (surface plaster/paving) — *never silently assumed; requires human confirmation of volume vs surface Brass!* |
| `Quintal` | `kg` | `100.0000` |
| `MT` (Metric Tonne) | `kg` | `1000.0000` |
| `Cement Bag (Standard India)` | `kg` / `m³` (bulk) | `50.0000 kg` (`0.03472 m³` at `1,440 kg/m³` bulk density) |

### 3.2 Precision & Rounding Policy (`IS 1200` & `IS 2`)
- **Intermediate Pipeline Precision:** All intermediate dimension multiplications, deductions, conversions, and material coefficients execute in fixed-point `Decimal` (`NUMERIC(14,4)` minimum; `8` decimal places internally in Go `shopspring/decimal` before boundary booking).
- **Line-Item Booking & Rounding (`ROUND_HALF_UP` per IS 2 convention in financial/QS software):**
  - Linear dimensions (`Length`, `Breadth`, `Height`): booked to nearest **`0.01 m`**.
  - Areas (`m²`): booked to nearest **`0.01 m²`**.
  - Volumes (`m³`): booked to nearest **`0.01 m³`**.
  - Steel mass: booked to nearest **`0.01 kg`** (or **`0.001 MT`**).
  - Item Rates & Line Amounts (`INR`): booked to nearest **`₹0.01`** (`NUMERIC(14,2)`).
  - Executive Abstract Summary Display: optionally formatted to nearest **`₹1`** or **`₹X.XX Lakh`** while preserving exact `₹0.01` reconciliation underneath.

---

## 4. Deterministic Measurement Rules & Exact Formulas

### 4.1 Earthwork (`IS 1200 Part 1`)
- **Pit / Trench Excavation Volume ($V_{\text{exc}}$):**
  $$V_{\text{exc}} = N \times (L_{\text{base}} + 2w) \times (B_{\text{base}} + 2w) \times D$$
  where $w$ is authorized **working space** around the lowest substructure face (PCC edge or protected footing face).
  - **Working Space Rule:** If explicitly shown on structural/excavation drawings, use specified $w$. If unspecified, apply IS 1200 Part 1 default **$w = 0.60\text{ m}$ ($600\text{ mm}$)** for depths requiring side formwork or waterproofing access. Extra unauthorized over-excavation is excluded.
- **Lift & Lead Classification:**
  - Base excavation item (`WBS-02.01`) covers **initial lift up to $1.50\text{ m}$** from commencing ground level and **initial lead up to $50\text{ m}$**.
  - If total depth $D > 1.50\text{ m}$, split volume by depth slice into successive **$1.50\text{ m}$ extra-lift stages** (`1.5–3.0 m`, `3.0–4.5 m`, etc.) priced separately (`WBS-02.02`).
- **Backfilling & Surplus Disposal:**
  $$V_{\text{backfill}} = V_{\text{exc}} - V_{\text{buried\_substructure}}$$
  $$V_{\text{disposal}} = \max(0,\ V_{\text{exc}} - V_{\text{backfill}} - V_{\text{plinth\_fill\_suitable}})$$
  where $V_{\text{buried\_substructure}} = V_{\text{PCC}} + V_{\text{footing}} + V_{\text{neck\_columns\_below\_NGL}} + V_{\text{substructure\_masonry\_below\_NGL}}$.

### 4.2 Concrete Works — PCC & RCC (`IS 1200 Part 2`)
- **PCC Bed & Rectangular Members:** $V = N \times L \times B \times H$.
- **Trapezoidal / Sloped Footing Volume (Exact Frustum Formula):**
  $$V_{\text{footing}} = V_{\text{rect}} + V_{\text{trap}} = (A_1 \times h_{\text{rect}}) + \frac{h_{\text{trap}}}{3}\left(A_1 + A_2 + \sqrt{A_1 \cdot A_2}\right)$$
  where $A_1 = L_{\text{bot}} \cdot B_{\text{bot}}$ (plan area at top of vertical base), $A_2 = L_{\text{top}} \cdot B_{\text{top}}$ (pedestal interface area at top of slope), $h_{\text{rect}}$ is vertical footing edge thickness, and $h_{\text{trap}}$ is sloped frustum height.
- **Deduction Rules (`IS 1200 Part 2`):**
  1. **Reinforcement Volume:** **0% deduction** for steel bars embedded inside concrete (steel is paid separately by mass under Part 8).
  2. **Small Openings / Voids:** **No deduction** for openings or cutouts with cross-sectional area $\le 0.10\text{ m}^2$. Openings $> 0.10\text{ m}^2$ are fully deducted.
  3. **Embedded Ends:** No deduction for ends of dissimilar materials (beams, girders, steps) $\le 0.05\text{ m}^2$ ($50\text{ cm}^2$).
- **Column–Beam–Slab Junction Hierarchy (Prevents Double-Counting):**
  To prevent overlapping concrete volumes at joints, Go engine enforces one consistent standard hierarchy:
  1. **Columns** run continuously from top of footing/pedestal through floor slabs (`floor-to-floor` height or clear height up to slab top — **Slab** deducts column cross-section area OR Columns are measured clear between slab soffit and lower slab top while Slab runs across columns). **BuildCost Canonical Choice:**
     - **Columns** run full floor-to-floor height (top of footing -> top of plinth/floor slab; or top of lower slab -> top of upper slab).
     - **Slabs** run clear between columns (`deduct column plan area` if column runs through) OR **Slabs** run continuously over beams & columns and **Columns** measure clear height (`slab top to upper slab soffit`) and **Beams** measure depth below slab soffit (`D_rib = D_total - t_slab`) and clear span between column faces (`L_clear = L_cc - b_col`).
     - **Canonical Engine Rule (`RULE-CONC-JUNC`):** Use **Slab-Continuous + Rib-Beam + Clear-Column** (most audit-transparent in residential takeoffs):
       - *Slab:* Full gross plan area $\times t_{\text{slab}}$ (no overlap with beams/columns).
       - *Beams:* Clear span between column faces $\times b_{\text{beam}} \times (D_{\text{beam}} - t_{\text{slab}})$ (drop rib below slab soffit).
       - *Columns:* Full cross-section $\times$ clear height from lower floor slab top (or footing top) to **upper slab soffit**.
       - *Verification:* Sum of `Slab + Rib Beams + Clear Columns` covers 100% of structural concrete with zero triple/double overlap at column-beam-slab nodes.

### 4.3 Formwork / Centering & Shuttering (`IS 1200 Part 5`)
Measured strictly as **actual concrete contact surface area** in `m²`:
- **Footing Vertical Base Sides:** $A_{\text{fw,footing}} = 2(L + B) \cdot h_{\text{rect}}$. *(Sloped top faces $\le 30^\circ$ require no top shuttering; if steep $> 30^\circ$, add sloped surface separately.)*
- **Columns:** $A_{\text{fw,col}} = 2(b + d) \cdot H_{\text{clear}}$ (deduct beam side pockets intersecting column top if measured up to beam soffit, or measure clear height below deepest intersecting beam soffit + collar).
- **Beams (Drop Rib):** $A_{\text{fw,beam}} = \left[b_{\text{beam}} + 2(D_{\text{beam}} - t_{\text{slab}})\right] \times L_{\text{clear}}$ (soffit + two vertical drops below slab; deduct secondary beam pocket intersections only if $> 0.40\text{ m}^2$).
- **Slabs:** $A_{\text{fw,slab}} = \text{Clear soffit area between beam/wall edges}$ (do **not** double-count beam width strips inside slab soffit!).
- **Opening Deduction Rule (`IS 1200 Part 5` — Critical Distinction):**
  - Cutouts/openings in formwork **up to $\le 0.40\text{ m}^2$** receive **NO deduction**.
  - Openings **$> 0.40\text{ m}^2$** are deducted from slab/wall formwork area, and edge boxing/jamb formwork is added separately.

### 4.4 Reinforcement Steel (`IS 1200 Part 8`)
Measured in **theoretical mass (`kg` / `MT`)**, never site weighbridge weight unless contractually specified:
- **Unit Weight Formula:**
  $$w_d = \frac{d^2}{162.2}\text{ kg/m} \quad (\text{derived from steel density } 7850\text{ kg/m}^3)$$

| Diameter $d$ (mm) | `8 mm` | `10 mm` | `12 mm` | `16 mm` | `20 mm` | `25 mm` | `32 mm` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Theoretical Unit Weight (`kg/m`)** | `0.3946` | `0.6165` | `0.8878` | `1.5783` | `2.4661` | `3.8533` | `6.3132` |

- **Cutting Length & Bend Deductions (IS 2502 / Standard BBS):**
  - Bend deduction per bend: $45^\circ = 1d$, $90^\circ = 2d$, $135^\circ = 3d$, $180^\circ = 4d$.
  - **Closed Stirrup Cutting Length (Rectangular core $a \times b$ after deducting clear cover on all sides):**
    $$L_{\text{stirrup}} = 2(a + b) + 2(10d) - 3(2d) - 2(3d) = 2(a + b) + 8d$$
    *(Represents $2$ end hooks of $10d$ at $135^\circ$, minus three $90^\circ$ bends and two $135^\circ$ bends).*
  - **Number of Bars:** $N = \lfloor \frac{\text{Span}_{\text{clear}}}{\text{Spacing}} \rfloor + 1$.
  - **Development Length ($L_d$) & Lapping:** Taken from structural notes (typically $45d$–$50d$ for M20/M25 Fe500D; laps included when bar run exceeds standard `12.0 m` bar stock length).
  - **Binding Wire & Wastage:** Under IS 1200 Part 8, binding wire is part of the steel fixing rate (not billed as extra steel tonnage unless specified); rolling margin/cut wastage (`~2–3%`) belongs in the **rate analysis**, never inflated into theoretical BBS quantities.
- **Fallback When BBS / Structural Drawings Are Absent (Service 1 Tier 2 / Service 2A):**
  Flag steel explicitly as `INDICATIVE_ALLOWANCE` using standard residential steel intensity bands (`75–95 kg/m³` overall RCC or element-wise: Footings `60–75`, Slabs `75–90`, Beams `110–140`, Columns `150–200 kg/m³`), never presenting an indicative ratio as an exact BBS takeoff.

### 4.5 Brick & AAC Block Masonry (`IS 1200 Part 3`)
- **Measurement Basis:**
  - Wall thickness $\ge 230\text{ mm}$ (`9"` brick or `200mm` AAC block): measured in **`m³`** (or `200mm` AAC optionally in `m³` matching contract).
  - Half-brick partition wall (`115 mm` / `4.5"` or `100 mm` AAC): measured in **`m²`** (distinct BOQ item `WBS-07.02`).
- **Two Supported Wall Length Methods (Must Reconcile Identically):**
  1. **Centre-Line Method:**
     $$L_{\text{net}} = L_{\text{total\_centerline}} - \frac{1}{2}\, n_T \cdot t_{\text{cross}} - n_+ \cdot t_{\text{cross}}$$
     where $n_T$ is the count of T-junctions and $n_+$ is the count of cross-junctions (closed L-loops require $0$ corner deduction because outer +half and inner -half cancel out).
  2. **Long-Wall / Short-Wall Method:**
     $$L_{\text{long, out-to-out}} = L_{\text{c-c}} + t, \qquad L_{\text{short, in-to-in}} = L_{\text{c-c}} - t$$
     Go engine cross-checks closed-wall polygons using both methods where applicable.
- **Deduction Rules (`IS 1200 Part 3`):**
  - Openings with area **$\le 0.10\text{ m}^2$**: **NO deduction**.
  - Openings with area **$> 0.10\text{ m}^2$**: **Full deduction** ($W \times H \times t$).
  - RCC Lintels, Beams, Sills embedded in walls: Deduct full volume of lintel/beam/column replacing masonry.
  - **No deduction** for bearing of floor/roof slabs, chajjas up to `10 cm` thickness, or ends of beams/rafters/purlins $\le 0.05\text{ m}^2$.

### 4.6 Plastering & Pointing (`IS 1200 Part 12`)
Measured in **`m²`**. Go calculation engine enforces the exact **3-tier IS 1200 Part 12 opening rule**:

| Opening Area $A_{\text{op}} = W \times H$ | Wall Face Deduction | Jambs, Soffits & Sills Addition | Go Engine Decision Logic |
| :--- | :--- | :--- | :--- |
| **Tier 1: $A_{\text{op}} \le 0.50\text{ m}^2$** | **None (`0.00 m²`)** | **None (`0.00 m²`)** | Small vent/opening extra labour offsets void area. |
| **Tier 2: $0.50\text{ m}^2 < A_{\text{op}} \le 3.00\text{ m}^2$** | **Deduct 1 face only** (`-1 × A_op`) when both faces have identical plaster type/spec *(if faces differ, deduct from the face with smaller reveal or internal face per spec)* | **None (`0.00 m²`)** | Standard doors & medium windows. |
| **Tier 3: $A_{\text{op}} > 3.00\text{ m}^2$** | **Deduct BOTH faces** (`-2 × A_op`) | **Add exact reveals** = $(2H + 2W)\cdot d_{\text{reveal}}$ for 4-sided window or $(2H + W)\cdot d_{\text{reveal}}$ for floor-level door (where $d_{\text{reveal}}$ is plastered jamb depth). | Large glazed openings, sliding doors, archways. |

*Note: If a wall is plastered on one face only (e.g., external wall where one face is exposed cladding/brick), openings $> 0.50\text{ m}^2$ are deducted from that face with jambs added only when $> 3.00\text{ m}^2$ (or per frame offset).*

### 4.7 Flooring, Dado & Skirting (`IS 1200 Part 11`)
- **Flooring Area:** Net internal room dimensions between plastered/unfinished wall faces ($L_{\text{room}} \times B_{\text{room}}$) **plus** door sill/threshold projections ($W_{\text{door}} \times t_{\text{wall}}$ where threshold receives same finish).
- **Deductions:** No deduction for columns, plinths, or voids **$\le 0.10\text{ m}^2$**; deduct voids $> 0.10\text{ m}^2$.
- **Skirting & Dado:** Skirting (`<= 150 mm` height) measured in **`rm`** (net perimeter minus door openings) or **`m²`** per BOQ spec; bathroom/kitchen wall dado (`> 300 mm` height) measured in **`m²`** net of openings $> 0.10\text{ m}^2$.

### 4.8 Painting & Finishing (`IS 1200 Part 13 & Part 15`)
- **Wall & Ceiling Surfaces (`Part 13`):** Measured net in **`m²`** using identical opening tiers (`<= 0.5 m²` none, `0.5–3.0 m²` 1 face, `> 3.0 m²` both faces + reveals).
- **Doors, Windows & Grills (`Part 15` Multiplying Coefficients on One-Side Flat Area $W \times H$):**

| Element Type | IS 1200 Part 15 Multiplying Factor (to obtain equivalent painted `m²`) |
| :--- | :--- |
| Paneled or flush wooden doors (both sides painted) | **`2.25`** (includes frames/edges; `1.125` per side) |
| Fully glazed or gauzed doors/windows (both sides painted) | **`1.00`** (`0.50` per side) |
| Partly paneled & partly glazed doors/windows (both sides) | **`2.00`** (`1.00` per side) |
| Mild Steel (MS) security grills / open collapsible gates | **`1.00`** (total both-side flat area) |

### 4.9 Waterproofing & MEP Scope Rules
- **Waterproofing (`DIV-08`):** Sunken toilet floor area + vertical turn-up perimeter (`Perimeter × 0.30 m` or full dado wall height behind wet zones); Terrace area + parapet vata/turn-up (`Perimeter × 0.30 m`).
- **Plumbing & Electrical (`DIV-13`, `DIV-14`):** Audited in V1 via **point counts** (lights, 6A/16A sockets, AC points, DBs, WC/basin/shower/bib-cock points) plus typical residential cost-share sanity band (**`12–18%`** of total construction cost combined, excluding high-end automation/imported sanitaryware).

---

## 5. Material Consumption Coefficients, Wastage & Rate Analysis Methodology

### 5.1 Dry-to-Wet Volume Factors & IS 456:2000 Mix Compliance

> [!CAUTION]
> **Mandatory Code Guard (`IS 456:2000 Clause 9.3`):** Nominal concrete mixes are permitted **ONLY up to Grade M20** (`1:1.5:3`). **Grade M25 and all higher grades strictly require a Design Mix** per `IS 10262`. The calculation engine must **never** prescribe or validate a `1:1:2` nominal ratio for M25. Under `IS 456:2000` Table 5 (moderate exposure RCC), minimum cement content for M25 is `300 kg/m³`, and CPWD DAR baseline for M25 design mix estimation is **`330 kg/m³` (`6.60 bags`)** subject to site mix-design verification.

- **Concrete Dry Volume Factor:** **`1.54`** (for nominal mixes PCC `1:4:8`, `1:3:6`, `1:2:4`, RCC `M15 1:2:4`, `M20 1:1.5:3`).
- **Brick Masonry Mortar Dry Factor:** **`1.33`** (accounts for joints `10 mm`, frog filling, and dry-to-wet bulking).
- **Plastering Mortar Dry Factor:** **`1.30`** (includes unevenness/dubbing allowance + `20–25%` dry-to-wet compaction).
- **Cement Bag Unit:** `1 Bag = 50 kg = 0.03472 m³`.

### 5.2 Standard Material & Labour Consumption Coefficient Table (V1 Master)

*Note: Coefficients below align with CPWD DAR / Indian civil QS norms and include standard site preparation allowances unless noted.*

| WBS Code | Work Item | Unit | Cement (`kg` / `bags`) | Fine Agg / Sand (`m³`) | Coarse Agg (`m³`) | Bricks / Blocks (`Nos`) | Labour Crew Benchmark (per unit) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| `03.01` | PCC `1:4:8` (40mm nominal agg) | `1 m³` | `170 kg` (`3.40 bags`) | `0.47 m³` | `0.94 m³` | — | `0.10` Mason + `1.63` Beldar + `0.70` Bhisti |
| `04.01` | RCC `M20` Nominal (`1:1.5:3`, 20mm agg) | `1 m³` | `400 kg` (`8.00 bags`) | `0.44 m³` | `0.88 m³` | — | `0.17` Mason + `2.00` Beldar + `0.90` Bhisti |
| `04.02` | RCC `M25` **Design Mix** (IS 456 / CPWD DAR baseline) | `1 m³` | `330 kg` (`6.60 bags`)* | `0.42 m³` | `0.84 m³` | — | `0.17` Mason + `2.00` Beldar + `0.90` Bhisti + Mixer/Vibrator |
| `07.01` | `230mm` Brick Masonry CM `1:6` (traditional `230×115×75mm` bricks) | `1 m³` | `62.5 kg` (`1.25 bags`) | `0.30 m³` | — | `500 Nos` | `0.75` Mason + `1.50` Beldar + `0.30` Bhisti |
| `07.02` | `115mm` Half-Brick Masonry CM `1:4` (incl. 2×6mm hoop/bar req. check) | `1 m²` | `10.5 kg` (`0.21 bags`) | `0.035 m³` | — | `57 Nos` | `0.11` Mason + `0.20` Beldar + `0.05` Bhisti |
| `07.03` | `200mm` AAC Block Masonry (polymer adhesive `3mm` joints, `600×200×200mm`) | `1 m³` | Adhesive `22 kg` | — | — | `41.67 Nos` | `0.45` Mason + `0.70` Helper |
| `09.01` | `12mm` Internal Cement Plaster CM `1:6` | `1 m²` | `3.60 kg` (`0.072 bags`) | `0.015 m³` | — | — | `0.067` Mason + `0.09` Helper |
| `09.02` | `15mm` External Cement Plaster CM `1:4` | `1 m²` | `6.75 kg` (`0.135 bags`) | `0.019 m³` | — | — | `0.080` Mason + `0.11` Helper |
| `10.02` | Vitrified Tile Flooring (`600×600mm`) over `20mm` CM `1:4` bed | `1 m²` | `9.50 kg` (`0.19 bags`) | `0.026 m³` | — | Tiles `1.05 m²` | `0.15` Tile Mason + `0.18` Helper |

*\*`M25` cement may be customized between `300 kg/m³` (IS 456 min) and `380 kg/m³` only if an approved site mix design report is uploaded.*

### 5.3 Explicit Wastage Policy (No Double-Wastage Rule)
If wastage is already built into a DAR coefficient (e.g., `500` traditional bricks vs theoretical ~`494`, or `1.05 m²` tile per `1 m²` laid floor), **do NOT apply a second percentage wastage multiplier**. Where net geometric coefficients are used, apply explicit documented wastage:

| Material | Cement | TMT Steel | Sand & Aggregates | Bricks / Blocks | Ceramic/Vitrified Tiles |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Allowed Wastage %** | `2.0%` | `2.5% – 3.0%` (rate only, not BBS weight) | `3.0%` (handling/bulking) | `3.0% – 5.0%` | `5.0%` (7% diagonal lay) |

### 5.4 Rate Analysis Build-Up Formula
For any assessed unit rate $R_{\text{assessed}}$ (excluding GST):
$$R_{\text{direct}} = \sum (Q_{\text{mat},i} \cdot P_{\text{mat},i}) + \sum (Q_{\text{lab},j} \cdot P_{\text{lab},j}) + C_{\text{plant}} + C_{\text{carriage}}$$
$$R_{\text{subtotal}} = R_{\text{direct}} \cdot (1 + w_{\text{water\_sundries}}) \quad [\text{Default } w_{\text{water\_sundries}} = 1.5\%]$$
$$R_{\text{assessed\_excl\_GST}} = R_{\text{subtotal}} \cdot (1 + w_{\text{OHP}}) \quad [\text{Default Contractor OH\&P } w_{\text{OHP}} = 15.0\%,\text{ configurable } 10\%\text{–}15\%]$$
$$R_{\text{incl\_GST}} = R_{\text{assessed\_excl\_GST}} \cdot (1 + g_{\text{rate}}) \quad [\text{Standard Works Contract GST } g_{\text{rate}} = 18.0\%]$$

### 5.5 Rate Provenance & Staleness Model
Every `rate_references` row carries `location_id`, `effective_date`, `source_type`, `spec_grade`, `gst_included` flag, and a volatility class governing automatic staleness warnings:
- **High Volatility (`TMT Steel`, `Cement`):** Fresh `<= 30d`, Caution `31–60d`, **Stale `> 60d`**.
- **Medium Volatility (`Sand`, `Aggregates`, `Bricks`, `Tiles`, `Labour`):** Fresh `<= 60d`, Caution `61–90d`, **Stale `> 90d`**.
- **Schedule / Index Baselines (`CPWD DAR`, `State PWD SOR`):** Fresh `<= 180d`, **Stale `> 180d`** (must carry explicit Cost Index adjustment factor).

---

## 6. Deterministic Audit & Discrepancy Rules Catalog

The Go validation engine runs these deterministic rules comparing `CONTRACTOR_QUOTED` vs `ASSESSED_INDEPENDENT`:

| Rule ID | Finding Code | Trigger Logic & Thresholds | Default Severity |
| :--- | :--- | :--- | :---: |
| **RULE-ARITH-001** | `ARITH-ERR` | `ABS(stated_amount - ROUND(qty * rate, 2)) > ₹1.00` OR `ABS(stated_total - SUM(line_amounts)) > ₹5.00` | `HIGH` (`CRITICAL` if `>= ₹50k`) |
| **RULE-DUP-001** | `DUP-ITEM` | Both a composite item (`RCC`/`Steel` at full composite rate) AND a separate sub-cost (`Steel wastage LS`, `Binding wire LS`, `Concrete mixing labour`) exist for the same WBS scope without credit deduction. | `HIGH` |
| **RULE-UNIT-001** | `UNIT-MISMATCH` | Contractor unit differs from canonical IS 1200 unit in incompatible dimension (`m²` billed as `m³`, `sq ft` price applied to `m²` quantity, `115mm` wall billed in `m³` inflated to full wall rate). | `CRITICAL` |
| **RULE-QTY-001** | `QTY-OVER` | `(Q_contractor - Q_assessed) / Q_assessed > tol_qty` where `tol_qty` is `±5%` for RCC/Formwork/Flooring, `±7%` for Masonry/Plaster, `±10%` for Earthwork/Rebar; AND absolute cost impact `> ₹2,500`. | `MEDIUM` / `HIGH` / `CRITICAL` by `₹` |
| **RULE-QTY-002** | `QTY-UNDER` | `(Q_contractor - Q_assessed) / Q_assessed < -tol_qty` (flags lowball quantity trap likely to trigger extra bills mid-construction). | `HIGH` |
| **RULE-RATE-001** | `RATE-HIGH` | `(R_contractor - R_assessed) / R_assessed > +15%` (Major civil items) or `> +25%` (Minor/specialty items). | `MEDIUM` / `HIGH` / `CRITICAL` by `₹` |
| **RULE-RATE-002** | `RATE-LOW` | `(R_contractor - R_assessed) / R_assessed < -20%` (Abnormally low rate signaling material dilution or omission trap). | `HIGH` |
| **RULE-MAT-001** | `MAT-SPEC-MISMATCH` | Concrete `>= M25` described as nominal `1:1:2` OR missing cement/steel brand/grade OR separate material supply claim deviates `> 12%` from theoretical CPWD DAR consumption. | `CRITICAL` |
| **RULE-TAX-001** | `TAX-SCOPE-AMBIGUITY` | Quotation omits explicit `GST Inclusive/Exclusive` tag OR includes uncapped escalation OR front-loaded payment milestone `> 20%` advance. | `HIGH` |
| **RULE-SCOPE-001** | `MISSING-SCOPE` | Any mandatory item from the **20-Item Residential Scope Completeness Checklist** (below) is missing from `CONTRACTOR_QUOTED` and not marked `Client-Supplied`. | `HIGH` / `CRITICAL` |

### 6.1 20-Item Mandatory Residential Scope Completeness Checklist (`RULE-SCOPE-001`)
1. Site clearing & layout marking
2. Anti-termite treatment (pre-construction foundation & plinth)
3. PCC leveling course under footings & plinth beams
4. Earth backfilling, compaction & surplus soil disposal
5. Plinth beam & DPC (Damp Proof Course)
6. Concrete curing & cube testing / concrete grade specification (`IS 456`)
7. Reinforcement steel (`Fe 500D/550D`) cutting, bending, tying & cover blocks
8. Lintels & weather shades (*Chajjas*) over openings
9. Staircase RCC waist slab & steps
10. Overhead water tank (OHT) staging / RCC slab & Underground sump waterproofing
11. Sunken toilet / wet-area waterproofing & screed protection
12. Terrace waterproofing (`brick-bat coba` / chemical membrane + parapet vata)
13. Chicken-mesh / fibre-mesh at masonry-to-RCC junctions prior to plaster
14. External weatherproof plaster & primer/exterior coat
15. Window sills, granite frames/thresholds & coping
16. Doors, windows, MS safety grills & hardware
17. Concealed plumbing, SWR drainage, pressure testing & inspection chambers
18. Concealed electrical conduits, FRLS wires, DB/RCCB & earthing pits
19. Plinth protection apron around house perimeter
20. Explicit GST treatment, debris clearing & Defect Liability Period (`DLP`) clause

### 6.2 Automated Confidence Gating & Customer Confirmation Triggers (V1 Full Automation)

In V1 (`review_mode = 'AUTOMATED'`), the calculation engine enforces **zero silent guessing**. Any extraction or domain ambiguity meeting the conditions below automatically pauses pipeline execution (`NEEDS_USER_CONFIRMATION`) until explicitly confirmed by the customer in the guided portal UI:

| Trigger ID | Ambiguity Condition | Guided Customer Prompt Action | Provenance Result |
| :--- | :--- | :--- | :--- |
| **CONF-SCALE-001** | Drawing PDF/Image lacks valid vector scale bar or calibrated `calibration_px_per_m` | User performs 2-point click calibration against any known wall/room dimension on drawing preview | `USER_CONFIRMED` |
| **CONF-OCR-001** | Extracted BOQ row or table cell has `confidence < 0.85` OR failed `Qty × Rate == Stated Amount` arithmetic match | Side-by-side image crop shown for 1-click confirmation or edit of `Qty`, `Unit`, `Rate` | `USER_CONFIRMED` |
| **CONF-UNIT-001** | Ambiguous regional unit detected (`Brass` without volume/surface qualifier, blank unit, `LS` on measured civil trade) | Radio selector: Volume `Brass (100 cu ft = 2.8317 m³)` vs Surface `Brass (100 sq ft = 9.2903 m²)` vs Lump Sum | `USER_CONFIRMED` |
| **CONF-SPEC-001** | Missing floor-to-floor height or wall material (`Brick` vs `AAC`) on Service 2 drawings | User confirms `3.05 m (10 ft)` default or enters exact section height + masonry material | `USER_CONFIRMED` |
| **CONF-MIX-001** | Contractor quote states `M25 1:1:2 nominal` | Automatically flags `MAT-SPEC-MISMATCH` (`IS 456:2000 Clause 9.3`) without needing customer override; prices `M25` at `330 kg/m³` DAR Design Mix baseline | `DETERMINISTIC_IS1200` |

---

## 7. Golden Numerical Verification Fixture (Executable Verification Baseline)

**Purpose:** The Go calculation engine (`Milestone M1`) must reproduce **every single computed number in this section to `0.01` precision**. All values below have been deterministically computed and cross-verified.

### 7.1 Fixture Geometry & Input Parameters (1-Bay G+1 Ground Floor Module)
- **Foundation (F1 + PCC):**
  - Isolated trapezoidal footing `F1`: Base $1.80\text{ m} \times 1.80\text{ m}$ ($A_1 = 3.24\text{ m}^2$), Pedestal interface $0.60\text{ m} \times 0.60\text{ m}$ ($A_2 = 0.36\text{ m}^2$), vertical base height $h_{\text{rect}} = 0.25\text{ m}$, sloped frustum height $h_{\text{trap}} = 0.35\text{ m}$ (total footing height $= 0.60\text{ m}$).
  - PCC `1:4:8` bed below `F1`: $2.00\text{ m} \times 2.00\text{ m} \times 0.10\text{ m}$ ($0.10\text{ m}$ projection all around).
  - Pit depth below NGL: $1.50\text{ m}$ (within initial $1.50\text{ m}$ lift). Working space unspecified $\implies$ `IS 1200 Part 1` default $w = 0.60\text{ m}$ around PCC edge ($2.00 + 2 \times 0.60 = 3.20\text{ m}$).
- **Column (`C1` — `M25` Design Mix):** $0.30\text{ m} \times 0.30\text{ m}$.
  - Neck column height (from footing top at $-0.80\text{ m}$ to plinth top at $+0.45\text{ m}$): $1.25\text{ m}$ (buried portion below NGL $= 0.80\text{ m}$).
  - Superstructure column height (from plinth top $+0.45\text{ m}$ to upper slab soffit $+3.45\text{ m}$): $3.00\text{ m}$. Total column height $= 4.25\text{ m}$.
- **Reinforcement (`Fe 500D`):**
  - Footing `F1` mesh: `12 mm` bars @ `150 mm c/c` both ways (`12` bars each way $= 24$ bars), clear cover `50 mm`, end upstands `150 mm` each side, two $90^\circ$ bends ($2 \times 2d = 0.048\text{ m}$ deduction).
  - Column `C1` main bars: `4 Nos` `16 mm` bars running `4.25 m` + `0.45 m` footing L-anchorage, minus one $90^\circ$ bend ($2d = 0.032\text{ m}$).
  - Column `C1` stirrups: `8 mm` bars @ `150 mm c/c` over `4.25 m` ($\lfloor 4.25/0.15 \rfloor + 1 = 29\text{ Nos}$), `40 mm` clear cover $\implies$ core outer-to-outer $a = b = 0.22\text{ m}$.
- **4-Wall Masonry & Plaster Room Bay (`230 mm` Brick Masonry `CM 1:6`, `12 mm` Plaster `CM 1:6` on Both Faces):**
  - Internal clear dimensions: $4.00\text{ m} \times 3.00\text{ m}$, wall thickness $t = 0.23\text{ m}$, wall height $H = 3.00\text{ m}$.
  - Three openings demonstrating **all three `IS 1200 Part 12` plaster tiers**:
    - `V1` (Ventilator): $0.60\text{ m} \times 0.60\text{ m} = 0.36\text{ m}^2$
    - `D1` (Door): $0.90\text{ m} \times 2.10\text{ m} = 1.89\text{ m}^2$
    - `W1` (Large Glazed Window, 4-sided plastered reveal): $2.40\text{ m} \times 1.50\text{ m} = 3.60\text{ m}^2$

### 7.2 Expected Deterministic Calculation Outputs

| WBS / Item | Formula & Calculation Steps | Exact Result | Booked (`IS 2`) |
| :--- | :--- | :---: | :---: |
| **Earthwork Excavation** (`Part 1`) | $3.20 \times 3.20 \times 1.50$ (within $1.50\text{ m}$ initial lift) | `15.3600 m³` | **`15.36 m³`** |
| **PCC `1:4:8` Bed** (`Part 2`) | $2.00 \times 2.00 \times 0.10$ | `0.4000 m³` | **`0.40 m³`** |
| **RCC `M25` Footing `F1`** (`Part 2`) | $(3.24 \times 0.25) + \frac{0.35}{3}(3.24 + 0.36 + \sqrt{3.24 \times 0.36}) = 0.81 + 0.546$ | `1.3560 m³` | **`1.36 m³`** |
| **RCC `M25` Neck Column `C1`** (`Part 2`) | $0.30 \times 0.30 \times 1.25$ | `0.1125 m³` | **`0.11 m³`** |
| **RCC `M25` Super Column `C1`** (`Part 2`) | $0.30 \times 0.30 \times 3.00$ | `0.2700 m³` | **`0.27 m³`** |
| **Total RCC `M25` Concrete** | $1.3560 + 0.1125 + 0.2700$ (matches $1.36 + 0.11 + 0.27$) | `1.7385 m³` | **`1.74 m³`** |
| **Earthwork Backfilling** (`Part 1`) | $15.36 - (0.40 + 1.356 + 0.30 \times 0.30 \times 0.80) = 15.36 - 1.828$ | `13.5320 m³` | **`13.53 m³`** |
| **Surplus Soil Disposal** (`Part 1`) | $15.36 - 13.5320$ | `1.8280 m³` | **`1.83 m³`** |
| **Formwork — Footing Sides** (`Part 5`) | $2(1.80 + 1.80) \times 0.25$ (vertical base sides) | `1.8000 m²` | **`1.80 m²`** |
| **Formwork — Column `C1`** (`Part 5`) | Neck $4(0.30)\times 1.25 = 1.50$; Super $4(0.30)\times 3.00 = 3.60$ | `5.1000 m²` | **`5.10 m²`** |
| **Total Formwork** | $1.80 + 1.50 + 3.60$ | `6.9000 m²` | **`6.90 m²`** |
| **Rebar — Footing `12mm`** (`Part 8`) | $L_{\text{cut}} = 1.80 - 0.10 + 0.30 - 0.048 = 1.952\text{ m}$; $24 \times 1.952 \times \frac{144}{162.2}$ | `41.5929 kg` | **`41.59 kg`** |
| **Rebar — Col Main `16mm`** (`Part 8`) | $L_{\text{cut}} = 4.25 + 0.45 - 0.032 = 4.668\text{ m}$; $4 \times 4.668 \times \frac{256}{162.2}$ | `29.4698 kg` | **`29.47 kg`** |
| **Rebar — Stirrups `8mm`** (`Part 8`) | $L_{\text{cut}} = 2(0.22 + 0.22) + 8(0.008) = 0.944\text{ m}$; $29 \times 0.944 \times \frac{64}{162.2}$ | `10.8012 kg` | **`10.80 kg`** |
| **Total Reinforcement Steel** | $41.59 + 29.47 + 10.80$ | `81.8639 kg` | **`81.86 kg`** |
| **Brickwork `230mm` Gross** (`Part 3`) | Centre-line $2(4.23 + 3.23) = 14.92\text{ m}$ (matches Long/Short Wall $8.92 + 6.00 = 14.92\text{ m}$); $14.92 \times 0.23 \times 3.00$ | `10.2948 m³` | `10.29 m³` |
| **Brickwork Deductions (`>0.1 m²`)** | `V1` ($0.0828$) + `D1` ($0.4347$) + `W1` ($0.8280$) | `-1.3455 m³` | `-1.35 m³` |
| **Brickwork Net Volume** (`Part 3`) | $10.2948 - 1.3455$ | `8.9493 m³` | **`8.95 m³`** |
| **Plaster Gross (Both Faces)** (`Part 12`) | Internal $2(4.00+3.00)\times 3.00 = 42.00\text{ m}^2$; External $2(4.46+3.46)\times 3.00 = 47.52\text{ m}^2$ | `89.5200 m²` | `89.52 m²` |
| **Plaster Tier 1 (`V1 = 0.36 m² <= 0.5`)** | No deduction, no reveals | `0.0000 m²` | `0.00 m²` |
| **Plaster Tier 2 (`D1 = 1.89 m² <= 3.0`)** | Deduct 1 face only (`-1.89 m²`), no reveals | `-1.8900 m²` | `-1.89 m²` |
| **Plaster Tier 3 (`W1 = 3.60 m² > 3.0`)** | Deduct 2 faces (`-7.20 m²`) + Add 4-sided reveals $2(2.40 + 1.50)\times 0.23 = +1.7940\text{ m}^2$ | `-5.4060 m²` | `-5.41 m²` |
| **Plaster Net Area** (`Part 12`) | $89.5200 - 1.8900 - 7.2000 + 1.7940$ | `82.2240 m²` | **`82.22 m²`** |

- **Material Extraction Check (Cement Consumption across Fixture):**
  - PCC (`0.40 m³ × 170 kg/m³`) $= 68.00\text{ kg}$
  - RCC `M25` Design Mix (`1.74 m³ × 330 kg/m³`) $= 574.20\text{ kg}$
  - Brickwork (`8.95 m³ × 62.5 kg/m³`) $= 559.375\text{ kg}$
  - Plaster (`82.22 m² × 3.60 kg/m²`) $= 295.992\text{ kg}$
  - **Total Theoretical Cement:** `1,497.567 kg` = **`29.95 bags`** (`50 kg/bag`).

### 7.3 Illustrative `M25` Rate Build-Up & Simulated Audit Reconciliation
- **Illustrative `M25` RCC Unit Rate Build-Up (per `1 m³`, Excl. GST):**
  - Materials (`330 kg` cement @ `₹7.60` = `₹2,508.00`; `0.43 m³` sand @ `₹1,800` = `₹774.00`; `0.86 m³` 20mm agg @ `₹1,400` = `₹1,204.00`; Admixture/Water = `₹140.00`) = `₹4,626.00`
  - Labour = `₹950.00`; Plant/Mixer/Vibrator = `₹220.00` $\implies$ Direct Base Cost = `₹5,796.00`
  - Add Contractor OH&P @ `15.0%` (`₹869.40`) $\implies$ **Assessed `M25` Rate = `₹6,665.40 / m³`**

- **Simulated Contractor Quote Audit Comparison (Fixture Total Check):**

| Item | Contractor Qty | Contractor Rate | Contractor Stated (`₹`) | Assessed Qty | Assessed Rate (`₹`) | Assessed Amt (`₹`) | Variance (`₹`) | Triggered Rule Codes |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| Excavation (`m³`) | `15.36` | `300.00` | `4,608.00` | `15.36` | `280.00` | `4,300.80` | `+307.20` | `VERIFIED` (Minor rate diff) |
| Backfilling (`m³`) | `13.53` | `150.00` | `2,029.50` | `13.53` | `140.00` | `1,894.20` | `+135.30` | `VERIFIED` |
| Soil Disposal (`m³`) | `1.83` | `220.00` | `402.60` | `1.83` | `220.00` | `402.60` | `0.00` | `VERIFIED` |
| PCC `1:4:8` (`m³`) | `0.40` | `5,200.00` | `2,080.00` | `0.40` | `4,850.00` | `1,940.00` | `+140.00` | `VERIFIED` |
| RCC `M25` (`m³`) | `1.74` | `9,200.00` | `16,008.00` | `1.74` | `6,665.40` | `11,597.80` | `+4,410.20` | **`RATE-HIGH`** (`+38.03%`) |
| Formwork (`m²`) | `6.90` | `500.00` | `3,450.00` | `6.90` | `480.00` | `3,312.00` | `+138.00` | `VERIFIED` |
| TMT Steel (`kg`) | `81.86` | `88.00` | `7,203.68` | `81.86` | `84.00` | `6,876.24` | `+327.44` | `VERIFIED` |
| Steel Wastage & Wire (`LS`) | `1.00` | `2,500.00` | `2,500.00` | `0.00` | `0.00` | `0.00` | `+2,500.00` | **`DUP-ITEM`** (Overlapping) |
| Brickwork `230mm` (`m³`) | `10.93` | `6,400.00` | `70,952.00` | `8.95` | `6,200.00` | `55,490.00` | `+15,462.00` | **`QTY-OVER`** (`+22.12%`) + **`ARITH-ERR`** (`+₹1,000`) |
| Plaster `12mm` (`m²`) | `89.52` | `325.00` | `29,094.00` | `82.22` | `310.00` | `25,488.20` | `+3,605.80` | **`QTY-OVER`** (`+8.88%`, un-deducted openings) |
| Anti-Termite & DPC | *Omitted* | — | `0.00` | *Flagged* | — | *Checklist* | — | **`MISSING-SCOPE`** (`Checklist #2, #5`) |
| **TOTAL (Excl. GST)** | — | — | **`₹1,38,327.78`** | — | — | **`₹1,11,301.84`** | **`+₹27,025.94`** | **All checks verified exact** |
