#!/usr/bin/env bash
# Prints the text and picture manuals, Czech and English, to PDF with headless Chromium.
# Run after every edit of a manual; the PDFs are committed next to the HTML.
set -euo pipefail
cd "$(dirname "$0")/../web/public"
PORT=8719
python3 -m http.server "$PORT" --bind 127.0.0.1 >/dev/null 2>&1 &
trap 'kill $!' EXIT
sleep 1
print() { "${CHROMIUM:-chromium}" --headless --no-pdf-header-footer --virtual-time-budget=5000 --print-to-pdf="$2" "http://127.0.0.1:$PORT/$1" 2>/dev/null; ls -la "$2"; }
print navod/ navod/navod-sestaveni-ulove-vahy.pdf
print navod/stavebnice/ navod/stavebnice/ulova-vaha-v-obrazcich.pdf
if [ -f en/manual/index.html ]; then print en/manual/ en/manual/beehive-scale-manual.pdf; fi
print en/manual/pictures/ en/manual/pictures/beehive-scale-in-pictures.pdf
