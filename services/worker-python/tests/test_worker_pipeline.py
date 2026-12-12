from __future__ import annotations

import io
import unittest
import zipfile
from decimal import Decimal

from worker.main import process_file_bytes
from worker.precheck import inspect_file_bytes
from worker.queue import CLAIM_NEXT_JOB_SQL


def _make_minimal_xlsx(rows: list[list[str]]) -> bytes:
    """Construct a valid OOXML .xlsx zip archive in pure stdlib for deterministic testing."""
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as zf:
        zf.writestr(
            "[Content_Types].xml",
            '<?xml version="1.0" encoding="UTF-8"?>'
            '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
            '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
            '<Default Extension="xml" ContentType="application/xml"/>'
            '<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>'
            '<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>'
            "</Types>",
        )
        zf.writestr(
            "_rels/.rels",
            '<?xml version="1.0" encoding="UTF-8"?>'
            '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
            '<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>'
            "</Relationships>",
        )
        zf.writestr(
            "xl/workbook.xml",
            '<?xml version="1.0" encoding="UTF-8"?>'
            '<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">'
            '<sheets><sheet name="ContractorBOQ" sheetId="1" r:id="rId1" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/></sheets>'
            "</workbook>",
        )
        zf.writestr(
            "xl/_rels/workbook.xml.rels",
            '<?xml version="1.0" encoding="UTF-8"?>'
            '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
            '<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>'
            "</Relationships>",
        )
        row_xml = []
        for r_idx, row in enumerate(rows, 1):
            cells = []
            for c_idx, val in enumerate(row):
                col = chr(ord("A") + c_idx)
                try:
                    float(val)
                    cells.append(f'<c r="{col}{r_idx}"><v>{val}</v></c>')
                except ValueError:
                    cells.append(f'<c r="{col}{r_idx}" t="inlineStr"><is><t>{val}</t></is></c>')
            row_xml.append(f'<row r="{r_idx}">{"".join(cells)}</row>')
        zf.writestr(
            "xl/worksheets/sheet1.xml",
            '<?xml version="1.0" encoding="UTF-8"?>'
            f'<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>{"".join(row_xml)}</sheetData></worksheet>',
        )
    return buf.getvalue()


class WorkerPipelineTest(unittest.TestCase):
    def test_xlsx_boq_parsing_and_brass_arithmetic_flags(self) -> None:
        xlsx_bytes = _make_minimal_xlsx([
            ["Item", "Description", "Qty", "Unit", "Rate", "Amount"],
            ["1", "RCC M25 Footing Concrete", "1.74", "m3", "9200.00", "16008.00"],
            ["2", "230mm Brick Masonry CM 1:6", "10.93", "m3", "6400.00", "70952.00"],
            ["3", "Coarse Sand Supply", "3", "Brass", "4500.00", "13500.00"],
        ])
        pre = inspect_file_bytes("contractor_boq.xlsx", xlsx_bytes)
        self.assertTrue(pre.is_readable)

        recs = process_file_bytes("contractor_boq.xlsx", xlsx_bytes, "rev-1")
        self.assertEqual(len(recs), 3)
        self.assertEqual(recs[0].wbs_code, "WBS-04.01")
        self.assertEqual(recs[0].confirmation_reason, "")
        self.assertEqual(recs[1].wbs_code, "WBS-07.01")
        self.assertEqual(recs[1].confirmation_reason, "ARITH_MISMATCH")
        self.assertEqual(recs[2].confirmation_reason, "UNIT_AMBIGUOUS")

    def test_dxf_closed_polygon_area_and_missing_scale_flag(self) -> None:
        # 4.0m x 3.0m room polygon with $INSUNITS = 6 (meters)
        dxf_with_units = "\n".join([
            "0", "SECTION", "2", "HEADER", "9", "$INSUNITS", "70", "6", "0", "ENDSEC",
            "0", "SECTION", "2", "ENTITIES",
            "0", "LWPOLYLINE", "8", "FLOOR_ROOM", "70", "1",
            "10", "0", "20", "0",
            "10", "4", "20", "0",
            "10", "4", "20", "3",
            "10", "0", "20", "3",
            "0", "ENDSEC", "0", "EOF",
        ]).encode("utf-8")

        recs = process_file_bytes("plan.dxf", dxf_with_units, "rev-2")
        self.assertEqual(len(recs), 1)
        self.assertEqual(Decimal(recs[0].quantity), Decimal("12.0000"))
        self.assertEqual(recs[0].confirmation_reason, "")

        # Same polygon WITHOUT $INSUNITS header -> must flag SCALE_MISSING
        dxf_no_units = dxf_with_units.replace(b"9\n$INSUNITS\n70\n6\n", b"")
        recs_no_scale = process_file_bytes("unscaled.dxf", dxf_no_units, "rev-3")
        self.assertEqual(recs_no_scale[0].confirmation_reason, "SCALE_MISSING")
        self.assertLess(Decimal(recs_no_scale[0].confidence_score), Decimal("0.85"))

    def test_pdf_vector_and_scanned_routing(self) -> None:
        vector_pdf = (
            b"%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n"
            b"BT (1 RCC M25 Design Mix 1.74 m3 9200.00 16008.00) Tj ET\n%%EOF"
        )
        recs = process_file_bytes("quote.pdf", vector_pdf, "rev-4")
        self.assertEqual(len(recs), 1)
        self.assertEqual(recs[0].wbs_code, "WBS-04.01")
        self.assertGreaterEqual(Decimal(recs[0].confidence_score), Decimal("0.85"))

        scanned_pdf = b"%PDF-1.4\n1 0 obj\n<< /Type /Page /Subtype /Image >>\nendobj\n%%EOF"
        scan_recs = process_file_bytes("scan.pdf", scanned_pdf, "rev-5")
        self.assertEqual(scan_recs[0].confirmation_reason, "LOW_CONFIDENCE")

    def test_precheck_blocks_corrupt_and_empty_and_skip_locked_sql(self) -> None:
        self.assertFalse(inspect_file_bytes("empty.pdf", b"").is_readable)
        self.assertFalse(inspect_file_bytes("fake.pdf", b"NOT_A_PDF").is_readable)
        self.assertIn("FOR UPDATE SKIP LOCKED", CLAIM_NEXT_JOB_SQL)


if __name__ == "__main__":
    unittest.main()
