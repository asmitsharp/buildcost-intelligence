"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import {
  createSupportTicket,
  fetchProject,
  fetchProjectReports,
  fetchSupportTickets,
  generateReports,
  getInvoiceDownloadUrl,
  getReportDownloadUrl,
  triggerFreeRerun,
} from "@/lib/api";
import { formatINR } from "@/lib/format";
import type { AuditFinding, ProjectRecord, ReportRecord, SupportTicket } from "@/lib/types";

interface SnapshotShape {
  summary?: {
    contractor_total_inr?: string;
    assessed_total_inr?: string;
    variance_inr?: string;
    cost_per_sqft_inr?: string;
  };
  findings?: AuditFinding[];
}

export default function ProjectReportPage() {
  const params = useParams<{ id: string }>();
  const projectId = params?.id || "";

  const [project, setProject] = useState<ProjectRecord | null>(null);
  const [reports, setReports] = useState<ReportRecord[]>([]);
  const [tickets, setTickets] = useState<SupportTicket[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [copiedIdx, setCopiedIdx] = useState<number | null>(null);

  const [ticketCategory, setTicketCategory] = useState("REPORT_CLARIFICATION");
  const [ticketSubject, setTicketSubject] = useState("");
  const [ticketMessage, setTicketMessage] = useState("");

  async function loadAll() {
    if (!projectId) return;
    try {
      const [p, reps, tix] = await Promise.all([
        fetchProject(projectId),
        fetchProjectReports(projectId).catch(() => []),
        fetchSupportTickets(projectId).catch(() => []),
      ]);
      setProject(p);
      setReports(reps);
      setTickets(tix);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load report workspace");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void loadAll();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId]);

  async function handleGenerateBundle() {
    setBusy(true);
    setError(null);
    try {
      const res = await generateReports(projectId);
      setProject(res.project);
      setReports(res.reports);
      setNotice("5-file deliverable bundle generated and SHA-256 sealed.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Bundle generation failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleDownloadReport(reportId: string) {
    try {
      const dl = await getReportDownloadUrl(projectId, reportId);
      window.open(dl.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Download failed");
    }
  }

  async function handleDownloadInvoice() {
    try {
      const res = await getInvoiceDownloadUrl(projectId);
      window.open(res.download.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      setError(err instanceof Error ? err.message : "No payment receipt available yet");
    }
  }

  async function handleFreeRerun() {
    setBusy(true);
    setError(null);
    try {
      const res = await triggerFreeRerun(projectId);
      setProject(res.project);
      setNotice(res.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Free re-run request failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleTicketSubmit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const created = await createSupportTicket(projectId, {
        category: ticketCategory,
        subject: ticketSubject,
        message: ticketMessage,
      });
      setTickets((prev) => [created, ...prev]);
      setTicketSubject("");
      setTicketMessage("");
      setNotice("Support ticket submitted. Our team will respond with reference to your frozen snapshot.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not submit ticket");
    } finally {
      setBusy(false);
    }
  }

  if (loading) {
    return <div className="card">Loading assessment report...</div>;
  }
  if (!project) {
    return <div className="alert alert-error">{error || "Project not found."}</div>;
  }

  const snap = (project.latest_gate?.snapshot_payload || {}) as SnapshotShape;
  const findings = snap.findings || [];

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", flexWrap: "wrap", gap: 14, marginBottom: 20 }}>
        <div>
          <span className="badge badge-green" style={{ marginBottom: 6 }}>
            {project.project_code} · {project.status}
          </span>
          <h1 style={{ margin: "0 0 4px", fontSize: 28 }}>{project.title}</h1>
          <p className="muted" style={{ margin: 0 }}>
            {project.city_name}, {project.state_name} · {project.built_up_area_sqft} sq ft · {project.assigned_tier}
          </p>
        </div>
        <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
          <button type="button" className="btn" onClick={handleDownloadInvoice}>
            Download Payment Receipt / Invoice PDF
          </button>
          <Link href="/dashboard" className="btn">
            ← My Assessments
          </Link>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {notice && <div className="alert alert-success">{notice}</div>}

      {/* Executive KPI Cards */}
      <div className="grid-4" style={{ marginBottom: 22 }}>
        <div className="card" style={{ marginBottom: 0 }}>
          <div className="muted" style={{ fontSize: 12 }}>Contractor Quoted</div>
          <div className="mono" style={{ fontSize: 22, fontWeight: 800, marginTop: 4 }}>
            {snap.summary?.contractor_total_inr ? formatINR(snap.summary.contractor_total_inr) : "—"}
          </div>
        </div>
        <div className="card" style={{ marginBottom: 0 }}>
          <div className="muted" style={{ fontSize: 12 }}>Assessed Fair Benchmark</div>
          <div className="mono" style={{ fontSize: 22, fontWeight: 800, marginTop: 4, color: "#059669" }}>
            {snap.summary?.assessed_total_inr ? formatINR(snap.summary.assessed_total_inr) : "—"}
          </div>
        </div>
        <div className="card" style={{ marginBottom: 0 }}>
          <div className="muted" style={{ fontSize: 12 }}>Variance Identified</div>
          <div className="mono" style={{ fontSize: 22, fontWeight: 800, marginTop: 4, color: "#d97706" }}>
            {snap.summary?.variance_inr ? formatINR(snap.summary.variance_inr) : "—"}
          </div>
        </div>
        <div className="card" style={{ marginBottom: 0 }}>
          <div className="muted" style={{ fontSize: 12 }}>Audit Findings</div>
          <div className="mono" style={{ fontSize: 22, fontWeight: 800, marginTop: 4 }}>
            {findings.length}
          </div>
        </div>
      </div>

      {/* 5-File Deliverable Download Center */}
      <div className="card">
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12, marginBottom: 14 }}>
          <div>
            <h2 style={{ margin: "0 0 4px", fontSize: 18 }}>5-File Deliverable Download Center</h2>
            <p className="muted" style={{ margin: 0, fontSize: 13 }}>
              Every file is verified against its SHA-256 checksum before generating a 15-minute signed download URL.
            </p>
          </div>
          {reports.length === 0 && (
            <button type="button" className="btn btn-primary" disabled={busy} onClick={handleGenerateBundle}>
              {busy ? "Generating 5 Files..." : "Generate 5-File Deliverable Bundle"}
            </button>
          )}
        </div>

        {reports.length > 0 ? (
          <div className="grid-3">
            {reports.map((rep) => (
              <div
                key={rep.id}
                style={{
                  border: "1px solid var(--border)",
                  borderRadius: 10,
                  padding: 14,
                  display: "flex",
                  flexDirection: "column",
                  justifyContent: "space-between",
                  gap: 10,
                }}
              >
                <div>
                  <span className={`badge ${rep.deliverable_type.endsWith("PDF") ? "badge-red" : "badge-green"}`}>
                    {rep.deliverable_type.endsWith("PDF") ? "PDF Report" : "Live-Formula XLSX"}
                  </span>
                  <div style={{ fontWeight: 700, fontSize: 14, marginTop: 8, wordBreak: "break-word" }}>
                    {rep.filename}
                  </div>
                  <div className="muted mono" style={{ fontSize: 11, marginTop: 4 }}>
                    {(rep.size_bytes / 1024).toFixed(1)} KB · R{rep.revision_no}
                  </div>
                </div>
                <button type="button" className="btn btn-navy" onClick={() => handleDownloadReport(rep.id)}>
                  Download File ↓
                </button>
              </div>
            ))}
          </div>
        ) : (
          <div className="muted" style={{ fontSize: 14 }}>
            Click &ldquo;Generate 5-File Deliverable Bundle&rdquo; once your confirmation gate is frozen.
          </div>
        )}
      </div>

      {/* Copyable Contractor Clarification Questions */}
      {findings.length > 0 && (
        <div className="card">
          <h2 style={{ marginTop: 0, fontSize: 18 }}>Contractor Clarification Questions (Ready to Copy)</h2>
          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            {findings.map((f, idx) => (
              <div
                key={`${f.rule_id}-${idx}`}
                style={{
                  border: "1px solid var(--border)",
                  borderRadius: 10,
                  padding: 14,
                  background: "var(--surface-subtle)",
                }}
              >
                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, marginBottom: 6 }}>
                  <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
                    <span className={`badge ${f.severity === "CRITICAL" || f.severity === "HIGH" ? "badge-red" : "badge-amber"}`}>
                      {f.severity}
                    </span>
                    <strong className="mono" style={{ fontSize: 13 }}>{f.finding_code}</strong>
                  </div>
                  <button
                    type="button"
                    className="btn"
                    style={{ padding: "5px 10px", fontSize: 12 }}
                    onClick={() => {
                      void navigator.clipboard?.writeText(f.contractor_question);
                      setCopiedIdx(idx);
                      setTimeout(() => setCopiedIdx(null), 2000);
                    }}
                  >
                    {copiedIdx === idx ? "Copied!" : "Copy Question"}
                  </button>
                </div>
                <div style={{ fontSize: 14, marginBottom: 6 }}>{f.explanation}</div>
                <div style={{ fontSize: 13, color: "#0f172a", fontWeight: 600 }}>
                  Ask Contractor: &ldquo;{f.contractor_question}&rdquo;
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Complimentary 48h Re-Run & Support Ticket */}
      <div className="grid-2">
        <div className="card" style={{ marginBottom: 0 }}>
          <h3 style={{ marginTop: 0 }}>Complimentary 48-Hour Re-Run (FR-037)</h3>
          <p className="muted" style={{ fontSize: 14 }}>
            Need to adjust a unit confirmation or re-verify after your contractor sends a revised quote? Every paid
            project includes 1 free re-run within 48 hours of initial delivery.
          </p>
          {project.free_rerun_used ? (
            <div style={{ display: "flex", gap: 10, alignItems: "center" }}>
              <span className="badge badge-amber">Free Re-Run Activated / Used</span>
              <Link href={`/projects/${project.id}/confirm`} className="btn">
                Open Confirmation Workbench →
              </Link>
            </div>
          ) : (
            <button type="button" className="btn" disabled={busy || project.status !== "DELIVERED"} onClick={handleFreeRerun}>
              Activate 1 Free 48-Hour Re-Run
            </button>
          )}
        </div>

        <div className="card" style={{ marginBottom: 0 }}>
          <h3 style={{ marginTop: 0 }}>Self-Serve Support Ticket</h3>
          <form onSubmit={handleTicketSubmit}>
            <div className="field">
              <label htmlFor="t-cat">Category</label>
              <select id="t-cat" value={ticketCategory} onChange={(e) => setTicketCategory(e.target.value)}>
                <option value="REPORT_CLARIFICATION">Report / Finding Clarification</option>
                <option value="BILLING_INVOICE">Billing / Receipt / GST Invoice</option>
                <option value="DOCUMENT_REUPLOAD">Document Re-Upload Issue</option>
              </select>
            </div>
            <div className="field">
              <label htmlFor="t-sub">Subject</label>
              <input id="t-sub" value={ticketSubject} onChange={(e) => setTicketSubject(e.target.value)} required />
            </div>
            <div className="field">
              <label htmlFor="t-msg">Message</label>
              <textarea id="t-msg" rows={3} value={ticketMessage} onChange={(e) => setTicketMessage(e.target.value)} required />
            </div>
            <button type="submit" className="btn btn-navy" disabled={busy}>
              Submit Support Ticket
            </button>
          </form>
          {tickets.length > 0 && (
            <div style={{ marginTop: 14, borderTop: "1px solid var(--border)", paddingTop: 10 }}>
              <div style={{ fontSize: 12, fontWeight: 700, marginBottom: 6 }}>Recent Tickets ({tickets.length})</div>
              {tickets.map((t) => (
                <div key={t.id} style={{ fontSize: 13, marginBottom: 6 }}>
                  <span className="badge badge-blue" style={{ marginRight: 6 }}>{t.status}</span>
                  <strong>{t.subject}</strong>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
