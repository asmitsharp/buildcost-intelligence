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
import { useLang } from "@/lib/i18n";
import {
  coverageLevelLabel,
  coverageSentence,
  deliverableLabel,
  findingLabel,
  floorsLabel,
  rupees,
  severityLabel,
  statusLabel,
  statusTone,
} from "@/lib/plain";
import type { AuditFinding, ProjectRecord, ReportRecord, SupportTicket } from "@/lib/types";

// What the frozen snapshot (services/api/internal/qa) holds that this page reads.
interface SnapshotShape {
  contractor_total_excl_gst_inr?: string;
  assessed_total_excl_gst_inr?: string;
  variance_inr?: string;
  findings?: AuditFinding[];
  quantity_coverage?: {
    level: string;
    measured_pct: string;
    range_checked_pct: string;
    rate_only_pct: string;
  };
}

const SEVERITY_ORDER: Record<string, number> = { CRITICAL: 0, HIGH: 1, MEDIUM: 2, LOW: 3, VERIFIED: 4 };

const DELIVERABLE_ORDER = ["FINAL_ASSESSMENT_PDF", "DETAILED_BOQ_XLSX", "MEASUREMENT_SHEET_XLSX", "RATE_ANALYSIS_XLSX", "ASSUMPTIONS_PDF"];

