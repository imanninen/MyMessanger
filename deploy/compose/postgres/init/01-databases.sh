#!/usr/bin/env bash
# Database per service: each service owns its database and connects with its own role.
# Runs only when the postgres volume is empty (first start).
# Passwords come from env (AUTH_DB_PASSWORD, CHAT_DB_PASSWORD), see deploy/compose/.env.
# By default every role may CONNECT to every database (granted to PUBLIC), so we revoke it:
# only the owner (and superuser) can connect.
set -euo pipefail   # stop on any error or unset variable

psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" \
     -v auth_pw="$AUTH_DB_PASSWORD" \
     -v chat_pw="$CHAT_DB_PASSWORD" <<'SQL'
CREATE ROLE auth_service LOGIN PASSWORD :'auth_pw';
CREATE DATABASE auth OWNER auth_service;
REVOKE CONNECT ON DATABASE auth FROM PUBLIC;

CREATE ROLE chat_service LOGIN PASSWORD :'chat_pw';
CREATE DATABASE chat OWNER chat_service;
REVOKE CONNECT ON DATABASE chat FROM PUBLIC;
SQL
