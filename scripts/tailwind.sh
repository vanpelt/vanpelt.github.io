#!/usr/bin/env bash
# Fetches the pinned Tailwind CSS standalone CLI into .bin/ (once) and verifies
# it against the release's sha256sums.txt. Prints the binary path.
set -euo pipefail

VERSION="v4.3.5"
DIR="$(cd "$(dirname "$0")/.." && pwd)/.bin"
BIN="$DIR/tailwindcss-$VERSION"

if [[ ! -x "$BIN" ]]; then
  case "$(uname -s)-$(uname -m)" in
    Darwin-arm64)  ASSET=tailwindcss-macos-arm64 ;;
    Darwin-x86_64) ASSET=tailwindcss-macos-x64 ;;
    Linux-x86_64)  ASSET=tailwindcss-linux-x64 ;;
    Linux-aarch64) ASSET=tailwindcss-linux-arm64 ;;
    *) echo "unsupported platform: $(uname -s)-$(uname -m)" >&2; exit 1 ;;
  esac
  URL="https://github.com/tailwindlabs/tailwindcss/releases/download/$VERSION"
  mkdir -p "$DIR"
  TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
  curl -fsSL -o "$TMP/$ASSET" "$URL/$ASSET"
  curl -fsSL -o "$TMP/sha256sums.txt" "$URL/sha256sums.txt"
  WANT="$(awk -v a="$ASSET" '$2 == "./" a || $2 == a { print $1 }' "$TMP/sha256sums.txt")"
  if command -v sha256sum >/dev/null; then GOT="$(sha256sum "$TMP/$ASSET" | awk '{print $1}')"
  else GOT="$(shasum -a 256 "$TMP/$ASSET" | awk '{print $1}')"; fi
  if [[ -z "$WANT" || "$WANT" != "$GOT" ]]; then
    echo "checksum mismatch for $ASSET (want $WANT, got $GOT)" >&2; exit 1
  fi
  chmod +x "$TMP/$ASSET" && mv "$TMP/$ASSET" "$BIN"
fi
echo "$BIN"
