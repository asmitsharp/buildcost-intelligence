#!/bin/sh
# Nightly Postgres backup to the environment's R2 bucket under backups/<env>/.
#   backup.sh loop   run forever, one backup a day after 02:30 (container default)
#   backup.sh now    take one backup immediately
# Restore: see infra/deploy/README.md.
set -eu

: "${DEPLOY_ENV:?}" "${BACKUP_BUCKET:?}"
KEEP_DAYS="${BACKUP_KEEP_DAYS:-14}"
DEST="r2:${BACKUP_BUCKET}/backups/${DEPLOY_ENV}"

take_backup() {
  stamp=$(date +%Y-%m-%dT%H%M)
  file="/tmp/buildcost-${DEPLOY_ENV}-${stamp}.dump"
  echo "[backup] dumping database to ${file}"
  pg_dump --format=custom --no-owner --file="$file"
  rclone copyto "$file" "${DEST}/${stamp}.dump"
  rm -f "$file"
  echo "[backup] uploaded ${DEST}/${stamp}.dump; removing copies older than ${KEEP_DAYS} days"
  rclone delete --min-age "${KEEP_DAYS}d" "$DEST"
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
