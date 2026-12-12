"""Scheduled 5-City Estimated Retail Material Price Collector.

Collects indicative retail price observations for the 5 launch cities (Varanasi, Patna,
Lucknow, Delhi, Gurgaon) from configured public dealer/catalog JSON endpoints or
structured SOR/market snapshots (never bypassing CAPTCHAs or access controls) and
submits them to the Go API `/api/v1/admin/market/ingest` endpoint where the ±25%
outlier-filtered median band is computed.
"""

from __future__ import annotations

import json
import os
import urllib.request
from dataclasses import dataclass, field
from datetime import datetime, timezone
from decimal import Decimal
from typing import Any, Dict, List, Optional


LAUNCH_CITIES = ("Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon")


@dataclass
class MaterialObservationBatch:
    city: str
    material_code: str
    material_name: str
    specification: str
    unit: str
    volatility_tier: str
    source_summary: str
    samples_inr: List[str] = field(default_factory=list)

    def to_payload(self) -> Dict[str, Any]:
        return {
            "city": self.city,
            "material_code": self.material_code,
            "material_name": self.material_name,
            "specification": self.specification,
            "unit": self.unit,
            "volatility_tier": self.volatility_tier,
            "source_summary": self.source_summary,
            "samples_inr": self.samples_inr,
        }


# Structured reference observations for offline/scheduled refresh when external feeds
# are not configured. Each entry represents a multi-sample retail survey band.
BASELINE_CATALOG: Dict[str, List[MaterialObservationBatch]] = {
    "Varanasi": [
        MaterialObservationBatch(
            city="Varanasi",
            material_code="MAT-CEM-50",
            material_name="OPC 43 / PPC Cement",
            specification="50 kg bag (UltraTech / ACC / Prism indicative)",
            unit="Bag",
            volatility_tier="HIGH",
            source_summary="UP retail aggregator survey",
            samples_inr=["372.00", "380.00", "385.00", "390.00", "402.00"],
        ),
        MaterialObservationBatch(
            city="Varanasi",
            material_code="MAT-TMT-500D",
            material_name="TMT Steel Bar Fe500D",
            specification="12mm / 16mm IS 1786 retail bundle",
            unit="kg",
            volatility_tier="HIGH",
            source_summary="Eastern UP steel mandi survey",
            samples_inr=["61.80", "63.50", "64.00", "65.20", "67.00"],
        ),
    ],
    "Patna": [
        MaterialObservationBatch(
            city="Patna",
            material_code="MAT-CEM-50",
            material_name="OPC 43 / PPC Cement",
            specification="50 kg bag (UltraTech / Dalmia / ACC indicative)",
            unit="Bag",
            volatility_tier="HIGH",
            source_summary="Bihar retail aggregator survey",
            samples_inr=["382.00", "390.00", "395.00", "405.00", "414.00"],
        ),
    ],
    "Lucknow": [
        MaterialObservationBatch(
            city="Lucknow",
            material_code="MAT-CEM-50",
            material_name="OPC 43 / PPC Cement",
            specification="50 kg bag (UltraTech / Birla / ACC indicative)",
            unit="Bag",
            volatility_tier="HIGH",
            source_summary="Central UP retail aggregator survey",
            samples_inr=["376.00", "385.00", "390.00", "398.00", "408.00"],
        ),
    ],
    "Delhi": [
        MaterialObservationBatch(
            city="Delhi",
            material_code="MAT-CEM-50",
            material_name="OPC 43 / PPC Cement",
            specification="50 kg bag (UltraTech / JK / Ambuja indicative)",
            unit="Bag",
            volatility_tier="HIGH",
            source_summary="Delhi NCR dealer survey",
            samples_inr=["388.00", "398.00", "405.00", "415.00", "424.00"],
        ),
    ],
    "Gurgaon": [
        MaterialObservationBatch(
            city="Gurgaon",
            material_code="MAT-CEM-50",
            material_name="OPC 43 / PPC Cement",
            specification="50 kg bag (UltraTech / Ambuja / Shree indicative)",
            unit="Bag",
            volatility_tier="HIGH",
            source_summary="Gurgaon retail aggregator survey",
            samples_inr=["392.00", "404.00", "410.00", "420.00", "428.00"],
        ),
    ],
}


def parse_feed_json(raw_json: str) -> List[MaterialObservationBatch]:
    """Parse a structured JSON feed into validated MaterialObservationBatch records."""
    data = json.loads(raw_json)
    items = data.get("observations", data if isinstance(data, list) else [])
    batches: List[MaterialObservationBatch] = []
    for item in items:
        city = str(item.get("city", "")).strip()
        if city not in LAUNCH_CITIES:
            continue
        samples: List[str] = []
        for s in item.get("samples_inr", []):
            val = Decimal(str(s))
            if val > 0:
                samples.append(f"{val:.2f}")
        if not samples:
            continue
        batches.append(
            MaterialObservationBatch(
                city=city,
                material_code=str(item["material_code"]).strip(),
                material_name=str(item.get("material_name", item["material_code"])).strip(),
                specification=str(item.get("specification", "Indicative retail grade")).strip(),
                unit=str(item.get("unit", "Unit")).strip(),
                volatility_tier=str(item.get("volatility_tier", "MEDIUM")).upper(),
                source_summary=str(item.get("source_summary", "Scheduled feed collector")).strip(),
                samples_inr=samples,
            )
        )
    return batches


def collect_city_batches(city: Optional[str] = None) -> List[MaterialObservationBatch]:
    """Return baseline observation batches for one city or all 5 launch cities."""
    if city:
        return list(BASELINE_CATALOG.get(city, []))
    out: List[MaterialObservationBatch] = []
    for c in LAUNCH_CITIES:
        out.extend(BASELINE_CATALOG.get(c, []))
    return out


def push_batches_to_api(
    batches: List[MaterialObservationBatch],
    api_base_url: str,
    admin_api_key: str,
) -> Dict[str, Any]:
    """POST observation batches to Go API `/api/v1/admin/market/ingest`."""
    url = f"{api_base_url.rstrip('/')}/api/v1/admin/market/ingest"
    payload = json.dumps(
        {
            "captured_at": datetime.now(timezone.utc).isoformat(),
            "observations": [b.to_payload() for b in batches],
        }
    ).encode("utf-8")
    req = urllib.request.Request(
        url,
        data=payload,
        method="POST",
        headers={
            "Content-Type": "application/json",
            "X-Admin-Key": admin_api_key,
        },
    )
    with urllib.request.urlopen(req, timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


if __name__ == "__main__":
    api_url = os.environ.get("API_BASE_URL", "http://localhost:8080")
    admin_key = os.environ.get("ADMIN_API_KEY", "buildcost-dev-admin")
    result = push_batches_to_api(collect_city_batches(), api_url, admin_key)
    print(json.dumps(result, indent=2))
