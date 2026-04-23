#!/usr/bin/env bash
# Writes docker/.env from root config.ini (single source of truth for host ports + creds, like AsteriaVPN Backend).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
CFG="$ROOT/config.ini"
OUT="$SCRIPT_DIR/.env"

if [[ ! -f "$CFG" ]]; then
  echo "Missing $CFG" >&2
  exit 1
fi

awk -v out="$OUT" '
function trim(s) { gsub(/^[ \t]+|[ \t]+$/,"",s); return s }
function dotenv(k, v) {
  if (v ~ /^[A-Za-z0-9_.+-]+$/) return k "=" v
  gsub(/\\/, "\\\\", v)
  gsub(/"/, "\\\"", v)
  return k "=\"" v "\""
}
BEGIN { sect = "" }
/^\[POSTGRES\]/ { sect = "POSTGRES"; next }
/^\[REDIS\]/ { sect = "REDIS"; next }
/^\[HTTP\]/ { sect = "HTTP"; next }
/^\[/ { sect = ""; next }
sect != "" && $0 !~ /^[[:space:]]*(#|;)/ && index($0, "=") > 0 {
  p = index($0, "=")
  key = trim(substr($0, 1, p - 1))
  val = trim(substr($0, p + 1))
  if (sect == "POSTGRES") {
    if (key == "USERNAME") pg_user = val
    if (key == "PASSWORD") pg_pass = val
    if (key == "DATABASE_NAME") pg_db = val
    if (key == "PORT") pg_port = val
  }
  if (sect == "REDIS") {
    if (key == "PASSWORD") redis_pass = val
    if (key == "PORT") redis_port = val
  }
  if (sect == "HTTP" && key == "PORT") app_port = val
}
END {
  if (pg_user == "" || pg_pass == "" || pg_db == "" || pg_port == "") {
    print "Missing [POSTGRES] USERNAME, PASSWORD, DATABASE_NAME, or PORT" > "/dev/stderr"
    exit 1
  }
  if (redis_pass == "" || redis_port == "") {
    print "Missing [REDIS] PASSWORD or PORT" > "/dev/stderr"
    exit 1
  }
  if (app_port == "") {
    print "Missing [HTTP] PORT" > "/dev/stderr"
    exit 1
  }
  print dotenv("POSTGRES_USER", pg_user) > out
  print dotenv("POSTGRES_PASSWORD", pg_pass) > out
  print dotenv("POSTGRES_DB", pg_db) > out
  print dotenv("POSTGRES_PORT", pg_port) > out
  print dotenv("REDIS_PASSWORD", redis_pass) > out
  print dotenv("REDIS_PORT", redis_port) > out
  print dotenv("APP_PORT", app_port) > out
}
' "$CFG"

echo "Wrote $OUT"
