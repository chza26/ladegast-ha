#!/usr/bin/env bash
# Baut eine neue Release des Add-ons.
#
#   ./build.sh 2026.12.2
#
# Versionsschema: JAHR.MONAT.NUMMER (Nummer beginnt jeden Monat bei 1).
# Baut das Frontend, die Programmdateien für aarch64/amd64/armv7 mit
# eingebauter Versionsnummer und trägt die Version in ladegast/config.yaml ein.
set -euo pipefail

VERSION="${1:-}"
if ! [[ "$VERSION" =~ ^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$ ]]; then
    echo "Aufruf: $0 JAHR.MONAT.NUMMER   (z. B. $0 2026.12.2)" >&2
    exit 1
fi

ROOT="$(cd "$(dirname "$0")" && pwd)"
SRC="$ROOT/source"
BIN="$ROOT/ladegast/bin"

(cd "$SRC/web" && npm ci --no-audit --no-fund && npm run build)

mkdir -p "$BIN"
build() { # $1 = HA-Architektur, $2 = GOARCH, $3 = GOARM
    (cd "$SRC" && CGO_ENABLED=0 GOOS=linux GOARCH="$2" GOARM="$3" \
        go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o "$BIN/ladegast-$1" .)
}
build aarch64 arm64 ""
build amd64 amd64 ""
build armv7 arm 7

sed -i "s/^version: .*/version: \"$VERSION\"/" "$ROOT/ladegast/config.yaml"
echo "Fertig: Version $VERSION"
