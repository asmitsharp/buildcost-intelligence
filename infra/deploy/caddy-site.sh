#!/usr/bin/env bash
# Prints the edge Caddy site block for one environment. deploy.sh writes it to
# /etc/buildcost/sites/<env>.caddy; CI checks it with `caddy validate`.
#   caddy-site.sh staging staging.example.in
set -euo pipefail
ENV_NAME="${1:?usage: caddy-site.sh <staging|production> <domain>}"
DOMAIN="${2:?usage: caddy-site.sh <staging|production> <domain>}"
case "$ENV_NAME" in staging|production) ;; *) echo "unknown environment $ENV_NAME" >&2; exit 2 ;; esac
[[ "$DOMAIN" =~ ^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$ ]] || { echo "bad domain $DOMAIN" >&2; exit 2; }
cat <<CADDY
# Written by infra/deploy/deploy.sh for $ENV_NAME. Do not edit by hand.
$DOMAIN {
	encode zstd gzip
	header {
		Strict-Transport-Security "max-age=31536000"
		X-Content-Type-Options nosniff
		Referrer-Policy strict-origin-when-cross-origin
		X-Frame-Options DENY
		Permissions-Policy "camera=(), microphone=(), geolocation=()"
		-Server
	}
	# Drawings and BOQs are uploaded through the API (up to 100 MB each).
	request_body {
		max_size 110MB
	}
	handle /api/* {
		reverse_proxy ${ENV_NAME}-api:8080
	}
	handle /healthz {
		reverse_proxy ${ENV_NAME}-api:8080
	}
	handle {
		reverse_proxy ${ENV_NAME}-web:3000
	}
}
CADDY
