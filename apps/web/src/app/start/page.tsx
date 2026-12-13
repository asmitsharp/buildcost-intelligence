"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  completeRazorpayTestWebhook,
  createProject,
  createRazorpayOrder,
  fetchLocations,
  runPrecheck,
  triggerExtraction,
  uploadAndCommitDocument,
} from "@/lib/api";
import { getStoredUser } from "@/lib/auth";
import { sha256Hex } from "@/lib/format";
import { useLang } from "@/lib/i18n";
import { floorsLabel, rupees, tierLabel } from "@/lib/plain";
import type { DocumentRevisionRecord, InvoiceRecord, Location, ProjectRecord, RazorpayOrder } from "@/lib/types";

// The first customer screens: describe the house, upload the quote, pay. The API calls are the
// same as before; only the words and layout changed so the flow works on a phone.

const FALLBACK_CITIES: Location[] = [
  { id: "1", city: "Varanasi", state: "Uttar Pradesh", state_code: "09", pin_prefix: "221", governing_sor: "UPPWD_SOR", seismic_zone: "ZONE_III", cpwd_cost_index: "0.94", is_active_launch: true },
  { id: "2", city: "Patna", state: "Bihar", state_code: "10", pin_prefix: "800", governing_sor: "BIHAR_BCD_SOR", seismic_zone: "ZONE_IV", cpwd_cost_index: "0.96", is_active_launch: true },
  { id: "3", city: "Lucknow", state: "Uttar Pradesh", state_code: "09", pin_prefix: "226", governing_sor: "UPPWD_SOR", seismic_zone: "ZONE_III", cpwd_cost_index: "0.97", is_active_launch: true },
  { id: "4", city: "Delhi", state: "NCT Delhi", state_code: "07", pin_prefix: "110", governing_sor: "CPWD_DSR", seismic_zone: "ZONE_IV", cpwd_cost_index: "1.05", is_active_launch: true },
  { id: "5", city: "Gurgaon", state: "Haryana", state_code: "06", pin_prefix: "122", governing_sor: "HARYANA_HSR", seismic_zone: "ZONE_IV", cpwd_cost_index: "1.07", is_active_launch: true },
];

const CITY_HI: Record<string, string> = {
  Varanasi: "वाराणसी",
  Patna: "पटना",
  Lucknow: "लखनऊ",
  Delhi: "दिल्ली",
  Gurgaon: "गुड़गाँव",
};

const FLOOR_OPTIONS = ["G+0", "G+1", "G+2", "G+3"];
const DRAFT_KEY = "buildcost_start_draft";

type Service = "SERVICE_1_AUDIT" | "SERVICE_2_ESTIMATE";

interface Slot {
  id: "CONTRACTOR_BOQ" | "ARCH_DRAWING" | "STRUCT_DRAWING";
  accept: string;
  required: boolean;
}

function slotsFor(service: Service): Slot[] {
  const quote: Slot = { id: "CONTRACTOR_BOQ", accept: ".pdf,.xlsx,.xls,.csv", required: true };
  const plan: Slot = { id: "ARCH_DRAWING", accept: ".pdf,.dxf,.dwg,.png,.jpg,.jpeg", required: service === "SERVICE_2_ESTIMATE" };
  const structure: Slot = { id: "STRUCT_DRAWING", accept: ".pdf,.dxf,.dwg,.png,.jpg,.jpeg", required: false };
  return service === "SERVICE_1_AUDIT" ? [quote, plan, structure] : [plan, structure];
}

function priceRange(areaRaw: string, service: Service): string {
  const area = Number(areaRaw) || 0;
  if (area <= 0) return "";
  const idx = area <= 1500 ? 0 : area <= 3000 ? 1 : 2;
  const low = service === "SERVICE_1_AUDIT" ? [1299, 1799, 2499][idx] : [2999, 4299, 5999][idx];
  const high = service === "SERVICE_1_AUDIT" ? [3499, 4999, 6999][idx] : [3999, 5499, 7499][idx];
  const extra = area > 5000 ? Math.round((area - 5000) * 1.5) : 0;
  return `${rupees(low + extra)} – ${rupees(high + extra)}`;
}

