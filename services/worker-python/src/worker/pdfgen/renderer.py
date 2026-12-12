from __future__ import annotations

import argparse
import hashlib
import html
import json
import os
from decimal import Decimal
from typing import Any

PROHIBITED_PHRASES = (
    "guaranteed savings",
    "guaranteed contractor savings",
    "structurally safe",
)


def verify_snapshot_checksum(raw_bytes: bytes, expected_hex: str) -> None:
    digest = hashlib.sha256(raw_bytes).hexdigest()
    if expected_hex and digest != expected_hex:
        raise ValueError(f"ReportSnapshot SHA-256 mismatch: expected {expected_hex}, got {digest}")


def _fmt_inr(val: Any) -> str:
    try:
        d = Decimal(str(val))
        return f"INR {d:,.2f}"
    except Exception:
        return f"INR {val}"


def render_assessment_html(snap: dict[str, Any], checksum: str) -> str:
    quoted = Decimal(str(snap.get("contractor_total_excl_gst_inr", "0")))
    assessed = Decimal(str(snap.get("assessed_total_excl_gst_inr", "0")))
    max_val = max(quoted, assessed, Decimal("1"))
    q_pct = int((quoted / max_val) * 100)
    a_pct = int((assessed / max_val) * 100)

    findings = snap.get("findings", []) or []
    finding_rows = []
    questions = []
    for f in findings:
        sev = html.escape(str(f.get("severity", "MEDIUM")))
        code = html.escape(str(f.get("finding_code", "")))
        rule = html.escape(str(f.get("rule_id", "")))
        imp = html.escape(_fmt_inr(f.get("financial_impact_inr", "0.00")))
        exp = html.escape(str(f.get("explanation", "")))
        finding_rows.append(
            f"<tr><td><span class='badge badge-{sev.lower()}'>{sev}</span></td>"
            f"<td><code>{code}</code><br/><small>{rule}</small></td>"
            f"<td class='num'>{imp}</td><td>{exp}</td></tr>"
        )
        q_txt = str(f.get("contractor_question", "")).strip()
        if q_txt:
            questions.append(f"<li>{html.escape(q_txt)}</li>")

    disclaimer = html.escape(str(snap.get("disclaimer_text", "")))
    return f"""<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8" />
<title>BuildCost Assessment Report - {html.escape(str(snap.get("project_code", "")))}</title>
<style>
  @page {{
    size: A4;
    margin: 18mm 16mm 18mm 16mm;
    @top-right {{ content: "{html.escape(str(snap.get("project_code", "")))} | Automated Assessment"; font-size: 8pt; color: #4b5563; }}
    @bottom-left {{ content: "BuildCost Intelligence · IS1200_V1"; font-size: 8pt; color: #6b7280; }}
    @bottom-right {{ content: "Page " counter(page) " of " counter(pages); font-size: 8pt; color: #6b7280; }}
  }}
  body {{ font-family: sans-serif; color: #111827; font-size: 9.5pt; line-height: 1.45; }}
  .cover {{ border-bottom: 3px solid #0f4c5c; padding-bottom: 12px; margin-bottom: 16px; }}
  .kicker {{ font-size: 8pt; text-transform: uppercase; letter-spacing: 0.08em; color: #0f4c5c; font-weight: 700; }}
  h1 {{ margin: 4px 0 6px; font-size: 18pt; color: #0b222a; }}
  h2 {{ font-size: 12pt; color: #0f4c5c; border-bottom: 1px solid #d1d5db; padding-bottom: 4px; margin-top: 16px; }}
  .kpi-grid {{ display: table; width: 100%; border-collapse: separate; border-spacing: 8px 0; margin: 10px 0; }}
  .kpi {{ display: table-cell; width: 33%; background: #f9fafb; border: 1px solid #d1d5db; padding: 10px; border-radius: 4px; }}
  .kpi-val {{ font-size: 13pt; font-weight: 700; font-family: monospace; }}
  table {{ width: 100%; border-collapse: collapse; margin-top: 8px; font-size: 8.5pt; }}
  th, td {{ border-bottom: 1px solid #e5e7eb; padding: 6px; text-align: left; vertical-align: top; }}
  th {{ background: #f3f4f6; font-weight: 700; }}
  .num {{ font-family: monospace; white-space: nowrap; }}
  .badge {{ padding: 2px 6px; border-radius: 4px; font-size: 7.5pt; font-weight: 700; }}
  .badge-critical, .badge-high {{ background: #fee2e2; color: #991b1b; }}
  .badge-medium {{ background: #fef3c7; color: #92400e; }}
  .notice {{ background: #fffbeb; border: 1px solid #f59e0b; padding: 8px 10px; border-radius: 4px; font-size: 8.5pt; margin: 10px 0; }}
</style>
</head>
<body>
  <div class="cover">
    <div class="kicker">BuildCost Intelligence · {html.escape(str(snap.get("review_mode", "AUTOMATED")))} Software Assessment</div>
    <h1>Independent Construction Cost Assessment Report</h1>
    <div>Project: <strong>{html.escape(str(snap.get("project_code", "")))}</strong> · Location: <strong>{html.escape(str(snap.get("city", "")))}, {html.escape(str(snap.get("state", "")))}</strong> · Tier: <code>{html.escape(str(snap.get("assigned_tier", "")))}</code></div>
    <div>Area: <code>{html.escape(str(snap.get("built_up_area_sqft", "")))} sq ft</code> · Rules: <code>{html.escape(str(snap.get("rule_version", "IS1200_V1")))}</code> · Snapshot SHA-256: <code>{html.escape(checksum[:16])}</code></div>
  </div>

  <h2>01 — Executive Assessment</h2>
  <div class="kpi-grid">
    <div class="kpi"><div>Contractor Quoted (Excl. GST)</div><div class="kpi-val">{html.escape(_fmt_inr(quoted))}</div></div>
    <div class="kpi"><div>Engine Assessed (Excl. GST)</div><div class="kpi-val">{html.escape(_fmt_inr(assessed))}</div></div>
    <div class="kpi"><div>Variance Requiring Reconciliation</div><div class="kpi-val">{html.escape(_fmt_inr(snap.get("variance_inr", "0.00")))}</div></div>
  </div>
  <div class="notice">{disclaimer}</div>

  <h2>02 — Visual Cost Comparison</h2>
  <svg width="520" height="72" viewBox="0 0 520 72" xmlns="http://www.w3.org/2000/svg">
    <text x="0" y="20" font-size="11" fill="#111827">Quoted</text>
    <rect x="90" y="8" width="{max(4, int(q_pct * 4))}" height="16" fill="#d97706" rx="2" />
    <text x="0" y="52" font-size="11" fill="#111827">Assessed</text>
    <rect x="90" y="40" width="{max(4, int(a_pct * 4))}" height="16" fill="#0f4c5c" rx="2" />
  </svg>

  <h2>03 — Detailed Audit Findings & Discrepancy Register</h2>
  <table>
    <thead><tr><th>Severity</th><th>Code / Rule</th><th>Impact</th><th>Explanation</th></tr></thead>
    <tbody>{"".join(finding_rows) or "<tr><td colspan='4'>No discrepancies flagged.</td></tr>"}</tbody>
  </table>

  <h2>04 — Pre-Contract Contractor Clarification Questions</h2>
  <ol>{"".join(questions) or "<li>No clarifications triggered.</li>"}</ol>

  <h2>05 — Deliverable Bundle Manifest</h2>
  <ul>
    <li>Detailed_BOQ.xlsx (Abstract of Cost, Live-Formula BOQ, Material Summary, 20-Item Scope Checklist)</li>
    <li>Measurement_Sheet.xlsx (IS 1200 Measurement Summary, Takeoff Lines, Opening Schedule)</li>
    <li>Rate_Analysis.xlsx (Rate Summary, Unit Rate Build-Ups, Dated City Resource Master)</li>
    <li>Assumptions_and_Exclusions.pdf</li>
  </ul>
</body>
</html>"""


