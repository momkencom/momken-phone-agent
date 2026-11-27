#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FORCE=0
SKIP_NGINX=0
WITH_ANDROID=0

usage() {
  cat <<'USAGE'
Momken Phone Agent — one-step Ubuntu/Debian installer

Usage:
  sudo ./install.sh [options]

Options:
  --force          Back up and replace the existing .env and Identity secret.
  --skip-nginx     Do not install/configure the Nginx reverse proxy.
  --with-android   Also build the production ARM64 Android APK (requires Android SDK).
  --check          Validate configuration and Compose files without changing services.
  -h, --help       Show this help.

The installer configures PostgreSQL, Docker Compose, Go MCP backend, Next.js web
console and Nginx. It never deletes the database or Docker volumes. Register the
exact Identity callback printed at the end in Momken Identity before login.
USAGE
}

CHECK_ONLY=0
while (($#)); do
  case "$1" in
    --force) FORCE=1 ;;
    --skip-nginx) SKIP_NGINX=1 ;;
    --with-android) WITH_ANDROID=1 ;;
    --check) CHECK_ONLY=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

fail() { echo "ERROR: $*" >&2; exit 1; }

if ((CHECK_ONLY)); then
  [[ -f "$ROOT_DIR/.env" ]] || fail "Missing .env. Run sudo ./install.sh first."
  [[ -s "$ROOT_DIR/.secrets/identity-client-secret" ]] || fail "Missing Identity client secret file."
  command -v docker >/dev/null 2>&1 || fail "Docker is not installed."
  docker compose version >/dev/null 2>&1 || fail "Docker Compose v2 is not installed."
  (cd "$ROOT_DIR" && docker compose config --quiet)
  echo "Configuration OK. Compose file resolves successfully."
  exit 0
fi

[[ "$(id -u)" -eq 0 ]] || fail "Run with sudo: sudo ./install.sh"
[[ -f "$ROOT_DIR/compose.yaml" && -f "$ROOT_DIR/Dockerfile.backend" && -f "$ROOT_DIR/Dockerfile.console" ]] || fail "Run this script from a complete Momken Phone Agent checkout."
command -v apt-get >/dev/null 2>&1 || fail "This installer supports Ubuntu/Debian hosts with apt."

if [[ -e "$ROOT_DIR/.env" && "$FORCE" -ne 1 ]]; then
  fail "An existing .env is present. Re-run with --force to back it up and reconfigure."
fi

EXISTING_DEVICE_TOKEN=""
EXISTING_MCP_TOKEN=""
EXISTING_DB_PASSWORD=""
if [[ -f "$ROOT_DIR/.env" && "$FORCE" -eq 1 ]]; then
  EXISTING_DEVICE_TOKEN="$(awk -F= '$1=="MOMKEN_DEVICE_TOKEN" {sub(/^[^=]*=/, ""); print; exit}' "$ROOT_DIR/.env")"
  EXISTING_MCP_TOKEN="$(awk -F= '$1=="MOMKEN_MCP_TOKEN" {sub(/^[^=]*=/, ""); print; exit}' "$ROOT_DIR/.env")"
  EXISTING_DB_PASSWORD="$(sed -n 's#^MOMKEN_DATABASE_URL=postgres://momken_phone_agent:\([A-Fa-f0-9]*\)@127\.0\.0\.1:5432/momken_phone_agent.*#\1#p' "$ROOT_DIR/.env" | head -n1)"
  [[ "$EXISTING_DEVICE_TOKEN" =~ ^[A-Fa-f0-9]{64}$ ]] || EXISTING_DEVICE_TOKEN=""
  [[ "$EXISTING_MCP_TOKEN" =~ ^[A-Za-z0-9_-]{16,256}$ ]] || EXISTING_MCP_TOKEN=""
fi

read_value() {
  local prompt="$1" default="$2" value
  read -r -p "$prompt [$default]: " value
  printf '%s' "${value:-$default}"
}

