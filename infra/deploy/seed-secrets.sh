#!/usr/bin/env bash
# Fills the generated secrets for one Infisical environment with fresh random values.
# Run it yourself after `infisical login`, from any machine with the Infisical CLI:
#   infra/deploy/seed-secrets.sh <project-id> staging
#   infra/deploy/seed-secrets.sh <project-id> prod
# It never prints the values and skips any key that already has one.
set -euo pipefail
project_id="${1:?usage: seed-secrets.sh <infisical-project-id> <staging|prod>}"
env_slug="${2:?usage: seed-secrets.sh <infisical-project-id> <staging|prod>}"

existing=$(infisical export --projectId="$project_id" --env="$env_slug" --format=dotenv --silent 2>/dev/null | cut -d= -f1 || true)
for key in POSTGRES_PASSWORD AUTH_SESSION_SECRET ADMIN_API_KEY WORKER_API_KEY STORAGE_SIGNING_SECRET; do
  if grep -qx "$key" <<<"$existing"; then
    echo "$key already set in $env_slug, leaving it"
    continue
  fi
  value=$(openssl rand -hex 32)
  infisical secrets set "$key=$value" --projectId="$project_id" --env="$env_slug" --silent >/dev/null
  echo "$key set in $env_slug"
done
