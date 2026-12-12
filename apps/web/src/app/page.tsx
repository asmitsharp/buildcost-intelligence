import type { Metadata } from "next";
import Link from "next/link";
import { PricingCalculator, Reveal } from "@/components/LandingInteractive";

export const metadata: Metadata = {
  title: "BuildCost Intelligence | House Construction Quote Audit & 5-City Material Rates",
  description:
    "Audit your contractor's house construction BOQ against BIS IS 1200 standards and live city rates in Varanasi, Patna, Lucknow, Delhi, and Gurgaon. Flat pricing, zero contractor commissions.",
  keywords: [
    "house construction cost audit India",
    "contractor quote verification",
    "BOQ audit Varanasi Patna Lucknow Delhi Gurgaon",
    "IS 1200 quantity takeoff",
    "construction material price index",
  ],
  alternates: { canonical: "/" },
  openGraph: {
    title: "BuildCost Intelligence — Audit Your Contractor Quote Before You Sign",
    description:
      "Independent, BIS IS 1200-grounded house construction BOQ audits and 5-city estimated material price benchmarks.",
    type: "website",
  },
};

const FAQS = [
  {
    q: "What files do I need to audit my contractor's quote?",
    a: "Just your contractor's quotation (PDF, Excel, or CSV) for a Rate & Scope Audit. Adding your architectural floor plan (PDF, DXF, or image) unlocks full quantity cross-checking against BIS IS 1200 rules.",
  },
  {
    q: "How is BuildCost Intelligence independent?",
    a: "We never sell cement, steel, tiles, or contractor leads, and we take zero commissions. You pay a transparent one-time flat fee based on your house's built-up area.",
  },
  {
    q: "Are the 5-City Material Index prices exact dealer quotes?",
    a: "No. They are estimated retail market bands (Low – Median – High) aggregated across city observations and outlier-filtered by ±25% to give you a realistic negotiation reference.",
  },
  {
    q: "What if my contractor sends a revised quote after the audit?",
    a: "Every paid assessment includes 1 complimentary re-run within 48 hours of delivery so you can update confirmations and regenerate your 5-file pack at no extra charge.",
  },
];

const LAUNCH_CITIES = [
  { city: "Varanasi", state: "Uttar Pradesh", sor: "UPPWD SOR", cement: "₹385 / bag" },
  { city: "Patna", state: "Bihar", sor: "Bihar BCD SOR", cement: "₹395 / bag" },
  { city: "Lucknow", state: "Uttar Pradesh", sor: "UPPWD SOR", cement: "₹390 / bag" },
  { city: "Delhi", state: "NCT Delhi", sor: "CPWD DSR", cement: "₹405 / bag" },
  { city: "Gurgaon", state: "Haryana", sor: "Haryana HSR", cement: "₹410 / bag" },
];

