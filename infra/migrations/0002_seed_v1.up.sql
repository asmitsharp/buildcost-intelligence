-- ==========================================
-- BuildCost Intelligence V1 Seed Data (Idempotent)
-- 1. Billing Settings (DEC-01 Slabs, DEC-03 GST Toggle, DEC-04 Razorpay)
-- 2. 5 Launch Cities (DEC-02: Varanasi, Lucknow, Patna, Delhi, Gurgaon)
-- 3. Canonical 15-Division WBS Catalog
-- 4. Core Construction Materials
-- 5. Initial 5-City Rate References
-- ==========================================

INSERT INTO billing_settings (
    id, is_active, gst_enabled, company_legal_name, company_gstin,
    company_state_code, default_sac_code, gst_rate_pct, pricing_slabs_json
) VALUES (
    '00000000-0000-0000-0002-000000000001',
    TRUE,
    FALSE,
    'BuildCost Intelligence',
    NULL,
    '09',
    '998349',
    18.00,
    '{
      "UP_TO_1500": {
        "max_sqft": 1500,
        "TIER_1_RATE_SCOPE": "1299.00",
        "TIER_2_ARCH_QTY": "2499.00",
        "TIER_3_FULL_BBS": "3499.00",
        "SERVICE_2A_ARCH": "2999.00",
        "SERVICE_2B_FULL": "3999.00"
      },
      "1501_TO_3000": {
        "min_sqft": 1501,
        "max_sqft": 3000,
        "TIER_1_RATE_SCOPE": "1799.00",
        "TIER_2_ARCH_QTY": "3499.00",
        "TIER_3_FULL_BBS": "4999.00",
        "SERVICE_2A_ARCH": "4299.00",
        "SERVICE_2B_FULL": "5499.00"
      },
      "3001_TO_5000": {
        "min_sqft": 3001,
        "max_sqft": 5000,
        "TIER_1_RATE_SCOPE": "2499.00",
        "TIER_2_ARCH_QTY": "4999.00",
        "TIER_3_FULL_BBS": "6999.00",
        "SERVICE_2A_ARCH": "5999.00",
        "SERVICE_2B_FULL": "7499.00"
      },
      "ABOVE_5000": {
        "min_sqft": 5001,
        "custom_required": false,
        "base_tier_ref": "3001_TO_5000",
        "incremental_per_sqft_inr": "1.50"
      }
    }'::jsonb
) ON CONFLICT (id) DO NOTHING;

-- 5 Launch Cities
INSERT INTO locations (id, city, state, state_code, pin_prefix, governing_sor, seismic_zone, cpwd_cost_index, is_active_launch) VALUES
('00000000-0000-0000-0001-000000000001', 'Varanasi', 'Uttar Pradesh', '09', '221', 'UPPWD_SOR', 'ZONE_III', 0.9400, TRUE),
('00000000-0000-0000-0001-000000000002', 'Lucknow', 'Uttar Pradesh', '09', '226', 'UPPWD_SOR', 'ZONE_III', 0.9700, TRUE),
('00000000-0000-0000-0001-000000000003', 'Patna', 'Bihar', '10', '800', 'BIHAR_BCD_SOR', 'ZONE_IV', 0.9600, TRUE),
('00000000-0000-0000-0001-000000000004', 'Delhi', 'Delhi', '07', '110', 'CPWD_DSR', 'ZONE_IV', 1.0000, TRUE),
('00000000-0000-0000-0001-000000000005', 'Gurgaon', 'Haryana', '06', '122', 'HARYANA_HSR', 'ZONE_IV', 1.0400, TRUE)
ON CONFLICT (city, state) DO NOTHING;