export default function StartPage() {
  const router = useRouter();
  const { t } = useLang();
  const fileInputs = useRef<Record<string, HTMLInputElement | null>>({});

  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [locations, setLocations] = useState<Location[]>(FALLBACK_CITIES);
  const [city, setCity] = useState("Varanasi");
  const [title, setTitle] = useState("");
  const [service, setService] = useState<Service>("SERVICE_1_AUDIT");
  const [floors, setFloors] = useState("G+1");
  const [areaSqFt, setAreaSqFt] = useState("");

  const [project, setProject] = useState<ProjectRecord | null>(null);
  const [uploads, setUploads] = useState<DocumentRevisionRecord[]>([]);
  const [uploadingSlot, setUploadingSlot] = useState<string | null>(null);
  const [dragSlot, setDragSlot] = useState<string | null>(null);

  const [razorpayOrder, setRazorpayOrder] = useState<RazorpayOrder | null>(null);
  const [testWebhook, setTestWebhook] = useState<{ payload: string; signature: string } | null>(null);
  const [invoice, setInvoice] = useState<InvoiceRecord | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [problems, setProblems] = useState<string[]>([]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const qCity = params.get("city");
    if (qCity) setCity(qCity);
    // Bring back what they typed before signing in.
    const saved = window.sessionStorage.getItem(DRAFT_KEY);
    if (saved) {
      try {
        const d = JSON.parse(saved) as { city?: string; title?: string; service?: Service; floors?: string; area?: string };
        if (d.city) setCity(d.city);
        if (d.title) setTitle(d.title);
        if (d.service) setService(d.service);
        if (d.floors) setFloors(d.floors);
        if (d.area) setAreaSqFt(d.area);
      } catch {
        // ignore a damaged draft
      }
      window.sessionStorage.removeItem(DRAFT_KEY);
    }
    fetchLocations()
      .then((locs) => {
        if (locs.length > 0) setLocations(locs);
      })
      .catch(() => {
        // The built-in city list keeps this screen usable while the API starts.
      });
  }, []);

  const selectedLoc = useMemo(
    () => locations.find((l) => l.city.toLowerCase() === city.toLowerCase()) || locations[0],
    [locations, city],
  );
  const cityName = (c: string) => t(c, CITY_HI[c] || c);
  const slots = slotsFor(service);
  const missingRequired = slots.some((s) => s.required && !uploads.some((u) => u.category === s.id && u.is_readable));

  function slotText(id: Slot["id"]) {
    switch (id) {
      case "CONTRACTOR_BOQ":
        return {
          title: t("Contractor's quote", "ठेकेदार का कोटेशन"),
          hint: t("PDF, Excel or CSV file", "PDF, Excel या CSV फ़ाइल"),
        };
      case "ARCH_DRAWING":
        return {
          title: t("Floor plan (naksha)", "नक्शा (फ़्लोर प्लान)"),
          hint:
            service === "SERVICE_1_AUDIT"
              ? t("Optional. Lets us check quantities, not just rates. PDF, DXF or a clear photo.", "ज़रूरी नहीं। इससे हम सिर्फ़ रेट नहीं, मात्रा भी जाँच पाते हैं। PDF, DXF या साफ़ फ़ोटो।")
              : t("PDF, DXF or a clear photo", "PDF, DXF या साफ़ फ़ोटो"),
        };
      case "STRUCT_DRAWING":
        return {
          title: t("Structure drawing", "स्ट्रक्चर ड्रॉइंग"),
          hint: t("Optional. Lets us check concrete and steel. PDF, DXF or a clear photo.", "ज़रूरी नहीं। इससे हम कंक्रीट और सरिया जाँच पाते हैं। PDF, DXF या साफ़ फ़ोटो।"),
        };
    }
  }

  async function handleHouseSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!selectedLoc) return;
    if (!getStoredUser()) {
      window.sessionStorage.setItem(
        DRAFT_KEY,
        JSON.stringify({ city, title, service, floors, area: areaSqFt }),
      );
      router.push("/login?next=/start");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const created = await createProject({
        city_name: selectedLoc.city,
        state_name: selectedLoc.state,
        state_code: selectedLoc.state_code,
        pin_code: `${selectedLoc.pin_prefix}001`,
        title: title.trim() || `${selectedLoc.city} ${floors} house`,
        service,
        building_type: "Independent House",
        floors_label: floors,
        built_up_area_sqft: areaSqFt,
      });
      setProject(created);
      setStep(2);
      window.scrollTo({ top: 0 });
    } catch (err) {
      setError(
        t("We couldn't save your house details. Please try again in a minute.", "आपके घर की जानकारी सेव नहीं हो पाई। कृपया एक मिनट बाद फिर कोशिश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setBusy(false);
    }
  }

  async function uploadFiles(slotId: Slot["id"], fileList: FileList | null) {
    if (!fileList || fileList.length === 0 || !project) return;
    setUploadingSlot(slotId);
    setError(null);
    setProblems([]);
    try {
      for (const file of Array.from(fileList)) {
        const sha = await sha256Hex(file);
        const rev = await uploadAndCommitDocument(project.id, file, slotId, sha);
        setUploads((prev) => [...prev, rev]);
      }
    } catch (err) {
      setError(
        t("The upload didn't finish. Check your internet and try again.", "अपलोड पूरा नहीं हुआ। इंटरनेट देखें और फिर कोशिश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setUploadingSlot(null);
    }
  }

  async function handleFilesDone() {
    if (!project) return;
    setBusy(true);
    setError(null);
    setProblems([]);
    try {
      const updated = await runPrecheck(project.id);
      setProject(updated);
      if (updated.precheck_result?.passed) {
        const ordRes = await createRazorpayOrder(updated.id);
        setRazorpayOrder(ordRes.order);
        if (ordRes.test_webhook_payload && ordRes.test_webhook_signature) {
          setTestWebhook({ payload: ordRes.test_webhook_payload, signature: ordRes.test_webhook_signature });
        }
        setStep(3);
        window.scrollTo({ top: 0 });
      } else {
        const defects = updated.precheck_result?.defects || [];
        setProblems(
          defects.length > 0
            ? defects.map((d) =>
                d.filename === "(missing)" || d.filename === "(none)"
                  ? service === "SERVICE_1_AUDIT"
                    ? t("Please add your contractor's quote.", "कृपया ठेकेदार का कोटेशन जोड़ें।")
                    : t("Please add your floor plan.", "कृपया अपना नक्शा जोड़ें।")
                  : t(`We couldn't open "${d.filename}". Upload it again, or save it as a PDF first.`, `"${d.filename}" खुल नहीं पाई। इसे दोबारा अपलोड करें, या पहले PDF में सेव करें।`),
              )
            : [t("Something in your files needs fixing. Please upload them again.", "आपकी फ़ाइलों में कुछ ठीक करना है। कृपया दोबारा अपलोड करें।")],
        );
      }
    } catch (err) {
      setError(
        t("We couldn't check your files just now. Please try again.", "अभी आपकी फ़ाइलें जाँची नहीं जा सकीं। कृपया फिर कोशिश करें।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setBusy(false);
    }
  }

  async function handlePay() {
    if (!project || !testWebhook) return;
    setBusy(true);
    setError(null);
    try {
      const res = await completeRazorpayTestWebhook(testWebhook.payload, testWebhook.signature);
      setInvoice(res.invoice);
      const ext = await triggerExtraction(project.id);
      setProject(ext.project);
    } catch (err) {
      setError(
        t("The payment didn't go through. No report has been started.", "भुगतान पूरा नहीं हुआ। रिपोर्ट शुरू नहीं हुई है।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setBusy(false);
    }
  }

  const stepNames = [t("Your house", "आपका घर"), t("Your files", "आपकी फ़ाइलें"), t("Pay", "भुगतान")];
  const quote = project?.latest_quote;

  return (
    <div>
      <div className="flow-head">
        <h1>{t("Check my quote", "मेरा कोटेशन जाँचें")}</h1>
        <p>{t("Three short steps. You can do it on your phone.", "तीन छोटे कदम। फ़ोन पर भी हो जाता है।")}</p>
      </div>

      <ol className="stepbar" aria-label={t("Steps", "कदम")}>
        {stepNames.map((name, i) => {
          const n = (i + 1) as 1 | 2 | 3;
          const state = n < step || (n === 3 && invoice) ? "done" : n === step ? "now" : "later";
          return (
            <li key={name} data-state={state} aria-current={n === step ? "step" : undefined}>
              {name}
            </li>
          );
        })}
      </ol>

      <div className="flow-grid">
        <div>
          {error && (
            <div className="notice notice-error" role="alert">
              {error}
            </div>
          )}

          {step === 1 && (
            <form onSubmit={handleHouseSubmit} className="panel">
              <h2>{t("What do you have?", "आपके पास क्या है?")}</h2>
              <div className="choice-list" role="group">
                <button type="button" className="choice" aria-pressed={service === "SERVICE_1_AUDIT"} onClick={() => setService("SERVICE_1_AUDIT")}>
                  <span className="choice-title">{t("A quote from my contractor", "ठेकेदार का कोटेशन")}</span>
                  <span className="choice-text">
                    {t("We check if the rates and quantities are fair.", "हम जाँचते हैं कि रेट और मात्रा सही हैं या नहीं।")}
                  </span>
                </button>
                <button type="button" className="choice" aria-pressed={service === "SERVICE_2_ESTIMATE"} onClick={() => setService("SERVICE_2_ESTIMATE")}>
                  <span className="choice-title">{t("Only my house drawings", "सिर्फ़ घर का नक्शा")}</span>
                  <span className="choice-text">
                    {t("We work out what the house should cost before you ask for quotes.", "कोटेशन माँगने से पहले हम बताते हैं कि घर कितने में बनना चाहिए।")}
                  </span>
                </button>
              </div>

              <p className="field-label" id="city-label" style={{ margin: "0 0 8px" }}>
                {t("Where is the house?", "घर कहाँ है?")}
              </p>
              <div className="chips" role="group" aria-labelledby="city-label">
                {locations.map((loc) => (
                  <button
                    key={loc.city}
                    type="button"
                    className="chip"
                    aria-pressed={city.toLowerCase() === loc.city.toLowerCase()}
                    onClick={() => setCity(loc.city)}
                  >
                    {cityName(loc.city)}
                  </button>
                ))}
              </div>

              <p className="field-label" id="floors-label" style={{ margin: "0 0 8px" }}>
                {t("How many floors?", "कितनी मंज़िलें?")}
              </p>
              <div className="chips" role="group" aria-labelledby="floors-label">
                {FLOOR_OPTIONS.map((f) => (
                  <button key={f} type="button" className="chip" aria-pressed={floors === f} onClick={() => setFloors(f)}>
                    {floorsLabel(f, t)}
                  </button>
                ))}
              </div>

              <div className="two-col">
                <div className="field">
                  <label htmlFor="area">{t("Total built-up area in sq ft", "कुल बना हुआ क्षेत्र (वर्ग फ़ुट)")}</label>
                  <input
                    id="area"
                    type="number"
                    inputMode="numeric"
                    min={200}
                    max={25000}
                    value={areaSqFt}
                    placeholder="1800"
                    onChange={(e) => setAreaSqFt(e.target.value)}
                    required
                  />
                  <p className="field-hint">{t("All floors added together. It's usually on the plan or the quote.", "सभी मंज़िलें जोड़कर। यह अक्सर नक्शे या कोटेशन पर लिखा होता है।")}</p>
                </div>
                <div className="field">
                  <label htmlFor="title">{t("A name for this check", "इस जाँच का नाम")}</label>
                  <input
                    id="title"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder={t("Sharma house, Sigra", "शर्मा जी का घर, सिगरा")}
                  />
                  <p className="field-hint">{t("Shown on your report.", "रिपोर्ट पर दिखेगा।")}</p>
                </div>
              </div>

              <div className="action-bar">
                <span className="small muted">{priceRange(areaSqFt, service)}</span>
                <button type="submit" className="btn btn-primary" disabled={busy}>
                  {busy ? t("Saving…", "सेव हो रहा है…") : t("Continue", "आगे बढ़ें")}
                </button>
              </div>
            </form>
          )}

          {step === 2 && project && (
            <div className="panel">
              <h2>{t("Upload your files", "अपनी फ़ाइलें अपलोड करें")}</h2>
              <p className="panel-lead">
                {t("A photo of a paper quote isn't enough yet. Ask your contractor for the PDF or Excel file.", "कागज़ी कोटेशन की फ़ोटो अभी काफ़ी नहीं है। ठेकेदार से PDF या Excel फ़ाइल माँगें।")}
              </p>

              {problems.length > 0 && (
                <div className="notice notice-warn" role="alert">
                  {problems.map((p) => (
                    <div key={p}>{p}</div>
                  ))}
                </div>
              )}

              {slots.map((slot) => {
                const text = slotText(slot.id);
                const files = uploads.filter((u) => u.category === slot.id);
                const done = files.some((f) => f.is_readable);
                return (
                  <div
                    key={slot.id}
                    className={`upload-slot${dragSlot === slot.id ? " is-dragging" : ""}${done ? " is-done" : ""}`}
                    onDragOver={(e) => {
                      e.preventDefault();
                      setDragSlot(slot.id);
                    }}
                    onDragLeave={() => setDragSlot(null)}
                    onDrop={(e) => {
                      e.preventDefault();
                      setDragSlot(null);
                      void uploadFiles(slot.id, e.dataTransfer.files);
                    }}
                  >
                    <h3>
                      {text.title}
                      {slot.required ? "" : ` ${t("(optional)", "(ज़रूरी नहीं)")}`}
                    </h3>
                    <p>{text.hint}</p>
                    <input
                      ref={(el) => {
                        fileInputs.current[slot.id] = el;
                      }}
                      id={`file-${slot.id}`}
                      type="file"
                      accept={slot.accept}
                      className="visually-hidden"
                      onChange={(e) => {
                        void uploadFiles(slot.id, e.target.files);
                        e.target.value = "";
                      }}
                      disabled={uploadingSlot !== null}
                    />
                    <button
                      type="button"
                      className={done ? "btn btn-small" : "btn btn-ink"}
                      onClick={() => fileInputs.current[slot.id]?.click()}
                      disabled={uploadingSlot !== null}
                    >
                      {uploadingSlot === slot.id
                        ? t("Uploading…", "अपलोड हो रहा है…")
                        : done
                          ? t("Add another file", "एक और फ़ाइल जोड़ें")
                          : t("Choose file", "फ़ाइल चुनें")}
                    </button>
                    {files.map((u) => (
                      <div key={u.id} className="file-line">
                        <span>{u.original_filename}</span>
                        {u.is_readable ? (
                          <span className="badge badge-ok">{t("Uploaded", "अपलोड हुई")}</span>
                        ) : (
                          <span className="badge badge-err">{t("Can't open", "खुल नहीं रही")}</span>
                        )}
                      </div>
                    ))}
                  </div>
                );
              })}

              <div className="action-bar">
                <button type="button" className="btn" onClick={() => setStep(1)} disabled={busy}>
                  {t("Back", "पीछे")}
                </button>
                <button type="button" className="btn btn-primary" disabled={busy || uploadingSlot !== null || missingRequired} onClick={handleFilesDone}>
                  {busy ? t("Checking files…", "फ़ाइलें जाँच रहे हैं…") : t("See my price", "मेरी कीमत देखें")}
                </button>
              </div>
            </div>
          )}

          {step === 3 && project && quote && (
            <div className="panel">
              {!invoice ? (
                <>
                  <h2>{t("Your price", "आपकी कीमत")}</h2>
                  <p className="panel-lead">{t("Your files are fine. Here is what we'll check and what it costs.", "आपकी फ़ाइलें ठीक हैं। यह रहा कि हम क्या जाँचेंगे और कितना लगेगा।")}</p>
                  <dl className="fee-lines" style={{ margin: 0 }}>
                    <div>
                      <dt>{t("What we'll check", "हम क्या जाँचेंगे")}</dt>
                      <dd style={{ textAlign: "right", maxWidth: "60%" }}>{tierLabel(project.assigned_tier, t)}</dd>
                    </div>
                    <div>
                      <dt>{t("House size", "घर का साइज़")}</dt>
                      <dd>{Number(project.built_up_area_sqft).toLocaleString("en-IN")} {t("sq ft", "वर्ग फ़ुट")}</dd>
                    </div>
                    {quote.gst_applied && (
                      <>
                        <div>
                          <dt>{t("Price", "कीमत")}</dt>
                          <dd>{rupees(quote.base_fee_inr)}</dd>
                        </div>
                        <div>
                          <dt>GST ({quote.gst_rate_pct}%)</dt>
                          <dd>{rupees(quote.total_gst_inr)}</dd>
                        </div>
                      </>
                    )}
                    <div className="fee-total">
                      <dt>{t("You pay", "आप भुगतान करेंगे")}</dt>
                      <dd>{rupees(quote.total_fee_inr)}</dd>
                    </div>
                  </dl>
                  <p className="promise">
                    {t(
                      "Full refund if your report isn't delivered within 48 hours of paying, or if we can't read your files.",
                      "भुगतान के 48 घंटे में रिपोर्ट न मिले, या हम आपकी फ़ाइलें न पढ़ पाएँ, तो पूरा पैसा वापस।",
                    )}{" "}
                    <Link href="/refunds">{t("Refund policy", "रिफ़ंड नीति")}</Link>
                  </p>
                  {!testWebhook && (
                    <div className="notice notice-warn">
                      {t(
                        "Online payment isn't switched on yet, so this check can't be paid for here. Please try again later.",
                        "ऑनलाइन भुगतान अभी चालू नहीं है, इसलिए यहाँ भुगतान नहीं हो सकता। कृपया बाद में कोशिश करें।",
                      )}
                    </div>
                  )}
                  <div className="action-bar">
                    <button type="button" className="btn btn-primary" disabled={busy || !testWebhook} onClick={handlePay}>
                      {busy ? t("Confirming payment…", "भुगतान की पुष्टि हो रही है…") : t(`Pay ${rupees(quote.total_fee_inr)}`, `${rupees(quote.total_fee_inr)} भुगतान करें`)}
                    </button>
                  </div>
                  {testWebhook && razorpayOrder?.mode === "TEST_SIMULATED" && (
                    <p className="small muted" style={{ marginTop: 10 }}>
                      {t("Test mode: no money is taken.", "टेस्ट मोड: कोई पैसा नहीं कटेगा।")}
                    </p>
                  )}
                </>
              ) : (
                <>
                  <h2>{t("Paid. Thank you.", "भुगतान हो गया। धन्यवाद।")}</h2>
                  <p className="panel-lead">
                    {t(`Receipt ${invoice.invoice_number}. We're reading your quote now.`, `रसीद ${invoice.invoice_number}। हम अभी आपका कोटेशन पढ़ रहे हैं।`)}
                  </p>
                  <p>
                    {t(
                      "Next, tell us your room sizes and check a few lines we couldn't read clearly. Then your report is made.",
                      "अब अपने कमरों का साइज़ बताएँ और कुछ लाइनें जाँचें जो हम साफ़ नहीं पढ़ पाए। फिर आपकी रिपोर्ट बन जाएगी।",
                    )}
                  </p>
                  <div className="action-bar">
                    <Link href={`/projects/${project.id}/confirm`} className="btn btn-primary">
                      {t("Continue", "आगे बढ़ें")}
                    </Link>
                  </div>
                </>
              )}
            </div>
          )}
        </div>

        <aside className="panel flow-aside" aria-label={t("Your check", "आपकी जाँच")}>
          <h2 style={{ fontSize: 19 }}>{title.trim() || t("Your check", "आपकी जाँच")}</h2>
          <dl className="summary-list">
            <div>
              <dt>{t("City", "शहर")}</dt>
              <dd>{selectedLoc ? cityName(selectedLoc.city) : ""}</dd>
            </div>
            <div>
              <dt>{t("Floors", "मंज़िलें")}</dt>
              <dd>{floorsLabel(floors, t)}</dd>
            </div>
            <div>
              <dt>{t("Size", "साइज़")}</dt>
              <dd>{areaSqFt ? `${Number(areaSqFt).toLocaleString("en-IN")} ${t("sq ft", "वर्ग फ़ुट")}` : "–"}</dd>
            </div>
            <div>
              <dt>{quote ? t("Price", "कीमत") : t("Likely price", "संभावित कीमत")}</dt>
              <dd>{quote ? rupees(quote.total_fee_inr) : priceRange(areaSqFt, service) || "–"}</dd>
            </div>
          </dl>
          <p className="small muted" style={{ margin: "12px 0 0" }}>
            {t(
              "Includes a PDF report, Excel sheets with every line, and one free re-check within 48 hours if your contractor changes the quote.",
              "इसमें PDF रिपोर्ट, हर लाइन वाली Excel शीट, और ठेकेदार कोटेशन बदले तो 48 घंटे में एक मुफ़्त दोबारा जाँच शामिल है।",
            )}
          </p>
        </aside>
      </div>
    </div>
  );
}
