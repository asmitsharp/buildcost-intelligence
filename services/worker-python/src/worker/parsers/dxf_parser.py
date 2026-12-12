from __future__ import annotations

import math
import uuid
from decimal import Decimal
from ..models import ParsedStagingRecord

# Standard DXF $INSUNITS mapping (1=Inches, 2=Feet, 4=mm, 5=cm, 6=m)
INSUNITS_TO_METERS = {
    1: Decimal("0.0254"),
    2: Decimal("0.3048"),
    4: Decimal("0.001"),
    5: Decimal("0.01"),
    6: Decimal("1.0"),
}


def _shoelace_area_and_perim(pts: list[tuple[Decimal, Decimal]], scale_to_m: Decimal, closed: bool) -> tuple[Decimal, Decimal]:
    if len(pts) < 2:
        return Decimal("0"), Decimal("0")
    perim = Decimal("0")
    for i in range(len(pts) - 1):
        dx = (pts[i + 1][0] - pts[i][0]) * scale_to_m
        dy = (pts[i + 1][1] - pts[i][1]) * scale_to_m
        perim += Decimal(str(math.hypot(float(dx), float(dy))))
    if closed and len(pts) >= 3:
        dx = (pts[0][0] - pts[-1][0]) * scale_to_m
        dy = (pts[0][1] - pts[-1][1]) * scale_to_m
        perim += Decimal(str(math.hypot(float(dx), float(dy))))

    area2 = Decimal("0")
    if closed and len(pts) >= 3:
        for i in range(len(pts)):
            x1, y1 = pts[i][0] * scale_to_m, pts[i][1] * scale_to_m
            x2, y2 = pts[(i + 1) % len(pts)][0] * scale_to_m, pts[(i + 1) % len(pts)][1] * scale_to_m
            area2 += (x1 * y2) - (x2 * y1)
    return abs(area2) / Decimal("2"), perim


def _parse_dxf_ascii(text: str) -> tuple[int | None, list[dict]]:
    lines = [ln.rstrip("\r\n") for ln in text.splitlines()]
    pairs: list[tuple[str, str]] = []
    for i in range(0, len(lines) - 1, 2):
        pairs.append((lines[i].strip(), lines[i + 1].strip()))

    insunits: int | None = None
    entities: list[dict] = []
    i = 0
    while i < len(pairs):
        code, val = pairs[i]
        if code == "9" and val == "$INSUNITS" and i + 1 < len(pairs):
            if pairs[i + 1][0] == "70":
                try:
                    insunits = int(pairs[i + 1][1])
                except ValueError:
                    pass
        elif code == "0" and val == "LWPOLYLINE":
            layer = "0"
            closed = False
            pts: list[tuple[Decimal, Decimal]] = []
            cur_x: Decimal | None = None
            j = i + 1
            while j < len(pairs) and pairs[j][0] != "0":
                c2, v2 = pairs[j]
                if c2 == "8":
                    layer = v2
                elif c2 == "70":
                    try:
                        closed = (int(v2) & 1) == 1
                    except ValueError:
                        pass
                elif c2 == "10":
                    cur_x = Decimal(v2)
                elif c2 == "20" and cur_x is not None:
                    pts.append((cur_x, Decimal(v2)))
                    cur_x = None
                j += 1
            entities.append({"type": "LWPOLYLINE", "layer": layer, "closed": closed, "points": pts})
            i = j
            continue
        elif code == "0" and val == "LINE":
            layer = "0"
            x1 = y1 = x2 = y2 = Decimal("0")
            j = i + 1
            while j < len(pairs) and pairs[j][0] != "0":
                c2, v2 = pairs[j]
                if c2 == "8":
                    layer = v2
                elif c2 == "10":
                    x1 = Decimal(v2)
                elif c2 == "20":
                    y1 = Decimal(v2)
                elif c2 == "11":
                    x2 = Decimal(v2)
                elif c2 == "21":
                    y2 = Decimal(v2)
                j += 1
            entities.append({"type": "LINE", "layer": layer, "closed": False, "points": [(x1, y1), (x2, y2)]})
            i = j
            continue
        i += 1
    return insunits, entities


def parse_dxf_bytes(filename: str, data: bytes, rev_id: str) -> list[ParsedStagingRecord]:
    """Parse DXF entities and header units into ELEMENT / DIMENSION staging records."""
    text = data.decode("utf-8", errors="replace")
    insunits, entities = _parse_dxf_ascii(text)
    scale_known = insunits in INSUNITS_TO_METERS
    scale_to_m = INSUNITS_TO_METERS.get(insunits or 6, Decimal("1.0"))
    conf = "0.9400" if scale_known else "0.7000"
    reason = "" if scale_known else "SCALE_MISSING"

    records: list[ParsedStagingRecord] = []
    for idx, ent in enumerate(entities, 1):
        area, perim = _shoelace_area_and_perim(ent["points"], scale_to_m, ent["closed"])
        if ent["type"] == "LWPOLYLINE" and ent["closed"]:
            records.append(
                ParsedStagingRecord(
                    id=str(uuid.uuid4()),
                    document_revision_id=rev_id,
                    record_kind="ELEMENT",
                    page_number=1,
                    source_sheet=ent["layer"],
                    item_code=f"DXF-POLY-{idx}",
                    wbs_code="WBS-10.02" if "ROOM" in ent["layer"].upper() or "FLOOR" in ent["layer"].upper() else "WBS-07.01",
                    description=f"CAD Closed Polygon on layer {ent['layer']} (perim {perim.quantize(Decimal('0.01'))} m)",
                    raw_unit="m2",
                    quantity=str(area.quantize(Decimal("0.0001"))),
                    rate_inr="0.00",
                    stated_amount_inr="0.00",
                    confidence_score=conf,
                    confirmation_reason=reason,
                )
            )
        else:
            records.append(
                ParsedStagingRecord(
                    id=str(uuid.uuid4()),
                    document_revision_id=rev_id,
                    record_kind="DIMENSION",
                    page_number=1,
                    source_sheet=ent["layer"],
                    item_code=f"DXF-LINE-{idx}",
                    description=f"CAD Linear Entity on layer {ent['layer']}",
                    raw_unit="m",
                    quantity=str(perim.quantize(Decimal("0.0001"))),
                    rate_inr="0.00",
                    stated_amount_inr="0.00",
                    confidence_score=conf,
                    confirmation_reason=reason,
                )
            )
    return records
