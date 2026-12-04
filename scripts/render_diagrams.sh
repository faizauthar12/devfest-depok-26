#!/bin/sh
# Renders every mermaid block in documents/architecture.md to a PNG in documents/architecture/.
# Needs bun and a Chrome binary: CHROME_PATH=/path/to/chrome scripts/render_diagrams.sh
set -eu
cd "$(dirname "$0")/.."
: "${CHROME_PATH:?set CHROME_PATH to a Chrome or Chromium binary}"
out=documents/architecture
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"

# One .mmd file per block, named after its "## N. Title" heading.
awk -v dir="$tmp" '
  /^## [0-9]+\. / { n=$2; sub(/\./,"",n); t=$0; sub(/^## [0-9]+\. /,"",t); t=tolower(t); gsub(/[^a-z0-9]+/,"-",t); sub(/-$/,"",t); name=n "-" t }
  /^```mermaid/   { f=dir "/" name ".mmd"; next }
  /^```/          { f=""; next }
  f != ""         { print > f }
' documents/architecture.md

printf '{"executablePath":"%s","args":["--no-sandbox"]}\n' "$CHROME_PATH" > "$tmp/puppeteer.json"
# A white halo behind sequence diagram text, so a lifeline never strikes through a label.
cat > "$tmp/mermaid.json" <<'JSON'
{"themeCSS": ".messageText, .loopText, .labelText { paint-order: stroke; stroke: #fff; stroke-width: 16px; stroke-linejoin: round; }", "sequence": {"messageMargin": 46, "boxMargin": 14}}
JSON
for f in "$tmp"/*.mmd; do
  name=$(basename "$f" .mmd)
  # Scale 3 keeps text sharp on a projector; white background suits any slide theme.
  PUPPETEER_SKIP_DOWNLOAD=1 bunx @mermaid-js/mermaid-cli -i "$f" -o "$out/$name.png" -b white -s 3 -p "$tmp/puppeteer.json" -c "$tmp/mermaid.json" -q
  echo "$out/$name.png"
done
