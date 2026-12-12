"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { fetchMarketQuotes } from "@/lib/api";
import { formatINR } from "@/lib/format";
import type { MarketQuote } from "@/lib/types";

const CITIES = ["Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon"] as const;

function Sparkline({ points, positive }: { points: string[]; positive: boolean }) {
  const nums = points.map((p) => Number(p)).filter((n) => Number.isFinite(n));
  if (nums.length < 2) {
    return null;
  }
  const min = Math.min(...nums);
  const max = Math.max(...nums);
  const span = max - min || 1;
  const w = 110;
  const h = 32;
  const coords = nums
    .map((v, i) => {
      const x = (i / (nums.length - 1)) * w;
      const y = h - 4 - ((v - min) / span) * (h - 8);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
  const stroke = positive ? "#d97706" : "#059669";
  return (
    <svg width={w} height={h} viewBox={`0 0 ${w} ${h}`} aria-label="7-day estimated price trend">
      <polyline fill="none" stroke={stroke} strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" points={coords} />
    </svg>
  );
}

export default function MarketIndexPage() {
  const [selectedCity, setSelectedCity] = useState<string>("Varanasi");
  const [compareMode, setCompareMode] = useState<boolean>(false);
  const [quotes, setQuotes] = useState<MarketQuote[]>([]);
  const [disclaimer, setDisclaimer] = useState<string>(
    "Estimated Market Reference — Not a Binding Dealer Quote.",
  );
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const cityParam = params.get("city");
    if (cityParam && CITIES.includes(cityParam as (typeof CITIES)[number])) {
      setSelectedCity(cityParam);
    }
    fetchMarketQuotes()
      .then((res) => {
        setQuotes(res.quotes || []);
        if (res.disclaimer) setDisclaimer(res.disclaimer);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load market index"))
      .finally(() => setLoading(false));
  }, []);

  const cityQuotes = useMemo(
    () => quotes.filter((q) => q.city.toLowerCase() === selectedCity.toLowerCase()),
    [quotes, selectedCity],
  );

  const uniqueMaterials = useMemo(() => {
    const map = new Map<string, { code: string; name: string; unit: string }>();
    for (const q of quotes) {
      if (!map.has(q.material_code)) {
        map.set(q.material_code, { code: q.material_code, name: q.material_name, unit: q.unit });
      }
    }
    return Array.from(map.values());
  }, [quotes]);

  return (
    <div>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", flexWrap: "wrap", gap: 16, marginBottom: 18 }}>
        <div>
          <span className="badge badge-amber" style={{ marginBottom: 8 }}>
            Indicative Retail Market Board · 5 Launch Cities
          </span>
          <h1 style={{ margin: "0 0 6px", fontSize: 30, letterSpacing: "-0.02em" }}>
            5-City Construction Material Price Index
          </h1>
          <p className="muted" style={{ margin: 0, maxWidth: 680 }}>
            Track estimated retail price bands across Varanasi, Patna, Lucknow, Delhi, and Gurgaon before negotiating
            with your contractor or material supplier.
          </p>
        </div>
        <Link href="/start" className="btn btn-primary">
          Audit My Contractor Quote →
        </Link>
      </div>

      <div className="alert alert-warn">
        <strong>Estimated Market Reference — Not a Binding Dealer Quote:</strong> {disclaimer}
      </div>

      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12, marginBottom: 18 }}>
        <div className="market-tabs" style={{ marginBottom: 0 }}>
          {CITIES.map((city) => (
            <button
              key={city}
              type="button"
              className={`market-tab ${!compareMode && selectedCity === city ? "active" : ""}`}
              onClick={() => {
                setCompareMode(false);
                setSelectedCity(city);
              }}
            >
              {city}
            </button>
          ))}
        </div>
        <button
          type="button"
          className={`btn ${compareMode ? "btn-navy" : ""}`}
          onClick={() => setCompareMode((prev) => !prev)}
        >
          {compareMode ? "Viewing All 5 Cities Matrix" : "Compare All 5 Cities"}
        </button>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {loading ? (
        <div className="card">Loading 5-city estimated material index...</div>
      ) : compareMode ? (
        <div className="card">
          <h2 style={{ marginTop: 0, fontSize: 18 }}>Cross-City Estimated Median Comparison (INR)</h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Material</th>
                  <th>Unit</th>
                  {CITIES.map((c) => (
                    <th key={c}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {uniqueMaterials.map((mat) => (
                  <tr key={mat.code}>
                    <td>
                      <strong>{mat.name}</strong>
                    </td>
                    <td className="mono muted">{mat.unit}</td>
                    {CITIES.map((c) => {
                      const match = quotes.find((q) => q.city === c && q.material_code === mat.code);
                      return (
                        <td key={c} className="mono">
                          {match ? (
                            <div>
                              <strong>{formatINR(match.median_inr)}</strong>
                              <div style={{ fontSize: 11 }} className="muted">
                                {formatINR(match.low_inr)} – {formatINR(match.high_inr)}
                              </div>
                            </div>
                          ) : (
                            "—"
                          )}
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : (
        <div className="grid-3">
          {cityQuotes.map((q) => {
            const delta = Number(q.delta_7d_pct);
            const isUp = delta > 0;
            const isDown = delta < 0;
            return (
              <div key={q.id} className="ticker-card">
                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 700, fontSize: 16 }}>{q.material_name}</div>
                    <div className="muted" style={{ fontSize: 12 }}>
                      {q.specification}
                    </div>
                  </div>
                  <span
                    className={`badge ${
                      isUp ? "badge-amber" : isDown ? "badge-green" : ""
                    } mono`}
                  >
                    {isUp ? "▲" : isDown ? "▼" : "•"} {delta > 0 ? `+${q.delta_7d_pct}%` : `${q.delta_7d_pct}%`} (7d)
                  </span>
                </div>

                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", marginTop: 4 }}>
                  <div>
                    <div className="ticker-price mono">
                      {formatINR(q.median_inr)}
                      <span style={{ fontSize: 13, fontWeight: 500 }} className="muted">
                        {" "}
                        / {q.unit}
                      </span>
                    </div>
                    <div className="muted mono" style={{ fontSize: 12 }}>
                      Est. Band: {formatINR(q.low_inr)} – {formatINR(q.high_inr)}
                    </div>
                  </div>
                  <Sparkline points={q.sparkline || []} positive={isUp} />
                </div>

                <div
                  style={{
                    borderTop: "1px solid var(--border)",
                    paddingTop: 10,
                    display: "flex",
                    justifyContent: "space-between",
                    fontSize: 12,
                  }}
                  className="muted"
                >
                  <span>{q.source_summary}</span>
                  <span>{q.sample_count} samples</span>
                </div>
              </div>
            );
          })}
        </div>
      )}

      <div className="card" style={{ marginTop: 24, display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 16 }}>
        <div>
          <h3 style={{ margin: "0 0 4px" }}>Is your contractor charging above {selectedCity} market bands?</h3>
          <p className="muted" style={{ margin: 0, fontSize: 14 }}>
            Upload your BOQ to run a line-by-line BIS IS 1200 rate &amp; quantity audit against {selectedCity} benchmarks.
          </p>
        </div>
        <Link href={`/start?city=${encodeURIComponent(selectedCity)}`} className="btn btn-primary">
          Audit My {selectedCity} Quote →
        </Link>
      </div>
    </div>
  );
}
