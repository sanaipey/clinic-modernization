#!/bin/bash
# -----------------------------------------------------------------------------
# Creates the READ-ONLY runtime account used by the Go API.
#
# Runs once, inside the official MySQL image, during first-time initialization
# of an empty data volume (files in /docker-entrypoint-initdb.d run in name
# order: 001 schema -> 002 seed -> 003 this script). Because the file is
# executable, the entrypoint runs it as a separate process (not sourced), so it
# talks to the temporary init server with the mysql client over the local
# socket. The root password is passed via MYSQL_PWD (environment), not argv.
#
# Least privilege: the API account gets SELECT on the workbench schema only.
# It cannot INSERT/UPDATE/DELETE, create objects, or see other schemas.
# This is technical enforcement by the database, not just a convention.
# -----------------------------------------------------------------------------
set -euo pipefail

: "${WORKBENCH_DB_USER:?WORKBENCH_DB_USER must be set}"
: "${WORKBENCH_DB_PASSWORD:?WORKBENCH_DB_PASSWORD must be set}"
: "${MYSQL_DATABASE:?MYSQL_DATABASE must be set}"
: "${MYSQL_ROOT_PASSWORD:?MYSQL_ROOT_PASSWORD must be set}"
: "${WORKBENCH_IT_DB_USER:?WORKBENCH_IT_DB_USER must be set}"
: "${WORKBENCH_IT_DB_PASSWORD:?WORKBENCH_IT_DB_PASSWORD must be set}"

# Reject characters that would break out of the SQL string literals below.
case "${WORKBENCH_DB_USER}${WORKBENCH_DB_PASSWORD}${MYSQL_DATABASE}${WORKBENCH_IT_DB_USER}${WORKBENCH_IT_DB_PASSWORD}" in
  *"'"* | *'\'* | *'`'*)
    echo "003_app_user.sh: quotes, backticks and backslashes are not allowed in DB user, password or name" >&2
    exit 1
    ;;
esac

echo "003_app_user.sh: creating read-only account '${WORKBENCH_DB_USER}' and test account '${WORKBENCH_IT_DB_USER}'"

MYSQL_PWD="${MYSQL_ROOT_PASSWORD}" mysql --protocol=socket -uroot --database=mysql <<-EOSQL
	CREATE USER IF NOT EXISTS '${WORKBENCH_DB_USER}'@'%' IDENTIFIED BY '${WORKBENCH_DB_PASSWORD}';
	GRANT SELECT ON \`${MYSQL_DATABASE}\`.* TO '${WORKBENCH_DB_USER}'@'%';
	-- Integration-test account: full control ONLY over throwaway databases whose
	-- names match workbench_it_* (the backslashes make "_" literal in the pattern).
	-- No access to the demo schema, no GRANT OPTION, no global privileges.
	CREATE USER IF NOT EXISTS '${WORKBENCH_IT_DB_USER}'@'%' IDENTIFIED BY '${WORKBENCH_IT_DB_PASSWORD}';
	GRANT ALL PRIVILEGES ON \`workbench\_it\_%\`.* TO '${WORKBENCH_IT_DB_USER}'@'%';
EOSQL

echo "003_app_user.sh: done (password not printed)"
