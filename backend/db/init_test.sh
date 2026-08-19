#!/usr/bin/env bash
# db/init_test.sh
#
# Verifies AC-07 / NFR-02: running db/init.sql more than once must not
# duplicate seed data. Spins up a throwaway, disposable Postgres container
# (independent of docker-compose.yml, so it never touches dev/CI data),
# applies init.sql twice, and asserts the row counts of `clientes` and
# `pagos` are identical after both runs (and match the seed: 3 / 7).
#
# Usage: ./db/init_test.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INIT_SQL="${SCRIPT_DIR}/init.sql"
CONTAINER_NAME="gymapp-init-test-pg-$$"
DB_USER="test"
DB_PASSWORD="test"
DB_NAME="test"

cleanup() {
  docker rm -f "${CONTAINER_NAME}" >/dev/null 2>&1 || true
}
trap cleanup EXIT

if [ ! -f "${INIT_SQL}" ]; then
  echo "FAIL: ${INIT_SQL} does not exist" >&2
  exit 1
fi

echo "Starting throwaway Postgres container ${CONTAINER_NAME}..."
docker run -d --name "${CONTAINER_NAME}" \
  -e POSTGRES_USER="${DB_USER}" \
  -e POSTGRES_PASSWORD="${DB_PASSWORD}" \
  -e POSTGRES_DB="${DB_NAME}" \
  postgres:16-alpine >/dev/null

echo "Waiting for Postgres to become ready..."
# postgres:16-alpine's entrypoint runs a bootstrap server (to apply
# initdb), shuts it down, then starts the real one. pg_isready can return
# true during that brief bootstrap window, right before the shutdown — so
# readiness alone is not enough; the actual psql call below is retried too.
for i in $(seq 1 30); do
  if docker exec "${CONTAINER_NAME}" pg_isready -U "${DB_USER}" -d "${DB_NAME}" >/dev/null 2>&1; then
    break
  fi
  sleep 1
  if [ "$i" -eq 30 ]; then
    echo "FAIL: Postgres did not become ready in time" >&2
    exit 1
  fi
done

count_rows() {
  local table="$1"
  docker exec -i "${CONTAINER_NAME}" psql -U "${DB_USER}" -d "${DB_NAME}" -t -A -c "SELECT COUNT(*) FROM ${table};" | tr -d '[:space:]'
}

run_sql() {
  local file="$1"
  local attempt
  for attempt in $(seq 1 10); do
    if docker exec -i "${CONTAINER_NAME}" psql -v ON_ERROR_STOP=1 -U "${DB_USER}" -d "${DB_NAME}" < "${file}"; then
      return 0
    fi
    echo "psql attempt ${attempt} failed (likely mid Postgres bootstrap restart), retrying..." >&2
    sleep 1
  done
  echo "FAIL: could not apply ${file} after retries" >&2
  exit 1
}

echo "Applying init.sql (run 1)..."
run_sql "${INIT_SQL}"

CLIENTES_1=$(count_rows clientes)
PAGOS_1=$(count_rows pagos)
PLANES_1=$(count_rows planes)
echo "After run 1: clientes=${CLIENTES_1} pagos=${PAGOS_1} planes=${PLANES_1}"

echo "Applying init.sql (run 2)..."
run_sql "${INIT_SQL}"

CLIENTES_2=$(count_rows clientes)
PAGOS_2=$(count_rows pagos)
PLANES_2=$(count_rows planes)
echo "After run 2: clientes=${CLIENTES_2} pagos=${PAGOS_2} planes=${PLANES_2}"

FAILED=0

if [ "${CLIENTES_1}" != "${CLIENTES_2}" ] || [ "${PAGOS_1}" != "${PAGOS_2}" ] || [ "${PLANES_1}" != "${PLANES_2}" ]; then
  echo "FAIL: row counts changed between run 1 and run 2 (clientes: ${CLIENTES_1} -> ${CLIENTES_2}, pagos: ${PAGOS_1} -> ${PAGOS_2}, planes: ${PLANES_1} -> ${PLANES_2})" >&2
  FAILED=1
fi

if [ "${CLIENTES_1}" != "3" ]; then
  echo "FAIL: expected 3 clientes after seed, got ${CLIENTES_1}" >&2
  FAILED=1
fi

if [ "${PAGOS_1}" != "7" ]; then
  echo "FAIL: expected 7 pagos after seed, got ${PAGOS_1}" >&2
  FAILED=1
fi

if [ "${FAILED}" -ne 0 ]; then
  exit 1
fi

echo "PASS: init.sql is idempotent (clientes=${CLIENTES_1}, pagos=${PAGOS_1} after both runs)"
