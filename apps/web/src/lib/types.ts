export type BrassMode = "" | "VOLUME" | "SURFACE";

export interface Location {
  id: string;
  city: string;
  state: string;
  state_code: string;
  pin_prefix: string;
  governing_sor: string;
  seismic_zone: string;
  cpwd_cost_index: string;
  is_active_launch: boolean;
}

export interface QuoteBreakdown {
  area_slab: string;
  tier: string;
  base_fee_inr: string;
  gst_applied: boolean;
  document_kind: "BILL_OF_SUPPLY" | "TAX_INVOICE";
  sac_code?: string;
  gst_rate_pct: string;
  cgst_inr: string;
  sgst_inr: string;
  igst_inr: string;
  total_gst_inr: string;
  total_fee_inr: string;
}

export interface PrecheckResult {
  passed: boolean;
  assigned_tier?: string;
  defects?: { revision_id: string; filename: string; reason: string }[];
  needs_scale_calibration: boolean;
  scope_summary: string;
}

export interface AuditFinding {
  rule_id: string;
  finding_code: string;
  severity: "CRITICAL" | "HIGH" | "MEDIUM" | "LOW" | "VERIFIED";
  contractor_item_id?: string;
  assessed_item_id?: string;
  financial_impact_inr: string;
  explanation: string;
  contractor_question: string;
}

export interface GateResult {
  passed: boolean;
  checks_passed: Record<string, boolean>;
  blockers?: string[];
  snapshot_payload?: unknown;
  sha256_checksum?: string;
}

export interface ProjectRecord {
  id: string;
  project_code: string;
  city_name: string;
  state_name: string;
  state_code: string;
  pin_code: string;
  title: string;
  service: "SERVICE_1_AUDIT" | "SERVICE_2_ESTIMATE";
  assigned_tier: string;
  review_mode: string;
  status: string;
  building_type: string;
  floors_label: string;
  built_up_area_sqft: string;
  built_up_area_sqm: string;
  latest_quote?: QuoteBreakdown;
  precheck_result?: PrecheckResult;
  latest_gate?: GateResult;
  free_rerun_used?: boolean;
  created_at?: string;
}

export interface MarketQuote {
  id: string;
  city: string;
  material_code: string;
  material_name: string;
  specification: string;
  unit: string;
  low_inr: string;
  median_inr: string;
  high_inr: string;
  prev_7d_inr: string;
  delta_7d_pct: string;
  volatility_tier: "HIGH" | "MEDIUM" | "LOW";
  sample_count: number;
  source_summary: string;
  sparkline: string[];
  captured_at: string;
}

export interface RazorpayOrder {
  order_id: string;
  project_id: string;
  receipt: string;
  currency: string;
  amount_paise: number;
  amount_inr: string;
  key_id: string;
  mode: "TEST_SIMULATED" | "LIVE";
  quote: QuoteBreakdown;
}

export interface InvoiceRecord {
  id: string;
  project_id: string;
  project_code: string;
  invoice_number: string;
  document_kind: "BILL_OF_SUPPLY" | "TAX_INVOICE";
  company_name: string;
  company_gstin?: string;
  razorpay_order_id: string;
  razorpay_payment_id: string;
  quote: QuoteBreakdown;
  issued_at: string;
}

export interface SupportTicket {
  id: string;
  project_id: string;
  category: string;
  subject: string;
  message: string;
  status: string;
  created_at: string;
}

export interface DocumentRevisionRecord {
  id: string;
  document_id: string;
  project_id: string;
  revision_no: number;
  category: string;
  original_filename: string;
  mime_type: string;
  file_size_bytes: number;
  sha256_checksum: string;
  s3_object_key: string;
  is_readable: boolean;
  corrupt_reason?: string;
  has_vector_scale: boolean;
  calibration_px_per_m?: string;
  scale_confirmed_by?: string;
}

export interface StagingRecord {
  id: string;
  document_revision_id: string;
  record_kind: string;
  page_number?: number;
  source_sheet?: string;
  item_code: string;
  wbs_code: string;
  description: string;
  raw_unit: string;
  brass_mode?: BrassMode;
  quantity: string;
  rate_inr: string;
  stated_amount_inr: string;
  confidence_score: string;
  confirmation_reason?: string;
  review_status: "PENDING" | "AUTO_HIGH_CONFIDENCE" | "CUSTOMER_CONFIRMED" | "ADMIN_EDITED" | "REJECTED";
  review_actor?: string;
}

export interface ConfirmationDecision {
  record_id: string;
  reject?: boolean;
  wbs_code?: string;
  description?: string;
  raw_unit?: string;
  brass_mode?: BrassMode;
  quantity?: string;
  rate_inr?: string;
  stated_amount_inr?: string;
}

export interface BillingSettings {
  gst_enabled: boolean;
  company_legal_name: string;
  company_gstin?: string;
  company_state_code: string;
  default_sac_code: string;
  gst_rate_pct: string;
  tier_fees: Record<string, Record<string, string>>;
  above_5000_per_sqft: string;
}

export interface BackgroundJob {
  id: string;
  job_type: string;
  project_id?: string;
  document_revision_id?: string;
  status: string;
  attempts: number;
  max_attempts: number;
  last_error?: string;
  created_at: string;
  updated_at: string;
}

export interface RateBenchmark {
  id: string;
  city: string;
  wbs_code: string;
  item_name: string;
  specification: string;
  unit: string;
  rate_inr: string;
  volatility_tier: string;
  source_detail: string;
  effective_date: string;
  staleness?: string;
}

export interface ReportRecord {
  id: string;
  project_id: string;
  revision_no: number;
  deliverable_type: string;
  filename: string;
  s3_object_key: string;
  sha256_checksum: string;
  size_bytes: number;
  created_at: string;
}

// House details used by the API to measure quantities itself (services/api/internal/takeoff).
export interface TakeoffOpening {
  tag: string;
  count: number;
  width_m: string;
  height_m: string;
  wall?: "EXTERNAL" | "INTERNAL";
}

export interface TakeoffRoom {
  name: string;
  length_m: string;
  breadth_m: string;
}

export interface TakeoffFloor {
  label: string;
  floor_to_floor_height_m: string;
  external_wall_centre_line_m: string;
  internal_wall_length_m: string;
  internal_wall_thickness_m: string;
  rooms: TakeoffRoom[];
  doors: TakeoffOpening[];
  windows: TakeoffOpening[];
}

export interface HouseGeometry {
  parapet_height_m: string;
  floors: TakeoffFloor[];
}

export interface TakeoffLine {
  wbs_code: string;
  description: string;
  unit: string;
  trade_group: string;
  quantity: string;
  basis: string;
  provenance: "DRAWING_TAKEOFF" | "TYPICAL_RANGE";
}

export interface TakeoffResult {
  lines: TakeoffLine[];
  built_up_sqm: string;
  built_up_sqft: string;
  assumptions: string[];
  floors_measured: number;
}

export interface QuantityCoverage {
  total_amount_inr: string;
  measured_pct: string;
  range_checked_pct: string;
  rate_only_pct: string;
  level: "HIGH" | "MEDIUM" | "LOW";
}
