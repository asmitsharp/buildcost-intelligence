"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { HouseDetailsForm } from "@/components/HouseDetailsForm";
import { ScaleCalibrator } from "@/components/ScaleCalibrator";
import { StagingConfirmationGrid } from "@/components/StagingConfirmationGrid";
import {
  confirmProject,
  fetchConfirmationTasks,
  fetchProjectReports,
  generateReports,
  getReportDownloadUrl,
} from "@/lib/api";
import { formatINR } from "@/lib/format";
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

export default function ProjectConfirmPage() {
  const params = useParams<{ id: string }>();
  const projectId = params?.id || "";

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
      setError(err instanceof Error ? err.message : "Failed to load confirmation tasks");
    } finally {
      setLoading(false);
    }
  }, [projectId]);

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
    } catch (err) {
      setError(err instanceof Error ? err.message : "Confirmation & evaluation failed");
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
      setError(err instanceof Error ? err.message : "Failed generating deliverable bundle");
    } finally {
      setGenerating(false);
    }
  }

  async function handleDownload(reportId: string) {
    setError(null);
    try {
      const dl = await getReportDownloadUrl(projectId, reportId);
      window.open(dl.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Download failed");
    }
  }

  const drawingRevisions = revisions.filter(
    (r) => r.category === "ARCH_DRAWING" || r.category === "STRUCT_DRAWING",
  );

  if (loading && !project) {
    return <div className="card">Loading confirmation tasks...</div>;
  }

  return (
    <div>
      {project && (
        <div className="card">
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12 }}>
            <div>
              <h1 style={{ margin: 0 }}>{project.title}</h1>
              <p style={{ margin: "4px 0 0", color: "#4b5563" }}>
                <span className="mono">{project.project_code}</span> · {project.city_name}, {project.state_name} ·{" "}
                <span className="mono">{project.built_up_area_sqft} sq ft</span> · {project.assigned_tier}
              </p>
            </div>
            <span className="badge badge-warn">{project.status}</span>
          </div>
        </div>
      )}

      {drawingRevisions.map((rev) => (
        <ScaleCalibrator key={rev.id} revision={rev} onCalibrated={handleRevisionCalibrated} />
      ))}

      <HouseDetailsForm projectId={projectId} onChange={setGeometry} />

      <StagingConfirmationGrid
        records={stagingRecords}
        submitting={submitting}
        onSubmitConfirmations={handleConfirmSubmit}
      />

      {gateResult && (
        <div className="card">
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10 }}>
            <h3 style={{ margin: 0 }}>Automated QA Gate & 5-File Deliverable Bundle</h3>
            <div style={{ display: "flex", gap: 10, alignItems: "center" }}>
              <span className={`badge ${gateResult.passed ? "badge-ok" : "badge-err"}`}>
                {gateResult.passed ? "AUTOMATED_GATE PASSED" : "BLOCKED"}
              </span>
              {gateResult.passed && (
                <>
                  <button className="btn btn-primary" type="button" onClick={handleGenerateBundle} disabled={generating}>
                    {generating ? "Generating PDFs & Excel..." : "Generate 5-File Assessment Bundle"}
                  </button>
                  <Link href={`/projects/${projectId}/report`} className="btn btn-navy">
                    Open Step 5: Executive Report &amp; Downloads →
                  </Link>
                </>
              )}
            </div>
          </div>
          {coverage && (
            <p style={{ margin: "10px 0" }}>
              <span className={`badge ${coverage.level === "HIGH" ? "badge-ok" : coverage.level === "MEDIUM" ? "badge-warn" : "badge-err"}`}>
                {coverage.level === "HIGH" ? "Well checked" : coverage.level === "MEDIUM" ? "Partly checked" : "Rates only"}
              </span>{" "}
              We measured the quantities for {coverage.measured_pct}% of the quote&apos;s value, compared{" "}
              {coverage.range_checked_pct}% against typical ranges, and checked rates only for the remaining{" "}
              {coverage.rate_only_pct}%.
            </p>
          )}
          {gateResult.sha256_checksum && (
            <p className="mono" style={{ fontSize: "0.82rem", color: "#065f46" }}>
              Immutable Snapshot SHA-256: {gateResult.sha256_checksum}
            </p>
          )}

          {reports.length > 0 && (
            <table style={{ marginBottom: 18 }}>
              <thead>
                <tr>
                  <th>Deliverable</th>
                  <th>Filename</th>
                  <th>Size</th>
                  <th>SHA-256 Prefix</th>
                  <th>Download</th>
                </tr>
              </thead>
              <tbody>
                {reports.map((rep) => (
                  <tr key={rep.id}>
                    <td className="mono">{rep.deliverable_type}</td>
                    <td className="mono">{rep.filename}</td>
                    <td className="mono">{(rep.size_bytes / 1024).toFixed(1)} KB</td>
                    <td className="mono">{rep.sha256_checksum.slice(0, 12)}...</td>
                    <td>
                      <button className="btn btn-secondary" type="button" onClick={() => handleDownload(rep.id)}>
                        Download (15m Signed URL)
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}

          {findings.length > 0 && (
            <table>
              <thead>
                <tr>
                  <th>Rule</th>
                  <th>Code</th>
                  <th>Severity</th>
                  <th>Impact</th>
                  <th>Explanation</th>
                </tr>
              </thead>
              <tbody>
                {findings.map((f, idx) => (
                  <tr key={idx}>
                    <td className="mono">{f.rule_id}</td>
                    <td className="mono">{f.finding_code}</td>
                    <td>
                      <span className={`badge ${f.severity === "CRITICAL" || f.severity === "HIGH" ? "badge-err" : "badge-warn"}`}>
                        {f.severity}
                      </span>
                    </td>
                    <td className="mono">{formatINR(f.financial_impact_inr)}</td>
                    <td>{f.explanation}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}

      {error && (
        <div className="card" style={{ borderColor: "#991b1b", background: "#fef2f2", color: "#991b1b" }}>
          {error}
        </div>
      )}
    </div>
  );
}
