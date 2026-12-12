-- 0003_market_index_and_invoicing.up.sql
-- Adds 5-city estimated material price index history, Razorpay orders/invoices, and support tickets.

CREATE TABLE IF NOT EXISTS material_price_history (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city            TEXT NOT NULL,
    material_code   TEXT NOT NULL,
    material_name   TEXT NOT NULL,
    specification   TEXT NOT NULL,
    unit            TEXT NOT NULL,
    low_inr         NUMERIC(14,2) NOT NULL CHECK (low_inr >= 0),
    median_inr      NUMERIC(14,2) NOT NULL CHECK (median_inr >= 0),
    high_inr        NUMERIC(14,2) NOT NULL CHECK (high_inr >= 0),
    prev_7d_inr     NUMERIC(14,2) NOT NULL CHECK (prev_7d_inr >= 0),
    delta_7d_pct    NUMERIC(8,2) NOT NULL DEFAULT 0.00,
    volatility_tier TEXT NOT NULL CHECK (volatility_tier IN ('HIGH', 'MEDIUM', 'LOW')),
    sample_count    INT NOT NULL DEFAULT 1,
    source_summary  TEXT NOT NULL,
    sparkline_json  JSONB NOT NULL DEFAULT '[]'::jsonb,
    captured_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_market_history_city_code_time
    ON material_price_history (city, material_code, captured_at DESC);

CREATE TABLE IF NOT EXISTS support_tickets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    category    TEXT NOT NULL,
    subject     TEXT NOT NULL,
    message     TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'OPEN',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed initial estimated retail market references for the 5 launch cities (DEC-02)
-- All values represent indicative retail bands (not binding dealer quotes).
INSERT INTO material_price_history
    (city, material_code, material_name, specification, unit, low_inr, median_inr, high_inr, prev_7d_inr, delta_7d_pct, volatility_tier, sample_count, source_summary, sparkline_json)
VALUES
    -- Varanasi
    ('Varanasi', 'MAT-CEM-50', 'OPC 43 / PPC Cement', '50 kg bag (UltraTech / ACC / Prism indicative)', 'Bag', 370.00, 385.00, 405.00, 380.00, 1.32, 'HIGH', 6, 'UP retail aggregator median', '[376,378,380,382,381,384,385]'),
    ('Varanasi', 'MAT-TMT-500D', 'TMT Steel Bar Fe500D', '12mm / 16mm IS 1786 retail bundle', 'kg', 61.50, 64.00, 67.50, 65.20, -1.84, 'HIGH', 6, 'Eastern UP steel mandi index', '[65.5,65.2,64.8,64.5,64.4,64.1,64.0]'),
    ('Varanasi', 'MAT-SAND-RIV', 'Coarse River Sand (Morrum)', 'Zone II washed river sand (per cft)', 'cft', 58.00, 64.00, 72.00, 62.00, 3.23, 'HIGH', 5, 'Sonbhadra/Varanasi retail band', '[61,62,62,63,63,64,64]'),
    ('Varanasi', 'MAT-AGG-20', '20mm Crushed Stone Aggregate', 'Hard granite/quartzite graded ballast', 'cft', 52.00, 56.00, 62.00, 56.00, 0.00, 'MEDIUM', 5, 'UPPWD / Mirzapur crusher index', '[56,56,55,56,56,56,56]'),
    ('Varanasi', 'MAT-BRK-CLAY', 'First-Class Clay Bricks', 'Kiln-burnt Class-A modular/traditional', '1000 Nos', 7400.00, 7900.00, 8600.00, 7800.00, 1.28, 'MEDIUM', 5, 'Varanasi brick kiln composite', '[7750,7800,7800,7850,7850,7900,7900]'),
    ('Varanasi', 'MAT-AAC-200', 'AAC Block 200mm', '600x200x200mm IS 2185 autoclave block', 'm3', 3850.00, 4150.00, 4450.00, 4100.00, 1.22, 'MEDIUM', 4, 'Eastern UP AAC dealer composite', '[4080,4100,4100,4120,4120,4140,4150]'),
    ('Varanasi', 'MAT-TILE-VIT', 'Vitrified Floor Tiles (GVT)', '600x600mm double-charge / GVT standard', 'sq ft', 48.00, 58.00, 74.00, 58.00, 0.00, 'LOW', 5, 'Retail showroom median band', '[58,58,58,58,58,58,58]'),

    -- Patna
    ('Patna', 'MAT-CEM-50', 'OPC 43 / PPC Cement', '50 kg bag (UltraTech / Dalmia / ACC indicative)', 'Bag', 380.00, 395.00, 415.00, 390.00, 1.28, 'HIGH', 6, 'Bihar retail aggregator median', '[388,390,390,392,394,394,395]'),
    ('Patna', 'MAT-TMT-500D', 'TMT Steel Bar Fe500D', '12mm / 16mm IS 1786 retail bundle', 'kg', 62.50, 65.50, 69.00, 66.50, -1.50, 'HIGH', 6, 'Patna steel market composite', '[66.8,66.5,66.2,66.0,65.8,65.6,65.5]'),
    ('Patna', 'MAT-SAND-RIV', 'Coarse River Sand (Sone)', 'Zone II Sone river sand (per cft)', 'cft', 60.00, 68.00, 76.00, 65.00, 4.62, 'HIGH', 5, 'Patna/Bihta ghat retail band', '[64,65,66,66,67,67,68]'),
    ('Patna', 'MAT-AGG-20', '20mm Crushed Stone Aggregate', 'Pakur/Sheikhpura black stone chips', 'cft', 58.00, 64.00, 70.00, 63.00, 1.59, 'MEDIUM', 5, 'Bihar BCD / crusher retail band', '[62,63,63,63,64,64,64]'),
    ('Patna', 'MAT-BRK-CLAY', 'First-Class Clay Bricks', 'Kiln-burnt Class-A 10-inch brick', '1000 Nos', 8200.00, 8800.00, 9500.00, 8700.00, 1.15, 'MEDIUM', 5, 'Patna suburban kiln composite', '[8650,8700,8700,8750,8750,8800,8800]'),
    ('Patna', 'MAT-AAC-200', 'AAC Block 200mm', '600x200x200mm IS 2185 autoclave block', 'm3', 4050.00, 4350.00, 4650.00, 4300.00, 1.16, 'MEDIUM', 4, 'Patna AAC distributor band', '[4280,4300,4310,4320,4330,4340,4350]'),
    ('Patna', 'MAT-TILE-VIT', 'Vitrified Floor Tiles (GVT)', '600x600mm double-charge / GVT standard', 'sq ft', 50.00, 60.00, 78.00, 60.00, 0.00, 'LOW', 5, 'Patna retail tile index', '[60,60,60,60,60,60,60]'),

    -- Lucknow
    ('Lucknow', 'MAT-CEM-50', 'OPC 43 / PPC Cement', '50 kg bag (UltraTech / Birla / ACC indicative)', 'Bag', 375.00, 390.00, 410.00, 385.00, 1.30, 'HIGH', 6, 'Central UP retail aggregator', '[384,385,386,387,388,389,390]'),
    ('Lucknow', 'MAT-TMT-500D', 'TMT Steel Bar Fe500D', '12mm / 16mm IS 1786 retail bundle', 'kg', 62.00, 64.50, 68.00, 65.50, -1.53, 'HIGH', 6, 'Lucknow steel dealer median', '[65.8,65.5,65.1,64.9,64.7,64.6,64.5]'),
    ('Lucknow', 'MAT-SAND-RIV', 'Coarse River Sand (Morrum)', 'Zone II Banda/Hamirpur morrum (per cft)', 'cft', 62.00, 69.00, 76.00, 67.00, 2.99, 'HIGH', 5, 'Lucknow retail morrum band', '[66,67,67,68,68,69,69]'),
    ('Lucknow', 'MAT-AGG-20', '20mm Crushed Stone Aggregate', 'Hard granite/quartzite graded ballast', 'cft', 55.00, 60.00, 66.00, 60.00, 0.00, 'MEDIUM', 5, 'UPPWD / Jhansi ballast index', '[60,60,60,60,60,60,60]'),
    ('Lucknow', 'MAT-BRK-CLAY', 'First-Class Clay Bricks', 'Kiln-burnt Class-A brick', '1000 Nos', 7600.00, 8200.00, 8900.00, 8100.00, 1.23, 'MEDIUM', 5, 'Lucknow/Barabanki kiln median', '[8050,8100,8120,8150,8180,8190,8200]'),
    ('Lucknow', 'MAT-AAC-200', 'AAC Block 200mm', '600x200x200mm IS 2185 autoclave block', 'm3', 3800.00, 4100.00, 4400.00, 4050.00, 1.23, 'MEDIUM', 4, 'Lucknow AAC supply composite', '[4030,4050,4060,4070,4080,4090,4100]'),
    ('Lucknow', 'MAT-TILE-VIT', 'Vitrified Floor Tiles (GVT)', '600x600mm double-charge / GVT standard', 'sq ft', 50.00, 62.00, 80.00, 62.00, 0.00, 'LOW', 5, 'Lucknow showroom median band', '[62,62,62,62,62,62,62]'),

    -- Delhi
    ('Delhi', 'MAT-CEM-50', 'OPC 43 / PPC Cement', '50 kg bag (UltraTech / JK / Ambuja indicative)', 'Bag', 385.00, 405.00, 425.00, 400.00, 1.25, 'HIGH', 7, 'Delhi NCR dealer composite', '[398,400,401,402,403,404,405]'),
    ('Delhi', 'MAT-TMT-500D', 'TMT Steel Bar Fe500D', '12mm / 16mm IS 1786 retail bundle', 'kg', 63.00, 66.00, 70.00, 67.20, -1.79, 'HIGH', 7, 'Naraina/NCR steel index', '[67.5,67.2,66.9,66.6,66.4,66.2,66.0]'),
    ('Delhi', 'MAT-SAND-RIV', 'Coarse River Sand (Badarpur/Yamuna)', 'Zone II washed coarse sand (per cft)', 'cft', 66.00, 74.00, 84.00, 72.00, 2.78, 'HIGH', 6, 'Delhi NCR building material band', '[71,72,72,73,73,74,74]'),
    ('Delhi', 'MAT-AGG-20', '20mm Crushed Stone Aggregate', 'Haryana/Rajasthan graded stone ballast', 'cft', 58.00, 63.00, 70.00, 63.00, 0.00, 'MEDIUM', 6, 'CPWD DSR / NCR retail band', '[63,63,63,63,63,63,63]'),
    ('Delhi', 'MAT-BRK-CLAY', 'First-Class Clay Bricks', 'Kiln-burnt Class-A brick (NCR supply)', '1000 Nos', 8600.00, 9200.00, 9900.00, 9100.00, 1.10, 'MEDIUM', 5, 'NCR perimeter kiln composite', '[9050,9100,9120,9140,9160,9180,9200]'),
    ('Delhi', 'MAT-AAC-200', 'AAC Block 200mm', '600x200x200mm IS 2185 autoclave block', 'm3', 3950.00, 4250.00, 4600.00, 4200.00, 1.19, 'MEDIUM', 5, 'NCR AAC factory-direct band', '[4180,4200,4210,4220,4230,4240,4250]'),
    ('Delhi', 'MAT-TILE-VIT', 'Vitrified Floor Tiles (GVT)', '600x600mm double-charge / GVT standard', 'sq ft', 55.00, 68.00, 88.00, 68.00, 0.00, 'LOW', 6, 'Delhi retail showroom band', '[68,68,68,68,68,68,68]'),

    -- Gurgaon
    ('Gurgaon', 'MAT-CEM-50', 'OPC 43 / PPC Cement', '50 kg bag (UltraTech / Ambuja / Shree indicative)', 'Bag', 390.00, 410.00, 430.00, 405.00, 1.23, 'HIGH', 7, 'Gurgaon retail aggregator', '[402,405,406,407,408,409,410]'),
    ('Gurgaon', 'MAT-TMT-500D', 'TMT Steel Bar Fe500D', '12mm / 16mm IS 1786 retail bundle', 'kg', 63.50, 66.50, 70.50, 67.50, -1.48, 'HIGH', 7, 'Gurgaon/Manesar steel index', '[67.8,67.5,67.2,67.0,66.8,66.6,66.5]'),
    ('Gurgaon', 'MAT-SAND-RIV', 'Coarse River Sand / Washed M-Sand', 'Zone II coarse sand (per cft)', 'cft', 68.00, 76.00, 86.00, 74.00, 2.70, 'HIGH', 6, 'Gurgaon/Sohna retail band', '[73,74,74,75,75,76,76]'),
    ('Gurgaon', 'MAT-AGG-20', '20mm Crushed Stone Aggregate', 'Aravalli/Rajasthan graded ballast', 'cft', 60.00, 65.00, 72.00, 65.00, 0.00, 'MEDIUM', 6, 'Haryana HSR / Gurgaon band', '[65,65,65,65,65,65,65]'),
    ('Gurgaon', 'MAT-BRK-CLAY', 'First-Class Clay Bricks', 'Kiln-burnt Class-A brick (Jhajjar/Sohna)', '1000 Nos', 8800.00, 9500.00, 10200.00, 9400.00, 1.06, 'MEDIUM', 5, 'Jhajjar/Sohna kiln composite', '[9350,9400,9420,9440,9460,9480,9500]'),
    ('Gurgaon', 'MAT-AAC-200', 'AAC Block 200mm', '600x200x200mm IS 2185 autoclave block', 'm3', 4000.00, 4300.00, 4650.00, 4250.00, 1.18, 'MEDIUM', 5, 'Gurgaon AAC distributor band', '[4230,4250,4260,4270,4280,4290,4300]'),
    ('Gurgaon', 'MAT-TILE-VIT', 'Vitrified Floor Tiles (GVT)', '600x600mm double-charge / GVT standard', 'sq ft', 58.00, 72.00, 92.00, 72.00, 0.00, 'LOW', 6, 'Gurgaon retail showroom band', '[72,72,72,72,72,72,72]');
