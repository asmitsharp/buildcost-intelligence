"use client";

import Link from "next/link";
import { useState } from "react";
import { useLang } from "@/lib/i18n";
import { ABOVE_5000_PER_SQFT, ESTIMATE_FROM, FAQS, FILE_SETS, SIZE_SLABS, type FileSetId, type SlabId } from "./content";
import { QuoteSheet } from "./QuoteSheet";

const inr = (n: number) => `₹${n.toLocaleString("en-IN")}`;

function PriceCheck() {
  const { t } = useLang();
  const [slab, setSlab] = useState<SlabId>("s2");
  const [files, setFiles] = useState<FileSetId>("plan");
  const set = FILE_SETS.find((f) => f.id === files) || FILE_SETS[0];
  const slabIndex = SIZE_SLABS.findIndex((s) => s.id === slab);
  const fee = set.fees[Math.min(slabIndex, 2)];

  return (
    <div className="price-box">
      <div>
        <p className="field-label" id="size-label" style={{ margin: "0 0 8px" }}>
          {t("How big is your house, all floors together?", "आपका घर कितना बड़ा है, सभी मंज़िलें मिलाकर?")}
        </p>
        <div className="chips" role="group" aria-labelledby="size-label">
          {SIZE_SLABS.map((s) => (
            <button key={s.id} type="button" className="chip" aria-pressed={slab === s.id} onClick={() => setSlab(s.id)}>
              {t(s.en, s.hi)}
            </button>
          ))}
        </div>
        <p className="field-label" id="files-label" style={{ margin: "8px 0 8px" }}>
          {t("What can you upload?", "आप क्या अपलोड कर सकते हैं?")}
        </p>
        <div className="choice-list" role="group" aria-labelledby="files-label" style={{ marginBottom: 0 }}>
          {FILE_SETS.map((f) => (
            <button key={f.id} type="button" className="choice" aria-pressed={files === f.id} onClick={() => setFiles(f.id)}>
              <span className="choice-title">{t(f.en, f.hi)}</span>
              <span className="choice-text">{t(f.noteEn, f.noteHi)}</span>
            </button>
          ))}
        </div>
      </div>
      <div>
        <div className="price-figure" aria-live="polite">
          <div className="muted">{t("You pay once", "एक बार का भुगतान")}</div>
          <div className="amount">{inr(fee)}</div>
          {slab === "s4" ? (
            <div>
              {t(
                `plus ₹${ABOVE_5000_PER_SQFT.toFixed(2)} for every sq ft above 5,000`,
                `और 5,000 से ऊपर हर वर्ग फ़ुट के ₹${ABOVE_5000_PER_SQFT.toFixed(2)}`,
              )}
            </div>
          ) : (
            <div>{t("for the whole house, not per floor", "पूरे घर के लिए, हर मंज़िल का अलग नहीं")}</div>
          )}
        </div>
        <p className="small muted" style={{ margin: "12px 0" }}>
          {t(
            `You see the exact price before you pay. No quote yet? We can make an estimate from your drawings, from ${inr(ESTIMATE_FROM)}.`,
            `भुगतान से पहले आपको सही कीमत दिखेगी। अभी कोटेशन नहीं है? हम आपके नक्शे से अनुमान बना सकते हैं, ${inr(ESTIMATE_FROM)} से शुरू।`,
          )}
        </p>
        <h3 style={{ fontSize: 18, margin: "0 0 4px" }}>{t("Full refund if", "पूरा पैसा वापस, अगर")}</h3>
        <ul className="refund-list small">
          <li>{t("your report isn't delivered within 48 hours of paying", "भुगतान के 48 घंटे में रिपोर्ट न मिले")}</li>
          <li>{t("we can't read your files and you don't want to upload new ones", "हम आपकी फ़ाइलें न पढ़ पाएँ और आप नई न डालना चाहें")}</li>
          <li>{t("you cancel before your report starts being made", "रिपोर्ट बनना शुरू होने से पहले आप रद्द करें")}</li>
          <li>{t("you were charged twice or the wrong amount", "आपसे दो बार या गलत रकम ली गई हो")}</li>
        </ul>
        <p className="small" style={{ margin: "8px 0 0" }}>
          <Link href="/refunds">{t("Read the refund policy", "रिफ़ंड नीति पढ़ें")}</Link>
        </p>
      </div>
    </div>
  );
}

