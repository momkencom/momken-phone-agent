#!/usr/bin/env bash
set -Eeuo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FLAVOR="${1:-prod}"
case "$FLAVOR" in dev|prod|play) ;; *) echo "Usage: $0 [dev|prod|play]" >&2; exit 2 ;; esac
command -v java >/dev/null 2>&1 || { echo "JDK 17+ is required." >&2; exit 1; }
if [[ -z "${MOMKEN_PHONE_BASE_URL:-}" && -f "$ROOT_DIR/.env" ]]; then
  MOMKEN_PHONE_BASE_URL="$(awk -F= '$1=="MOMKEN_PUBLIC_URL" {sub(/^[^=]*=/, ""); print; exit}' "$ROOT_DIR/.env")"
fi
export MOMKEN_PHONE_BASE_URL="${MOMKEN_PHONE_BASE_URL:-https://phone.momken.com}"
[[ "$MOMKEN_PHONE_BASE_URL" =~ ^https://[A-Za-z0-9.-]+(:[0-9]{1,5})?/?$ ]] || { echo "MOMKEN_PHONE_BASE_URL must be an HTTPS origin." >&2; exit 2; }
cd "$ROOT_DIR"
if [[ "$FLAVOR" == play ]]; then
  : "${MOMKEN_PLAY_STORE_FILE:?Set MOMKEN_PLAY_STORE_FILE to the upload keystore path}"
  : "${MOMKEN_PLAY_STORE_PASSWORD:?Set MOMKEN_PLAY_STORE_PASSWORD}"
  : "${MOMKEN_PLAY_KEY_ALIAS:?Set MOMKEN_PLAY_KEY_ALIAS}"
  : "${MOMKEN_PLAY_KEY_PASSWORD:?Set MOMKEN_PLAY_KEY_PASSWORD}"
  [[ -f "$MOMKEN_PLAY_STORE_FILE" ]] || { echo "Play upload keystore not found: $MOMKEN_PLAY_STORE_FILE" >&2; exit 1; }
  TASK=":app:bundlePlayRelease"
  OUTPUT="$ROOT_DIR/app/build/outputs/bundle/playRelease/app-play-release.aab"
  DEST="$ROOT_DIR/dist/android/momken-phone-agent-play.aab"
else
  TASK=":app:assemble${FLAVOR^}Release"
  OUT_DIR="$ROOT_DIR/app/build/outputs/apk/$FLAVOR/release"
fi
if command -v momken-build >/dev/null 2>&1; then momken-build -- ./gradlew "$TASK" --no-daemon; else ./gradlew "$TASK" --no-daemon; fi
mkdir -p "$ROOT_DIR/dist/android"
if [[ "$FLAVOR" == play ]]; then
  [[ -f "$OUTPUT" ]] || { echo "Gradle finished but no AAB was found at $OUTPUT" >&2; exit 1; }
else
  APK="$(find "$OUT_DIR" -maxdepth 1 -type f -name '*.apk' -print -quit)"
  [[ -n "$APK" && -f "$APK" ]] || { echo "Gradle finished but no APK was found under $OUT_DIR" >&2; exit 1; }
  DEST="$ROOT_DIR/dist/android/momken-phone-agent-${FLAVOR}-arm64-v8a.apk"
  cp "$APK" "$DEST"
fi
if [[ "$FLAVOR" == play ]]; then cp "$OUTPUT" "$DEST"; fi
if [[ -z "${MOMKEN_PLAY_STORE_FILE:-}" || -z "${MOMKEN_PLAY_STORE_PASSWORD:-}" || -z "${MOMKEN_PLAY_KEY_ALIAS:-}" || -z "${MOMKEN_PLAY_KEY_PASSWORD:-}" ]]; then
  echo "WARNING: no complete signing configuration supplied; this artifact is unsigned and must be signed before distribution." >&2
fi
sha256sum "$DEST"
echo "Android artifact: $DEST"
