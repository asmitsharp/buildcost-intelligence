"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { fetchProjects } from "@/lib/api";
import { getStoredUser } from "@/lib/auth";
import { useLang } from "@/lib/i18n";
import { floorsLabel, hasReport, isPaidStatus, rupees, statusLabel, statusTone } from "@/lib/plain";
import type { ProjectRecord } from "@/lib/types";

export default function MyChecksPage() {
  const { t } = useLang();
  const [projects, setProjects] = useState<ProjectRecord[]>([]);
  const [loading, setLoading] = useState(true);
  const [signedIn, setSignedIn] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!getStoredUser()) {
      setSignedIn(false);
      setLoading(false);
      return;
    }
    fetchProjects()
      .then(setProjects)
      .catch((err) =>
        setError(
          t("We couldn't load your checks. Please refresh the page.", "आपकी जाँचें लोड नहीं हो पाईं। कृपया पेज रीफ़्रेश करें।") +
            (err instanceof Error ? ` (${err.message})` : ""),
        ),
      )
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <div className="row-between" style={{ marginBottom: 20 }}>
        <div>
          <h1 style={{ margin: "0 0 4px" }}>{t("My checks", "मेरी जाँचें")}</h1>
          <p className="muted" style={{ margin: 0 }}>
            {t("Every quote you've asked us to check, and where each one stands.", "जो भी कोटेशन आपने जाँचने को दिए, और हर एक की स्थिति।")}
          </p>
        </div>
        <Link href="/start" className="btn btn-primary">
          {t("Check a new quote", "नया कोटेशन जाँचें")}
        </Link>
      </div>

      {error && (
        <div className="notice notice-error" role="alert">
          {error}
        </div>
      )}

      {loading ? (
        <p className="muted">{t("Loading…", "लोड हो रहा है…")}</p>
      ) : !signedIn ? (
        <div className="panel">
          <h2>{t("Sign in to see your checks", "अपनी जाँचें देखने के लिए साइन इन करें")}</h2>
          <Link href="/login?next=/dashboard" className="btn btn-primary">
            {t("Sign in", "साइन इन करें")}
          </Link>
        </div>
      ) : projects.length === 0 ? (
        <div className="panel">
          <h2>{t("No checks yet", "अभी कोई जाँच नहीं")}</h2>
          <p className="muted">
            {t("Upload your contractor's quote and we'll tell you if it's fair.", "अपने ठेकेदार का कोटेशन अपलोड करें, हम बताएँगे कि वह सही है या नहीं।")}
          </p>
          <Link href="/start" className="btn btn-primary">
            {t("Check my quote", "मेरा कोटेशन जाँचें")}
          </Link>
        </div>
      ) : (
        <ul className="project-list">
          {projects.map((p) => {
            const tone = statusTone(p.status);
            return (
              <li key={p.id} className="project-card">
                <div>
                  <h2 style={{ fontSize: 19, margin: "0 0 4px" }}>{p.title}</h2>
                  <p className="small muted" style={{ margin: 0 }}>
                    {p.city_name}, {floorsLabel(p.floors_label, t)}, {Number(p.built_up_area_sqft).toLocaleString("en-IN")} {t("sq ft", "वर्ग फ़ुट")}
                    {p.latest_quote ? `, ${rupees(p.latest_quote.total_fee_inr)}` : ""}
                  </p>
                  <p className="small muted mono" style={{ margin: "2px 0 0" }}>
                    {p.project_code}
                  </p>
                </div>
                <div className="row" style={{ gap: 10 }}>
                  <span className="status" data-tone={tone}>
                    {statusLabel(p.status, t)}
                  </span>
                  {hasReport(p.status) ? (
                    <Link href={`/projects/${p.id}/report`} className="btn btn-primary btn-small">
                      {t("Open report", "रिपोर्ट खोलें")}
                    </Link>
                  ) : isPaidStatus(p.status) ? (
                    <Link href={`/projects/${p.id}/confirm`} className="btn btn-small">
                      {p.status === "NEEDS_USER_CONFIRMATION" ? t("Answer questions", "सवालों के जवाब दें") : t("Open", "खोलें")}
                    </Link>
                  ) : p.status === "CANCELLED" || p.status === "CLOSED" ? null : (
                    <Link href="/start" className="btn btn-small">
                      {t("Start again", "फिर से शुरू करें")}
                    </Link>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
