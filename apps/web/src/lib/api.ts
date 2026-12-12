import { clearAuthSession, getAuthToken, type AuthUser } from "./auth";
import type {
  AuditFinding,
  BackgroundJob,
  BillingSettings,
  ConfirmationDecision,
  DocumentRevisionRecord,
  GateResult,
  HouseGeometry,
  InvoiceRecord,
  Location,
  MarketQuote,
  ProjectRecord,
  QuantityCoverage,
  RateBenchmark,
  RazorpayOrder,
  ReportRecord,
  StagingRecord,
  SupportTicket,
  TakeoffResult,
} from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

async function reqJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getAuthToken();
  const authHeader: Record<string, string> = token ? { Authorization: `Bearer ${token}` } : {};
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...authHeader,
      ...(init?.headers || {}),
    },
    cache: "no-store",
  });
  if (!res.ok) {
    const errBody = await res.json().catch(() => ({}));
    throw new Error(errBody.detail || errBody.title || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export async function fetchAuthConfig(): Promise<{
  provider: string;
  google_client_id: string;
  dev_login_enabled: boolean;
}> {
  return reqJSON("/auth/config");
}

export async function loginWithGoogleToken(idToken: string): Promise<{
  token: string;
  expires_at: string;
  user: AuthUser;
}> {
  return reqJSON("/auth/google", {
    method: "POST",
    body: JSON.stringify({ id_token: idToken }),
  });
}

export async function loginWithDevGoogle(email: string, fullName: string): Promise<{
  token: string;
  expires_at: string;
  user: AuthUser;
}> {
  return reqJSON("/auth/dev-google", {
    method: "POST",
    body: JSON.stringify({ email, full_name: fullName }),
  });
}

export async function logoutUser(): Promise<void> {
  try {
    await reqJSON("/auth/logout", { method: "POST" });
  } catch {
    // Best-effort server revoke; always clear local token
  } finally {
    clearAuthSession();
  }
}

function adminHeaders(adminKey: string): HeadersInit {
  return { "X-Admin-Key": adminKey };
}

export async function fetchLocations(): Promise<Location[]> {
  const data = await reqJSON<{ locations: Location[] }>("/locations");
  return data.locations || [];
}

export async function fetchMarketQuotes(city = ""): Promise<{
  disclaimer: string;
  cities: string[];
  quotes: MarketQuote[];
}> {
  const qs = city ? `?city=${encodeURIComponent(city)}` : "";
  return reqJSON(`/market/quotes${qs}`);
}

export async function fetchProjects(): Promise<ProjectRecord[]> {
  const data = await reqJSON<{ projects: ProjectRecord[] }>("/projects");
  return data.projects || [];
}

export async function fetchProject(projectId: string): Promise<ProjectRecord> {
  return reqJSON<ProjectRecord>(`/projects/${projectId}`);
}

export async function createProject(payload: {
  city_name: string;
  state_name: string;
  state_code: string;
  pin_code: string;
  title: string;
  service: "SERVICE_1_AUDIT" | "SERVICE_2_ESTIMATE";
  building_type: string;
  floors_label: string;
  built_up_area_sqft: string;
}): Promise<ProjectRecord> {
  return reqJSON<ProjectRecord>("/projects", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function uploadAndCommitDocument(
  projectId: string,
  file: File,
  category: string,
  sha256: string,
): Promise<DocumentRevisionRecord> {
  const presigned = await reqJSON<{ url: string; object_key: string }>(`/projects/${projectId}/documents/presign`, {
    method: "POST",
    body: JSON.stringify({
      filename: file.name,
      content_type: file.type || "application/octet-stream",
      file_size_bytes: file.size,
    }),
  });

  const putRes = await fetch(presigned.url, {
    method: "PUT",
    body: file,
    headers: { "Content-Type": file.type || "application/octet-stream" },
  });
  if (!putRes.ok) {
    throw new Error(`Upload failed (${putRes.status})`);
  }

  return reqJSON<DocumentRevisionRecord>(`/projects/${projectId}/documents/commit`, {
    method: "POST",
    body: JSON.stringify({
      category,
      original_filename: file.name,
      mime_type: file.type || "application/octet-stream",
      file_size_bytes: file.size,
      sha256_checksum: sha256,
      s3_object_key: presigned.object_key,
    }),
  });
}

export async function runPrecheck(projectId: string): Promise<ProjectRecord> {
  return reqJSON<ProjectRecord>(`/projects/${projectId}/precheck`, { method: "POST" });
}

export async function createRazorpayOrder(projectId: string): Promise<{
  order: RazorpayOrder;
  test_webhook_payload?: string;
  test_webhook_signature?: string;
}> {
  return reqJSON(`/projects/${projectId}/orders/razorpay`, { method: "POST" });
}

export async function completeRazorpayTestWebhook(
  payload: string,
  signature: string,
): Promise<{ status: string; project: ProjectRecord; invoice: InvoiceRecord }> {
  const res = await fetch(`${API_BASE}/webhooks/razorpay`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-Razorpay-Signature": signature,
    },
    body: payload,
    cache: "no-store",
  });
  if (!res.ok) {
    const errBody = await res.json().catch(() => ({}));
    throw new Error(errBody.detail || errBody.title || `HTTP ${res.status}`);
  }
  return res.json();
}

export async function getInvoiceDownloadUrl(
  projectId: string,
): Promise<{ invoice: InvoiceRecord; download: { url: string } }> {
  return reqJSON(`/projects/${projectId}/invoice/download`);
}

export async function devCheckout(projectId: string): Promise<ProjectRecord> {
  return reqJSON<ProjectRecord>(`/projects/${projectId}/checkout`, { method: "POST" });
}

export async function triggerExtraction(projectId: string): Promise<{ project: ProjectRecord; jobs: BackgroundJob[] }> {
  return reqJSON<{ project: ProjectRecord; jobs: BackgroundJob[] }>(`/projects/${projectId}/extract`, { method: "POST" });
}

export async function fetchConfirmationTasks(projectId: string): Promise<{
  project: ProjectRecord;
  revisions: DocumentRevisionRecord[];
  staging_records: StagingRecord[];
  drawing_scale_required: boolean;
  drawing_scale_ready: boolean;
}> {
  return reqJSON(`/projects/${projectId}/confirmation-tasks`);
}

export async function calibrateRevisionScale(
  revId: string,
  payload: { x1: string; y1: string; x2: string; y2: string; real_length: string; unit: "m" | "ft" },
): Promise<DocumentRevisionRecord> {
  return reqJSON<DocumentRevisionRecord>(`/revisions/${revId}/calibrate`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
}

export async function confirmProject(
  projectId: string,
  decisions: ConfirmationDecision[],
  presentChecklistCodes: Record<string, boolean>,
  houseGeometry?: HouseGeometry | null,
): Promise<{
  project: ProjectRecord;
  gate_result: GateResult;
  findings: AuditFinding[];
  coverage?: QuantityCoverage;
  takeoff?: TakeoffResult | null;
}> {
  return reqJSON(`/projects/${projectId}/confirm`, {
    method: "POST",
    body: JSON.stringify({
      decisions,
      present_checklist_codes: presentChecklistCodes,
      ...(houseGeometry ? { house_geometry: houseGeometry } : {}),
    }),
  });
}

export async function previewTakeoff(projectId: string, geometry: HouseGeometry): Promise<TakeoffResult> {
  return reqJSON(`/projects/${projectId}/takeoff/preview`, {
    method: "POST",
    body: JSON.stringify(geometry),
  });
}

export async function generateReports(projectId: string): Promise<{ project: ProjectRecord; reports: ReportRecord[] }> {
  return reqJSON(`/projects/${projectId}/reports/generate`, { method: "POST" });
}

export async function fetchProjectReports(projectId: string): Promise<ReportRecord[]> {
  const data = await reqJSON<{ reports: ReportRecord[] }>(`/projects/${projectId}/reports`);
  return data.reports || [];
}

export async function getReportDownloadUrl(projectId: string, reportId: string): Promise<{ url: string }> {
  const data = await reqJSON<{ download: { url: string } }>(`/projects/${projectId}/reports/${reportId}/download`);
  return data.download;
}

export async function triggerFreeRerun(projectId: string): Promise<{ message: string; project: ProjectRecord }> {
  return reqJSON(`/projects/${projectId}/free-rerun`, { method: "POST" });
}

export async function createSupportTicket(
  projectId: string,
  payload: { category: string; subject: string; message: string },
): Promise<SupportTicket> {
  return reqJSON(`/projects/${projectId}/tickets`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchSupportTickets(projectId: string): Promise<SupportTicket[]> {
  const data = await reqJSON<{ tickets: SupportTicket[] }>(`/projects/${projectId}/tickets`);
  return data.tickets || [];
}

// --- Internal Founder Admin APIs (require X-Admin-Key) ---

export async function fetchBillingSettings(adminKey: string): Promise<BillingSettings> {
  return reqJSON<BillingSettings>("/admin/billing-settings", { headers: adminHeaders(adminKey) });
}

export async function updateBillingSettings(adminKey: string, cfg: BillingSettings): Promise<BillingSettings> {
  return reqJSON<BillingSettings>("/admin/billing-settings", {
    method: "PUT",
    headers: adminHeaders(adminKey),
    body: JSON.stringify(cfg),
  });
}

export async function fetchAdminJobs(adminKey: string): Promise<BackgroundJob[]> {
  const data = await reqJSON<{ jobs: BackgroundJob[] }>("/admin/jobs", { headers: adminHeaders(adminKey) });
  return data.jobs || [];
}

export async function retryAdminJob(adminKey: string, jobId: string): Promise<BackgroundJob> {
  return reqJSON<BackgroundJob>(`/admin/jobs/${jobId}/retry`, {
    method: "POST",
    headers: adminHeaders(adminKey),
  });
}

export async function fetchAdminRates(adminKey: string, city = ""): Promise<RateBenchmark[]> {
  const qs = city ? `?city=${encodeURIComponent(city)}` : "";
  const data = await reqJSON<{ rates: RateBenchmark[] }>(`/admin/rates${qs}`, {
    headers: adminHeaders(adminKey),
  });
  return data.rates || [];
}

export async function upsertAdminRate(
  adminKey: string,
  payload: {
    city: string;
    wbs_code: string;
    item_name: string;
    specification: string;
    unit: string;
    rate_inr: string;
    volatility_tier: string;
    source_detail: string;
    effective_date: string;
  },
): Promise<RateBenchmark> {
  return reqJSON<RateBenchmark>("/admin/rates", {
    method: "POST",
    headers: adminHeaders(adminKey),
    body: JSON.stringify(payload),
  });
}

export async function ingestAdminMarketQuotes(
  adminKey: string,
  observations: Array<{
    city: string;
    material_code: string;
    material_name: string;
    specification: string;
    unit: string;
    volatility_tier: string;
    source_summary: string;
    samples_inr: string[];
  }>,
): Promise<{ ingested_count: number; outliers_dropped: number; quotes: MarketQuote[] }> {
  return reqJSON("/admin/market/ingest", {
    method: "POST",
    headers: adminHeaders(adminKey),
    body: JSON.stringify({ observations }),
  });
}
