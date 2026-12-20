#!/bin/sh
set -eu

if [ -z "${APP_KEY:-}" ]; then
    echo "APP_KEY belum diatur. Generate dengan:" >&2
    echo "  docker compose run --rm --entrypoint ./app app key:generate --show" >&2
    exit 1
fi

if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
    echo "Menjalankan migrasi database..."
    ./app migrate --force
fi

if [ "${RUN_SEED:-false}" = "true" ]; then
    echo "Menjalankan seeder database..."
    ./app db:seed --force
fi

exec ./app "$@"
