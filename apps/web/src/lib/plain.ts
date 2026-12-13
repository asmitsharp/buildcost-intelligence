// Plain-word names for the codes the API uses, in English and Hindi, so customer screens never
// show internal labels such as tier codes, rule ids or deliverable types.

type T = (en: string, hi: string) => string;

export function statusLabel(status: string, t: T): string {
  switch (status) {
    case "DRAFT":
      return t("Started", "शुरू किया");
    case "AUTO_PRECHECK":
      return t("Checking your files", "फ़ाइलें जाँची जा रही हैं");
    case "FAILED_NEEDS_REUPLOAD":
      return t("Files need uploading again", "फ़ाइलें दोबारा अपलोड करनी हैं");
    case "QUOTED":
    case "PAYMENT_PENDING":
      return t("Not paid yet", "भुगतान बाकी है");
    case "PAID":
    case "EXTRACTING":
      return t("Reading your quote", "कोटेशन पढ़ा जा रहा है");
    case "NEEDS_USER_CONFIRMATION":
      return t("Needs your answers", "आपके जवाब चाहिए");
    case "CALCULATING_AND_AUDITING":
    case "AUTO_QA_GATE":
      return t("Checking your quote", "कोटेशन जाँचा जा रहा है");
    case "EXPERT_REVIEW_PENDING":
      return t("Being reviewed", "समीक्षा हो रही है");
    case "SNAPSHOT_FROZEN":
      return t("Check done, report not made yet", "जाँच पूरी, रिपोर्ट बनानी है");
    case "DELIVERED":
      return t("Report ready", "रिपोर्ट तैयार");
    case "CLOSED":
      return t("Closed", "बंद");
    case "CANCELLED":
      return t("Cancelled", "रद्द");
    default:
      return status;
  }
}

export type StatusTone = "ok" | "wait" | "act" | "off";

export function statusTone(status: string): StatusTone {
  if (status === "DELIVERED" || status === "SNAPSHOT_FROZEN") return "ok";
  if (status === "NEEDS_USER_CONFIRMATION" || status === "FAILED_NEEDS_REUPLOAD" || status === "QUOTED" || status === "PAYMENT_PENDING") return "act";
  if (status === "CLOSED" || status === "CANCELLED" || status === "DRAFT") return "off";
  return "wait";
}

export function isPaidStatus(status: string): boolean {
  return !["DRAFT", "AUTO_PRECHECK", "FAILED_NEEDS_REUPLOAD", "QUOTED", "PAYMENT_PENDING", "CANCELLED"].includes(status);
}

export function hasReport(status: string): boolean {
  return status === "DELIVERED" || status === "SNAPSHOT_FROZEN" || status === "CLOSED";
}

export function findingLabel(code: string, t: T): string {
  switch (code) {
    case "ARITH-ERR":
      return t("Maths mistake in the quote", "कोटेशन में हिसाब की गलती");
    case "DUP-ITEM":
      return t("Same work charged twice", "एक ही काम दो बार जोड़ा गया");
    case "MAT-SPEC-MISMATCH":
      return t("Material doesn't match the description", "सामग्री विवरण से मेल नहीं खाती");
    case "TAX-SCOPE-AMBIGUITY":
      return t("Not clear if GST is included", "GST शामिल है या नहीं, साफ़ नहीं");
    case "UNIT-MISMATCH":
      return t("The unit looks wrong", "इकाई (यूनिट) गलत लगती है");
    case "QTY-OVER":
      return t("More quantity than your house needs", "घर की ज़रूरत से ज़्यादा मात्रा");
    case "QTY-UNDER":
      return t("Less quantity than your house needs", "घर की ज़रूरत से कम मात्रा");
    case "RATE-HIGH":
      return t("Rate is higher than your city's price", "रेट आपके शहर के भाव से ज़्यादा");
    case "RATE-LOW":
      return t("Rate is unusually low", "रेट असामान्य रूप से कम");
    case "MISSING-SCOPE":
      return t("Work missing from the quote", "कोटेशन में काम छूटा हुआ है");
    default:
      return code;
  }
}

export function severityLabel(severity: string, t: T): string {
  switch (severity) {
    case "CRITICAL":
      return t("Serious", "गंभीर");
    case "HIGH":
      return t("Important", "ज़रूरी");
    case "MEDIUM":
      return t("Worth asking", "पूछने लायक");
    case "LOW":
      return t("Small", "छोटा");
    case "VERIFIED":
      return t("Looks fine", "ठीक है");
    default:
      return severity;
  }
}