export default function LandingPage() {
  const jsonLd = {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "Organization",
        name: "BuildCost Intelligence",
        description:
          "Independent Indian residential construction cost intelligence, BOQ audit, and IS 1200 quantity surveying platform.",
        areaServed: ["Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon"],
      },
      {
        "@type": "SoftwareApplication",
        name: "BuildCost Intelligence BOQ Audit",
        applicationCategory: "BusinessApplication",
        operatingSystem: "Web",
        offers: {
          "@type": "AggregateOffer",
          priceCurrency: "INR",
          lowPrice: "1299",
          highPrice: "7499",
        },
      },
      {
        "@type": "FAQPage",
        mainEntity: FAQS.map((item) => ({
          "@type": "Question",
          name: item.q,
          acceptedAnswer: { "@type": "Answer", text: item.a },
        })),
      },
    ],
  };

  return (
    <div>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
      />

      {/* 1. Editorial Hero */}
      <section className="hero-editorial">
        <div className="animate-fade-up">
          <span className="hero-eyebrow">
            <span className="pulse-dot" aria-hidden="true" />
            Independent · BIS IS 1200 · 5 Northern India Cities
          </span>
          <h1>Verify Your House Construction Quote Before You Sign.</h1>
          <p className="lead">
            Upload your contractor&apos;s BOQ or floor plans. We check every quantity, unit, missing scope item, and
            city rate in minutes — so you negotiate with facts, not guesswork.
          </p>
          <div className="hero-actions">
            <Link href="/start" className="btn btn-primary">
              Audit My Contractor Quote →
            </Link>
            <Link href="/market" className="btn btn-ghost-light">
              Check 5-City Material Rates
            </Link>
          </div>
        </div>

        <aside className="audit-preview-card animate-fade-up delay-1" aria-label="Sample Audit Report Summary">
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 14 }}>
            <span className="muted" style={{ fontSize: 12, fontWeight: 600 }}>
              SAMPLE AUDIT · G+1 HOUSE (2,200 SQ FT)
            </span>
            <span className="badge badge-green">IS 1200 Checked</span>
          </div>

          <div className="audit-preview-row">
            <span className="muted">Contractor Quoted</span>
            <strong className="mono" style={{ fontSize: 16 }}>₹42,10,000</strong>
          </div>
          <div className="audit-preview-row">
            <span className="muted">Fair City Benchmark</span>
            <strong className="mono" style={{ fontSize: 16, color: "var(--brand)" }}>₹39,48,500</strong>
          </div>
          <div className="audit-preview-row">
            <span className="muted">Potential Variance Flagged</span>
            <strong className="mono" style={{ fontSize: 16, color: "var(--accent)" }}>₹2,61,500 (6.6%)</strong>
          </div>

          <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginTop: 14 }}>
            <span className="badge badge-amber">Rate Spike on RCC M25</span>
            <span className="badge badge-red">Missing Anti-Termite</span>
            <span className="badge">Brass Unit Flagged</span>
          </div>
        </aside>
      </section>

      {/* 2. Scannable Trust Strip */}
      <section className="trust-strip animate-fade-up delay-2" aria-label="Platform Guarantees">
        <div className="trust-item">
          <strong>Zero Commissions</strong>
          <span>We never sell materials or contractor leads.</span>
        </div>
        <div className="trust-item">
          <strong>BIS IS 1200 &amp; IS 456</strong>
          <span>Deterministic decimal math, never AI guesswork.</span>
        </div>
        <div className="trust-item">
          <strong>5 Files Delivered</strong>
          <span>2 executive PDFs + 3 live-formula Excel sheets.</span>
        </div>
        <div className="trust-item">
          <strong>1 Free 48h Re-Run</strong>
          <span>Re-check revised contractor quotes at ₹0 extra.</span>
        </div>
      </section>

      {/* 3. What Homeowners Catch (3 Simple Cards) */}
      <Reveal>
        <section className="section" aria-labelledby="what-we-catch">
          <div className="section-header">
            <span className="section-kicker">Why Audit First</span>
            <h2 id="what-we-catch">Three Costly Traps Hidden in Most Quotes</h2>
            <p>Simple, line-by-line checks that protect ₹30L–₹60L residential builds from mid-project surprises.</p>
          </div>
          <div className="grid-3">
            <article className="card card-interactive" style={{ marginBottom: 0 }}>
              <span className="badge badge-amber" style={{ marginBottom: 12 }}>01 · Rate Spikes</span>
              <h3 style={{ margin: "0 0 8px", fontSize: 18 }}>Inflated Material &amp; Trade Rates</h3>
              <p className="muted" style={{ margin: 0, fontSize: 14.5 }}>
                We compare every BOQ rate against your city&apos;s SOR baseline and estimated retail material bands so
                you spot 15–30% markups immediately.
              </p>
            </article>
            <article className="card card-interactive" style={{ marginBottom: 0 }}>
              <span className="badge badge-red" style={{ marginBottom: 12 }}>02 · Missing Scope</span>
              <h3 style={{ margin: "0 0 8px", fontSize: 18 }}>Omitted Items That Become &ldquo;Extras&rdquo;</h3>
              <p className="muted" style={{ margin: 0, fontSize: 14.5 }}>
                Anti-termite treatment, terrace waterproofing, and curing are often left out to look cheap upfront —
                then billed at double rates later.
              </p>
            </article>
            <article className="card card-interactive" style={{ marginBottom: 0 }}>
              <span className="badge badge-green" style={{ marginBottom: 12 }}>03 · Unit &amp; Math Errors</span>
              <h3 style={{ margin: "0 0 8px", fontSize: 18 }}>Brass Ambiguity &amp; Quantity Padding</h3>
              <p className="muted" style={{ margin: 0, fontSize: 14.5 }}>
                We flag ambiguous units like <em>Brass</em> (volume vs surface), missing door/window deductions, and
                row arithmetic mismatches before you pay an advance.
              </p>
            </article>
          </div>
        </section>
      </Reveal>

      {/* 4. How It Works (3 Clean Steps) */}
      <Reveal>
        <section id="how-it-works" className="section" aria-labelledby="how-heading">
          <div className="section-header">
            <span className="section-kicker">Simple 3-Step Flow</span>
            <h2 id="how-heading">From Quote Upload to Audit Pack in Minutes</h2>
            <p>100% self-serve, guided, and verifiable — no waiting weeks for manual consultants.</p>
          </div>
          <div className="grid-3">
            {[
              {
                num: "Step 1",
                title: "Upload Quote & Floor Plan",
                body: "Pick your city, upload your contractor's PDF/Excel BOQ (and optional drawings), and lock your flat fee via Razorpay.",
              },
              {
                num: "Step 2",
                title: "Confirm Flagged Rows",
                body: "Clear rows auto-verify. You only review low-confidence lines, Brass units, or 2-point drawing scale in a 2-minute check.",
              },
              {
                num: "Step 3",
                title: "Download Your 5-File Pack",
                body: "Get 2 PDFs, 3 live-formula Excel workbooks, and ready-to-copy questions to ask your contractor.",
              },
            ].map((s) => (
              <div key={s.num} className="card" style={{ marginBottom: 0 }}>
                <span className="mono" style={{ fontSize: 12, fontWeight: 700, color: "var(--brand)" }}>
                  {s.num.toUpperCase()}
                </span>
                <h3 style={{ margin: "6px 0 8px", fontSize: 18 }}>{s.title}</h3>
                <p className="muted" style={{ margin: 0, fontSize: 14.5 }}>
                  {s.body}
                </p>
              </div>
            ))}
          </div>
        </section>
      </Reveal>

      {/* 5. Interactive Pricing Calculator */}
      <Reveal>
        <section id="pricing" className="section" aria-labelledby="pricing-heading">
          <div className="section-header">
            <span className="section-kicker">Flat Area-Slab Pricing</span>
            <h2 id="pricing-heading">Know Your Exact Fee Before You Upload</h2>
            <p>Move the slider to your built-up area. No percentage fees, no hidden upsells.</p>
          </div>
          <PricingCalculator />
        </section>
      </Reveal>

      {/* 6. 5-City Material Index Preview */}
      <Reveal>
        <section className="section" aria-labelledby="cities-heading">
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "flex-end",
              flexWrap: "wrap",
              gap: 16,
              marginBottom: 24,
            }}
          >
            <div className="section-header" style={{ marginBottom: 0 }}>
              <span className="section-kicker">Live Estimated Benchmarks</span>
              <h2 id="cities-heading">5 Northern India Launch Cities</h2>
              <p>Track estimated Cement, TMT Steel, Sand, Aggregate, Bricks, AAC &amp; Tile bands free.</p>
            </div>
            <Link href="/market" className="btn">
              Open Full Material Index →
            </Link>
          </div>

          <div className="grid-5">
            {LAUNCH_CITIES.map((c) => (
              <Link
                key={c.city}
                href={`/market?city=${encodeURIComponent(c.city)}`}
                className="card card-interactive"
                style={{ marginBottom: 0, padding: 18 }}
              >
                <div style={{ fontWeight: 700, fontSize: 16, color: "var(--navy)" }}>{c.city}</div>
                <div className="muted" style={{ fontSize: 12, marginBottom: 12 }}>
                  {c.sor}
                </div>
                <div className="mono" style={{ fontSize: 13, fontWeight: 700, color: "var(--brand)" }}>
                  Est. Cement {c.cement}
                </div>
              </Link>
            ))}
          </div>
        </section>
      </Reveal>

      {/* 7. Homeowner FAQs (Scannable & SEO-Friendly) */}
      <Reveal>
        <section id="faq" className="section" aria-labelledby="faq-heading">
          <div className="section-header">
            <span className="section-kicker">Common Questions</span>
            <h2 id="faq-heading">Everything Homeowners Ask First</h2>
          </div>
          <div className="faq-list">
            {FAQS.map((item) => (
              <details key={item.q} className="faq-item">
                <summary>
                  <span>{item.q}</span>
                  <span aria-hidden="true" style={{ color: "var(--muted)", fontSize: 18 }}>+</span>
                </summary>
                <p>{item.a}</p>
              </details>
            ))}
          </div>
        </section>
      </Reveal>

      {/* 8. Calm Closing CTA */}
      <Reveal>
        <section className="cta-banner" aria-label="Get Started">
          <div style={{ maxWidth: 560 }}>
            <h2 style={{ margin: "0 0 8px", fontSize: 26, letterSpacing: "-0.02em" }}>
              Ready to Audit Your Contractor&apos;s Quote?
            </h2>
            <p style={{ margin: 0, color: "#cbd5d1", fontSize: 15 }}>
              Upload your BOQ or check today&apos;s estimated material bands in Varanasi, Patna, Lucknow, Delhi, or
              Gurgaon.
            </p>
          </div>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
            <Link href="/start" className="btn btn-primary">
              Start Assessment →
            </Link>
            <Link href="/market" className="btn btn-ghost-light">
              View Material Index
            </Link>
          </div>
        </section>
      </Reveal>
    </div>
  );
}
