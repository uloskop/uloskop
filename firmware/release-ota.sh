#!/usr/bin/env bash
# Offers the firmware from the web installer to all scales as an automatic update.
# Run it only after that version has worked on a real scale for a few days.
# Needs the private signing key, which must never be in the repository.
set -euo pipefail
cd "$(dirname "$0")/../web/public/flash"
KEY=${OTA_KEY:-$HOME/.config/uloskop/ota-signing.pem}
VERSION=$(sed -n 's/.*"version": "\(.*\)".*/\1/p' manifest.json)
SIZE=$(wc -c < firmware/ulova_vaha.bin | tr -d ' ')
SHA=$(openssl dgst -sha256 -r firmware/ulova_vaha.bin | cut -d' ' -f1)
SIG=$(printf 'uloskop-ota\n%s\n%s\n%s\n' "$VERSION" "$SIZE" "$SHA" | openssl dgst -sha256 -sign "$KEY" | od -An -v -tx1 | tr -d ' \n')
mkdir -p ota
cp firmware/ulova_vaha.bin ota/firmware.bin
echo "$VERSION $SIZE $SHA $SIG" > ota/release.txt
echo "Firmware $VERSION is offered as an automatic update after the next deploy."
