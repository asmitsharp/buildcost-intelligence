#!/bin/sh
# Nightly backup of one environment: a Postgres dump plus the uploaded files.
# Dumps are kept on the server in /backups for BACKUP_KEEP_DAYS days. When BACKUP_S3_BUCKET
# is set, the dump and the files are also copied off the server to that bucket under
# backups/<env>/ and files/<env>/. On AWS the server's own role grants access to the bucket,
# so no keys are needed; for another S3-compatible store set the endpoint and keys.
#   backup.sh loop   run forever, one backup a day after 02:30 (container default)
#   backup.sh now    take one backup immediately
# Restore: see infra/deploy/README.md.
set -eu

: "${DEPLOY_ENV:?}"
KEEP_DAYS="${BACKUP_KEEP_DAYS:-14}"
LOCAL_DIR="/backups"
OFFSITE=""
if [ -n "${BACKUP_S3_BUCKET:-}" ]; then
  OFFSITE="offsite:${BACKUP_S3_BUCKET}"
fi

take_backup() {
  stamp=$(date +%Y-%m-%dT%H%M)
  file="${LOCAL_DIR}/buildcost-${DEPLOY_ENV}-${stamp}.dump"
  echo "[backup] dumping database to ${file}"
  pg_dump --format=custom --no-owner --file="$file"
  find "$LOCAL_DIR" -name 'buildcost-*.dump' -mtime +"$KEEP_DAYS" -delete
  if [ -z "$OFFSITE" ]; then
    echo "[backup] no off-site bucket set; kept on this server only"
    return 0
  fi
  rclone copyto "$file" "${OFFSITE}/backups/${DEPLOY_ENV}/${stamp}.dump"
  rclone delete --min-age "${KEEP_DAYS}d" "${OFFSITE}/backups/${DEPLOY_ENV}"
  if [ -d /data/blobs ]; then
    rclone sync /data/blobs "${OFFSITE}/files/${DEPLOY_ENV}"
  fi
  echo "[backup] copied database and files off the server"
}

case "${1:-loop}" in
  now)
    take_backup
    ;;
  loop)
    last=""
    while true; do
      today=$(date +%F)
      now_hm=$(date +%H%M)
      if [ "$today" != "$last" ] && [ "$now_hm" -ge 0230 ]; then
        if take_backup; then last="$today"; else echo "[backup] failed, will retry in 10 minutes"; fi
      fi
      sleep 600
    done
    ;;
  *)
    echo "usage: backup.sh [loop|now]" >&2
    exit 2
    ;;
esac
