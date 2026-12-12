"use client";

import Link from "next/link";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  completeRazorpayTestWebhook,
  createProject,
  createRazorpayOrder,
  fetchLocations,
  runPrecheck,
  triggerExtraction,
  uploadAndCommitDocument,
} from "@/lib/api";
import { formatINR } from "@/lib/format";
import type { DocumentRevisionRecord, InvoiceRecord, Location, ProjectRecord, RazorpayOrder } from "@/lib/types";

const FALLBACK_CITIES: Location[] = [
  { id: "1", city: "Varanasi", state: "Uttar Pradesh", state_code: "09", pin_prefix: "221", governing_sor: "UPPWD_SOR", seismic_zone: "ZONE_III", cpwd_cost_index: "0.94", is_active_launch: true },
  { id: "2", city: "Patna", state: "Bihar", state_code: "10", pin_prefix: "800", governing_sor: "BIHAR_BCD_SOR", seismic_zone: "ZONE_IV", cpwd_cost_index: "0.96", is_active_launch: true },
  { id: "3", city: "Lucknow", state: "Uttar Pradesh", state_code: "09", pin_prefix: "226", governing_sor: "UPPWD_SOR", seismic_zone: "ZONE_III", cpwd_cost_index: "0.97", is_active_launch: true },
  { id: "4", city: "Delhi", state: "NCT Delhi", state_code: "07", pin_prefix: "110", governing_sor: "CPWD_DSR", seismic_zone: "ZONE_IV", cpwd_cost_index: "1.05", is_active_launch: true },
  { id: "5", city: "Gurgaon", state: "Haryana", state_code: "06", pin_prefix: "122", governing_sor: "HARYANA_HSR", seismic_zone: "ZONE_IV", cpwd_cost_index: "1.07", is_active_launch: true },
];

const FLOOR_PRESETS = ["G+0", "G+1", "G+2", "G+3"];
const AREA_PRESETS = ["1200", "2000", "2800", "4200"];

const DOC_CATEGORIES = [
  { id: "CONTRACTOR_BOQ", label: "Contractor Quote / BOQ", hint: "PDF, Excel (.xlsx), or CSV" },
  { id: "ARCH_DRAWING", label: "Architectural Floor Plan", hint: "PDF, DXF, PNG, or JPG" },
  { id: "STRUCT_DRAWING", label: "Structural / RCC Drawing", hint: "Optional · PDF or DXF" },
] as const;

