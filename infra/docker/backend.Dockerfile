# One image for the API and the document worker.
# The API renders PDF reports through the worker's WeasyPrint code, so both need Python,
# its libraries and the worker source. Build with the repository root as the context:
#   docker build -f infra/docker/backend.Dockerfile .
FROM golang:1.26-bookworm AS api-build
WORKDIR /src
COPY services/api/go.mod services/api/go.sum ./
RUN go mod download
COPY services/api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM python:3.11-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates tzdata \
      libcairo2 libpango-1.0-0 libpangocairo-1.0-0 libgdk-pixbuf-2.0-0 \
      libffi8 shared-mime-info fonts-dejavu-core tesseract-ocr \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY services/worker-python/pyproject.toml /app/worker/pyproject.toml
# Install the worker's dependencies straight from pyproject.toml so a failed install stops the build.
RUN python -c "import tomllib; print('\n'.join(tomllib.load(open('/app/worker/pyproject.toml','rb'))['project']['dependencies']))" > /tmp/requirements.txt \
    && pip install --no-cache-dir -r /tmp/requirements.txt \
    && rm /tmp/requirements.txt
COPY services/worker-python/src /app/worker/src
COPY --from=api-build /out/api /usr/local/bin/api

RUN useradd --system --uid 10001 --home /app app && mkdir -p /data/blobs && chown -R app /data
USER app

ENV TZ=Asia/Kolkata \
    PYTHONUNBUFFERED=1 \
    PYTHONPATH=/app/worker/src \
    PYTHON_BIN=/usr/local/bin/python3 \
    WORKER_SRC=/app/worker/src \
    BLOB_DIR=/data/blobs \
    PORT=8080
EXPOSE 8080
# Default is the API; the worker runs the same image with: python -m worker.main
CMD ["/usr/local/bin/api"]
