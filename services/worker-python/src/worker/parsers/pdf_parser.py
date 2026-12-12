from __future__ import annotations

import io
import re
import uuid
from ..models import ParsedStagingRecord

BOQ_LINE_RE = re.compile(
    r"^\s*(?P<code>[A-Za-z0-9.\-]+)?\s*(?P<desc>[A-Za-z][A-Za-z0-9\s,:/()\-]{4,}?)\s+"
    r"(?P<qty>\d+(?:\.\d+)?)\s+(?P<unit>m3|m2|cum|sqm|sqft|sq\.ft|cft|cu\.ft|kg|nos|ls|brass|rm)\s+"
    r"(?P<rate>[\d,]+(?:\.\d+)?)\s+(?P<amt>[\d,]+(?:\.\d+)?)\s*$",
    re.IGNORECASE,
)


def _extract_pdf_text_pages(data: bytes) -> tuple[list[str], bool]:
    try:
        import fitz  # type: ignore

        doc = fitz.open(stream=data, filetype="pdf")
        pages = [page.get_text("text") or "" for page in doc]
        is_scanned = all(not p.strip() for p in pages)
        return pages, is_scanned
    except ImportError:
        # Deterministic stdlib PDF literal text extractor for unit testing & light vector PDFs
        raw = data.decode("latin-1", errors="ignore")
        chunks = re.findall(r"\(([^()]{2,200})\)\s*Tj", raw)
        if not chunks:
            return [""], True
        return ["\n".join(chunks)], False


def parse_pdf_bytes(filename: str, data: bytes, rev_id: str) -> list[ParsedStagingRecord]:
    """Parse vector or scanned PDF text lines into staging records with honest confidence scores."""
    pages, is_scanned = _extract_pdf_text_pages(data)
    records: list[ParsedStagingRecord] = []

    if is_scanned:
        records.append(
            ParsedStagingRecord(
                id=str(uuid.uuid4()),
                document_revision_id=rev_id,
                record_kind="SPEC_NOTE",
                page_number=1,
                source_sheet=filename,
                item_code="PDF-SCAN-1",
                description=f"Scanned PDF ({filename}): OCR review / manual confirmation required",
                raw_unit="LS",
                quantity="1",
                rate_inr="0.00",
                stated_amount_inr="0.00",
                confidence_score="0.6000",
                confirmation_reason="LOW_CONFIDENCE",
            )
        )
        return records

    seq = 0
    for pno, text in enumerate(pages, 1):
        for line in text.splitlines():
            m = BOQ_LINE_RE.match(line.strip())
            if not m:
                continue
            seq += 1
            qty = m.group("qty").replace(",", "")
            rate = m.group("rate").replace(",", "")
            amt = m.group("amt").replace(",", "")
            records.append(
                ParsedStagingRecord(
                    id=str(uuid.uuid4()),
                    document_revision_id=rev_id,
                    record_kind="BOQ_ROW",
                    page_number=pno,
                    source_sheet=filename,
                    item_code=m.group("code") or f"PDF-{seq}",
                    description=m.group("desc").strip(),
                    raw_unit=m.group("unit").strip(),
                    quantity=qty,
                    rate_inr=rate,
                    stated_amount_inr=amt,
                    confidence_score="0.9000",
                )
            )
    return records
