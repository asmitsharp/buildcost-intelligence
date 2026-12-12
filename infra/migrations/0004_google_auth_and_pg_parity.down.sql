-- 0004_google_auth_and_pg_parity.down.sql
DROP TABLE IF EXISTS project_invoices;
DROP SEQUENCE IF EXISTS project_invoice_seq;
DROP TABLE IF EXISTS razorpay_orders;
DROP TABLE IF EXISTS project_reports;
DROP TABLE IF EXISTS project_staging_records;

ALTER TABLE projects
    DROP COLUMN IF EXISTS delivered_at,
    DROP COLUMN IF EXISTS contractor_items_json,
    DROP COLUMN IF EXISTS latest_gate_json,
    DROP COLUMN IF EXISTS precheck_result_json,
    DROP COLUMN IF EXISTS latest_quote_json,
    DROP COLUMN IF EXISTS state_code,
    DROP COLUMN IF EXISTS owner_user_id;

DROP TABLE IF EXISTS user_sessions;

ALTER TABLE users
    DROP COLUMN IF EXISTS avatar_url,
    DROP COLUMN IF EXISTS google_sub;
