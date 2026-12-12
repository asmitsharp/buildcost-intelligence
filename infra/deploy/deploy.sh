#!/usr/bin/env bash
# Builds and starts one environment on this server. GitHub Actions runs it on the server's
# runner; you can also run it by hand as user "deploy" from the repository root:
#   infra/deploy/deploy.sh staging
#   infra/deploy/deploy.sh production
# Secrets come from Infisical into a file in /run (memory only) that is deleted afterwards.
set -euo pipefail
ENV_NAME="${1:?usage: deploy.sh <staging|production>}"
case "$ENV_NAME" in staging|production) ;; *) echo "unknown environment $ENV_NAME" >&2; exit 2 ;; esac

# Infisical's default environment slugs are "staging" and "prod".
INFISICAL_ENV="$ENV_NAME"; [[ "$ENV_NAME" == production ]] && INFISICAL_ENV=prod

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
COMPOSE=(docker compose -f "$ROOT/infra/docker-compose.prod.yml")
EDGE=(docker compose -f "$ROOT/infra/edge/docker-compose.yml")
SITES_DIR=/etc/buildcost/sites

set -a; . /etc/buildcost/infisical.env; set +a
INFISICAL_TOKEN=$(infisical login --method=universal-auth --silent --plain)
export INFISICAL_TOKEN

ENV_FILE="/run/buildcost/${ENV_NAME}.env"
trap 'rm -f "$ENV_FILE"' EXIT
umask 077
infisical export --projectId="$INFISICAL_PROJECT_ID" --env="$INFISICAL_ENV" --format=dotenv --silent > "$ENV_FILE"
unset INFISICAL_TOKEN INFISICAL_UNIVERSAL_AUTH_CLIENT_SECRET

# On AWS the stack writes the backup bucket and region to /etc/buildcost/aws.env.
# Any key that Infisical leaves unset or empty is taken from there.
if [[ -r /etc/buildcost/aws.env ]]; then
  while IFS='=' read -r key value; do
    [[ "$key" =~ ^[A-Z0-9_]+$ ]] || continue
    grep -Eq "^${key}=[\"']?[^\"'[:space:]]" "$ENV_FILE" && continue
    sed -i "/^${key}=/d" "$ENV_FILE"
    printf '%s=%s\n' "$key" "$value" >> "$ENV_FILE"
  done < /etc/buildcost/aws.env
fi

# The domain Caddy serves for this environment comes from PUBLIC_SITE_URL.
site_url=$(sed -n 's/^PUBLIC_SITE_URL=//p' "$ENV_FILE" | tail -n1 | tr -d "\"'")
DOMAIN=${site_url#https://}; DOMAIN=${DOMAIN%%/*}
if [[ "$site_url" != https://* || ! "$DOMAIN" =~ ^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$ ]]; then
  echo "PUBLIC_SITE_URL in Infisical must look like https://staging.example.in (got '$site_url')" >&2
  exit 1
fi

echo "==> Front door: https://$DOMAIN"
"$ROOT/infra/deploy/caddy-site.sh" "$ENV_NAME" "$DOMAIN" > "$SITES_DIR/${ENV_NAME}.caddy.tmp"
mv "$SITES_DIR/${ENV_NAME}.caddy.tmp" "$SITES_DIR/${ENV_NAME}.caddy"
"${EDGE[@]}" up -d
for attempt in $(seq 1 10); do
  "${EDGE[@]}" exec -T caddy caddy reload --config /etc/caddy/Caddyfile && break
  [[ $attempt == 10 ]] && { echo "Caddy did not accept the site config" >&2; exit 1; }
  sleep 2
done

export DEPLOY_ENV="$ENV_NAME" BUILDCOST_ENV_FILE="$ENV_FILE"
echo "==> Building and starting $ENV_NAME"
"${COMPOSE[@]}" --env-file "$ENV_FILE" up -d --build --remove-orphans

echo "==> Waiting for the API to report healthy"
for _ in $(seq 1 40); do
  cid=$("${COMPOSE[@]}" --env-file "$ENV_FILE" ps -q api)
  status=$(docker inspect -f '{{.State.Health.Status}}' "$cid" 2>/dev/null || echo starting)
  if [[ "$status" == healthy ]]; then
    echo "==> $ENV_NAME is up"
    docker image prune -f >/dev/null
    exit 0
  fi
  sleep 5
done
echo "API did not become healthy; recent logs:" >&2
"${COMPOSE[@]}" --env-file "$ENV_FILE" logs --tail 80 api migrate >&2
exit 1
