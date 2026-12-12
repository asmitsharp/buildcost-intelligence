from __future__ import annotations

from decimal import Decimal
from .models import ParsedStagingRecord

WBS_KEYWORDS: list[tuple[tuple[str, ...], str]] = [
    (("excavation", "earthwork", "trench"), "WBS-02.01"),
    (("backfill", "filling"), "WBS-02.03"),
    (("pcc", "1:4:8", "1:5:10", "leveling course"), "WBS-03.01"),
    (("footing", "rcc", "m25", "m20", "column", "slab", "beam"), "WBS-04.01"),
    (("shuttering", "formwork", "centering"), "WBS-05.01"),
    (("tmt", "steel", "reinforcement", "rebar"), "WBS-06.01"),
    (("aac", "aerated"), "WBS-07.03"),
    (("half brick", "115mm", "115 mm", "4.5"), "WBS-07.02"),
    (("brick", "masonry", "230mm", "brickwork"), "WBS-07.01"),
    (("waterproof", "dpc", "damp proof"), "WBS-08.02"),
    (("plaster", "plastering"), "WBS-09.01"),
    (("tile", "flooring", "vitrified", "granite"), "WBS-10.02"),
    (("paint", "emulsion", "putty", "primer"), "WBS-12.02"),
    (("plumb", "sanitary", "cpvc", "swr"), "WBS-13.01"),
    (("electr", "wiring", "conduit", "mcb"), "WBS-14.01"),
]


def infer_wbs_code(description: str) -> str:
    lower = description.lower()
    for keywords, wbs in WBS_KEYWORDS:
        if any(k in lower for k in keywords):
            return wbs
    return "WBS-15.01"


def normalize_staging_records(records: list[ParsedStagingRecord]) -> list[ParsedStagingRecord]:
    """Map WBS codes deterministically and flag ambiguous units or arithmetic errors."""
    for rec in records:
        if not rec.wbs_code:
            rec.wbs_code = infer_wbs_code(rec.description)

        unit_clean = rec.raw_unit.strip().lower()
        if not unit_clean or unit_clean == "brass":
            rec.confirmation_reason = "UNIT_AMBIGUOUS"
            if Decimal(rec.confidence_score) >= Decimal("0.85"):
                rec.confidence_score = "0.7500"
            continue

        if rec.record_kind == "BOQ_ROW":
            qty = Decimal(rec.quantity)
            rate = Decimal(rec.rate_inr)
            stated = Decimal(rec.stated_amount_inr)
            calc = (qty * rate).quantize(Decimal("0.01"))
            if stated > 0 and abs(calc - stated) > Decimal("1.00"):
                rec.confirmation_reason = "ARITH_MISMATCH"
    return records
