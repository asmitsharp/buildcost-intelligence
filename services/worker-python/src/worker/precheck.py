from __future__ import annotations

import os
import zipfile
from .models import PrecheckReport

MAX_UPLOAD_BYTES = 100 * 1024 * 1024


def inspect_file_bytes(filename: str, data: bytes) -> PrecheckReport:
    """Verify magic bytes, ZIP/PDF readability, and PDF vector vs scanned hint."""
    size = len(data)
    if size == 0:
        return PrecheckReport(filename, False, "application/octet-stream", 0, defect_reason="file is empty (0 bytes)")
    if size > MAX_UPLOAD_BYTES:
        return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="file exceeds 100 MB limit")

    ext = os.path.splitext(filename.lower())[1]
    if ext == ".pdf":
        if b"%PDF-" not in data[:1024]:
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid PDF header")
        is_vector_text = (b"/Font" in data or b"BT" in data or b"Tj" in data or b"TJ" in data)
        has_scale = (b"1:100" in data or b"1:50" in data or b"SCALE" in data.upper())
        page_count = max(1, data.count(b"/Type /Page") - data.count(b"/Type /Pages"))
        return PrecheckReport(
            filename=filename,
            is_readable=True,
            detected_mime="application/pdf",
            file_size_bytes=size,
            has_vector_scale=has_scale,
            is_scanned_pdf=not is_vector_text,
            page_count=page_count,
        )

    if ext == ".xlsx":
        if not data[:4] == b"PK\x03\x04":
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid XLSX zip header")
        try:
            import io
            with zipfile.ZipFile(io.BytesIO(data)) as zf:
                names = zf.namelist()
                if "EncryptedPackage" in names:
                    return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="encrypted XLSX not permitted")
                if not any(n.startswith("xl/worksheets/sheet") for n in names):
                    return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="no worksheet tabs found")
        except zipfile.BadZipFile:
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="corrupt XLSX archive")
        return PrecheckReport(filename, True, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", size)

    if ext == ".csv":
        try:
            if b"\x00" in data:
                raise ValueError("binary NUL byte in CSV")
            text = data.decode("utf-8")
            if not text.strip():
                raise ValueError("empty CSV")
        except (UnicodeDecodeError, ValueError) as exc:
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason=str(exc))
        return PrecheckReport(filename, True, "text/csv", size)

    if ext == ".dxf":
        try:
            text = data.decode("utf-8", errors="strict")
        except UnicodeDecodeError:
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid DXF encoding")
        if "SECTION" not in text[:4096] and "ENTITIES" not in text:
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="missing DXF ENTITIES section")
        has_units = "$INSUNITS" in text
        return PrecheckReport(filename, True, "application/dxf", size, has_vector_scale=has_units)

    if ext == ".png":
        if not data.startswith(b"\x89PNG\r\n\x1a\n"):
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid PNG magic header")
        return PrecheckReport(filename, True, "image/png", size)

    if ext in (".jpg", ".jpeg"):
        if not data.startswith(b"\xff\xd8\xff"):
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid JPEG magic header")
        return PrecheckReport(filename, True, "image/jpeg", size)

    if ext == ".docx":
        if data[:4] != b"PK\x03\x04":
            return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason="invalid DOCX archive")
        return PrecheckReport(filename, True, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", size)

    return PrecheckReport(filename, False, "application/octet-stream", size, defect_reason=f"unsupported extension {ext}")
