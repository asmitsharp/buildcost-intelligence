"use client";

import { useLang } from "@/lib/i18n";

// A made-up contractor quote with pen marks, showing in one look what BuildCost does.
// The loops and notes draw in once on load (skipped when the visitor prefers less motion).

function PenLoop({ order }: { order: 1 | 2 }) {
  return (
    <svg className="pen-loop" viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true" data-order={order}>
      <path d="M8 22 C 6 8, 40 3, 62 5 S 98 12, 95 24 S 60 39, 35 37 S 2 31, 10 15" />
    </svg>
  );
}

export function QuoteSheet() {
  const { t } = useLang();
  return (
    <figure className="quote-sheet is-drawing" style={{ margin: 0 }} aria-label={t("Example of a marked-up contractor quote", "जाँचे गए कोटेशन का उदाहरण")}>
      <span className="qs-tag">{t("Example", "उदाहरण")}</span>
      <div className="qs-letterhead">
        <div className="qs-firm">
          Sharma Builders
          <div className="qs-calc" style={{ fontWeight: 400 }}>
            {t("Quotation", "कोटेशन")}
          </div>
        </div>
        <div className="qs-meta">
          {t("G+1 house, 1,800 sq ft", "G+1 मकान, 1,800 वर्ग फ़ुट")}
          <br />
          {t("Varanasi", "वाराणसी")}
        </div>
      </div>

      <div className="qs-row">
        <span className="qs-item">{t("Digging for foundation", "नींव की खुदाई")}</span>
        <span className="qs-calc">210 m³ × ₹280</span>
        <span className="qs-amount">₹58,800</span>
      </div>
      <div className="qs-row">
        <span className="qs-item">{t("Base concrete (PCC)", "नीचे का कंक्रीट (PCC)")}</span>
        <span className="qs-calc">18 m³ × ₹5,900</span>
        <span className="qs-amount">₹1,06,200</span>
      </div>
      <div className="qs-row">
        <span className="qs-item">{t("Brickwork, 9 inch walls", "ईंट की चिनाई, 9 इंच दीवार")}</span>
        <span className="qs-calc">
          96 m³ ×{" "}
          <span className="marked">
            ₹7,800
            <PenLoop order={1} />
          </span>
        </span>
        <span className="qs-amount">₹7,48,800</span>
        <span className="pen-note" data-order="1">
          {t("Varanasi rate is about ₹6,450. That's ₹1.3 lakh extra.", "वाराणसी में रेट लगभग ₹6,450 है। यानी ₹1.3 लाख ज़्यादा।")}
        </span>
      </div>
      <div className="qs-row">
        <span className="qs-item">{t("Plaster, 12 mm", "प्लास्टर, 12 mm")}</span>
        <span className="qs-calc">
          <span className="marked">
            1,450 m²
            <PenLoop order={2} />
          </span>{" "}
          × ₹310
        </span>
        <span className="qs-amount">₹4,49,500</span>
        <span className="pen-note" data-order="2">
          {t("Your house needs about 1,190 m². Ask how they measured.", "आपके घर में लगभग 1,190 m² लगेगा। पूछें कैसे नापा।")}
        </span>
      </div>
      <div className="qs-row">
        <span className="qs-item">{t("Floor tiles", "फ़र्श की टाइल")}</span>
        <span className="qs-calc">160 m² × ₹1,150</span>
        <span className="qs-amount">₹1,84,000</span>
      </div>
      <div className="pen-insert" data-order="3">
        {t("Roof waterproofing is missing. Ask if it's included.", "छत की वॉटरप्रूफ़िंग नहीं लिखी है। पूछें कि शामिल है या नहीं।")}
      </div>
      <div className="qs-total">
        <span>{t("Total", "कुल")}</span>
        <span className="num">₹15,47,300</span>
      </div>
    </figure>
  );
}
