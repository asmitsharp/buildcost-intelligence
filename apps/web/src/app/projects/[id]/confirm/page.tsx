"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { HouseDetailsForm } from "@/components/HouseDetailsForm";
import { ScaleCalibrator } from "@/components/ScaleCalibrator";
import { StagingConfirmationGrid } from "@/components/StagingConfirmationGrid";
import { confirmProject, fetchConfirmationTasks, fetchProjectReports, generateReports } from "@/lib/api";
import { useLang } from "@/lib/i18n";
import { coverageLevelLabel, coverageSentence, findingLabel, floorsLabel, hasReport, rupees, statusLabel, statusTone } from "@/lib/plain";
import type {
  AuditFinding,
  ConfirmationDecision,
  DocumentRevisionRecord,
  GateResult,
  HouseGeometry,
  ProjectRecord,
  QuantityCoverage,
  ReportRecord,
  StagingRecord,
} from "@/lib/types";

const STILL_READING = ["PAID", "EXTRACTING"];

export default function ProjectConfirmPage() {
  const params = useParams<{ id: string }>();
  const projectId = params?.id || "";
  const { t } = useLang();

  const [project, setProject] = useState<ProjectRecord | null>(null);
  const [revisions, setRevisions] = useState<DocumentRevisionRecord[]>([]);
  const [stagingRecords, setStagingRecords] = useState<StagingRecord[]>([]);
  const [gateResult, setGateResult] = useState<GateResult | null>(null);
  const [findings, setFindings] = useState<AuditFinding[]>([]);
  const [reports, setReports] = useState<ReportRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [generating, setGenerating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [geometry, setGeometry] = useState<HouseGeometry | null>(null);
  const [coverage, setCoverage] = useState<QuantityCoverage | null>(null);

  const loadTasks = useCallback(async () => {
    if (!projectId) return;
    setLoading(true);
    setError(null);
    try {
      const data = await fetchConfirmationTasks(projectId);
      setProject(data.project);
      setRevisions(data.revisions || []);
      setStagingRecords(data.staging_records || []);
      if (data.project.latest_gate) {
        setGateResult(data.project.latest_gate);
      }
      if (data.project.status === "DELIVERED" || data.project.status === "CLOSED") {
        const repList = await fetchProjectReports(projectId);
        setReports(repList);
      }
    } catch (err) {
      setError(
        t("We couldn't load this check. Please refresh the page.", "यह जाँच लोड नहीं हो पाई। कृपया पेज रीफ़्रेश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setLoading(false);
    }
    // The words of the error follow the language at the time it happens; reloading on a language
    // switch would throw away what the customer typed.
  }, [projectId]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    loadTasks();
  }, [loadTasks]);

  function handleRevisionCalibrated(updated: DocumentRevisionRecord) {
    setRevisions((prev) => prev.map((r) => (r.id === updated.id ? updated : r)));
  }

  async function handleConfirmSubmit(decisions: ConfirmationDecision[]) {
    setSubmitting(true);
    setError(null);
    try {
      const res = await confirmProject(projectId, decisions, { "CHK-03": true, "CHK-04": true }, geometry);
      setProject(res.project);
      setCoverage(res.coverage || null);
      setGateResult(res.gate_result);
      setFindings(res.findings || []);
      await loadTasks();
      window.setTimeout(() => document.getElementById("result")?.scrollIntoView({ behavior: "smooth", block: "start" }), 50);
    } catch (err) {
      setError(
        t("The check didn't finish. Please try again.", "जाँच पूरी नहीं हुई। कृपया फिर कोशिश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleGenerateBundle() {
    setGenerating(true);
    setError(null);
    try {
      const res = await generateReports(projectId);
      setProject(res.project);
      setReports(res.reports || []);
    } catch (err) {
      setError(
        t("Your report couldn't be made just now. Please try again.", "अभी आपकी रिपोर्ट नहीं बन पाई। कृपया फिर कोशिश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setGenerating(false);
    }
  }

  const drawingRevisions = revisions.filter((r) => r.category === "ARCH_DRAWING" || r.category === "STRUCT_DRAWING");

  if (loading && !project) {
    return <p className="muted">{t("Loading…", "लोड हो रहा है…")}</p>;
  }

  if (!project) {
    return (
      <div className="narrow">
        {error && (
          <div className="notice notice-error" role="alert">
            {error}
          </div>
        )}
        <Link href="/dashboard" className="btn">
          {t("Back to my checks", "मेरी जाँचों पर वापस")}
        </Link>
      </div>
    );
  }

  const done = hasReport(project.status);
  const stillReading = STILL_READING.includes(project.status) && stagingRecords.length === 0;
  const problems = findings.filter((f) => f.severity !== "VERIFIED");
  const moneyAtRisk = problems.reduce((sum, f) => sum + Math.max(0, Number(f.financial_impact_inr) || 0), 0);
  const reportReady = project.status === "DELIVERED" || project.status === "CLOSED" || reports.length > 0;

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

      {stillReading && (
        <div className="panel">
          <h2>{t("We're reading your quote", "हम आपका कोटेशन पढ़ रहे हैं")}</h2>
          <p className="panel-lead">
            {t(
              "This usually takes a minute or two. You can fill in your house measurements below while you wait.",
              "आमतौर पर एक-दो मिनट लगते हैं। तब तक आप नीचे अपने घर की नाप भर सकते हैं।",
            )}
          </p>
          <button type="button" className="btn" onClick={() => loadTasks()} disabled={loading}>
            {loading ? t("Checking…", "देख रहे हैं…") : t("Check again", "फिर देखें")}
          </button>
        </div>
      )}

      {!done && (
        <>
          <HouseDetailsForm projectId={projectId} onChange={setGeometry} floorsLabel={project.floors_label} />

          {drawingRevisions.length > 0 && (
            <details className="fold panel">
              <summary>{t("Drawing scale (only for photos or scanned plans)", "नक्शे का स्केल (सिर्फ़ फ़ोटो या स्कैन किए नक्शे के लिए)")}</summary>
              <div className="fold-body">
                <p className="small muted">
                  {t(
                    "If your plan is a photo or a scan, tell us how long one wall is so we can read the other sizes from it. Skip this if you typed your room sizes above.",
                    "अगर आपका नक्शा फ़ोटो या स्कैन है, तो किसी एक दीवार की लंबाई बताएँ ताकि हम बाकी नाप पढ़ सकें। ऊपर कमरों के नाप भर दिए हैं तो इसे छोड़ दें।",
                  )}
                </p>
                {drawingRevisions.map((rev) => (
                  <ScaleCalibrator key={rev.id} revision={rev} onCalibrated={handleRevisionCalibrated} />
                ))}
              </div>
            </details>
          )}

          {!stillReading && (
            <>
              {!geometry && (
                <div className="notice notice-info">
                  {t(
                    "Tip: press \"Measure my house\" above first. Without your measurements we can only check rates, not whether the quote asks for too much material.",
                    "सुझाव: पहले ऊपर \"मेरा घर नापें\" दबाएँ। आपकी नाप के बिना हम सिर्फ़ रेट जाँच सकते हैं, यह नहीं कि कोटेशन में ज़्यादा सामग्री तो नहीं माँगी गई।",
                  )}
                </div>
              )}
              <StagingConfirmationGrid records={stagingRecords} submitting={submitting} onSubmitConfirmations={handleConfirmSubmit} />
            </>
          )}
        </>
      )}

      {gateResult && (
        <section id="result" className="panel">
          {gateResult.passed ? (
            <>
              <h2>{t("Your quote has been checked", "आपका कोटेशन जाँच लिया गया")}</h2>
              {findings.length > 0 && (
                <p className="panel-lead">
                  {problems.length === 0
                    ? t("We didn't find any problems.", "हमें कोई गड़बड़ी नहीं मिली।")
                    : t(
                        `We found ${problems.length} thing(s) to ask your contractor about${moneyAtRisk > 0 ? `, worth about ${rupees(moneyAtRisk)}` : ""}.`,
                        `हमें ${problems.length} बात(ें) मिलीं जो ठेकेदार से पूछनी हैं${moneyAtRisk > 0 ? `, करीब ${rupees(moneyAtRisk)} की` : ""}।`,
                      )}
                </p>
              )}
              {problems.length > 0 && (
                <ul className="summary-list" style={{ listStyle: "none", padding: 0 }}>
                  {problems.slice(0, 6).map((f, idx) => (
                    <li key={idx} className="row-between" style={{ padding: "8px 0", borderBottom: "1px solid var(--border)" }}>
                      <span>{findingLabel(f.finding_code, t)}</span>
                      {Number(f.financial_impact_inr) > 0 && <strong className="num">{rupees(f.financial_impact_inr)}</strong>}
                    </li>
                  ))}
                </ul>
              )}
              {coverage && (
                <p className="coverage-line">
                  <span className="badge badge-blue">{coverageLevelLabel(coverage.level, t)}</span> {coverageSentence(coverage, t)}
                </p>
              )}
              <div className="action-bar">
                {reportReady ? (
                  <Link href={`/projects/${projectId}/report`} className="btn btn-primary">
                    {t("Open my report", "मेरी रिपोर्ट खोलें")}
                  </Link>
                ) : (
                  <button className="btn btn-primary" type="button" onClick={handleGenerateBundle} disabled={generating}>
                    {generating ? t("Making your report…", "आपकी रिपोर्ट बन रही है…") : t("Make my report", "मेरी रिपोर्ट बनाएँ")}
                  </button>
                )}
              </div>
            </>
          ) : (
            <>
              <h2>{t("We need a little more before we can finish", "पूरा करने से पहले थोड़ा और चाहिए")}</h2>
              <p className="panel-lead">
                {t(
                  "Something in the check didn't add up, so we haven't made a report. Look over the lines above, fix anything that looks wrong and press \"Check my quote\" again. If it still stops here, write to us from your report page and we'll sort it out free.",
                  "जाँच में कुछ मेल नहीं खाया, इसलिए रिपोर्ट नहीं बनी। ऊपर की लाइनें देखें, जो गलत लगे उसे ठीक करें और फिर \"मेरा कोटेशन जाँचें\" दबाएँ। फिर भी यहीं रुके तो रिपोर्ट पेज से हमें लिखें, हम मुफ़्त में ठीक करेंगे।",
                )}
              </p>
              {gateResult.blockers && gateResult.blockers.length > 0 && (
                <details className="fold">
                  <summary>{t("Details for our team", "हमारी टीम के लिए जानकारी")}</summary>
                  <ul className="fold-body small">
                    {gateResult.blockers.map((b) => (
                      <li key={b}>{b}</li>
                    ))}
                  </ul>
                </details>
              )}
            </>
          )}
        </section>
      )}

      {done && !gateResult && (
        <div className="panel">
          <h2>{t("Your check is done", "आपकी जाँच पूरी हो गई")}</h2>
          <Link href={`/projects/${projectId}/report`} className="btn btn-primary">
            {t("Open my report", "मेरी रिपोर्ट खोलें")}
          </Link>
        </div>
      )}
    </div>
  );
}
