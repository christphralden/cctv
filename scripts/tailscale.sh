#!/usr/bin/env bash
# Install Tailscale (macOS, Homebrew) and publish the CCTV app as a Tailscale Service
# (https://<TS_SERVICE name>.<tailnet>.ts.net), tailnet only. Other services on this Mac are untouched.
# Idempotent: safe to re-run. Usage: [TS_SERVICE=svc:cctv] scripts/tailscale.sh [--off]
set -euo pipefail

cd "$(dirname "$0")/.."

SVC="${TS_SERVICE:-svc:cctv}"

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
  "$TS" serve --service="$SVC" --https=443 off
  echo "$SVC is no longer served (other services untouched)."
  exit 0
fi

if ! "$TS" status >/dev/null 2>&1; then
  echo "Tailscale is not logged in. Approve the login in the browser, then re-run this script."
  "$TS" up || true
  exit 1
fi

PORT="$(grep -E '^APP_PORT=' .env 2>/dev/null | tail -1 | cut -d= -f2 || true)"
PORT="${PORT:-8080}"

# Remove our old node-level rule (pre-Services setup); no-op if absent. Other rules stay.
"$TS" serve --https=443 off >/dev/null 2>&1 || true

# Needs: Service defined in the admin console and this Mac tagged (see notes below).
"$TS" serve --service="$SVC" --bg --https=443 "http://127.0.0.1:${PORT}"

"$TS" serve status
cat <<MSG

Done. Open https://${SVC#svc:}.<tailnet>.ts.net from any device on your tailnet.
One-time steps this script cannot do:
  - Admin console, Access controls: define a tag (e.g. tag:cctv) in tagOwners; optionally add an
    autoApprovers entry: "svc:${SVC#svc:}": ["tag:cctv"].
  - Admin console, Services: Define a Service named ${SVC#svc:} with endpoint tcp:443.
  - Tag this Mac (a tagged device cannot be a user device): tailscale up --advertise-tags=tag:cctv
  - Admin console, Services: approve this host (unless autoApprovers covers it).
  - Admin console: enable MagicDNS and HTTPS Certificates; disable key expiry for this Mac.
  - Tailscale menu bar app: enable "Start at login".
  - For tailnet-only access, set APP_BIND=127.0.0.1 in .env and run: docker compose up -d
MSG