async function computeSHA256Hex(file: File): Promise<string> {
  const buf = await file.arrayBuffer();
  const digest = await crypto.subtle.digest("SHA-256", buf);
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

function estimateSlabPreview(areaRaw: string, service: "SERVICE_1_AUDIT" | "SERVICE_2_ESTIMATE") {
  const area = Number(areaRaw) || 0;
  if (area <= 0) return { slab: "Enter built-up area", range: "—" };
  if (area <= 1500) {
    return {
      slab: "Up to 1,500 sq ft",
      range: service === "SERVICE_1_AUDIT" ? "₹1,299 – ₹3,499" : "₹2,999 – ₹3,999",
    };
  }
  if (area <= 3000) {
    return {
      slab: "1,501 – 3,000 sq ft",
      range: service === "SERVICE_1_AUDIT" ? "₹1,799 – ₹4,999" : "₹4,299 – ₹5,499",
    };
  }
  if (area <= 5000) {
    return {
      slab: "3,001 – 5,000 sq ft",
      range: service === "SERVICE_1_AUDIT" ? "₹2,499 – ₹6,999" : "₹5,999 – ₹7,499",
    };
  }
  return { slab: "Above 5,000 sq ft", range: "Base + ₹1.50/sq ft" };
}

export default function StartAssessmentWizardPage() {
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [locations, setLocations] = useState<Location[]>(FALLBACK_CITIES);
  const [city, setCity] = useState("Varanasi");
  const [title, setTitle] = useState("My G+1 Independent House");
  const [service, setService] = useState<"SERVICE_1_AUDIT" | "SERVICE_2_ESTIMATE">("SERVICE_1_AUDIT");
  const [floors, setFloors] = useState("G+1");
  const [areaSqFt, setAreaSqFt] = useState("2200");

  const [project, setProject] = useState<ProjectRecord | null>(null);
  const [uploads, setUploads] = useState<DocumentRevisionRecord[]>([]);
  const [docCategory, setDocCategory] = useState<string>("CONTRACTOR_BOQ");
  const [dragging, setDragging] = useState(false);

  const [razorpayOrder, setRazorpayOrder] = useState<RazorpayOrder | null>(null);
  const [testWebhook, setTestWebhook] = useState<{ payload: string; signature: string } | null>(null);
  const [invoice, setInvoice] = useState<InvoiceRecord | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const qCity = params.get("city");
    if (qCity) setCity(qCity);
    fetchLocations()
      .then((locs) => {
        if (locs.length > 0) setLocations(locs);
      })
      .catch(() => {
        // Fallback cities keep step 1 smooth even if API is starting up
      });
  }, []);

  const selectedLoc = useMemo(
    () => locations.find((l) => l.city.toLowerCase() === city.toLowerCase()) || locations[0],
    [locations, city],
  );

  const slabPreview = useMemo(() => estimateSlabPreview(areaSqFt, service), [areaSqFt, service]);
  const progressPct = step === 1 ? 33 : step === 2 ? 66 : 100;

  async function handleStep1Submit(e: React.FormEvent) {
    e.preventDefault();
    if (!selectedLoc) return;
    setBusy(true);
    setError(null);
    setStatusMsg(null);
    try {
      const created = await createProject({
        city_name: selectedLoc.city,
        state_name: selectedLoc.state,
        state_code: selectedLoc.state_code,
        pin_code: `${selectedLoc.pin_prefix}001`,
        title: title.trim() || `${selectedLoc.city} ${floors} Residence`,
        service,
        building_type: "Independent House",
        floors_label: floors,
        built_up_area_sqft: areaSqFt,
      });
      setProject(created);
      setDocCategory(service === "SERVICE_1_AUDIT" ? "CONTRACTOR_BOQ" : "ARCH_DRAWING");
      setStep(2);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create assessment. Make sure the Go API is running on port 8080.");
    } finally {
      setBusy(false);
    }
  }

  async function processFiles(fileList: FileList | null) {
    if (!fileList || fileList.length === 0 || !project) return;
    setBusy(true);
    setError(null);
    setStatusMsg(null);
    try {
      for (const file of Array.from(fileList)) {
        const sha = await computeSHA256Hex(file);
        const rev = await uploadAndCommitDocument(project.id, file, docCategory, sha);
        setUploads((prev) => [...prev, rev]);
      }
      setStatusMsg("File uploaded & SHA-256 verified. Add more drawings or run pre-check below.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Upload failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleRunPrecheck() {
    if (!project) return;
    setBusy(true);
    setError(null);
    setStatusMsg(null);
    try {
      const updated = await runPrecheck(project.id);
      setProject(updated);
      if (updated.precheck_result?.passed) {
        const ordRes = await createRazorpayOrder(updated.id);
        setRazorpayOrder(ordRes.order);
        if (ordRes.test_webhook_payload && ordRes.test_webhook_signature) {
          setTestWebhook({
            payload: ordRes.test_webhook_payload,
            signature: ordRes.test_webhook_signature,
          });
        }
        setStep(3);
      } else {
        setError(updated.precheck_result?.scope_summary || "Pre-check flagged missing or unreadable documents.");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Pre-check failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleCompletePayment() {
    if (!project || !testWebhook) return;
    setBusy(true);
    setError(null);
    try {
      const res = await completeRazorpayTestWebhook(testWebhook.payload, testWebhook.signature);
      setInvoice(res.invoice);
      const ext = await triggerExtraction(project.id);
      setProject(ext.project);
      setStatusMsg(`Payment captured (${res.invoice.invoice_number}). Extraction queued — ready for Step 4!`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Payment verification failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="animate-fade-up">
      <div style={{ marginBottom: 22 }}>
        <span className="section-kicker">Self-Serve Onboarding</span>
        <h1 style={{ margin: "0 0 6px", fontSize: 30, letterSpacing: "-0.02em", color: "var(--navy)" }}>
          Start Your Cost Assessment
        </h1>
        <p className="muted" style={{ margin: 0, maxWidth: 620 }}>
          Three quick steps — tell us about your house, drop your files, and lock your transparent flat fee.
        </p>
      </div>

      {/* Smooth Progress Bar + Step Pills */}
      <div className="wizard-progress-track" role="progressbar" aria-valuenow={progressPct} aria-valuemin={0} aria-valuemax={100}>
        <div className="wizard-progress-fill" style={{ width: `${progressPct}%` }} />
      </div>
      <div className="stepper">
        <div className={`step-pill ${step === 1 ? "active" : "done"}`}>
          <span>{step > 1 ? "✓" : "1"}</span> Scope &amp; City
        </div>
        <div className={`step-pill ${step === 2 ? "active" : step > 2 ? "done" : ""}`}>
          <span>{step > 2 ? "✓" : "2"}</span> Upload Files
        </div>
        <div className={`step-pill ${step === 3 ? "active" : ""}`}>
          <span>{invoice ? "✓" : "3"}</span> Pre-Check &amp; Pay
        </div>
      </div>

      <div className="wizard-layout">
        {/* Main Wizard Column */}
        <div>
          {error && <div className="alert alert-error">{error}</div>}
          {statusMsg && <div className="alert alert-success">{statusMsg}</div>}

          {step === 1 && (
            <form onSubmit={handleStep1Submit} className="card" style={{ padding: 28 }}>
              <h2 style={{ margin: "0 0 14px", fontSize: 19, color: "var(--navy)" }}>
                1. What would you like us to do?
              </h2>
              <div className="choice-grid">
                <button
                  type="button"
                  className={`choice-card ${service === "SERVICE_1_AUDIT" ? "selected" : ""}`}
                  onClick={() => setService("SERVICE_1_AUDIT")}
                >
                  <div style={{ fontWeight: 700, fontSize: 15, marginBottom: 4 }}>Audit Contractor Quote</div>
                  <div className="muted" style={{ fontSize: 13 }}>
                    Already have a contractor BOQ? We check rates, math, missing scope &amp; quantities.
                  </div>
                </button>
                <button
                  type="button"
                  className={`choice-card ${service === "SERVICE_2_ESTIMATE" ? "selected" : ""}`}
                  onClick={() => setService("SERVICE_2_ESTIMATE")}
                >
                  <div style={{ fontWeight: 700, fontSize: 15, marginBottom: 4 }}>Fresh BOQ Estimate</div>
                  <div className="muted" style={{ fontSize: 13 }}>
                    Have floor plans ready? Generate an independent IS 1200 budget &amp; BOQ from scratch.
                  </div>
                </button>
              </div>

              <h3 style={{ margin: "4px 0 10px", fontSize: 15, color: "var(--navy)" }}>Select Your City</h3>
              <div className="pill-group">
                {locations.map((loc) => (
                  <button
                    key={loc.city}
                    type="button"
                    className={`pill-btn ${city.toLowerCase() === loc.city.toLowerCase() ? "selected" : ""}`}
                    onClick={() => setCity(loc.city)}
                  >
                    {loc.city}
                  </button>
                ))}
              </div>

              <div className="grid-2" style={{ gap: 16, marginTop: 18 }}>
                <div className="field">
                  <label htmlFor="area-sqft">Total Built-Up Area (sq ft)</label>
                  <input
                    id="area-sqft"
                    type="number"
                    min={200}
                    max={25000}
                    value={areaSqFt}
                    onChange={(e) => setAreaSqFt(e.target.value)}
                    required
                  />
                  <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginTop: 6 }}>
                    {AREA_PRESETS.map((preset) => (
                      <button
                        key={preset}
                        type="button"
                        onClick={() => setAreaSqFt(preset)}
                        style={{
                          padding: "3px 9px",
                          borderRadius: 999,
                          border: "1px solid var(--border)",
                          background: areaSqFt === preset ? "var(--surface-subtle)" : "transparent",
                          fontSize: 12,
                          cursor: "pointer",
                          color: "var(--muted)",
                        }}
                      >
                        {Number(preset).toLocaleString("en-IN")} sq ft
                      </button>
                    ))}
                  </div>
                </div>

                <div className="field">
                  <label>Floors</label>
                  <div className="pill-group" style={{ marginBottom: 0 }}>
                    {FLOOR_PRESETS.map((f) => (
                      <button
                        key={f}
                        type="button"
                        className={`pill-btn ${floors === f ? "selected" : ""}`}
                        onClick={() => setFloors(f)}
                      >
                        {f}
                      </button>
                    ))}
                  </div>
                </div>
              </div>

              <div className="field" style={{ marginTop: 6 }}>
                <label htmlFor="project-title">Project Name (for your report cover)</label>
                <input
                  id="project-title"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder="e.g. Sharma Residence — Gomti Nagar"
                  required
                />
              </div>

              <div style={{ display: "flex", justifyContent: "flex-end", marginTop: 20 }}>
                <button type="submit" className="btn btn-primary" disabled={busy}>
                  {busy ? "Setting up your workspace..." : "Continue to Upload Files →"}
                </button>
              </div>
            </form>
          )}

          {step === 2 && project && (
            <div className="card" style={{ padding: 28 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10, marginBottom: 14 }}>
                <h2 style={{ margin: 0, fontSize: 19, color: "var(--navy)" }}>2. Upload Your Documents</h2>
                <span className="badge badge-green mono">{project.project_code}</span>
              </div>
              <p className="muted" style={{ margin: "0 0 18px", fontSize: 14 }}>
                {service === "SERVICE_1_AUDIT"
                  ? "Start with your contractor's BOQ (PDF, Excel, or CSV). Adding floor plans unlocks quantity cross-checking."
                  : "Upload your architectural floor plans (DXF, PDF, PNG, or JPG). Add structural drawings if available."}
              </p>

              <div className="pill-group">
                {DOC_CATEGORIES.map((cat) => (
                  <button
                    key={cat.id}
                    type="button"
                    className={`pill-btn ${docCategory === cat.id ? "selected" : ""}`}
                    onClick={() => setDocCategory(cat.id)}
                  >
                    {cat.label}
                  </button>
                ))}
              </div>

              <div
                className={`dropzone ${dragging ? "dragging" : ""}`}
                onClick={() => fileInputRef.current?.click()}
                onDragOver={(e) => {
                  e.preventDefault();
                  setDragging(true);
                }}
                onDragLeave={() => setDragging(false)}
                onDrop={(e) => {
                  e.preventDefault();
                  setDragging(false);
                  void processFiles(e.dataTransfer.files);
                }}
                role="button"
                tabIndex={0}
                onKeyDown={(e) => {
                  if (e.key === "Enter" || e.key === " ") fileInputRef.current?.click();
                }}
              >
                <input
                  ref={fileInputRef}
                  type="file"
                  style={{ display: "none" }}
                  onChange={(e) => {
                    void processFiles(e.target.files);
                    e.target.value = "";
                  }}
                  disabled={busy}
                />
                <div style={{ fontWeight: 700, fontSize: 15.5, color: "var(--navy)", marginBottom: 4 }}>
                  {busy ? "Uploading & verifying checksum..." : "Drop your file here, or click to browse"}
                </div>
                <div className="muted" style={{ fontSize: 13 }}>
                  Uploading as <strong>{DOC_CATEGORIES.find((c) => c.id === docCategory)?.label}</strong> ·{" "}
                  {DOC_CATEGORIES.find((c) => c.id === docCategory)?.hint} · Max 100 MB
                </div>
              </div>

              {uploads.length > 0 && (
                <div style={{ marginBottom: 20 }}>
                  <div style={{ fontSize: 12, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.05em", marginBottom: 8 }} className="muted">
                    Attached Files ({uploads.length})
                  </div>
                  {uploads.map((u) => (
                    <div key={u.id} className="file-row">
                      <div>
                        <div style={{ fontWeight: 650, fontSize: 14 }}>{u.original_filename}</div>
                        <div className="muted mono" style={{ fontSize: 12 }}>
                          {u.category} · {(u.file_size_bytes / 1024).toFixed(1)} KB
                        </div>
                      </div>
                      <span className={`badge ${u.is_readable ? "badge-green" : "badge-red"}`}>
                        {u.is_readable ? "✓ Verified" : u.corrupt_reason || "Unreadable"}
                      </span>
                    </div>
                  ))}
                </div>
              )}

              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
                <button type="button" className="btn" onClick={() => setStep(1)} disabled={busy}>
                  ← Back
                </button>
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={busy || uploads.length === 0}
                  onClick={handleRunPrecheck}
                >
                  {busy ? "Validating files..." : "Run Instant Pre-Check & Lock Quote →"}
                </button>
              </div>
            </div>
          )}

          {step === 3 && project && project.latest_quote && (
            <div className="card" style={{ padding: 28 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10, marginBottom: 16 }}>
                <h2 style={{ margin: 0, fontSize: 19, color: "var(--navy)" }}>3. Pre-Check Passed — Lock &amp; Pay</h2>
                <span className="badge badge-green">{project.latest_quote.document_kind}</span>
              </div>

              <div
                style={{
                  background: "var(--bg)",
                  border: "1px solid var(--border)",
                  borderRadius: 14,
                  padding: 18,
                  marginBottom: 20,
                }}
              >
                <div className="audit-preview-row">
                  <span className="muted">Assigned Tier</span>
                  <strong className="mono">{project.assigned_tier}</strong>
                </div>
                <div className="audit-preview-row">
                  <span className="muted">Built-Up Area Slab</span>
                  <strong className="mono">{project.latest_quote.area_slab}</strong>
                </div>
                <div className="audit-preview-row">
                  <span className="muted">Base Assessment Fee</span>
                  <strong className="mono">{formatINR(project.latest_quote.base_fee_inr)}</strong>
                </div>
                <div className="audit-preview-row">
                  <span className="muted">Tax / GST</span>
                  <span className="mono">
                    {project.latest_quote.gst_applied
                      ? `${formatINR(project.latest_quote.total_gst_inr)} (${project.latest_quote.gst_rate_pct}%)`
                      : "₹0.00 (Unregistered Bill of Supply)"}
                  </span>
                </div>
                <div className="audit-preview-row" style={{ paddingTop: 14 }}>
                  <strong style={{ fontSize: 16 }}>Total Payable</strong>
                  <strong className="mono" style={{ fontSize: 22, color: "var(--brand)" }}>
                    {formatINR(project.latest_quote.total_fee_inr)}
                  </strong>
                </div>
              </div>

              {!invoice ? (
                <div>
                  <button
                    type="button"
                    className="btn btn-primary"
                    style={{ width: "100%", padding: "13px 20px", fontSize: 15 }}
                    disabled={busy || !testWebhook}
                    onClick={handleCompletePayment}
                  >
                    {busy
                      ? "Confirming Razorpay Payment..."
                      : `Pay ${formatINR(project.latest_quote.total_fee_inr)} via Razorpay (UPI / Card / NetBanking)`}
                  </button>
                  <p className="muted" style={{ fontSize: 12.5, textAlign: "center", marginTop: 10, marginBottom: 0 }}>
                    Secured by Razorpay · Instant Payment Receipt PDF ·{" "}
                    {razorpayOrder ? `Order ${razorpayOrder.order_id}` : "INR Checkout"}
                  </p>
                </div>
              ) : (
                <div className="alert alert-success" style={{ padding: 20, marginBottom: 0 }}>
                  <div style={{ fontWeight: 700, fontSize: 16, marginBottom: 6 }}>
                    ✓ Payment Confirmed · Receipt {invoice.invoice_number}
                  </div>
                  <p style={{ margin: "0 0 14px", fontSize: 14 }}>
                    Your files have been queued for extraction. Proceed to Step 4 to confirm any flagged rows and
                    generate your 5-file deliverable pack.
                  </p>
                  <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
                    <Link href={`/projects/${project.id}/confirm`} className="btn btn-primary">
                      Continue to Step 4: Guided Confirmation →
                    </Link>
                    <Link href="/dashboard" className="btn">
                      View My Assessments
                    </Link>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Live Sticky Summary Sidebar */}
        <aside className="wizard-sidebar" aria-label="Live Assessment Summary">
          <div style={{ fontSize: 12, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.06em", color: "var(--accent)", marginBottom: 10 }}>
            Live Summary
          </div>
          <div style={{ fontWeight: 700, fontSize: 16, color: "var(--navy)", marginBottom: 4 }}>
            {title || "Untitled Project"}
          </div>
          <div className="muted" style={{ fontSize: 13.5, marginBottom: 16 }}>
            {selectedLoc?.city}, {selectedLoc?.state} · {floors} · {Number(areaSqFt || 0).toLocaleString("en-IN")} sq ft
          </div>

          <div style={{ borderTop: "1px solid var(--border)", paddingTop: 14, marginBottom: 14 }}>
            <div style={{ display: "flex", justifyContent: "space-between", fontSize: 13.5, marginBottom: 8 }}>
              <span className="muted">Service</span>
              <strong>{service === "SERVICE_1_AUDIT" ? "BOQ Audit" : "Fresh Estimate"}</strong>
            </div>
            <div style={{ display: "flex", justifyContent: "space-between", fontSize: 13.5, marginBottom: 8 }}>
              <span className="muted">Benchmark SOR</span>
              <span className="mono">{selectedLoc?.governing_sor}</span>
            </div>
            <div style={{ display: "flex", justifyContent: "space-between", fontSize: 13.5, marginBottom: 8 }}>
              <span className="muted">Area Slab</span>
              <span>{slabPreview.slab}</span>
            </div>
            <div style={{ display: "flex", justifyContent: "space-between", fontSize: 14, paddingTop: 8, borderTop: "1px dashed var(--border)" }}>
              <span className="muted">{project?.latest_quote ? "Locked Fee" : "Est. Flat Fee"}</span>
              <strong className="mono" style={{ color: "var(--brand)" }}>
                {project?.latest_quote ? formatINR(project.latest_quote.total_fee_inr) : slabPreview.range}
              </strong>
            </div>
          </div>

          <div style={{ background: "var(--surface-subtle)", borderRadius: 10, padding: 12, fontSize: 12.5 }} className="muted">
            <strong style={{ color: "var(--navy)", display: "block", marginBottom: 4 }}>Included in every order:</strong>
            • 2 Executive PDFs + 3 Live-Formula Excel files<br />
            • Copyable contractor clarification questions<br />
            • 1 complimentary re-run within 48 hours
          </div>
        </aside>
      </div>
    </div>
  );
}
