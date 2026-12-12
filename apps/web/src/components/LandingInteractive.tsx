"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { formatINR } from "@/lib/format";

export function Reveal({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  const ref = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }
    const obs = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          setVisible(true);
          obs.disconnect();
        }
      },
      { threshold: 0.12 },
    );
    obs.observe(el);
    return () => obs.disconnect();
  }, []);

  return (
    <div ref={ref} className={`reveal ${visible ? "is-visible" : ""} ${className}`}>
      {children}
    </div>
  );
}

function computeSlab(area: number, service: "AUDIT" | "ESTIMATE") {
  if (area <= 1500) {
    return {
      slab: "Up to 1,500 sq ft",
      fee: service === "AUDIT" ? 2499 : 2999,
      rateOnly: 1299,
    };
  }
  if (area <= 3000) {
    return {
      slab: "1,501 – 3,000 sq ft",
      fee: service === "AUDIT" ? 3499 : 4299,
      rateOnly: 1799,
    };
  }
  if (area <= 5000) {
    return {
      slab: "3,001 – 5,000 sq ft",
      fee: service === "AUDIT" ? 4999 : 5999,
      rateOnly: 2499,
    };
  }
  const extra = Math.round((area - 5000) * 1.5);
  return {
    slab: "Above 5,000 sq ft",
    fee: (service === "AUDIT" ? 4999 : 5999) + extra,
    rateOnly: 2499 + extra,
  };
}

export function PricingCalculator() {
  const [area, setArea] = useState(2200);
  const [service, setService] = useState<"AUDIT" | "ESTIMATE">("AUDIT");
  const quote = computeSlab(area, service);

  return (
    <div className="card" style={{ padding: 28 }}>
      <div className="grid-2" style={{ alignItems: "center", gap: 28 }}>
        <div>
          <div style={{ display: "flex", gap: 8, marginBottom: 20, flexWrap: "wrap" }}>
            <button
              type="button"
              className={`btn ${service === "AUDIT" ? "btn-navy" : ""}`}
              onClick={() => setService("AUDIT")}
            >
              Audit Contractor Quote
            </button>
            <button
              type="button"
              className={`btn ${service === "ESTIMATE" ? "btn-navy" : ""}`}
              onClick={() => setService("ESTIMATE")}
            >
              Fresh BOQ Estimate
            </button>
          </div>

          <div className="field">
            <label htmlFor="landing-area-slider" style={{ fontSize: 14 }}>
              Built-Up Area:{" "}
              <strong className="mono" style={{ fontSize: 16, color: "var(--navy)" }}>
                {area.toLocaleString("en-IN")} sq ft
              </strong>
            </label>
            <input
              id="landing-area-slider"
              type="range"
              min={600}
              max={6000}
              step={100}
              value={area}
              onChange={(e) => setArea(Number(e.target.value))}
            />
          </div>

          <div style={{ display: "flex", justifyContent: "space-between", fontSize: 12 }} className="muted mono">
            <span>600</span>
            <span>1,500</span>
            <span>3,000</span>
            <span>5,000</span>
            <span>6,000+ sq ft</span>
          </div>

          {service === "AUDIT" && (
            <p className="muted" style={{ fontSize: 13.5, marginTop: 16, marginBottom: 0 }}>
              Have only a contractor quote without floor plans? Rate &amp; Scope Audit starts at{" "}
              <strong className="mono" style={{ color: "var(--navy)" }}>
                {formatINR(quote.rateOnly)}
              </strong>
              .
            </p>
          )}
        </div>

        <div
          style={{
            background: "var(--surface-subtle)",
            border: "1px solid var(--border)",
            borderRadius: 16,
            padding: 24,
          }}
        >
          <span className="badge badge-green">{quote.slab}</span>
          <div className="mono" style={{ fontSize: 38, fontWeight: 800, color: "var(--navy)", margin: "10px 0 4px" }}>
            {formatINR(quote.fee)}
          </div>
          <p className="muted" style={{ margin: "0 0 18px", fontSize: 13.5 }}>
            One-time flat fee · 5 deliverable files · 1 free re-run within 48 hours · Razorpay UPI / Cards.
          </p>
          <Link href="/start" className="btn btn-primary" style={{ width: "100%" }}>
            Start My Assessment →
          </Link>
        </div>
      </div>
    </div>
  );
}
