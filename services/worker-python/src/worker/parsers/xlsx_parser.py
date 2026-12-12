from __future__ import annotations

import csv
import io
import uuid
import xml.etree.ElementTree as ET
import zipfile
from decimal import Decimal, InvalidOperation
from typing import Any

from ..models import ParsedStagingRecord


def _to_dec_str(val: Any, default: str = "0") -> str:
    if val is None:
        return default
    s = str(val).replace(",", "").replace("₹", "").replace("Rs.", "").replace("Rs", "").strip()
    if not s:
        return default
    try:
        return str(Decimal(s))
    except InvalidOperation:
        return default


def _rows_to_boq_records(rows: list[list[str]], sheet_name: str, rev_id: str, base_conf: str) -> list[ParsedStagingRecord]:
    if not rows:
        return []
    header_idx = -1
    col_map: dict[str, int] = {}
    for idx, row in enumerate(rows[:15]):
        joined = [c.strip().lower() for c in row]
        for ci, cell in enumerate(joined):
            if any(k in cell for k in ("description", "particular", "item name", "work item")):
                col_map.setdefault("desc", ci)
            elif cell in ("item", "item no", "sr", "sl no", "s.no", "code"):
                col_map.setdefault("code", ci)
            elif any(k in cell for k in ("qty", "quantity")):
                col_map.setdefault("qty", ci)
            elif "unit" in cell or cell == "uom":
                col_map.setdefault("unit", ci)
            elif "rate" in cell:
                col_map.setdefault("rate", ci)
            elif any(k in cell for k in ("amount", "total")):
                col_map.setdefault("amount", ci)
        if "desc" in col_map and ("qty" in col_map or "rate" in col_map or "amount" in col_map):
            header_idx = idx
            break
        col_map = {}

    if header_idx < 0:
        return []

    records: list[ParsedStagingRecord] = []
    seq = 0
    for row in rows[header_idx + 1 :]:
        if len(row) <= col_map["desc"]:
            continue
        desc = row[col_map["desc"]].strip()
        if not desc or desc.lower().startswith(("total", "sub total", "subtotal", "grand total")):
            continue
        seq += 1
        code = row[col_map["code"]].strip() if "code" in col_map and col_map["code"] < len(row) else f"ROW-{seq}"
        unit = row[col_map["unit"]].strip() if "unit" in col_map and col_map["unit"] < len(row) else ""
        qty = _to_dec_str(row[col_map["qty"]] if "qty" in col_map and col_map["qty"] < len(row) else "0")
        rate = _to_dec_str(row[col_map["rate"]] if "rate" in col_map and col_map["rate"] < len(row) else "0.00", "0.00")
        amt = _to_dec_str(row[col_map["amount"]] if "amount" in col_map and col_map["amount"] < len(row) else "0.00", "0.00")
        if Decimal(qty) == 0 and Decimal(rate) == 0 and Decimal(amt) == 0:
            continue

        records.append(
            ParsedStagingRecord(
                id=str(uuid.uuid4()),
                document_revision_id=rev_id,
                record_kind="BOQ_ROW",
                page_number=1,
                source_sheet=sheet_name,
                item_code=code or f"ROW-{seq}",
                description=desc,
                raw_unit=unit,
                quantity=qty,
                rate_inr=rate,
                stated_amount_inr=amt,
                confidence_score=base_conf,
            )
        )
    return records


def _parse_ooxml_stdlib(data: bytes) -> dict[str, list[list[str]]]:
    """Zero-dependency OOXML .xlsx sheet parser using zipfile + ElementTree."""
    ns = {"a": "http://schemas.openxmlformats.org/spreadsheetml/2006/main"}
    sheets: dict[str, list[list[str]]] = {}
    with zipfile.ZipFile(io.BytesIO(data)) as zf:
        shared: list[str] = []
        if "xl/sharedStrings.xml" in zf.namelist():
            root = ET.fromstring(zf.read("xl/sharedStrings.xml"))
            for si in root.findall("a:si", ns):
                parts = [t.text or "" for t in si.findall(".//a:t", ns)]
                shared.append("".join(parts))

        sheet_files = sorted(n for n in zf.namelist() if n.startswith("xl/worksheets/sheet") and n.endswith(".xml"))
        for sf in sheet_files:
            root = ET.fromstring(zf.read(sf))
            rows: list[list[str]] = []
            for r_el in root.findall(".//a:sheetData/a:row", ns):
                row_vals: list[str] = []
                for c_el in r_el.findall("a:c", ns):
                    c_type = c_el.attrib.get("t", "")
                    v_el = c_el.find("a:v", ns)
                    is_el = c_el.find("a:is/a:t", ns)
                    val = ""
                    if c_type == "s" and v_el is not None and v_el.text is not None:
                        idx = int(v_el.text)
                        val = shared[idx] if 0 <= idx < len(shared) else ""
                    elif c_type == "inlineStr" and is_el is not None:
                        val = is_el.text or ""
                    elif v_el is not None and v_el.text is not None:
                        val = v_el.text
                    row_vals.append(val)
                if any(v.strip() for v in row_vals):
                    rows.append(row_vals)
            sheets[sf.split("/")[-1].replace(".xml", "")] = rows
    return sheets


def parse_spreadsheet_bytes(filename: str, data: bytes, rev_id: str) -> list[ParsedStagingRecord]:
    """Parse CSV or XLSX contractor BOQs into staging records."""
    lower = filename.lower()
    if lower.endswith(".csv"):
        text = data.decode("utf-8", errors="replace")
        rows = list(csv.reader(io.StringIO(text)))
        return _rows_to_boq_records(rows, "csv", rev_id, "0.9600")

    try:
        import openpyxl  # type: ignore

        wb = openpyxl.load_workbook(io.BytesIO(data), data_only=True, read_only=True)
        out: list[ParsedStagingRecord] = []
        for sname in wb.sheetnames:
            ws = wb[sname]
            rows = [[str(c) if c is not None else "" for c in row] for row in ws.iter_rows(values_only=True)]
            out.extend(_rows_to_boq_records(rows, sname, rev_id, "0.9700"))
        return out
    except ImportError:
        sheets = _parse_ooxml_stdlib(data)
        out = []
        for sname, rows in sheets.items():
            out.extend(_rows_to_boq_records(rows, sname, rev_id, "0.9700"))
        return out