def render_assumptions_html(snap: dict[str, Any], checksum: str) -> str:
    disclaimer = html.escape(str(snap.get("disclaimer_text", "")))
    return f"""<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8" />
<title>Assumptions & Exclusions - {html.escape(str(snap.get("project_code", "")))}</title>
<style>
  @page {{ size: A4; margin: 18mm 16mm; }}
  body {{ font-family: sans-serif; color: #111827; font-size: 9.5pt; line-height: 1.5; }}
  h1 {{ font-size: 16pt; color: #0b222a; border-bottom: 2px solid #0f4c5c; padding-bottom: 6px; }}
  h2 {{ font-size: 11.5pt; color: #0f4c5c; margin-top: 14px; }}
</style>
</head>
<body>
  <h1>Assumptions, Standards & Service Exclusions</h1>
  <p>Project: <strong>{html.escape(str(snap.get("project_code", "")))}</strong> ({html.escape(str(snap.get("city", "")))}, {html.escape(str(snap.get("state", "")))}) · Snapshot SHA-256: <code>{html.escape(checksum[:16])}</code></p>
  <h2>1. Measurement & Concrete Design Standards</h2>
  <ul>
    <li>Quantities follow IS 1200 (Parts 1, 2, 3, 5, 8, 11, 12, 13 &amp; 15) with IS 2 booking rounding.</li>
    <li>Concrete grades &ge; M25 follow IS 456:2000 Clause 9.3 Design Mix (330 kg/m3 CPWD DAR baseline).</li>
  </ul>
  <h2>2. Explicit Exclusions</h2>
  <ul>
    <li>Structural safety validation, soil bearing capacity investigation, and municipal sanctioning.</li>
    <li>Interior loose furniture, borewells, statutory utility charges, and site supervision.</li>
  </ul>
  <h2>3. Automated Assessment Legal Notice</h2>
  <p>{disclaimer}</p>
</body>
</html>"""