-- Canonical 15-Division WBS Catalog
INSERT INTO wbs_catalog (code, division_code, division_name, standard_title, canonical_unit, is1200_part, rule_code, is_active) VALUES
('WBS-01.01', 'DIV-01', 'Site Preparation & Anti-Termite', 'Site clearing and vegetation removal', 'm2', 'Part 1', 'IS1200.P1.CLEAR', TRUE),
('WBS-01.03', 'DIV-01', 'Site Preparation & Anti-Termite', 'Pre-construction anti-termite chemical treatment', 'm2', 'Part 1', 'IS1200.P1.TERMITE', TRUE),
('WBS-02.01', 'DIV-02', 'Earthwork', 'Earthwork excavation in foundation trenches <= 1.5m lift', 'm3', 'Part 1', 'IS1200.P1.EXCAVATION', TRUE),
('WBS-02.02', 'DIV-02', 'Earthwork', 'Extra lift earthwork excavation beyond 1.5m depth', 'm3', 'Part 1', 'IS1200.P1.EXTRA_LIFT', TRUE),
('WBS-02.03', 'DIV-02', 'Earthwork', 'Backfilling excavated earth in trenches & sides of foundations', 'm3', 'Part 1', 'IS1200.P1.BACKFILL', TRUE),
('WBS-02.04', 'DIV-02', 'Earthwork', 'Surplus excavated earth disposal beyond initial 50m lead', 'm3', 'Part 1', 'IS1200.P1.DISPOSAL', TRUE),
('WBS-03.01', 'DIV-03', 'Plain Cement Concrete (PCC)', 'PCC 1:4:8 (40mm nominal aggregate) leveling course', 'm3', 'Part 2', 'IS1200.P2.PCC', TRUE),
('WBS-04.01', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M25 Design Mix in isolated/combined footings', 'm3', 'Part 2', 'IS1200.P2.FOOTING', TRUE),
('WBS-04.02', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M25 Design Mix in columns and pedestals', 'm3', 'Part 2', 'IS1200.P2.COLUMN', TRUE),
('WBS-04.03', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M20/M25 in plinth beams and tie beams', 'm3', 'Part 2', 'IS1200.P2.BEAM', TRUE),
('WBS-04.04', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M20 Nominal Mix in lintels, bands and chajjas', 'm3', 'Part 2', 'IS1200.P2.LINTEL', TRUE),
('WBS-04.05', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M20/M25 in roof slabs and beams', 'm3', 'Part 2', 'IS1200.P2.SLAB', TRUE),
('WBS-04.06', 'DIV-04', 'Reinforced Cement Concrete (RCC)', 'RCC M20/M25 in staircase waist slab and steps', 'm3', 'Part 2', 'IS1200.P2.STAIR', TRUE),
('WBS-05.01', 'DIV-05', 'Formwork / Centering & Shuttering', 'Centering and shuttering for footings and plinth beams', 'm2', 'Part 5', 'IS1200.P5.FOOTING', TRUE),
('WBS-05.02', 'DIV-05', 'Formwork / Centering & Shuttering', 'Centering and shuttering for columns', 'm2', 'Part 5', 'IS1200.P5.COLUMN', TRUE),
('WBS-05.03', 'DIV-05', 'Formwork / Centering & Shuttering', 'Centering and shuttering for beams and slabs', 'm2', 'Part 5', 'IS1200.P5.SLAB_BEAM', TRUE),
('WBS-06.01', 'DIV-06', 'Reinforcement Steel (TMT)', 'TMT Fe 500D/550D reinforcement steel cutting, bending & tying', 'kg', 'Part 8', 'IS1200.P8.BBS', TRUE),
('WBS-06.03', 'DIV-06', 'Reinforcement Steel (TMT)', 'Indicative structural reinforcement allowance (when BBS absent)', 'kg', 'Part 8', 'IS1200.P8.INDICATIVE', TRUE),
('WBS-07.01', 'DIV-07', 'Masonry & Partition Walls', '230mm Brick masonry in cement mortar 1:6 in superstructure', 'm3', 'Part 3', 'IS1200.P3.FULL_BRICK', TRUE),
('WBS-07.02', 'DIV-07', 'Masonry & Partition Walls', '115mm Half-brick partition masonry in cement mortar 1:4', 'm2', 'Part 3', 'IS1200.P3.HALF_BRICK', TRUE),
('WBS-07.03', 'DIV-07', 'Masonry & Partition Walls', '200mm AAC block masonry in polymer modified adhesive', 'm3', 'Part 3', 'IS1200.P3.AAC_BLOCK', TRUE),
('WBS-08.01', 'DIV-08', 'Waterproofing & DPC', '40mm Damp Proof Course (DPC) 1:2:4 with waterproofing compound', 'm2', 'Part 2', 'IS1200.P2.DPC', TRUE),
('WBS-08.02', 'DIV-08', 'Waterproofing & DPC', 'Sunken toilet & terrace chemical / brick-bat waterproofing', 'm2', 'Part 11', 'IS1200.P11.WP', TRUE),
('WBS-09.01', 'DIV-09', 'Plastering, Punning & Pointing', '12mm Internal cement plaster CM 1:6', 'm2', 'Part 12', 'IS1200.P12.INT_PLASTER', TRUE),
('WBS-09.02', 'DIV-09', 'Plastering, Punning & Pointing', '15mm/20mm External cement plaster CM 1:4', 'm2', 'Part 12', 'IS1200.P12.EXT_PLASTER', TRUE),
('WBS-10.02', 'DIV-10', 'Flooring, Skirting & Dado', 'Vitrified tile flooring (600x600mm) over 20mm CM 1:4 bed', 'm2', 'Part 11', 'IS1200.P11.TILING', TRUE),
('WBS-10.03', 'DIV-10', 'Flooring, Skirting & Dado', 'Vitrified tile skirting 100mm height', 'rm', 'Part 11', 'IS1200.P11.SKIRTING', TRUE),
('WBS-11.01', 'DIV-11', 'Doors, Windows, Grills & Hardware', 'Doors, windows, frames, glazing and MS safety grills', 'm2', 'Part 14', 'IS1200.P14.OPENINGS', TRUE),
('WBS-12.02', 'DIV-12', 'Painting & Surface Finishes', 'Internal acrylic putty, primer and two coats emulsion paint', 'm2', 'Part 13', 'IS1200.P13.INT_PAINT', TRUE),
('WBS-12.03', 'DIV-12', 'Painting & Surface Finishes', 'External weatherproof primer and two coats exterior emulsion', 'm2', 'Part 13', 'IS1200.P13.EXT_PAINT', TRUE),
('WBS-12.04', 'DIV-12', 'Painting & Surface Finishes', 'Synthetic enamel painting on wood/steel doors and windows', 'm2', 'Part 15', 'IS1200.P15.ENAMEL', TRUE),
('WBS-13.01', 'DIV-13', 'Plumbing & Sanitary Works', 'Concealed CPVC/SWR plumbing, drainage & sanitary fixtures', 'Point', 'Part 19', 'IS1200.P19.PLUMBING', TRUE),
('WBS-14.01', 'DIV-14', 'Electrical Works', 'Concealed PVC conduits, FRLS wiring, DB/RCCB & modular switches', 'Point', 'Industry', 'IND.ELEC.POINTS', TRUE),
('WBS-15.01', 'DIV-15', 'External Works & Misc Allowances', 'Compound wall, plinth protection, rainwater harvesting & misc', 'LS', 'Part 1', 'IS1200.P1.EXTERNAL', TRUE)
ON CONFLICT (code) DO NOTHING;

-- Core Materials
INSERT INTO materials (id, code, name, category, canonical_unit, volatility_tier) VALUES
('00000000-0000-0000-0003-000000000001', 'MAT-CEM-OPC53', 'Cement OPC 53 / PPC Structural Grade', 'BINDER', 'kg', 'HIGH'),
('00000000-0000-0000-0003-000000000002', 'MAT-STEEL-FE500D', 'TMT Reinforcement Steel Fe 500D', 'STEEL', 'kg', 'HIGH'),
('00000000-0000-0000-0003-000000000003', 'MAT-SAND-RIVER', 'Coarse River Sand (Morang / Sone)', 'AGGREGATE', 'm3', 'MEDIUM'),
('00000000-0000-0000-0003-000000000004', 'MAT-SAND-MSAND', 'Crushed Stone M-Sand (Zone II)', 'AGGREGATE', 'm3', 'MEDIUM'),
('00000000-0000-0000-0003-000000000005', 'MAT-AGG-20MM', 'Graded Crushed Stone Aggregate 20mm', 'AGGREGATE', 'm3', 'MEDIUM'),
('00000000-0000-0000-0003-000000000006', 'MAT-AGG-40MM', 'Crushed Stone Aggregate 40mm', 'AGGREGATE', 'm3', 'MEDIUM'),
('00000000-0000-0000-0003-000000000007', 'MAT-BRICK-CLAY', 'First Class Clay Burnt Bricks', 'MASONRY', 'Nos', 'MEDIUM'),
('00000000-0000-0000-0003-000000000008', 'MAT-AAC-200', 'AAC Autoclaved Aerated Concrete Block (600x200x200)', 'MASONRY', 'Nos', 'MEDIUM'),
('00000000-0000-0000-0003-000000000009', 'MAT-TILE-VITRIFIED', 'Double-Charge Vitrified Floor Tiles', 'FINISHING', 'm2', 'MEDIUM')
ON CONFLICT (code) DO NOTHING;

-- Baseline 5-City Benchmark Rates (Excl. GST, Dated Seed Baseline 2026-11-01)
INSERT INTO rate_references (id, location_id, material_id, wbs_code, resource_type, item_name, specification, unit, rate_inr, gst_included, source_type, source_detail, effective_date, is_active) VALUES
-- Varanasi (0001)
('00000000-0000-0000-0004-000000000101', '00000000-0000-0000-0001-000000000001', '00000000-0000-0000-0003-000000000001', NULL, 'MATERIAL', 'Cement (per kg)', 'OPC/PPC 50kg bag @ Rs 365', 'kg', 7.30, FALSE, 'VERIFIED_DEALER_QUOTE', 'Varanasi Market Baseline', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000102', '00000000-0000-0000-0001-000000000001', '00000000-0000-0000-0003-000000000002', 'WBS-06.01', 'COMPOSITE_ITEM', 'TMT Steel Fe 500D Cut/Bent/Tied', 'Supply + fabrication', 'kg', 80.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Varanasi + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000103', '00000000-0000-0000-0001-000000000001', NULL, 'WBS-04.01', 'COMPOSITE_ITEM', 'RCC M25 Design Mix', 'Site/RMC excl. steel & shuttering', 'm3', 6250.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Varanasi + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000104', '00000000-0000-0000-0001-000000000001', NULL, 'WBS-07.01', 'COMPOSITE_ITEM', '230mm Brick Masonry CM 1:6', 'Red clay brick + Morang sand', 'm3', 5650.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Varanasi + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000105', '00000000-0000-0000-0001-000000000001', NULL, 'WBS-09.01', 'COMPOSITE_ITEM', '12mm Internal Plaster CM 1:6', 'Morang sand plaster', 'm2', 280.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Varanasi + Local Market', '2026-11-01', TRUE),
-- Lucknow (0002)
('00000000-0000-0000-0004-000000000201', '00000000-0000-0000-0001-000000000002', '00000000-0000-0000-0003-000000000001', NULL, 'MATERIAL', 'Cement (per kg)', 'OPC/PPC 50kg bag @ Rs 370', 'kg', 7.40, FALSE, 'VERIFIED_DEALER_QUOTE', 'Lucknow Market Baseline', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000202', '00000000-0000-0000-0001-000000000002', '00000000-0000-0000-0003-000000000002', 'WBS-06.01', 'COMPOSITE_ITEM', 'TMT Steel Fe 500D Cut/Bent/Tied', 'Supply + fabrication', 'kg', 81.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Lucknow + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000203', '00000000-0000-0000-0001-000000000002', NULL, 'WBS-04.01', 'COMPOSITE_ITEM', 'RCC M25 Design Mix', 'Site/RMC excl. steel & shuttering', 'm3', 6450.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Lucknow + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000204', '00000000-0000-0000-0001-000000000002', NULL, 'WBS-07.01', 'COMPOSITE_ITEM', '230mm Brick Masonry CM 1:6', 'Red clay brick + Morang sand', 'm3', 5850.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Lucknow + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000205', '00000000-0000-0000-0001-000000000002', NULL, 'WBS-09.01', 'COMPOSITE_ITEM', '12mm Internal Plaster CM 1:6', 'Morang sand plaster', 'm2', 295.00, FALSE, 'STATE_PWD_SOR', 'UPPWD Lucknow + Local Market', '2026-11-01', TRUE),
-- Patna (0003)
('00000000-0000-0000-0004-000000000301', '00000000-0000-0000-0001-000000000003', '00000000-0000-0000-0003-000000000001', NULL, 'MATERIAL', 'Cement (per kg)', 'OPC/PPC 50kg bag @ Rs 375', 'kg', 7.50, FALSE, 'VERIFIED_DEALER_QUOTE', 'Patna Market Baseline', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000302', '00000000-0000-0000-0001-000000000003', '00000000-0000-0000-0003-000000000002', 'WBS-06.01', 'COMPOSITE_ITEM', 'TMT Steel Fe 500D Cut/Bent/Tied', 'Seismic Zone IV Fe500D', 'kg', 82.00, FALSE, 'STATE_PWD_SOR', 'Bihar BCD SOR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000303', '00000000-0000-0000-0001-000000000003', NULL, 'WBS-04.01', 'COMPOSITE_ITEM', 'RCC M25 Design Mix', 'Site/RMC excl. steel & shuttering', 'm3', 6400.00, FALSE, 'STATE_PWD_SOR', 'Bihar BCD SOR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000304', '00000000-0000-0000-0001-000000000003', NULL, 'WBS-07.01', 'COMPOSITE_ITEM', '230mm Brick Masonry CM 1:6', 'Red clay brick + Sone sand', 'm3', 5750.00, FALSE, 'STATE_PWD_SOR', 'Bihar BCD SOR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000305', '00000000-0000-0000-0001-000000000003', NULL, 'WBS-09.01', 'COMPOSITE_ITEM', '12mm Internal Plaster CM 1:6', 'Sone sand plaster', 'm2', 290.00, FALSE, 'STATE_PWD_SOR', 'Bihar BCD SOR + Local Market', '2026-11-01', TRUE),
-- Delhi (0004)
('00000000-0000-0000-0004-000000000401', '00000000-0000-0000-0001-000000000004', '00000000-0000-0000-0003-000000000001', NULL, 'MATERIAL', 'Cement (per kg)', 'OPC/PPC 50kg bag @ Rs 380', 'kg', 7.60, FALSE, 'CPWD_DSR', 'Delhi CPWD DSR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000402', '00000000-0000-0000-0001-000000000004', '00000000-0000-0000-0003-000000000002', 'WBS-06.01', 'COMPOSITE_ITEM', 'TMT Steel Fe 500D Cut/Bent/Tied', 'NCR Seismic Zone IV Fe500D', 'kg', 84.00, FALSE, 'CPWD_DSR', 'Delhi CPWD DSR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000403', '00000000-0000-0000-0001-000000000004', NULL, 'WBS-04.01', 'COMPOSITE_ITEM', 'RCC M25 Design Mix', 'RMC M25 pump/place excl. steel', 'm3', 6800.00, FALSE, 'CPWD_DSR', 'Delhi CPWD DSR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000404', '00000000-0000-0000-0001-000000000004', NULL, 'WBS-07.01', 'COMPOSITE_ITEM', '230mm Brick Masonry CM 1:6', 'Clay brick / M-Sand baseline', 'm3', 6250.00, FALSE, 'CPWD_DSR', 'Delhi CPWD DSR + Local Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000405', '00000000-0000-0000-0001-000000000004', NULL, 'WBS-09.01', 'COMPOSITE_ITEM', '12mm Internal Plaster CM 1:6', 'CPWD Delhi NCR baseline', 'm2', 315.00, FALSE, 'CPWD_DSR', 'Delhi CPWD DSR + Local Market', '2026-11-01', TRUE),
-- Gurgaon (0005)
('00000000-0000-0000-0004-000000000501', '00000000-0000-0000-0001-000000000005', '00000000-0000-0000-0003-000000000001', NULL, 'MATERIAL', 'Cement (per kg)', 'OPC/PPC 50kg bag @ Rs 385', 'kg', 7.70, FALSE, 'VERIFIED_DEALER_QUOTE', 'Gurgaon Market Baseline', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000502', '00000000-0000-0000-0001-000000000005', '00000000-0000-0000-0003-000000000002', 'WBS-06.01', 'COMPOSITE_ITEM', 'TMT Steel Fe 500D Cut/Bent/Tied', 'NCR Seismic Zone IV Fe500D', 'kg', 85.00, FALSE, 'STATE_PWD_SOR', 'Haryana HSR + NCR Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000503', '00000000-0000-0000-0001-000000000005', NULL, 'WBS-04.01', 'COMPOSITE_ITEM', 'RCC M25 Design Mix', 'RMC M25 pump/place excl. steel', 'm3', 6950.00, FALSE, 'STATE_PWD_SOR', 'Haryana HSR + NCR Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000504', '00000000-0000-0000-0001-000000000005', NULL, 'WBS-07.01', 'COMPOSITE_ITEM', '230mm Brick Masonry CM 1:6', 'Clay brick / M-Sand baseline', 'm3', 6350.00, FALSE, 'STATE_PWD_SOR', 'Haryana HSR + NCR Market', '2026-11-01', TRUE),
('00000000-0000-0000-0004-000000000505', '00000000-0000-0000-0001-000000000005', NULL, 'WBS-09.01', 'COMPOSITE_ITEM', '12mm Internal Plaster CM 1:6', 'NCR market baseline', 'm2', 320.00, FALSE, 'STATE_PWD_SOR', 'Haryana HSR + NCR Market', '2026-11-01', TRUE)
ON CONFLICT (id) DO NOTHING;