function SampleReport() {
  const { t } = useLang();
  const flags = [
    {
      title: t("Brickwork rate is higher than Varanasi's", "ईंट की चिनाई का रेट वाराणसी से ज़्यादा"),
      amount: "₹1,29,600",
      why: t("₹7,800 per m³ in the quote, about ₹6,450 in Varanasi.", "कोटेशन में ₹7,800 प्रति m³, वाराणसी में लगभग ₹6,450।"),
      ask: t(
        "Your brickwork rate is ₹7,800 per cubic metre, and Varanasi rates are about ₹6,450. What does your rate include that makes it higher?",
        "आपका ईंट की चिनाई का रेट ₹7,800 प्रति घन मीटर है, जबकि वाराणसी में लगभग ₹6,450 है। आपके रेट में ऐसा क्या शामिल है जिससे यह ज़्यादा है?",
      ),
    },
    {
      title: t("More plaster than the house needs", "घर की ज़रूरत से ज़्यादा प्लास्टर"),
      amount: "₹80,600",
      why: t("1,450 m² in the quote. Your house details work out to about 1,190 m².", "कोटेशन में 1,450 m²। आपके घर की नाप से लगभग 1,190 m² बनता है।"),
      ask: t(
        "Can you show me how you measured 1,450 square metres of plaster? My drawings work out to about 1,190.",
        "क्या आप दिखा सकते हैं कि 1,450 वर्ग मीटर प्लास्टर कैसे नापा? मेरे नक्शे से लगभग 1,190 बनता है।",
      ),
    },
    {
      title: t("Roof waterproofing is missing", "छत की वॉटरप्रूफ़िंग छूटी हुई है"),
      amount: "",
      why: t("Most houses need it, and it isn't in the quote.", "ज़्यादातर घरों में यह लगती है, और कोटेशन में नहीं है।"),
      ask: t("Is roof waterproofing included in your price? I don't see it in the quote.", "क्या छत की वॉटरप्रूफ़िंग आपकी कीमत में शामिल है? कोटेशन में मुझे नहीं दिखी।"),
    },
  ];

  return (
    <div className="sample-wrap">
      <div>
        <span className="sample-label">{t("Example report", "रिपोर्ट का उदाहरण")}</span>
        <div className="money-head">
          <div className="big">₹2,42,200</div>
          <p className="big-caption">
            {t(
              "more in the quote than our check of the same work. Here is what to ask your contractor.",
              "उसी काम की हमारी जाँच से कोटेशन में इतना ज़्यादा है। ठेकेदार से ये पूछें।",
            )}
          </p>
          <dl className="totals">
            <div>
              <dt>{t("Contractor's quote", "ठेकेदार का कोटेशन")}</dt>
              <dd>₹15,47,300</dd>
            </div>
            <div>
              <dt>{t("Our check", "हमारी जाँच")}</dt>
              <dd>₹13,05,100</dd>
            </div>
          </dl>
        </div>
        <div className="panel">
          {flags.map((f) => (
            <div className="flag" key={f.title}>
              <div className="flag-top">
                <h3>{f.title}</h3>
                {f.amount && <span className="flag-amount">{f.amount}</span>}
              </div>
              <p>{f.why}</p>
              <div className="ask">
                <div className="ask-label">{t("Ask your contractor", "ठेकेदार से पूछें")}</div>
                <p className="ask-text">{f.ask}</p>
              </div>
            </div>
          ))}
          <p className="coverage-line" style={{ marginTop: 16 }}>
            {t(
              "We measured the quantities for 71% of the quote's money from the house details, compared 18% with typical ranges, and checked only the rate for the remaining 11%.",
              "कोटेशन की 71% रकम की मात्रा हमने घर की नाप से निकाली, 18% को आम दायरे से मिलाया, और बाकी 11% में सिर्फ़ रेट जाँचा।",
            )}
          </p>
        </div>
      </div>
      <ul className="sample-notes">
        <li>
          <strong>{t("The money first", "पहले रकम")}</strong>
          {t("How much more the quote asks than the same work should cost in your city.", "उसी काम के लिए आपके शहर में जितना लगना चाहिए, कोटेशन उससे कितना ज़्यादा माँग रहा है।")}
        </li>
        <li>
          <strong>{t("A question for each problem", "हर गड़बड़ी के लिए एक सवाल")}</strong>
          {t("Copy it or send it on WhatsApp. No technical words needed.", "कॉपी करें या WhatsApp पर भेजें। कोई तकनीकी शब्द नहीं।")}
        </li>
        <li>
          <strong>{t("How much we could check", "हम कितना जाँच पाए")}</strong>
          {t("We tell you plainly which parts we measured and which we could only compare by rate.", "हम साफ़ बताते हैं कि क्या नापा और किसका सिर्फ़ रेट मिलाया।")}
        </li>
        <li>
          <strong>{t("Files to keep", "रखने लायक फ़ाइलें")}</strong>
          {t("A PDF report and Excel sheets with every line, measurement and rate.", "PDF रिपोर्ट और Excel शीट, हर लाइन, नाप और रेट के साथ।")}
        </li>
      </ul>
    </div>
  );
}