def _html_to_pdf_bytes(html_text: str, summary_lines: list[str]) -> bytes:
    lower_html = html_text.lower()
    for bad in PROHIBITED_PHRASES:
        if bad in lower_html:
            raise ValueError(f"prohibited phrase found in PDF HTML: {bad}")
    try:
        import weasyprint  # type: ignore

        return weasyprint.HTML(string=html_text).write_pdf()
    except ImportError:
        return _build_minimal_pdf(summary_lines)


def _build_minimal_pdf(lines: list[str]) -> bytes:
    body_ops = ["BT", "/F1 10 Tf", "40 780 Td", "14 TL"]
    for ln in lines:
        safe = "".join(
            ("\\" + ch) if ch in ("\\", "(", ")") else (ch if 32 <= ord(ch) <= 126 else " ")
            for ch in ln.replace("₹", "INR ")
        )
        body_ops.append(f"({safe[:95]}) Tj T*")
    body_ops.append("ET")
    stream_str = "\n".join(body_ops) + "\n"
    stream_bytes = stream_str.encode("latin-1")

    buf = bytearray(b"%PDF-1.4\n")
    offsets: list[int] = []

    def add_obj(obj_id: int, content: bytes) -> None:
        offsets.append(len(buf))
        buf.extend(f"{obj_id} 0 obj\n".encode("ascii"))
        buf.extend(content)
        buf.extend(b"\nendobj\n")

    add_obj(1, b"<< /Type /Catalog /Pages 2 0 R >>")
    add_obj(2, b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
    add_obj(3, b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>")
    add_obj(4, b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
    add_obj(5, f"<< /Length {len(stream_bytes)} >>\nstream\n".encode("ascii") + stream_bytes + b"endstream")

    xref_pos = len(buf)
    buf.extend(f"xref\n0 {len(offsets) + 1}\n0000000000 65535 f \n".encode("ascii"))
    for off in offsets:
        buf.extend(f"{off:010d} 00000 n \n".encode("ascii"))
    buf.extend(
        f"trailer\n<< /Size {len(offsets) + 1} /Root 1 0 R >>\nstartxref\n{xref_pos}\n%%EOF\n".encode("ascii")
    )
    return bytes(buf)


def generate_pdf_deliverables(raw_snapshot_bytes: bytes, checksum: str) -> tuple[bytes, bytes]:
    verify_snapshot_checksum(raw_snapshot_bytes, checksum)
    snap = json.loads(raw_snapshot_bytes.decode("utf-8"))
    ass_html = render_assessment_html(snap, checksum)
    excl_html = render_assumptions_html(snap, checksum)

    ass_lines = [
        f"BUILDCOST ASSESSMENT - {snap.get('project_code', '')}",
        f"City: {snap.get('city', '')}, {snap.get('state', '')} | Tier: {snap.get('assigned_tier', '')}",
        f"Quoted: {_fmt_inr(snap.get('contractor_total_excl_gst_inr', '0'))} | Assessed: {_fmt_inr(snap.get('assessed_total_excl_gst_inr', '0'))}",
        f"Variance: {_fmt_inr(snap.get('variance_inr', '0'))} | Findings: {len(snap.get('findings', []))}",
        f"Snapshot SHA-256: {checksum[:16]}",
    ]
    excl_lines = [
        f"BUILDCOST ASSUMPTIONS & EXCLUSIONS - {snap.get('project_code', '')}",
        "Standards: IS 1200 Parts 1-15, IS 456:2000 Clause 9.3, IS 2, CPWD DAR",
        f"Snapshot SHA-256: {checksum[:16]}",
    ]
    return _html_to_pdf_bytes(ass_html, ass_lines), _html_to_pdf_bytes(excl_html, excl_lines)


def main() -> None:
    parser = argparse.ArgumentParser(description="BuildCost WeasyPrint PDF Renderer")
    parser.add_argument("--snapshot", required=True)
    parser.add_argument("--checksum", default="")
    parser.add_argument("--out-dir", required=True)
    args = parser.parse_args()

    with open(args.snapshot, "rb") as fh:
        raw = fh.read()
    ass_pdf, excl_pdf = generate_pdf_deliverables(raw, args.checksum)
    os.makedirs(args.out_dir, exist_ok=True)
    with open(os.path.join(args.out_dir, "Final_Assessment_Report.pdf"), "wb") as fh:
        fh.write(ass_pdf)
    with open(os.path.join(args.out_dir, "Assumptions_and_Exclusions.pdf"), "wb") as fh:
        fh.write(excl_pdf)


if __name__ == "__main__":
    main()
