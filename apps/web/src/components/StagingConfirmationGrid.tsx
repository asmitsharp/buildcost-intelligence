"use client";

import { useState } from "react";
import { formatINR } from "@/lib/format";
import type { BrassMode, ConfirmationDecision, StagingRecord } from "@/lib/types";

interface EditableRowState {
  wbs_code: string;
  raw_unit: string;
  brass_mode: BrassMode;
  quantity: string;
  rate_inr: string;
  stated_amount_inr: string;
  reject: boolean;
}

export function StagingConfirmationGrid({
  records,
  submitting,
  onSubmitConfirmations,
}: {
  records: StagingRecord[];
  submitting: boolean;
  onSubmitConfirmations: (decisions: ConfirmationDecision[]) => void;
}) {
  const flagged = records.filter((r) => r.review_status === "PENDING");
  const autoPromoted = records.filter((r) => r.review_status !== "PENDING");

  const [edits, setEdits] = useState<Record<string, EditableRowState>>(() => {
    const initial: Record<string, EditableRowState> = {};
    for (const r of flagged) {
      initial[r.id] = {
        wbs_code: r.wbs_code,
        raw_unit: r.raw_unit,
        brass_mode: r.brass_mode || "",
        quantity: r.quantity,
        rate_inr: r.rate_inr,
        stated_amount_inr: r.stated_amount_inr,
        reject: false,
      };
    }
    return initial;
  });

  function updateField<K extends keyof EditableRowState>(id: string, key: K, val: EditableRowState[K]) {
    setEdits((prev) => ({
      ...prev,
      [id]: {
        ...prev[id],
        [key]: val,
      },
    }));
  }

  function handleConfirmAll() {
    const decisions: ConfirmationDecision[] = flagged.map((r) => {
      const e = edits[r.id];
      return {
        record_id: r.id,
        reject: e?.reject ?? false,
        wbs_code: e?.wbs_code,
        raw_unit: e?.raw_unit,
        brass_mode: e?.brass_mode,
        quantity: e?.quantity,
        rate_inr: e?.rate_inr,
        stated_amount_inr: e?.stated_amount_inr,
      };
    });
    onSubmitConfirmations(decisions);
  }

  return (
    <div className="card">
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
        <div>
          <h3 style={{ margin: 0 }}>Guided Staging Confirmation ({flagged.length} Flagged / {autoPromoted.length} Auto-Promoted)</h3>
          <p style={{ margin: "4px 0 0", color: "#4b5563", fontSize: "0.88rem" }}>
            High-confidence digital rows (&ge; 0.85) promote automatically. Confirm ambiguous units, OCR numbers, or arithmetic lines below.
          </p>
        </div>
        <button className="btn" type="button" onClick={handleConfirmAll} disabled={submitting}>
          {submitting ? "Running IS 1200 Engine & QA Gate..." : "Confirm & Run Deterministic Audit"}
        </button>
      </div>

      {flagged.length > 0 && (
        <div style={{ overflowX: "auto", marginBottom: 20 }}>
          <table>
            <thead>
              <tr>
                <th>Item & Flag Reason</th>
                <th>Description</th>
                <th>Unit / Brass Disambiguation</th>
                <th>Qty</th>
                <th>Rate (₹)</th>
                <th>Stated Amt (₹)</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {flagged.map((r) => {
                const e = edits[r.id] || {
                  wbs_code: r.wbs_code,
                  raw_unit: r.raw_unit,
                  brass_mode: r.brass_mode || "",
                  quantity: r.quantity,
                  rate_inr: r.rate_inr,
                  stated_amount_inr: r.stated_amount_inr,
                  reject: false,
                };
                const isBrass = e.raw_unit.trim().toLowerCase() === "brass";
                return (
                  <tr key={r.id} style={{ background: "#fffdf5" }}>
                    <td>
                      <div className="mono" style={{ fontWeight: 700 }}>{r.item_code}</div>
                      <span className="badge badge-warn">{r.confirmation_reason || "CONFIRM"}</span>
                    </td>
                    <td>
                      <div style={{ fontWeight: 600 }}>{r.description}</div>
                      <div className="mono" style={{ fontSize: "0.78rem", color: "#4b5563" }}>
                        WBS: {e.wbs_code} · Conf: {r.confidence_score}
                      </div>
                    </td>
                    <td>
                      <input
                        className="mono"
                        value={e.raw_unit}
                        onChange={(ev) => updateField(r.id, "raw_unit", ev.target.value)}
                      />
                      {isBrass && (
                        <select
                          style={{ marginTop: 6 }}
                          value={e.brass_mode}
                          onChange={(ev) => updateField(r.id, "brass_mode", ev.target.value as BrassMode)}
                        >
                          <option value="">Select Brass Meaning...</option>
                          <option value="VOLUME">Volume Brass (100 cu ft = 2.8317 m³)</option>
                          <option value="SURFACE">Surface Brass (100 sq ft = 9.2903 m²)</option>
                        </select>
                      )}
                    </td>
                    <td>
                      <input
                        className="mono"
                        value={e.quantity}
                        onChange={(ev) => updateField(r.id, "quantity", ev.target.value)}
                      />
                    </td>
                    <td>
                      <input
                        className="mono"
                        value={e.rate_inr}
                        onChange={(ev) => updateField(r.id, "rate_inr", ev.target.value)}
                      />
                    </td>
                    <td>
                      <input
                        className="mono"
                        value={e.stated_amount_inr}
                        onChange={(ev) => updateField(r.id, "stated_amount_inr", ev.target.value)}
                      />
                    </td>
                    <td>
                      <label style={{ display: "flex", alignItems: "center", gap: 6, margin: 0 }}>
                        <input
                          type="checkbox"
                          style={{ width: "auto" }}
                          checked={e.reject}
                          onChange={(ev) => updateField(r.id, "reject", ev.target.checked)}
                        />
                        Exclude
                      </label>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {autoPromoted.length > 0 && (
        <div>
          <h4 style={{ marginBottom: 8 }}>Verified / Auto-Promoted Items</h4>
          <table>
            <thead>
              <tr>
                <th>Code</th>
                <th>Description</th>
                <th>Unit</th>
                <th>Qty</th>
                <th>Rate</th>
                <th>Stated Amount</th>
                <th>Provenance</th>
              </tr>
            </thead>
            <tbody>
              {autoPromoted.map((r) => (
                <tr key={r.id}>
                  <td className="mono">{r.item_code}</td>
                  <td>{r.description}</td>
                  <td className="mono">{r.raw_unit}</td>
                  <td className="mono">{r.quantity}</td>
                  <td className="mono">{formatINR(r.rate_inr)}</td>
                  <td className="mono">{formatINR(r.stated_amount_inr)}</td>
                  <td>
                    <span className="badge badge-ok">{r.review_status}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