PUBLIC_URL="$(read_value 'Public HTTPS URL' 'https://phone.momken.com')"
PUBLIC_URL="${PUBLIC_URL%/}"
[[ "$PUBLIC_URL" =~ ^https://[A-Za-z0-9.-]+$ ]] || fail "Public URL must be an HTTPS origin, e.g. https://phone.momken.com (no path)."
PUBLIC_HOST="${PUBLIC_URL#https://}"
IDENTITY_ISSUER="$(read_value 'Momken Identity issuer' 'https://account.momken.com')"
IDENTITY_ISSUER="${IDENTITY_ISSUER%/}"
[[ "$IDENTITY_ISSUER" =~ ^https://[A-Za-z0-9.-]+$ ]] || fail "Identity issuer must be an HTTPS origin."
read -r -p 'Momken Identity OAuth client ID: ' IDENTITY_CLIENT_ID
[[ "$IDENTITY_CLIENT_ID" =~ ^[A-Za-z0-9_.-]{3,200}$ ]] || fail "Identity client ID must contain only letters, numbers, dot, underscore or dash."
read -r -s -p 'Momken Identity OAuth client secret: ' IDENTITY_CLIENT_SECRET
printf '\n'
[[ -n "$IDENTITY_CLIENT_SECRET" ]] || fail "Identity client secret is required."
read -r -p 'X/Twitter handle (optional, e.g. @momkencom): ' X_HANDLE
[[ -z "$X_HANDLE" || "$X_HANDLE" =~ ^@?[A-Za-z0-9_]{1,15}$ ]] || fail "X handle must be a valid @handle without spaces."
read -r -s -p 'TURN shared secret (optional; leave blank if TURN is not configured): ' TURN_SECRET
printf '\n'
[[ -z "$TURN_SECRET" || "$TURN_SECRET" =~ ^[A-Za-z0-9_-]{16,256}$ ]] || fail "TURN secret must use URL-safe letters, numbers, underscore or dash (16–256 characters)."

echo 'Installing/checking host dependencies...'
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y ca-certificates curl openssl postgresql postgresql-client
if ! command -v docker >/dev/null 2>&1; then
  DEBIAN_FRONTEND=noninteractive apt-get install -y docker.io
fi
if ! docker compose version >/dev/null 2>&1; then
  DEBIAN_FRONTEND=noninteractive apt-get install -y docker-compose-v2
fi
command -v docker >/dev/null 2>&1 || fail "Docker installation did not provide the docker command."
docker compose version >/dev/null 2>&1 || fail "Docker Compose v2 is required (docker compose)."
command -v psql >/dev/null 2>&1 || fail "PostgreSQL client is required."
systemctl enable --now docker postgresql
pg_isready -h 127.0.0.1 >/dev/null 2>&1 || fail "PostgreSQL is not accepting local TCP connections."

if [[ "$SKIP_NGINX" -ne 1 ]]; then
  DEBIAN_FRONTEND=noninteractive apt-get install -y nginx certbot python3-certbot-nginx
  existing_vhosts="$(grep -RIlE "server_name[[:space:]][^;]*${PUBLIC_HOST//./\.}" /etc/nginx/sites-enabled 2>/dev/null | grep -v '/momken-phone-agent$' || true)"
  if [[ -n "$existing_vhosts" ]]; then
    echo "An Nginx site already claims $PUBLIC_HOST:"
    printf '%s\n' "$existing_vhosts"
    fail "Disable the old site first, or rerun with --skip-nginx and configure the proxy manually."
  fi
fi

# Avoid binding Compose to ports still owned by the legacy systemd deployment.
for unit in momken-phone-agent-prod.service momken-phone-console-prod.service; do
  if systemctl is-active --quiet "$unit"; then
    read -r -p "$unit is active and conflicts with Compose ports. Stop and disable it now? [y/N]: " STOP_LEGACY
    [[ "$STOP_LEGACY" =~ ^[Yy]$ ]] || fail "Stop $unit or choose a different deployment strategy before continuing."
    systemctl disable --now "$unit"
  fi
done

if [[ -e "$ROOT_DIR/.env" ]]; then
  backup="$ROOT_DIR/.env.backup.$(date -u +%Y%m%dT%H%M%SZ)"
  cp -a "$ROOT_DIR/.env" "$backup"
  echo "Existing environment backed up to $backup"
fi
mkdir -p "$ROOT_DIR/.secrets"
chmod 700 "$ROOT_DIR/.secrets"
if [[ -e "$ROOT_DIR/.secrets/identity-client-secret" ]]; then
  cp -a "$ROOT_DIR/.secrets/identity-client-secret" "$ROOT_DIR/.secrets/identity-client-secret.backup.$(date -u +%Y%m%dT%H%M%SZ)"
fi
umask 077
printf '%s\n' "$IDENTITY_CLIENT_SECRET" > "$ROOT_DIR/.secrets/identity-client-secret"
chown 5001:5001 "$ROOT_DIR/.secrets" "$ROOT_DIR/.secrets/identity-client-secret"
chmod 700 "$ROOT_DIR/.secrets"
chmod 400 "$ROOT_DIR/.secrets/identity-client-secret"
unset IDENTITY_CLIENT_SECRET

DB_PASSWORD="${EXISTING_DB_PASSWORD:-$(openssl rand -hex 32)}"
DEVICE_TOKEN="${EXISTING_DEVICE_TOKEN:-$(openssl rand -hex 32)}"
MCP_TOKEN="$EXISTING_MCP_TOKEN"
if runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='momken_phone_agent'" | grep -q 1; then
  runuser -u postgres -- psql -v ON_ERROR_STOP=1 -c "ALTER ROLE momken_phone_agent WITH LOGIN PASSWORD '$DB_PASSWORD'"
else
  runuser -u postgres -- psql -v ON_ERROR_STOP=1 -c "CREATE ROLE momken_phone_agent LOGIN PASSWORD '$DB_PASSWORD'"
fi
if ! runuser -u postgres -- psql -tAc "SELECT 1 FROM pg_database WHERE datname='momken_phone_agent'" | grep -q 1; then
  runuser -u postgres -- createdb -O momken_phone_agent momken_phone_agent
fi
runuser -u postgres -- psql -v ON_ERROR_STOP=1 -d momken_phone_agent -c "GRANT ALL PRIVILEGES ON DATABASE momken_phone_agent TO momken_phone_agent"
runuser -u postgres -- psql -v ON_ERROR_STOP=1 -d momken_phone_agent -c "GRANT ALL ON SCHEMA public TO momken_phone_agent"
runuser -u postgres -- psql -v ON_ERROR_STOP=1 -d momken_phone_agent -c "GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO momken_phone_agent"
runuser -u postgres -- psql -v ON_ERROR_STOP=1 -d momken_phone_agent -c "GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO momken_phone_agent"

cat > "$ROOT_DIR/.env" <<ENV
MOMKEN_PUBLIC_URL=$PUBLIC_URL
NEXT_PUBLIC_PHONE_BASE_URL=$PUBLIC_URL
NEXT_PUBLIC_GITHUB_REPO_URL=https://github.com/momkencom/momken-phone-agent
NEXT_PUBLIC_X_HANDLE=$X_HANDLE
SITE_INDEXING_ENABLED=true
MOMKEN_DEVICE_TOKEN=$DEVICE_TOKEN
MOMKEN_DATABASE_URL=postgres://momken_phone_agent:$DB_PASSWORD@127.0.0.1:5432/momken_phone_agent?sslmode=disable
LISTEN_ADDR=127.0.0.1:8775
MOMKEN_IDENTITY_ISSUER=$IDENTITY_ISSUER
MOMKEN_IDENTITY_CLIENT_ID=$IDENTITY_CLIENT_ID
MOMKEN_IDENTITY_CLIENT_SECRET_FILE=/run/secrets/identity-client-secret
MOMKEN_IDENTITY_REDIRECT_URL=$PUBLIC_URL/identity/callback
MOMKEN_OAUTH_ISSUER=$PUBLIC_URL
MOMKEN_OAUTH_RESOURCE=$PUBLIC_URL/mcp
MOMKEN_MCP_TOKEN=$MCP_TOKEN
MOMKEN_TURN_SHARED_SECRET=$TURN_SECRET
ENV
chmod 600 "$ROOT_DIR/.env"
unset DB_PASSWORD DEVICE_TOKEN MCP_TOKEN TURN_SECRET EXISTING_DEVICE_TOKEN EXISTING_MCP_TOKEN EXISTING_DB_PASSWORD

if [[ "$SKIP_NGINX" -ne 1 ]]; then
  if [[ -e "/etc/nginx/sites-available/momken-phone-agent" ]]; then
    cp -a "/etc/nginx/sites-available/momken-phone-agent" "/etc/nginx/sites-available/momken-phone-agent.backup.$(date -u +%Y%m%dT%H%M%SZ)"
  fi
  install -m 644 "$ROOT_DIR/deploy/nginx-location.example.conf" "/etc/nginx/sites-available/momken-phone-agent"
  if [[ -e "/etc/nginx/sites-enabled/momken-phone-agent" && ! -L "/etc/nginx/sites-enabled/momken-phone-agent" ]]; then
    cp -a "/etc/nginx/sites-enabled/momken-phone-agent" "/etc/nginx/sites-enabled/momken-phone-agent.backup.$(date -u +%Y%m%dT%H%M%SZ)"
  fi
  ln -sfn /etc/nginx/sites-available/momken-phone-agent /etc/nginx/sites-enabled/momken-phone-agent
  # The example is a location include; wrap it in an HTTP virtual host for this hostname.
  tmp_conf="$(mktemp)"
  {
    printf 'server {\n    listen 80;\n    listen [::]:80;\n    server_name %s;\n' "$PUBLIC_HOST"
    cat "$ROOT_DIR/deploy/nginx-location.example.conf"
    printf '\n}\n'
  } > "$tmp_conf"
  install -m 644 "$tmp_conf" /etc/nginx/sites-available/momken-phone-agent
  rm -f "$tmp_conf"
  nginx -t
  systemctl enable --now nginx
  systemctl reload nginx
  read -r -p 'Issue a free Let’s Encrypt TLS certificate now? Ensure DNS points to this server. [y/N]: ' ISSUE_TLS
  if [[ "$ISSUE_TLS" =~ ^[Yy]$ ]]; then
    read -r -p 'Certificate contact email: ' CERT_EMAIL
    [[ "$CERT_EMAIL" == *@*.* ]] || fail "A valid certificate contact email is required."
    certbot --nginx -d "$PUBLIC_HOST" --redirect -m "$CERT_EMAIL" --agree-tos --non-interactive
  else
    echo "TLS not issued. When DNS is ready, run: certbot --nginx -d $PUBLIC_HOST --redirect"
  fi
fi

cd "$ROOT_DIR"
docker compose config --quiet
echo 'Building backend and web console containers...'
docker compose build --pull
docker compose up -d --remove-orphans

for attempt in $(seq 1 40); do
  if curl -fsS http://127.0.0.1:8775/healthz >/dev/null; then break; fi
  sleep 3
done
curl -fsS http://127.0.0.1:8775/healthz >/dev/null || fail "Backend did not become healthy. Inspect: docker compose logs phone-agent"
for attempt in $(seq 1 40); do
  if curl -fsS http://127.0.0.1:3015/ >/dev/null; then break; fi
  sleep 3
done
curl -fsS http://127.0.0.1:3015/ >/dev/null || fail "Web console did not become healthy. Inspect: docker compose logs console"

if ((WITH_ANDROID)); then
  "$ROOT_DIR/scripts/build-android.sh" prod
fi

cat <<SUMMARY

Momken Phone Agent installation completed.
  Public URL:       $PUBLIC_URL
  Web console:      http://127.0.0.1:3015 (behind Nginx)
  MCP endpoint:     $PUBLIC_URL/mcp
  Backend health:   http://127.0.0.1:8775/healthz
  Identity callback:$PUBLIC_URL/identity/callback
  GitHub:           https://github.com/momkencom/momken-phone-agent

Register this exact redirect URI in Momken Identity:
  $PUBLIC_URL/identity/callback

TLS: use the Let's Encrypt certificate requested above, or run certbot --nginx -d $PUBLIC_HOST --redirect after DNS is ready.
Secrets are in .env (0600) and .secrets/identity-client-secret (0600); both are git-ignored.
Database and Docker volumes were preserved; no destructive reset was run.
SUMMARY
