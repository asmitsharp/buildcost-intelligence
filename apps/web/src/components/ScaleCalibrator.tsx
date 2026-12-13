"use client";

import { useState } from "react";
import { calibrateRevisionScale } from "@/lib/api";
import { useLang } from "@/lib/i18n";
import type { DocumentRevisionRecord } from "@/lib/types";

interface Point {
  x: number;
  y: number;
}

export function ScaleCalibrator({
  revision,
  onCalibrated,
}: {
  revision: DocumentRevisionRecord;
  onCalibrated: (updated: DocumentRevisionRecord) => void;
}) {
  const { t } = useLang();
  const [p1, setP1] = useState<Point | null>({ x: 100, y: 180 });
  const [p2, setP2] = useState<Point | null>({ x: 460, y: 180 });
  const [realLen, setRealLen] = useState("3.60");
  const [unit, setUnit] = useState<"m" | "ft">("m");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function handleSvgClick(e: React.MouseEvent<SVGSVGElement>) {
    const rect = e.currentTarget.getBoundingClientRect();
    const x = Math.round(((e.clientX - rect.left) / rect.width) * 600);
    const y = Math.round(((e.clientY - rect.top) / rect.height) * 320);

    if (!p1 || (p1 && p2)) {
      setP1({ x, y });
      setP2(null);
    } else {
      setP2({ x, y });
    }
  }

  const pxDistance =
    p1 && p2 ? Math.hypot(p2.x - p1.x, p2.y - p1.y).toFixed(2) : "0.00";

  async function handleSave() {
    if (!p1 || !p2) {
      setError(t("Tap the two ends of a wall first.", "पहले दीवार के दोनों सिरों पर टैप करें।"));
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const updated = await calibrateRevisionScale(revision.id, {
        x1: String(p1.x),
        y1: String(p1.y),
        x2: String(p2.x),
        y2: String(p2.y),
        real_length: realLen,
        unit,
      });
      onCalibrated(updated);
    } catch (err) {
      setError(t("The scale wasn't saved. Please try again.", "स्केल सेव नहीं हुआ। कृपया फिर कोशिश करें।") + (err instanceof Error ? ` (${err.message})` : ""));
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="scale-block">
      <div className="row-between" style={{ marginBottom: 10 }}>
        <div>
          <h3 style={{ margin: 0, fontSize: 17 }}>{revision.original_filename}</h3>
          <p className="small muted" style={{ margin: "2px 0 0" }}>
            {t(
              "Tap both ends of one wall, then type how long that wall really is.",
              "किसी एक दीवार के दोनों सिरों पर टैप करें, फिर लिखें कि वह दीवार असल में कितनी लंबी है।",
            )}
          </p>
        </div>
        {revision.calibration_px_per_m ? (
          <span className="badge badge-ok">{t("Scale saved", "स्केल सेव हुआ")}</span>
        ) : (
          <span className="badge badge-warn">{t("No scale yet", "अभी स्केल नहीं")}</span>
        )}
      </div>

      <div className="scale-box">
        <svg viewBox="0 0 600 320" style={{ width: "100%", height: "auto", display: "block", cursor: "crosshair" }} onClick={handleSvgClick}>
          <defs>
            <pattern id={`grid-${revision.id}`} width="30" height="30" patternUnits="userSpaceOnUse">
              <path d="M 30 0 L 0 0 0 30" fill="none" stroke="#d9dbd3" strokeWidth="1" />
            </pattern>
          </defs>
          <rect width="600" height="320" fill={`url(#grid-${revision.id})`} />
          <rect x="100" y="60" width="360" height="200" fill="none" stroke="#17202b" strokeWidth="4" />
          <text x="280" y="165" fill="#5b6470" fontSize="14" textAnchor="middle">
            {t("Room", "कमरा")}
          </text>
          {p1 && <circle cx={p1.x} cy={p1.y} r="7" fill="#c42b1c" />}
          {p2 && <circle cx={p2.x} cy={p2.y} r="7" fill="#c42b1c" />}
          {p1 && p2 && <line x1={p1.x} y1={p1.y} x2={p2.x} y2={p2.y} stroke="#c42b1c" strokeWidth="3" strokeDasharray="8 5" />}
        </svg>
      </div>

      <div className="two-col" style={{ marginTop: 12, alignItems: "end" }}>
        <div className="field" style={{ marginBottom: 0 }}>
          <label htmlFor={`len-${revision.id}`}>{t("Real length of that wall", "उस दीवार की असली लंबाई")}</label>
          <div className="row" style={{ gap: 8 }}>
            <input
              id={`len-${revision.id}`}
              className="num"
              type="number"
              inputMode="decimal"
              step="0.01"
              value={realLen}
              onChange={(e) => setRealLen(e.target.value)}
              style={{ flex: 1 }}
            />
            <select value={unit} onChange={(e) => setUnit(e.target.value as "m" | "ft")} aria-label={t("Unit", "इकाई")} style={{ width: 110 }}>
              <option value="m">{t("metres", "मीटर")}</option>
              <option value="ft">{t("feet", "फ़ुट")}</option>
            </select>
          </div>
          <p className="field-hint">
            {t(`Line on screen: ${pxDistance} px`, `स्क्रीन पर लाइन: ${pxDistance} px`)}
          </p>
        </div>
        <div className="field" style={{ marginBottom: 0 }}>
          <button className="btn btn-ink" type="button" onClick={handleSave} disabled={saving}>
            {saving ? t("Saving…", "सेव हो रहा है…") : t("Save scale", "स्केल सेव करें")}
          </button>
        </div>
      </div>
      {error && (
        <div className="notice notice-error" role="alert" style={{ marginTop: 10 }}>
          {error}
        </div>
      )}
    </div>
  );
}
