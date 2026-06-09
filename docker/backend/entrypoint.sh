#!/bin/sh
set -eu

MYSQL_HOST="${VIDEO_BACKEND_MYSQL_HOST:-mysql}"
MYSQL_PORT="${VIDEO_BACKEND_MYSQL_PORT:-3306}"

echo "waiting for mysql at ${MYSQL_HOST}:${MYSQL_PORT}"
until nc -z "${MYSQL_HOST}" "${MYSQL_PORT}"; do
  sleep 2
done

echo "mysql is ready"

if [ "${VIDEO_BACKEND_RUN_MIGRATION:-1}" = "1" ]; then
  echo "running schema migration"
  /app/videoBackend migrate-schema
fi

exec /app/videoBackend serve
