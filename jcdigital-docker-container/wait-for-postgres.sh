#!/bin/sh
set -e

: "${DB_HOST:=db}"
: "${DB_PORT:=5432}"
: "${DB_USER:=postgres}"
: "${DB_NAME:=jendelakodedb}"
: "${DB_PASSWORD:=postgres}"

export PGPASSWORD="${DB_PASSWORD}"
# Pastikan psql tersedia di image app. Jika tidak, install libpq-client atau gunakan pg_isready alternatif.

echo "Waiting for postgres at ${DB_HOST}:${DB_PORT} (sslmode=disable)..."

until psql "host=${DB_HOST} port=${DB_PORT} dbname=${DB_NAME} user=${DB_USER} sslmode=disable" -c '\q' >/dev/null 2>&1; do
  echo "Waiting for postgres at ${DB_HOST}:${DB_PORT}..."
  sleep 1
done

echo "Postgres is available, starting app..."
exec "$@"
