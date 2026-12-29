#!/usr/bin/env bash
set -euo pipefail

# Reproducibly builds app/android/app/libs/transport_manager.aar and
# app/android/app/src/debug/libs/transport_manager.aar from transport-manager/.
# Requires: go, gomobile/gobind (installed via golang.org/x/mobile), ANDROID_HOME,
# and ANDROID_NDK_HOME (defaults to NDK 28.2.13676358 under ANDROID_HOME if present).

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TM_DIR="$REPO_ROOT/transport-manager"
RELEASE_DIR="$REPO_ROOT/app/android/app/libs"
DEBUG_DIR="$REPO_ROOT/app/android/app/src/debug/libs"
ANDROID_API="${ANDROID_API:-24}"
TARGETS="${GOMOBILE_TARGETS:-android/arm64,android/arm}"

if [[ -z "${ANDROID_HOME:-}" && -n "${ANDROID_SDK_ROOT:-}" ]]; then
  export ANDROID_HOME="$ANDROID_SDK_ROOT"
fi
if [[ -z "${ANDROID_HOME:-}" ]]; then
  echo "ERROR: ANDROID_HOME (or ANDROID_SDK_ROOT) must be set." >&2
  exit 1
fi
if [[ -z "${ANDROID_NDK_HOME:-}" ]]; then
  if [[ -d "$ANDROID_HOME/ndk/28.2.13676358" ]]; then
    export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/28.2.13676358"
  else
    echo "ERROR: ANDROID_NDK_HOME must be set." >&2
    exit 1
  fi
fi

if ! command -v gomobile >/dev/null 2>&1; then
  echo "ERROR: gomobile not found in PATH." >&2
  echo "Install with: go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init" >&2
  exit 1
fi

mkdir -p "$RELEASE_DIR" "$DEBUG_DIR"

echo "Building transport_manager.aar ($TARGETS, androidapi=$ANDROID_API)..."
echo "  ANDROID_HOME=$ANDROID_HOME"
echo "  ANDROID_NDK_HOME=$ANDROID_NDK_HOME"

(
  cd "$TM_DIR"
  gomobile bind -v -target="$TARGETS" -androidapi="$ANDROID_API" -o "$RELEASE_DIR/transport_manager.aar" .
)

cp -f "$RELEASE_DIR/transport_manager.aar" "$DEBUG_DIR/transport_manager.aar"
sha256sum "$RELEASE_DIR/transport_manager.aar" "$DEBUG_DIR/transport_manager.aar"
echo "Done."
