from __future__ import annotations

import argparse
import os
import time
import urllib.request
from typing import Any

from .models import ParsedStagingRecord
from .normalizer import normalize_staging_records
from .parsers import parse_dxf_bytes, parse_pdf_bytes, parse_spreadsheet_bytes
from .precheck import inspect_file_bytes
from .queue import HTTPWorkerBridge


def process_file_bytes(filename: str, data: bytes, rev_id: str) -> list[ParsedStagingRecord]:
    """Run pre-check + format-specific parser + deterministic WBS/unit/arithmetic normalizer."""
    pre = inspect_file_bytes(filename, data)
    if not pre.is_readable:
        raise ValueError(f"unreadable file {filename}: {pre.defect_reason}")

    ext = os.path.splitext(filename.lower())[1]
    if ext in (".xlsx", ".csv"):
        raw = parse_spreadsheet_bytes(filename, data, rev_id)
    elif ext == ".dxf":
        raw = parse_dxf_bytes(filename, data, rev_id)
    elif ext == ".pdf":
        raw = parse_pdf_bytes(filename, data, rev_id)
    else:
        raw = []
    return normalize_staging_records(raw)


def _read_job_file(job: dict[str, Any], s3_key: str, blob_root: str) -> bytes:
    """Read the job's file from the shared disk if present, else from its signed download link."""
    file_path = os.path.join(blob_root, s3_key) if blob_root else s3_key
    if os.path.isfile(file_path):
        with open(file_path, "rb") as fh:
            return fh.read()
    url = job.get("download_url") or ""
    if not url.startswith(("https://", "http://")):
        raise FileNotFoundError(f"file {s3_key} not on disk and no download link given")
    with urllib.request.urlopen(url, timeout=120) as resp:  # noqa: S310 - URL signed by our API
        return resp.read()


def run_http_poll_loop(api_url: str, blob_root: str = "") -> None:
    bridge = HTTPWorkerBridge(api_base_url=api_url)
    print(f"[worker-python] polling Go bridge at {api_url}")
    while True:
        job: dict[str, Any] | None = bridge.claim_job()
        if not job:
            time.sleep(2.0)
            continue
        job_id = job["id"]
        payload = job.get("payload", {})
        try:
            filename = payload["filename"]
            rev_id = payload["document_revision_id"]
            s3_key = payload["s3_object_key"]
            data = _read_job_file(job, s3_key, blob_root)
            records = process_file_bytes(filename, data, rev_id)
            bridge.complete_job(job_id, [r.to_go_staging_dict() for r in records])
        except Exception as exc:
            bridge.fail_job(job_id, str(exc))


def main() -> None:
    parser = argparse.ArgumentParser(description="BuildCost Python 3.11+ Document Worker")
    parser.add_argument("--api-url", default=os.getenv("API_URL", "http://localhost:8080"))
    parser.add_argument("--blob-root", default=os.getenv("BLOB_DIR", ""))
    args = parser.parse_args()
    run_http_poll_loop(args.api_url, args.blob_root)


if __name__ == "__main__":
    main()
