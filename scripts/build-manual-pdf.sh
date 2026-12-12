#!/usr/bin/env bash
# Prints web/public/navod/index.html to PDF with headless Chromium.
# Run after every edit of the manual; the PDF is committed next to the HTML.
set -euo pipefail
cd "$(dirname "$0")/../web/public"
PORT=8719
python3 -m http.server "$PORT" --bind 127.0.0.1 >/dev/null 2>&1 &
trap 'kill $!' EXIT
sleep 1
"${CHROMIUM:-chromium}" --headless --no-pdf-header-footer --virtual-time-budget=5000 \
  --print-to-pdf=navod/navod-sestaveni-ulove-vahy.pdf "http://127.0.0.1:$PORT/navod/" 2>/dev/null
ls -la navod/navod-sestaveni-ulove-vahy.pdf