export function reasonLabel(reason: string | undefined, t: T): string {
  switch (reason) {
    case "UNIT_AMBIGUOUS":
      return t("The unit isn't clear", "इकाई (यूनिट) साफ़ नहीं है");
    case "LOW_CONFIDENCE":
      return t("We couldn't read this line clearly", "यह लाइन साफ़ पढ़ी नहीं जा सकी");
    case "ARITH_MISMATCH":
      return t("Quantity × rate doesn't match the amount", "मात्रा × रेट, रकम से मेल नहीं खाता");
    case "SCALE_MISSING":
      return t("The drawing has no scale", "नक्शे पर स्केल नहीं है");
    default:
      return t("Please check this line", "कृपया यह लाइन देखें");
  }
}

export function deliverableLabel(type: string, t: T): string {
  switch (type) {
    case "FINAL_ASSESSMENT_PDF":
      return t("Your report", "आपकी रिपोर्ट");
    case "ASSUMPTIONS_PDF":
      return t("What we assumed", "हमने क्या माना");
    case "DETAILED_BOQ_XLSX":
      return t("Line-by-line check", "हर लाइन की जाँच");
    case "MEASUREMENT_SHEET_XLSX":
      return t("Our measurements", "हमारी नाप-जोख");
    case "RATE_ANALYSIS_XLSX":
      return t("Rate comparison", "रेट की तुलना");
    default:
      return type;
  }
}

export function coverageSentence(
  c: { measured_pct: string; range_checked_pct: string; rate_only_pct: string },
  t: T,
): string {
  const n = (v: string) => Math.round(Number(v) || 0);
  return t(
    `We measured the quantities for ${n(c.measured_pct)}% of the quote's money from your house details, compared ${n(c.range_checked_pct)}% with typical ranges, and checked only the rate for the remaining ${n(c.rate_only_pct)}%.`,
    `कोटेशन की ${n(c.measured_pct)}% रकम की मात्रा हमने आपके घर की नाप से निकाली, ${n(c.range_checked_pct)}% को आम दायरे से मिलाया, और बाकी ${n(c.rate_only_pct)}% में सिर्फ़ रेट जाँचा।`,
  );
}

export function coverageLevelLabel(level: string, t: T): string {
  if (level === "HIGH") return t("Well checked", "अच्छी तरह जाँचा");
  if (level === "MEDIUM") return t("Partly checked", "कुछ हद तक जाँचा");
  return t("Rates only", "सिर्फ़ रेट जाँचे");
}

/** Whole rupees in the Indian style (₹15,47,300) for amounts a homeowner reads at a glance. */
export function rupees(amount: string | number | undefined): string {
  const num = typeof amount === "string" ? Number(amount) : amount ?? 0;
  if (!Number.isFinite(num)) return `₹${amount}`;
  return `${num < 0 ? "−" : ""}₹${Math.round(Math.abs(num)).toLocaleString("en-IN")}`;
}

export function tierLabel(tier: string | undefined, t: T): string {
  switch (tier) {
    case "TIER_1_RATE_SCOPE":
      return t("Rates, maths and missing work", "रेट, हिसाब और छूटा हुआ काम");
    case "TIER_2_ARCH_QTY":
      return t("Rates, maths, missing work and quantities from your floor plan", "रेट, हिसाब, छूटा काम और नक्शे से मात्रा");
    case "TIER_3_FULL_BBS":
      return t(
        "Rates, maths, missing work, and quantities including concrete and steel",
        "रेट, हिसाब, छूटा काम, और कंक्रीट-सरिया समेत मात्रा",
      );
    case "SERVICE_2A_ARCH":
      return t("An estimate from your floor plan", "आपके नक्शे से अनुमान");
    case "SERVICE_2B_FULL":
      return t("An estimate from your floor plan and structure drawing", "नक्शे और स्ट्रक्चर ड्रॉइंग से अनुमान");
    default:
      return tier || "";
  }
}

export function floorsLabel(floors: string, t: T): string {
  const m = /^G\+(\d)$/.exec(floors);
  if (!m) return floors;
  const n = Number(m[1]);
  if (n === 0) return t("Ground floor only", "सिर्फ़ भूतल");
  return t(`Ground + ${n} ${n === 1 ? "floor" : "floors"}`, `भूतल + ${n} मंज़िल`);
}
