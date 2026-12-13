"use client";

import { useState } from "react";
import { useLang } from "@/lib/i18n";
import { reasonLabel, rupees } from "@/lib/plain";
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

function startState(r: StagingRecord): EditableRowState {
  return {
    wbs_code: r.wbs_code,
    raw_unit: r.raw_unit,
    brass_mode: r.brass_mode || "",
    quantity: r.quantity,
    rate_inr: r.rate_inr,
    stated_amount_inr: r.stated_amount_inr,
    reject: false,
  };
}

// The lines we couldn't read with confidence, one card each, so a homeowner can fix a number
// on a phone. The decisions sent to the API are the same as before.
export function StagingConfirmationGrid({
  records,
  submitting,
  onSubmitConfirmations,
}: {
  records: StagingRecord[];
  submitting: boolean;
  onSubmitConfirmations: (decisions: ConfirmationDecision[]) => void;
}) {
  const { t } = useLang();
  const flagged = records.filter((r) => r.review_status === "PENDING");
  const autoPromoted = records.filter((r) => r.review_status !== "PENDING");

  const [edits, setEdits] = useState<Record<string, EditableRowState>>(() => {
    const initial: Record<string, EditableRowState> = {};
    for (const r of flagged) initial[r.id] = startState(r);
    return initial;
  });

  function updateField<K extends keyof EditableRowState>(id: string, key: K, val: EditableRowState[K]) {
    setEdits((prev) => ({
      ...prev,
      [id]: {
        ...(prev[id] || startState(records.find((r) => r.id === id) as StagingRecord)),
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

  const brassMissing = flagged.some((r) => {
    const e = edits[r.id] || startState(r);
    return !e.reject && e.raw_unit.trim().toLowerCase() === "brass" && !e.brass_mode;
  });

  return (
    <section className="panel">
      <h2>{t("Check these lines from your quote", "अपने कोटेशन की ये लाइनें देखें")}</h2>
      <p className="panel-lead">
        {flagged.length === 0
          ? t(
              `We read all ${autoPromoted.length} lines of your quote clearly. Nothing to fix here.`,
              `हमने आपके कोटेशन की सभी ${autoPromoted.length} लाइनें साफ़ पढ़ लीं। यहाँ कुछ ठीक नहीं करना है।`,
            )
          : t(
              `We read ${autoPromoted.length} lines clearly. Please look at these ${flagged.length} and correct anything we got wrong. Copy the numbers from your quote exactly.`,
              `हमने ${autoPromoted.length} लाइनें साफ़ पढ़ लीं। कृपया ये ${flagged.length} लाइनें देखें और जो गलत पढ़ा गया हो उसे ठीक करें। नंबर कोटेशन से हूबहू लिखें।`,
            )}
      </p>

      {flagged.map((r) => {
        const e = edits[r.id] || startState(r);
        const isBrass = e.raw_unit.trim().toLowerCase() === "brass";
        return (
          <article key={r.id} className={`line-card${e.reject ? " is-excluded" : ""}`}>
            <h3>{r.description || r.item_code}</h3>
            <p className="line-why">{reasonLabel(r.confirmation_reason, t)}</p>
            <div className="line-fields">
              <div className="field">
                <label htmlFor={`qty-${r.id}`}>{t("Quantity", "मात्रा")}</label>
                <input
                  id={`qty-${r.id}`}
                  className="num"
                  inputMode="decimal"
                  value={e.quantity}
                  onChange={(ev) => updateField(r.id, "quantity", ev.target.value)}
                  disabled={e.reject}
                />
              </div>
              <div className="field">
                <label htmlFor={`unit-${r.id}`}>{t("Unit", "इकाई")}</label>
                <input
                  id={`unit-${r.id}`}
                  value={e.raw_unit}
                  onChange={(ev) => updateField(r.id, "raw_unit", ev.target.value)}
                  disabled={e.reject}
                />
              </div>
              <div className="field">
                <label htmlFor={`rate-${r.id}`}>{t("Rate (₹)", "रेट (₹)")}</label>
                <input
                  id={`rate-${r.id}`}
                  className="num"
                  inputMode="decimal"
                  value={e.rate_inr}
                  onChange={(ev) => updateField(r.id, "rate_inr", ev.target.value)}
                  disabled={e.reject}
                />
              </div>
              <div className="field">
                <label htmlFor={`amt-${r.id}`}>{t("Amount (₹)", "रकम (₹)")}</label>
                <input
                  id={`amt-${r.id}`}
                  className="num"
                  inputMode="decimal"
                  value={e.stated_amount_inr}
                  onChange={(ev) => updateField(r.id, "stated_amount_inr", ev.target.value)}
                  disabled={e.reject}
                />
              </div>
            </div>
            {isBrass && !e.reject && (
              <div className="field">
                <span className="field-label">{t("What does \"brass\" mean on this line?", "इस लाइन में \"ब्रास\" का क्या मतलब है?")}</span>
                <div className="chips" role="group">
                  <button
                    type="button"
                    className="chip"
                    aria-pressed={e.brass_mode === "VOLUME"}
                    onClick={() => updateField(r.id, "brass_mode", "VOLUME")}
                  >
                    {t("100 cubic feet (sand, earth, concrete)", "100 घन फ़ुट (बालू, मिट्टी, कंक्रीट)")}
                  </button>
                  <button
                    type="button"
                    className="chip"
                    aria-pressed={e.brass_mode === "SURFACE"}
                    onClick={() => updateField(r.id, "brass_mode", "SURFACE")}
                  >
                    {t("100 square feet (plaster, tiles, paint)", "100 वर्ग फ़ुट (प्लास्टर, टाइल, पेंट)")}
                  </button>
                </div>
              </div>
            )}
            <label className="check-line">
              <input type="checkbox" checked={e.reject} onChange={(ev) => updateField(r.id, "reject", ev.target.checked)} />
              {t("This isn't a real line of work (a heading, a note or a total). Leave it out.", "यह असली काम की लाइन नहीं है (शीर्षक, नोट या जोड़)। इसे छोड़ दें।")}
            </label>
          </article>
        );
      })}

      {autoPromoted.length > 0 && (
        <details className="fold">
          <summary>{t(`Lines we read clearly (${autoPromoted.length})`, `साफ़ पढ़ी गई लाइनें (${autoPromoted.length})`)}</summary>
          <div className="fold-body table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{t("Work", "काम")}</th>
                  <th>{t("Quantity", "मात्रा")}</th>
                  <th>{t("Rate", "रेट")}</th>
                  <th>{t("Amount", "रकम")}</th>
                </tr>
              </thead>
              <tbody>
                {autoPromoted.map((r) => (
                  <tr key={r.id} className={r.review_status === "REJECTED" ? "muted" : undefined}>
                    <td>{r.description}</td>
                    <td className="num">
                      {r.quantity} {r.raw_unit}
                    </td>
                    <td className="num">{rupees(r.rate_inr)}</td>
                    <td className="num">{rupees(r.stated_amount_inr)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </details>
      )}

      {brassMissing && (
        <div className="notice notice-warn" style={{ marginTop: 14 }}>
          {t("Pick what \"brass\" means on each brass line, so we measure it correctly.", "हर ब्रास वाली लाइन में चुनें कि \"ब्रास\" का क्या मतलब है, ताकि हम सही नापें।")}
        </div>
      )}

      <div className="action-bar">
        <span className="small muted">{t("Next we compare your quote with your house and local rates.", "अब हम कोटेशन को आपके घर और स्थानीय रेट से मिलाएँगे।")}</span>
        <button className="btn btn-primary" type="button" onClick={handleConfirmAll} disabled={submitting || brassMissing}>
          {submitting ? t("Checking your quote…", "कोटेशन जाँच रहे हैं…") : t("Check my quote", "मेरा कोटेशन जाँचें")}
        </button>
      </div>
    </section>
  );
}