export default function ProjectReportPage() {
  const params = useParams<{ id: string }>();
  const projectId = params?.id || "";
  const { t } = useLang();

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

  function failed(en: string, hi: string, err: unknown) {
    setError(t(en, hi) + (err instanceof Error ? ` (${err.message})` : ""));
  }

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
      failed("We couldn't load your report. Please refresh the page.", "आपकी रिपोर्ट लोड नहीं हो पाई। कृपया पेज रीफ़्रेश करें।", err);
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
      setNotice(t("Your report is ready to download.", "आपकी रिपोर्ट डाउनलोड के लिए तैयार है।"));
    } catch (err) {
      failed("Your report couldn't be made just now. Please try again.", "अभी आपकी रिपोर्ट नहीं बन पाई। कृपया फिर कोशिश करें।", err);
    } finally {
      setBusy(false);
    }
  }

  async function handleDownloadReport(reportId: string) {
    setError(null);
    try {
      const dl = await getReportDownloadUrl(projectId, reportId);
      window.open(dl.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      failed("The download didn't start. Please try again.", "डाउनलोड शुरू नहीं हुआ। कृपया फिर कोशिश करें।", err);
    }
  }

  async function handleDownloadInvoice() {
    setError(null);
    try {
      const res = await getInvoiceDownloadUrl(projectId);
      window.open(res.download.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      failed("Your receipt isn't available yet.", "आपकी रसीद अभी उपलब्ध नहीं है।", err);
    }
  }

  async function handleFreeRerun() {
    setBusy(true);
    setError(null);
    try {
      const res = await triggerFreeRerun(projectId);
      setProject(res.project);
      setNotice(
        t(
          "Your free re-check is on. Open the re-check to change your answers and check again.",
          "आपकी मुफ़्त दोबारा जाँच चालू है। दोबारा जाँच खोलें, अपने जवाब बदलें और फिर जाँचें।",
        ),
      );
    } catch (err) {
      failed("The free re-check couldn't be started.", "मुफ़्त दोबारा जाँच शुरू नहीं हो पाई।", err);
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
      setNotice(t("Message sent. We'll reply by email.", "संदेश भेज दिया। हम ईमेल से जवाब देंगे।"));
    } catch (err) {
      failed("Your message wasn't sent. Please try again.", "आपका संदेश नहीं गया। कृपया फिर कोशिश करें।", err);
    } finally {
      setBusy(false);
    }
  }

  function copyQuestion(text: string, idx: number) {
    void navigator.clipboard?.writeText(text);
    setCopiedIdx(idx);
    window.setTimeout(() => setCopiedIdx(null), 2000);
  }

  if (loading) {
    return <p className="muted">{t("Loading your report…", "आपकी रिपोर्ट लोड हो रही है…")}</p>;
  }
  if (!project) {
    return (
      <div className="narrow">
        <div className="notice notice-error" role="alert">
          {error || t("We couldn't find this check.", "यह जाँच नहीं मिली।")}
        </div>
        <Link href="/dashboard" className="btn">
          {t("Back to my checks", "मेरी जाँचों पर वापस")}
        </Link>
      </div>
    );
  }

  const snap = (project.latest_gate?.snapshot_payload || {}) as SnapshotShape;
  const findings = [...(snap.findings || [])]
    .filter((f) => f.severity !== "VERIFIED")
    .sort(
      (a, b) =>
        (SEVERITY_ORDER[a.severity] ?? 9) - (SEVERITY_ORDER[b.severity] ?? 9) ||
        Number(b.financial_impact_inr || 0) - Number(a.financial_impact_inr || 0),
    );
  const hasTotals = snap.contractor_total_excl_gst_inr !== undefined && snap.assessed_total_excl_gst_inr !== undefined;
  const variance = Number(snap.variance_inr || 0);
  const quoteIsHigher = variance > 0;
  const rank = (type: string) => {
    const i = DELIVERABLE_ORDER.indexOf(type);
    return i === -1 ? DELIVERABLE_ORDER.length : i;
  };
  const sortedReports = [...reports].sort((a, b) => rank(a.deliverable_type) - rank(b.deliverable_type));

  return (
    <div>
      <div className="flow-head">
        <h1>{project.title}</h1>
        <p className="row" style={{ gap: 10 }}>
          <span className="status" data-tone={statusTone(project.status)}>
            {statusLabel(project.status, t)}
          </span>
          <span className="small muted">
            {project.city_name}, {floorsLabel(project.floors_label, t)}, {Number(project.built_up_area_sqft).toLocaleString("en-IN")} {t("sq ft", "वर्ग फ़ुट")}
          </span>
        </p>
      </div>

      {error && (
        <div className="notice notice-error" role="alert">
          {error}
        </div>
      )}
      {notice && (
        <div className="notice notice-ok" role="status">
          {notice}
        </div>
      )}

      {!project.latest_gate?.passed ? (
        <div className="panel">
          <h2>{t("Your report isn't ready yet", "आपकी रिपोर्ट अभी तैयार नहीं है")}</h2>
          <p className="panel-lead">
            {t("A few questions about your house are still open.", "आपके घर के बारे में कुछ सवाल अभी बाकी हैं।")}
          </p>
          <Link href={`/projects/${project.id}/confirm`} className="btn btn-primary">
            {t("Answer the questions", "सवालों के जवाब दें")}
          </Link>
        </div>
      ) : (
        <>
          {hasTotals && (
            <div className={`money-head${quoteIsHigher ? "" : " is-fine"}`}>
              <div className="big">{rupees(Math.abs(variance))}</div>
              <p className="big-caption">
                {quoteIsHigher
                  ? t(
                      "more in the quote than our check of the same work. Here is what to ask your contractor.",
                      "उसी काम की हमारी जाँच से कोटेशन में इतना ज़्यादा है। ठेकेदार से ये पूछें।",
                    )
                  : t(
                      "less in the quote than our check of the same work. The total looks fair, but read the points below before you sign.",
                      "उसी काम की हमारी जाँच से कोटेशन में इतना कम है। कुल रकम ठीक लगती है, पर साइन करने से पहले नीचे की बातें पढ़ लें।",
                    )}
              </p>
              <dl className="totals">
                <div>
                  <dt>{t("Contractor's quote", "ठेकेदार का कोटेशन")}</dt>
                  <dd>{rupees(snap.contractor_total_excl_gst_inr)}</dd>
                </div>
                <div>
                  <dt>{t("Our check", "हमारी जाँच")}</dt>
                  <dd>{rupees(snap.assessed_total_excl_gst_inr)}</dd>
                </div>
              </dl>
              <p className="small muted" style={{ margin: "10px 0 0" }}>
                {t("Both totals are before GST.", "दोनों रकम GST से पहले की हैं।")}
              </p>
            </div>
          )}

          <section className="panel">
            <h2>
              {findings.length === 0
                ? t("We didn't find anything to question", "पूछने लायक कुछ नहीं मिला")
                : t(`${findings.length} thing(s) to ask your contractor`, `ठेकेदार से पूछने की ${findings.length} बात(ें)`)}
            </h2>
            {findings.map((f, idx) => {
              const impact = Number(f.financial_impact_inr || 0);
              const shareText = `${f.contractor_question}`;
              return (
                <div className="flag" key={`${f.rule_id}-${idx}`}>
                  <div className="flag-top">
                    <h3>{findingLabel(f.finding_code, t)}</h3>
                    {impact > 0 && <span className="flag-amount">{rupees(impact)}</span>}
                  </div>
                  <p className="small muted" style={{ margin: "0 0 4px" }}>
                    {severityLabel(f.severity, t)}
                  </p>
                  <p>{f.explanation}</p>
                  {f.contractor_question && (
                    <div className="ask">
                      <div className="ask-label">{t("Ask your contractor", "ठेकेदार से पूछें")}</div>
                      <p className="ask-text">{f.contractor_question}</p>
                      <div className="row" style={{ gap: 8, marginTop: 8 }}>
                        <button type="button" className="btn btn-small" onClick={() => copyQuestion(f.contractor_question, idx)}>
                          {copiedIdx === idx ? t("Copied", "कॉपी हो गया") : t("Copy question", "सवाल कॉपी करें")}
                        </button>
                        <a
                          className="btn btn-small"
                          href={`https://wa.me/?text=${encodeURIComponent(shareText)}`}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {t("Send on WhatsApp", "WhatsApp पर भेजें")}
                        </a>
                      </div>
                    </div>
                  )}
                </div>
              );
            })}
            {snap.quantity_coverage && (
              <p className="coverage-line" style={{ marginTop: 16 }}>
                <span className="badge badge-blue">{coverageLevelLabel(snap.quantity_coverage.level, t)}</span>{" "}
                {coverageSentence(snap.quantity_coverage, t)}
              </p>
            )}
          </section>

          <section className="panel">
            <h2>{t("Your files", "आपकी फ़ाइलें")}</h2>
            {sortedReports.length > 0 ? (
              <>
                <p className="panel-lead">
                  {t(
                    "The PDF is the report to read and share. The Excel sheets show every line, if you or your engineer want the detail.",
                    "PDF पढ़ने और भेजने वाली रिपोर्ट है। Excel शीट में हर लाइन है, अगर आपको या आपके इंजीनियर को पूरा हिसाब देखना हो।",
                  )}
                </p>
                {sortedReports.map((rep) => (
                  <div className="download-row" key={rep.id}>
                    <div>
                      <strong>{deliverableLabel(rep.deliverable_type, t)}</strong>
                      <span className="kind">
                        {rep.deliverable_type.endsWith("PDF") ? "PDF" : "Excel"}, {Math.max(1, Math.round(rep.size_bytes / 1024))} KB
                      </span>
                    </div>
                    <button
                      type="button"
                      className={rep.deliverable_type === "FINAL_ASSESSMENT_PDF" ? "btn btn-primary btn-small" : "btn btn-small"}
                      onClick={() => handleDownloadReport(rep.id)}
                    >
                      {t("Download", "डाउनलोड")}
                    </button>
                  </div>
                ))}
              </>
            ) : (
              <>
                <p className="panel-lead">{t("Your check is done. Make the report to download it.", "आपकी जाँच पूरी है। डाउनलोड के लिए रिपोर्ट बनाएँ।")}</p>
                <button type="button" className="btn btn-primary" disabled={busy} onClick={handleGenerateBundle}>
                  {busy ? t("Making your report…", "आपकी रिपोर्ट बन रही है…") : t("Make my report", "मेरी रिपोर्ट बनाएँ")}
                </button>
              </>
            )}
            <div className="download-row">
              <div>
                <strong>{t("Payment receipt", "भुगतान की रसीद")}</strong>
                <span className="kind">PDF</span>
              </div>
              <button type="button" className="btn btn-small" onClick={handleDownloadInvoice}>
                {t("Download", "डाउनलोड")}
              </button>
            </div>
          </section>
        </>
      )}

      <div className="two-col">
        <section className="panel">
          <h2 style={{ fontSize: 20 }}>{t("Contractor changed the quote?", "ठेकेदार ने कोटेशन बदला?")}</h2>
          <p className="muted">
            {t(
              "You get one free re-check within 48 hours of your report.",
              "रिपोर्ट मिलने के 48 घंटे के अंदर एक दोबारा जाँच मुफ़्त है।",
            )}
          </p>
          {project.free_rerun_used ? (
            <Link href={`/projects/${project.id}/confirm`} className="btn">
              {t("Open the re-check", "दोबारा जाँच खोलें")}
            </Link>
          ) : (
            <button type="button" className="btn" disabled={busy || project.status !== "DELIVERED"} onClick={handleFreeRerun}>
              {t("Start my free re-check", "मेरी मुफ़्त दोबारा जाँच शुरू करें")}
            </button>
          )}
        </section>

        <section className="panel">
          <h2 style={{ fontSize: 20 }}>{t("Need help?", "मदद चाहिए?")}</h2>
          <form onSubmit={handleTicketSubmit}>
            <div className="field">
              <label htmlFor="t-cat">{t("About", "किस बारे में")}</label>
              <select id="t-cat" value={ticketCategory} onChange={(e) => setTicketCategory(e.target.value)}>
                <option value="REPORT_CLARIFICATION">{t("Something in my report", "मेरी रिपोर्ट में कुछ")}</option>
                <option value="BILLING_INVOICE">{t("Payment or receipt", "भुगतान या रसीद")}</option>
                <option value="DOCUMENT_REUPLOAD">{t("Uploading my files", "फ़ाइलें अपलोड करना")}</option>
              </select>
            </div>
            <div className="field">
              <label htmlFor="t-sub">{t("Subject", "विषय")}</label>
              <input id="t-sub" value={ticketSubject} onChange={(e) => setTicketSubject(e.target.value)} required />
            </div>
            <div className="field">
              <label htmlFor="t-msg">{t("Your message", "आपका संदेश")}</label>
              <textarea id="t-msg" rows={3} value={ticketMessage} onChange={(e) => setTicketMessage(e.target.value)} required />
            </div>
            <button type="submit" className="btn btn-ink" disabled={busy}>
              {t("Send message", "संदेश भेजें")}
            </button>
          </form>
          {tickets.length > 0 && (
            <ul className="small" style={{ listStyle: "none", padding: 0, margin: "16px 0 0" }}>
              {tickets.map((tk) => (
                <li key={tk.id} className="row" style={{ gap: 8, padding: "6px 0", borderTop: "1px solid var(--border)" }}>
                  <span className="badge badge-blue">{tk.status === "OPEN" ? t("Open", "खुला") : tk.status === "RESOLVED" || tk.status === "CLOSED" ? t("Answered", "जवाब दिया") : tk.status}</span>
                  <span>{tk.subject}</span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <p style={{ marginTop: 24 }}>
        <Link href="/dashboard">{t("Back to my checks", "मेरी जाँचों पर वापस")}</Link>
      </p>
    </div>
  );
}
