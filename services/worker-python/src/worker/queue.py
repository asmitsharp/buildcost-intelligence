from __future__ import annotations

import json
import os
import urllib.request
from typing import Any

# Exact SQL parity with services/api/internal/jobs/queue.go
CLAIM_NEXT_JOB_SQL = """
WITH next_job AS (
    SELECT id
    FROM background_jobs
    WHERE status = 'QUEUED'
      AND run_after <= now()
    ORDER BY run_after ASC, created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE background_jobs j
SET status = 'RUNNING',
    attempts = j.attempts + 1,
    locked_by = %s,
    locked_until = now() + (%s || ' seconds')::interval,
    updated_at = now()
FROM next_job
WHERE j.id = next_job.id
RETURNING j.id::text, j.job_type, COALESCE(j.project_id::text,''), COALESCE(j.document_revision_id::text,''), j.payload;
"""


class HTTPWorkerBridge:
    """Connects Python 3.11+ worker to Go API worker bridge endpoints for local dev without Docker."""

    def __init__(self, api_base_url: str, worker_id: str = "worker-python-311") -> None:
        self.api_base_url = api_base_url.rstrip("/")
        self.worker_id = worker_id
        # Shared key checked by the API's worker routes (X-Worker-Key); required in production.
        self.worker_key = os.environ.get("WORKER_API_KEY", "")

    def _headers(self) -> dict[str, str]:
        headers = {"Content-Type": "application/json"}
        if self.worker_key:
            headers["X-Worker-Key"] = self.worker_key
        return headers

    def claim_job(self) -> dict[str, Any] | None:
        req = urllib.request.Request(
            f"{self.api_base_url}/api/v1/internal/worker/jobs/claim",
            data=json.dumps({"worker_id": self.worker_id, "lease_seconds": 300}).encode("utf-8"),
            headers=self._headers(),
            method="POST",
        )
        with urllib.request.urlopen(req, timeout=15) as resp:
            if resp.status == 204:
                return None
            return json.loads(resp.read().decode("utf-8"))

    def complete_job(self, job_id: str, staging_dicts: list[dict[str, Any]]) -> dict[str, Any]:
        req = urllib.request.Request(
            f"{self.api_base_url}/api/v1/internal/worker/jobs/{job_id}/complete",
            data=json.dumps({"records": staging_dicts}).encode("utf-8"),
            headers=self._headers(),
            method="POST",
        )
        with urllib.request.urlopen(req, timeout=30) as resp:
            return json.loads(resp.read().decode("utf-8"))

    def fail_job(self, job_id: str, error_message: str) -> dict[str, Any]:
        req = urllib.request.Request(
            f"{self.api_base_url}/api/v1/internal/worker/jobs/{job_id}/fail",
            data=json.dumps({"error_message": error_message}).encode("utf-8"),
            headers=self._headers(),
            method="POST",
        )
        with urllib.request.urlopen(req, timeout=15) as resp:
            return json.loads(resp.read().decode("utf-8"))