export function LandingBody() {
  const { t, lang } = useLang();
  return (
    <>
      <section className="hero">
        <div>
          <h1 className="hero-title">{t("Find out if your construction quote is fair.", "जानिए आपके मकान का कोटेशन सही है या नहीं।")}</h1>
          <p className="hero-sub">
            {t(
              "Upload your contractor's quote. We check every rate against your city's prices and every quantity against your house, and tell you what to ask before you sign.",
              "ठेकेदार का कोटेशन अपलोड करें। हम हर रेट को आपके शहर के भाव से और हर मात्रा को आपके घर की नाप से मिलाते हैं, और बताते हैं कि साइन करने से पहले क्या पूछें।",
            )}
          </p>
          <div className="hero-actions">
            <Link href="/start" className="btn btn-primary">
              {t("Check my quote", "मेरा कोटेशन जाँचें")}
            </Link>
            <Link href="#sample" className="btn btn-quiet">
              {t("See an example report", "रिपोर्ट का उदाहरण देखें")}
            </Link>
          </div>
          <p className="hero-price">
            <strong>{t("From ₹1,299, paid once.", "₹1,299 से, एक बार का भुगतान।")}</strong>{" "}
            {t(
              "Full refund if your report isn't delivered within 48 hours of paying.",
              "भुगतान के 48 घंटे में रिपोर्ट न मिले तो पूरा पैसा वापस।",
            )}
          </p>
        </div>
        <QuoteSheet />
      </section>

      <section className="lp-section" id="how">
        <h2 className="lp-h2">{t("How it works", "यह कैसे काम करता है")}</h2>
        <ol className="steps">
          <li>
            <h3>{t("Upload the quote", "कोटेशन अपलोड करें")}</h3>
            <p>{t("A PDF or Excel file from your contractor. Add your floor plan if you have it.", "ठेकेदार की PDF या Excel फ़ाइल। नक्शा हो तो वह भी जोड़ें।")}</p>
          </li>
          <li>
            <h3>{t("Tell us about your house", "अपने घर के बारे में बताएँ")}</h3>
            <p>
              {t(
                "Room sizes, wall lengths, doors and windows, copied from your plan. It takes about five minutes.",
                "कमरों का साइज़, दीवारों की लंबाई, दरवाज़े और खिड़कियाँ, नक्शे से देखकर। लगभग पाँच मिनट लगते हैं।",
              )}
            </p>
          </li>
          <li>
            <h3>{t("Get your report", "रिपोर्ट पाएँ")}</h3>
            <p>{t("See the money at risk and the exact questions to ask your contractor.", "देखें कितना पैसा दाँव पर है और ठेकेदार से ठीक क्या पूछना है।")}</p>
          </li>
        </ol>
      </section>

      <section className="lp-section" id="sample">
        <h2 className="lp-h2">{t("What your report looks like", "आपकी रिपोर्ट कैसी दिखती है")}</h2>
        <p className="lp-lead">
          {t(
            "This example is for a made-up two-storey house in Varanasi. Your report uses your own quote and house.",
            "यह उदाहरण वाराणसी के एक काल्पनिक दो-मंज़िला घर का है। आपकी रिपोर्ट आपके अपने कोटेशन और घर से बनेगी।",
          )}
        </p>
        <SampleReport />
      </section>

      <section className="lp-section" id="price">
        <h2 className="lp-h2">{t("One price, based on your house size", "एक कीमत, घर के साइज़ के हिसाब से")}</h2>
        <p className="lp-lead">
          {t(
            "Pick your house size and what you can upload to see your price.",
            "अपनी कीमत देखने के लिए घर का साइज़ और आप क्या अपलोड कर सकते हैं, चुनें।",
          )}
        </p>
        <PriceCheck />
      </section>

      <section className="lp-section" id="cities">
        <h2 className="lp-h2">{t("Where we check quotes", "हम कहाँ के कोटेशन जाँचते हैं")}</h2>
        <p className="city-line">
          {t(
            "Varanasi, Patna, Lucknow, Delhi and Gurgaon. ",
            "वाराणसी, पटना, लखनऊ, दिल्ली और गुड़गाँव। ",
          )}
          <Link href="/market">{t("See this week's material prices in these cities", "इन शहरों में इस हफ़्ते के सामग्री भाव देखें")}</Link>
        </p>
      </section>

      <section className="lp-section faq" id="questions">
        <h2 className="lp-h2">{t("Questions people ask", "लोग क्या पूछते हैं")}</h2>
        {FAQS.map((f) => (
          <details key={f.q.en}>
            <summary>{lang === "hi" ? f.q.hi : f.q.en}</summary>
            <p>{lang === "hi" ? f.a.hi : f.a.en}</p>
          </details>
        ))}
      </section>

      <section className="closing">
        <div>
          <h2>{t("Check the quote before you sign it.", "साइन करने से पहले कोटेशन जाँच लें।")}</h2>
          <p>{t("It takes about ten minutes of your time.", "आपके लगभग दस मिनट लगते हैं।")}</p>
        </div>
        <Link href="/start" className="btn btn-primary">
          {t("Check my quote", "मेरा कोटेशन जाँचें")}
        </Link>
      </section>
    </>
  );
}
