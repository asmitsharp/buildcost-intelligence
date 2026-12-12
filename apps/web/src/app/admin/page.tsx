"use client";

import { useState } from "react";
import {
  fetchAdminJobs,
  fetchAdminRates,
  fetchBillingSettings,
  ingestAdminMarketQuotes,
  retryAdminJob,
  updateBillingSettings,
  upsertAdminRate,
} from "@/lib/api";
import { formatINR } from "@/lib/format";
import type { BackgroundJob, BillingSettings, RateBenchmark } from "@/lib/types";

const CITIES = ["Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon"] as const;

export default function FounderAdminConsolePage() {
  const [adminKey, setAdminKey] = useState("buildcost-dev-admin");
  const [unlocked, setUnlocked] = useState(false);
  const [activeTab, setActiveTab] = useState<"billing" | "market" | "rates" | "jobs">("billing");

  const [billing, setBilling] = useState<BillingSettings | null>(null);
  const [rates, setRates] = useState<RateBenchmark[]>([]);
  const [jobs, setJobs] = useState<BackgroundJob[]>([]);
  const [rateCityFilter, setRateCityFilter] = useState("Varanasi");

  const [marketCity, setMarketCity] = useState("Varanasi");
  const [marketCode, setMarketCode] = useState("MAT-CEM-50");
  const [marketName, setMarketName] = useState("OPC 43 / PPC Cement");
  const [marketUnit, setMarketUnit] = useState("Bag");
  const [marketSamples, setMarketSamples] = useState("375, 385, 392, 405");

  const [newRateWBS, setNewRateWBS] = useState("WBS-04.01");
  const [newRateName, setNewRateName] = useState("RCC M25 Design Mix");
  const [newRateVal, setNewRateVal] = useState("6350.00");

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  async function handleUnlock(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const [cfg, rList, jList] = await Promise.all([
        fetchBillingSettings(adminKey),
        fetchAdminRates(adminKey, rateCityFilter),
        fetchAdminJobs(adminKey),
      ]);
      setBilling(cfg);
      setRates(rList);
      setJobs(jList);
      setUnlocked(true);
      setNotice("Authenticated with X-Admin-Key.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Invalid admin key");
    } finally {
      setBusy(false);
    }
  }

  async function handleSaveBilling(e: React.FormEvent) {
    e.preventDefault();
    if (!billing) return;
    setBusy(true);
    setError(null);
    try {
      const saved = await updateBillingSettings(adminKey, billing);
      setBilling(saved);
      setNotice(
        saved.gst_enabled
          ? "GST Enabled (TAX_INVOICE mode active with SAC 998349)."
          : "GST Disabled (BILL_OF_SUPPLY / Receipt mode active).",
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save billing settings");
    } finally {
      setBusy(false);
    }
  }

  async function handleIngestMarket(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const samples = marketSamples
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean);
      const res = await ingestAdminMarketQuotes(adminKey, [
        {
          city: marketCity,
          material_code: marketCode,
          material_name: marketName,
          specification: "Founder admin retail survey batch",
          unit: marketUnit,
          volatility_tier: "HIGH",
          source_summary: "Admin verified multi-dealer median",
          samples_inr: samples,
        },
      ]);
      setNotice(
        `Ingested ${res.ingested_count} material quote(s) for ${marketCity}. Outliers dropped (±25% guard): ${res.outliers_dropped}.`,
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Market ingest failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleUpsertRate(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await upsertAdminRate(adminKey, {
        city: rateCityFilter,
        wbs_code: newRateWBS,
        item_name: newRateName,
        specification: "Updated via Founder Admin Console",
        unit: "m3",
        rate_inr: newRateVal,
        volatility_tier: "MEDIUM",
        source_detail: "Admin SOR Override",
        effective_date: new Date().toISOString().slice(0, 10),
      });
      const refreshed = await fetchAdminRates(adminKey, rateCityFilter);
      setRates(refreshed);
      setNotice(`Saved ${newRateWBS} for ${rateCityFilter}.`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Rate save failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleRetryJob(jobId: string) {
    setBusy(true);
    try {
      await retryAdminJob(adminKey, jobId);
      setJobs(await fetchAdminJobs(adminKey));
      setNotice(`Re-queued job ${jobId}.`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Retry failed");
    } finally {
      setBusy(false);
    }
  }

  if (!unlocked) {
    return (
      <div className="admin-card" style={{ maxWidth: 460, margin: "48px auto" }}>
        <h1 style={{ marginTop: 0, fontSize: 22 }}>Founder Admin Authentication</h1>
        <p style={{ color: "#94a3b8", fontSize: 14 }}>
          This console is isolated from the public customer portal. Enter your <code className="mono">X-Admin-Key</code>{" "}
          to manage GST billing settings, 5-city market index ingestion, SOR rates, and worker jobs.
        </p>
        {error && <div className="alert alert-error">{error}</div>}
        <form onSubmit={handleUnlock}>
          <div className="field">
            <label htmlFor="admin-key" style={{ color: "#cbd5e1" }}>Admin API Key</label>
            <input
              id="admin-key"
              type="password"
              value={adminKey}
              onChange={(e) => setAdminKey(e.target.value)}
              required
            />
          </div>
          <button type="submit" className="btn btn-primary" disabled={busy}>
            {busy ? "Verifying..." : "Unlock Admin Console"}
          </button>
        </form>
      </div>
    );
  }

  return (
    <div>
      <div style={{ display: "flex", gap: 10, flexWrap: "wrap", marginBottom: 20 }}>
        {[
          { id: "billing", label: "Billing & GST Toggle (DEC-03)" },
          { id: "market", label: "5-City Market Collector Ingest" },
          { id: "rates", label: "Trade Rate Master (SOR)" },
          { id: "jobs", label: `Worker Queue (${jobs.length})` },
        ].map((tab) => (
          <button
            key={tab.id}
            type="button"
            className={`btn ${activeTab === tab.id ? "btn-primary" : ""}`}
            onClick={() => setActiveTab(tab.id as typeof activeTab)}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {notice && <div className="alert alert-success">{notice}</div>}

      {activeTab === "billing" && billing && (
        <form onSubmit={handleSaveBilling} className="admin-card">
          <h2 style={{ marginTop: 0 }}>Configurable GST &amp; Invoicing Settings (DEC-03)</h2>
          <div className="grid-2">
            <div className="field">
              <label style={{ color: "#cbd5e1" }}>
                <input
                  type="checkbox"
                  checked={billing.gst_enabled}
                  onChange={(e) => setBilling({ ...billing, gst_enabled: e.target.checked })}
                  style={{ marginRight: 8 }}
                />
                Enable GST Invoicing (Switch from BILL_OF_SUPPLY to 18% TAX_INVOICE)
              </label>
            </div>
            <div className="field">
              <label htmlFor="gstin" style={{ color: "#cbd5e1" }}>Company GSTIN</label>
              <input
                id="gstin"
                value={billing.company_gstin || ""}
                placeholder="e.g. 09AABCB1234F1Z5"
                onChange={(e) => setBilling({ ...billing, company_gstin: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="legal-name" style={{ color: "#cbd5e1" }}>Company Legal Name</label>
              <input
                id="legal-name"
                value={billing.company_legal_name}
                onChange={(e) => setBilling({ ...billing, company_legal_name: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="sac-code" style={{ color: "#cbd5e1" }}>Default SAC Code</label>
              <input
                id="sac-code"
                value={billing.default_sac_code}
                onChange={(e) => setBilling({ ...billing, default_sac_code: e.target.value })}
              />
            </div>
          </div>
          <button type="submit" className="btn btn-primary" disabled={busy}>
            Save Billing Settings
          </button>
        </form>
      )}

      {activeTab === "market" && (
        <form onSubmit={handleIngestMarket} className="admin-card">
          <h2 style={{ marginTop: 0 }}>5-City Market Price Collector Ingestion (±25% Outlier Guard)</h2>
          <p style={{ color: "#94a3b8", fontSize: 14 }}>
            Submit comma-separated retail observations. The Go aggregator automatically drops values deviating &gt;±25%
            from median and updates the public <code className="mono">/market</code> stock board.
          </p>
          <div className="grid-2">
            <div className="field">
              <label htmlFor="m-city" style={{ color: "#cbd5e1" }}>City</label>
              <select id="m-city" value={marketCity} onChange={(e) => setMarketCity(e.target.value)}>
                {CITIES.map((c) => (
                  <option key={c} value={c}>{c}</option>
                ))}
              </select>
            </div>
            <div className="field">
              <label htmlFor="m-code" style={{ color: "#cbd5e1" }}>Material Code</label>
              <input id="m-code" value={marketCode} onChange={(e) => setMarketCode(e.target.value)} />
            </div>
            <div className="field">
              <label htmlFor="m-name" style={{ color: "#cbd5e1" }}>Material Name</label>
              <input id="m-name" value={marketName} onChange={(e) => setMarketName(e.target.value)} />
            </div>
            <div className="field">
              <label htmlFor="m-unit" style={{ color: "#cbd5e1" }}>Unit</label>
              <input id="m-unit" value={marketUnit} onChange={(e) => setMarketUnit(e.target.value)} />
            </div>
          </div>
          <div className="field">
            <label htmlFor="m-samples" style={{ color: "#cbd5e1" }}>Observed Retail Prices in INR (comma-separated)</label>
            <input id="m-samples" value={marketSamples} onChange={(e) => setMarketSamples(e.target.value)} />
          </div>
          <button type="submit" className="btn btn-primary" disabled={busy}>
            Run Outlier-Filtered Ingest
          </button>
        </form>
      )}

      {activeTab === "rates" && (
        <div className="admin-card">
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 14 }}>
            <h2 style={{ margin: 0 }}>Trade Rate Master (SOR + Composite Rates)</h2>
            <select
              value={rateCityFilter}
              onChange={async (e) => {
                const c = e.target.value;
                setRateCityFilter(c);
                setRates(await fetchAdminRates(adminKey, c));
              }}
            >
              {CITIES.map((c) => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
          </div>
          <form onSubmit={handleUpsertRate} className="grid-4" style={{ alignItems: "end", marginBottom: 18 }}>
            <div className="field" style={{ marginBottom: 0 }}>
              <label style={{ color: "#cbd5e1" }}>WBS Code</label>
              <input value={newRateWBS} onChange={(e) => setNewRateWBS(e.target.value)} />
            </div>
            <div className="field" style={{ marginBottom: 0 }}>
              <label style={{ color: "#cbd5e1" }}>Item Name</label>
              <input value={newRateName} onChange={(e) => setNewRateName(e.target.value)} />
            </div>
            <div className="field" style={{ marginBottom: 0 }}>
              <label style={{ color: "#cbd5e1" }}>Rate (INR)</label>
              <input value={newRateVal} onChange={(e) => setNewRateVal(e.target.value)} />
            </div>
            <button type="submit" className="btn btn-primary" disabled={busy}>
              Upsert Rate
            </button>
          </form>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>WBS</th>
                  <th>Item</th>
                  <th>Unit</th>
                  <th>Rate (INR)</th>
                  <th>Source</th>
                </tr>
              </thead>
              <tbody>
                {rates.map((r) => (
                  <tr key={r.id}>
                    <td className="mono">{r.wbs_code}</td>
                    <td>{r.item_name}</td>
                    <td className="mono">{r.unit}</td>
                    <td className="mono">{formatINR(r.rate_inr)}</td>
                    <td style={{ color: "#94a3b8" }}>{r.source_detail}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {activeTab === "jobs" && (
        <div className="admin-card">
          <h2 style={{ marginTop: 0 }}>Background Worker Queue</h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Job ID</th>
                  <th>Type</th>
                  <th>Status</th>
                  <th>Attempts</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {jobs.map((j) => (
                  <tr key={j.id}>
                    <td className="mono">{j.id.slice(0, 8)}</td>
                    <td className="mono">{j.job_type}</td>
                    <td><span className="badge badge-blue">{j.status}</span></td>
                    <td className="mono">{j.attempts}/{j.max_attempts}</td>
                    <td>
                      <button type="button" className="btn" onClick={() => handleRetryJob(j.id)}>
                        Retry
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
