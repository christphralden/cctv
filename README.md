### Self hosted live feed of cctv on your LAN.

```
browser --> Go app (:APP_PORT, auth, SPA, API) --> go2rtc (127.0.0.1 only) --> cameras
```

- Existing drivers: `rtsp`, `onvif`, `xiaomi`
- Single-user login, YAML camera config, secrets kept in `.env`

## Prerequisites

If you are running docker on macOS, enable `host networking` and `kernel networking for UDP`. Some protocol requires it like xiaomi, using default bridge networking will result in stream timing out.
If ur on linux no config changes needed
If ur on windows you should consider changing ur os

Refer to go2rtc github, but xiaomi needs initial authentication with mi account to fetch keys

## Quick start

1. `cp .env.example .env && chmod 600 .env`, then set every value. `SESSION_KEY` must be 16+ random characters.
2. `cp config.example.yaml config.yaml` and edit the cameras.
3. `docker compose up -d --build`, then open `http://<server>:<APP_PORT>` (default 8080).
4. Xiaomi only, once: open `http://127.0.0.1:1984` on the server, choose Add, Xiaomi, and log in. The token is stored in `go2rtc/data/` in plaintext; treat it as a secret.

Both containers use host networking, so ports are host-level: `APP_PORT` 8080, `GO2RTC_API_PORT` 1984, `GO2RTC_RTSP_PORT` 8554, `GO2RTC_WEBRTC_PORT` 8555. go2rtc binds to loopback; only `APP_PORT` is reachable from the LAN.

## Remote access (Tailscale)

On the server, run `scripts/tailscale.sh`. It installs Tailscale with Homebrew if missing, asks you to log in, and publishes the app as the [Tailscale Service](https://tailscale.com/docs/features/tailscale-services) `svc:cctv` at `https://cctv.<tailnet>.ts.net` (change the name with `TS_SERVICE=svc:name`). Each service you add gets its own name, so they don't compete for port 443. `scripts/tailscale.sh --off` removes only this service. The script prints the one-time admin-console steps (define the service, tag the Mac, approve the host). Install Tailscale and log in on the client device too.

To make the app reachable only through Tailscale, set `APP_BIND=127.0.0.1` in `.env` and run `docker compose up -d`. Leave it empty to also allow LAN access. The script prints the one-time admin-console steps (MagicDNS, HTTPS certificates, key expiry).

## Configuration

`config.yaml` lists cameras; each has an `id`, `name`, `strategy` (`rtsp`, `onvif` or `xiaomi`), driver-specific `options` and a `streams` map. Any `${VAR}` is replaced from the environment, and a missing variable stops startup. See `config.example.yaml`.

## Development

```
cd server && go vet ./... && go test ./...
cd web && npm ci && npm run dev    # proxies /api to a Go app on :8080
```
