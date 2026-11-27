#!/usr/bin/env bash
set -Eeuo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bash -n "$ROOT_DIR/install.sh"
bash -n "$ROOT_DIR/scripts/install.sh"
bash -n "$ROOT_DIR/scripts/build-android.sh"
grep -q ':app:bundlePlayRelease' "$ROOT_DIR/scripts/build-android.sh"
HELP="$(bash "$ROOT_DIR/install.sh" --help)"
grep -q 'one-step Ubuntu/Debian installer' <<<"$HELP"
grep -q -- '--with-android' <<<"$HELP"
grep -q -- '--skip-nginx' <<<"$HELP"
grep -q 'momkencom/momken-phone-agent' "$ROOT_DIR/compose.yaml"
grep -q 'identity-client-secret' "$ROOT_DIR/compose.yaml"
grep -q 'server/momken-phone-agent' "$ROOT_DIR/.dockerignore"
if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  mkdir -p "$ROOT_DIR/.secrets"
  : > "$ROOT_DIR/.secrets/installer-test-secret"
  cat > "$ROOT_DIR/.env.installer-test" <<'ENV'
MOMKEN_PUBLIC_URL=https://phone.example.test
NEXT_PUBLIC_PHONE_BASE_URL=https://phone.example.test
NEXT_PUBLIC_GITHUB_REPO_URL=https://github.com/momkencom/momken-phone-agent
NEXT_PUBLIC_X_HANDLE=
SITE_INDEXING_ENABLED=true
MOMKEN_DEVICE_TOKEN=test-token
MOMKEN_DATABASE_URL=postgres://test:test@127.0.0.1:5432/test?sslmode=disable
LISTEN_ADDR=127.0.0.1:8775
MOMKEN_IDENTITY_ISSUER=https://account.momken.com
MOMKEN_IDENTITY_CLIENT_ID=test-client
MOMKEN_IDENTITY_CLIENT_SECRET_FILE=/run/secrets/identity-client-secret
MOMKEN_IDENTITY_REDIRECT_URL=https://phone.example.test/identity/callback
MOMKEN_OAUTH_ISSUER=https://phone.example.test
MOMKEN_OAUTH_RESOURCE=https://phone.example.test/mcp
MOMKEN_MCP_TOKEN=
MOMKEN_TURN_SHARED_SECRET=
ENV
  sed -e 's@./.env@./.env.installer-test@g' -e 's@./.secrets/identity-client-secret@./.secrets/installer-test-secret@g' "$ROOT_DIR/compose.yaml" > "$ROOT_DIR/compose.installer-test.yaml"
  docker compose --env-file "$ROOT_DIR/.env.installer-test" -f "$ROOT_DIR/compose.installer-test.yaml" config --quiet
  rm -f "$ROOT_DIR/.env.installer-test" "$ROOT_DIR/compose.installer-test.yaml" "$ROOT_DIR/.secrets/installer-test-secret"
  rmdir "$ROOT_DIR/.secrets" 2>/dev/null || true
fi
if git -c safe.directory="$ROOT_DIR" -C "$ROOT_DIR" check-ignore -q .env && git -c safe.directory="$ROOT_DIR" -C "$ROOT_DIR" check-ignore -q .secrets/identity-client-secret; then :; else
  echo 'Generated environment and Identity secret must be git-ignored.' >&2
  exit 1
fi
echo 'Installer smoke tests passed.'
