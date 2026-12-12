"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { fetchProjects } from "@/lib/api";
import { formatINR } from "@/lib/format";
import type { ProjectRecord } from "@/lib/types";

export default function CustomerDashboardPage() {
  const [projects, setProjects] = useState<ProjectRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchProjects()
      .then(setProjects)
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load assessments"))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 14, marginBottom: 20 }}>
        <div>
          <h1 style={{ margin: "0 0 6px", fontSize: 28 }}>My Assessments</h1>
          <p className="muted" style={{ margin: 0 }}>
            Track active BOQ audits, complete guided confirmations, and download your 5-file deliverable packs.
          </p>
        </div>
        <Link href="/start" className="btn btn-primary">
          + Start New Assessment
        </Link>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      {loading ? (
        <div className="card">Loading your assessments...</div>
      ) : projects.length === 0 ? (
        <div className="card" style={{ textAlign: "center", padding: 40 }}>
          <h2 style={{ marginTop: 0 }}>No Assessments Yet</h2>
          <p className="muted">Upload a contractor BOQ or floor plan to run your first BIS IS 1200 audit.</p>
          <Link href="/start" className="btn btn-primary">
            Start Your First Audit →
          </Link>
        </div>
      ) : (
        <div className="card">
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Project Code</th>
                  <th>Title &amp; City</th>
                  <th>Area</th>
                  <th>Fee</th>
                  <th>Status</th>
                  <th>Next Action</th>
                </tr>
              </thead>
              <tbody>
                {projects.map((p) => {
                  const isReadyForReport = p.status === "DELIVERED" || p.status === "SNAPSHOT_FROZEN" || p.status === "CLOSED";
                  return (
                    <tr key={p.id}>
                      <td className="mono"><strong>{p.project_code}</strong></td>
                      <td>
                        <div><strong>{p.title}</strong></div>
                        <div className="muted" style={{ fontSize: 12 }}>
                          {p.city_name}, {p.state_name} · {p.assigned_tier || p.service}
                        </div>
                      </td>
                      <td className="mono">{p.built_up_area_sqft} sq ft</td>
                      <td className="mono">
                        {p.latest_quote ? formatINR(p.latest_quote.total_fee_inr) : "Pending Pre-Check"}
                      </td>
                      <td>
                        <span className={`badge ${isReadyForReport ? "badge-green" : "badge-amber"}`}>
                          {p.status}
                        </span>
                      </td>
                      <td>
                        <div style={{ display: "flex", gap: 8 }}>
                          {isReadyForReport ? (
                            <Link href={`/projects/${p.id}/report`} className="btn btn-primary">
                              View Report &amp; Downloads
                            </Link>
                          ) : (
                            <Link href={`/projects/${p.id}/confirm`} className="btn">
                              Open Confirmation
                            </Link>
                          )}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
