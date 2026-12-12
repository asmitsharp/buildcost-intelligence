from __future__ import annotations

from dataclasses import asdict, dataclass, field
from typing import Any


@dataclass
class ParsedStagingRecord:
    id: str
    document_revision_id: str
    record_kind: str  # BOQ_ROW | DIMENSION | OPENING | ELEMENT | SPEC_NOTE
    page_number: int = 1
    source_sheet: str = ""
    item_code: str = ""
    wbs_code: str = ""
    description: str = ""
    raw_unit: str = ""
    quantity: str = "0"
    rate_inr: str = "0.00"
    stated_amount_inr: str = "0.00"
    confidence_score: str = "0.0000"
    confirmation_reason: str = ""
    extra: dict[str, Any] = field(default_factory=dict)

    def to_go_staging_dict(self) -> dict[str, Any]:
        return {
            "id": self.id,
            "document_revision_id": self.document_revision_id,
            "record_kind": self.record_kind,
            "page_number": self.page_number,
            "source_sheet": self.source_sheet,
            "item_code": self.item_code,
            "wbs_code": self.wbs_code,
            "description": self.description,
            "raw_unit": self.raw_unit,
            "quantity": self.quantity,
            "rate_inr": self.rate_inr,
            "stated_amount_inr": self.stated_amount_inr,
            "confidence_score": self.confidence_score,
            "confirmation_reason": self.confirmation_reason,
        }


@dataclass
class PrecheckReport:
    filename: str
    is_readable: bool
    detected_mime: str
    file_size_bytes: int
    has_vector_scale: bool = False
    is_scanned_pdf: bool = False
    page_count: int = 1
    defect_reason: str = ""

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)
