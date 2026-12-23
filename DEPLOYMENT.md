# The Vagabond — 24/7 Production Deployment Guide

The Vagabond ships as a single self-contained binary (`cmd/bot`) that runs:
1. The Telegram Bot (`telebot.v3`)
2. The PostgreSQL-backed Tick Engine (protected by a PostgreSQL advisory lock `88421001` so multiple replicas never double-tick)
3. The REST + SSE API (`internal/api`)
4. The embedded Telegram Mini App & Web Client (`web/` compiled into `internal/api/dist`)

---

## Option 1: Fly.io (Recommended Always-On Container)

```bash
fly launch --no-deploy
fly secrets set TELEGRAM_TOKEN="..." DATABASE_URL="postgres://..." ADMIN_IDS="123456"
fly deploy
```

`fly.toml` is preconfigured with `auto_stop_machines = "off"` and `min_machines_running = 1` so the tick engine runs 24/7 without sleeping, and `/healthz` is monitored every 30s.

---

## Option 2: Railway

1. Connect this GitHub repository to Railway.
2. Railway automatically reads `railway.toml` and builds `Dockerfile`.
3. Add environment variables: `TELEGRAM_TOKEN`, `DATABASE_URL` (use Railway Postgres or Supabase), `GAME_TICK_SECONDS=60`, `ADMIN_IDS`.

---

## Option 3: VPS (Hetzner / DigitalOcean) with Docker Compose

```bash
cp .env.example .env
# Set TELEGRAM_TOKEN and POSTGRES_PASSWORD in .env
docker compose up -d --build
```

---

## Endpoints for Monitoring & Telegram Mini App

- `GET /healthz` — Liveness probe (`200 SYSTEM OPERATIONAL`)
- `GET /readyz` — Readiness JSON (DB ping, tick status, active season, SSE clients)
- `GET /metrics` — Prometheus-compatible metrics
- `GET /` — Telegram Mini App & Web Client (configure this HTTPS URL in `@BotFather` under Menu Button / Web App)
- `GET /api/v1/events` — Server-Sent Events stream for real-time tick updates
