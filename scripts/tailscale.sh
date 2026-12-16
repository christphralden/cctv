#!/usr/bin/env bash
# Install Tailscale (macOS, Homebrew) and expose the CCTV app to your tailnet only, over HTTPS.
# Idempotent: safe to re-run. Usage: scripts/tailscale.sh [--off]
set -euo pipefail

cd "$(dirname "$0")/.."

[[ "$(uname)" == "Darwin" ]] || { echo "macOS only (Linux: install tailscale, then run the 'serve' line below)"; exit 1; }

APP_CLI=/Applications/Tailscale.app/Contents/MacOS/Tailscale
find_cli() {
  if command -v tailscale >/dev/null 2>&1; then command -v tailscale
  elif [[ -x "$APP_CLI" ]]; then echo "$APP_CLI"
  fi
}

TS="$(find_cli || true)"
if [[ -z "$TS" ]]; then
  command -v brew >/dev/null 2>&1 || { echo "Homebrew is required: https://brew.sh"; exit 1; }
  echo "Installing Tailscale (brew install --cask tailscale)..."
  brew install --cask tailscale
  open -a Tailscale
  TS="$(find_cli || true)"
  [[ -n "$TS" ]] || { echo "Tailscale installed but its CLI was not found; open the app once and re-run."; exit 1; }
fi

if [[ "${1:-}" == "--off" ]]; then
  "$TS" serve reset
  echo "tailscale serve is off."
  exit 0
fi

if ! "$TS" status >/dev/null 2>&1; then
  echo "Tailscale is not logged in. Approve the login in the browser, then re-run this script."
  "$TS" up || true
  exit 1
fi

PORT="$(grep -E '^APP_PORT=' .env 2>/dev/null | tail -1 | cut -d= -f2 || true)"
PORT="${PORT:-8080}"

"$TS" serve --bg --https=443 "http://127.0.0.1:${PORT}"

# Never public: refuse (and undo) if Funnel is on.
if "$TS" serve status 2>&1 | grep -qi 'funnel on'; then
  "$TS" serve reset
  echo "Funnel makes this public; refusing. Serve was reset."
  exit 1
fi

"$TS" serve status
cat <<MSG

Done. Open the https://<name>.<tailnet>.ts.net URL above from any device on your tailnet.
One-time steps this script cannot do:
  - Tailscale admin console: enable MagicDNS and HTTPS Certificates.
  - Admin console, Machines: disable key expiry for this Mac.
  - Tailscale menu bar app: enable "Start at login".
  - For tailnet-only access, set APP_BIND=127.0.0.1 in .env and run: docker compose up -d
MSG
