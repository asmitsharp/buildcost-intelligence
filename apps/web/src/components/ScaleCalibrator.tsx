"use client";

import { useState } from "react";
import { calibrateRevisionScale } from "@/lib/api";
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
      setError("Click two points on a known wall or grid line first.");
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
      setError(err instanceof Error ? err.message : "Calibration failed");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="card">
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
        <div>
          <h3 style={{ margin: 0 }}>2-Point Drawing Scale Calibration</h3>
          <p style={{ margin: "4px 0 0", color: "#4b5563", fontSize: "0.88rem" }}>
            File: <span className="mono">{revision.original_filename}</span> — Click two endpoints of any known
            dimension line on the floor plan.
          </p>
        </div>
        {revision.calibration_px_per_m ? (
          <span className="badge badge-ok">
            USER_CONFIRMED: {revision.calibration_px_per_m} px/m
          </span>
        ) : (
          <span className="badge badge-warn">SCALE_MISSING</span>
        )}
      </div>

      <div className="canvas-box">
        <svg
          viewBox="0 0 600 320"
          style={{ width: "100%", height: "auto", display: "block" }}
          onClick={handleSvgClick}
        >
          <defs>
            <pattern id="draftGrid" width="30" height="30" patternUnits="userSpaceOnUse">
              <path d="M 30 0 L 0 0 0 30" fill="none" stroke="#163544" strokeWidth="1" />
            </pattern>
          </defs>
          <rect width="600" height="320" fill="url(#draftGrid)" />
          {/* Architectural sample room walls for visual drafting reference */}
          <rect x="100" y="60" width="360" height="200" fill="none" stroke="#38bdf8" strokeWidth="4" />
          <text x="245" y="155" fill="#bae6fd" fontSize="13" fontFamily="monospace">
            MASTER BEDROOM
          </text>
          <text x="235" y="198" fill="#7dd3fc" fontSize="12" fontFamily="monospace">
            Known Span (click P1 → P2)
          </text>
          {p1 && <circle cx={p1.x} cy={p1.y} r="6" fill="#f59e0b" />}
          {p2 && <circle cx={p2.x} cy={p2.y} r="6" fill="#10b981" />}
          {p1 && p2 && (
            <line
              x1={p1.x}
              y1={p1.y}
              x2={p2.x}
              y2={p2.y}
              stroke="#fbbf24"
              strokeWidth="2.5"
              strokeDasharray="6 4"
            />
          )}
        </svg>
      </div>

      <div className="grid-2" style={{ marginTop: 14, alignItems: "end" }}>
        <div>
          <label>Measured Pixel Span (Canvas)</label>
          <input className="mono" value={`${pxDistance} px`} readOnly />
        </div>
        <div>
          <label>Real-World Wall / Grid Length</label>
          <input
            className="mono"
            type="number"
            step="0.01"
            value={realLen}
            onChange={(e) => setRealLen(e.target.value)}
          />
        </div>
        <div>
          <label>Unit</label>
          <select value={unit} onChange={(e) => setUnit(e.target.value as "m" | "ft")}>
            <option value="m">Meters (m)</option>
            <option value="ft">Feet (ft)</option>
          </select>
        </div>
        <div>
          <button className="btn" type="button" onClick={handleSave} disabled={saving}>
            {saving ? "Calibrating..." : "Lock Drawing Scale"}
          </button>
        </div>
      </div>
      {error && (
        <p style={{ color: "#991b1b", marginTop: 10, fontSize: "0.88rem" }}>{error}</p>
      )}
    </div>
  );
}
