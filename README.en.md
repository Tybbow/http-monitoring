# HTTP Monitoring

[Français](README.md) · **English**

A self-hosted, real-time HTTP/HTTPS monitoring dashboard.

Every request is broken down phase by phase (**DNS, TCP connection, TLS, server wait, download**): when a site slows down, you can see right away whether the cause is DNS, the network, encryption or the server itself.

> The user interface is in French for now. Labels are short and the screens are visual, so it stays easy to use.

![Domain list](docs/captures/liste.png)

## Why this tool

- **Simple.** One URL, one interval, and you're done. No dozens of options to tune.
- **Detailed.** Each request measures separately:
  - DNS resolution time;
  - TCP connection time;
  - encryption time (TLS handshake);
  - server response time (TTFB, up to the first byte);
  - data download time.

  It also records the HTTP status code, response size, IP address reached, DNS server used and certificate expiry date. When the URL redirects, each phase adds up every step of the redirect, so the phases always add up to the total time.
- **Alerting.** Anyone can subscribe by email to outages of the domains they care about, right from the domain's page.
- **Readable.** URLs are grouped by domain, with four views: list, grid, honeycomb and favicons.
- **Lightweight.** A Go checker and API, PostgreSQL, a Nuxt interface. Everything starts with Docker Compose.

## Features

- HTTP and HTTPS probes using `GET` or `POST`, with custom headers and body.
- Success checked on three criteria: maximum delay, expected HTTP status (any 2xx/3xx by default, or a specific code) and expected text in the response. Expected text lets you monitor a database, for example, through a page that connects to it and replies "OK".
- Requests look like a browser (Chrome, HTTP/2) to avoid 403 or 429 rejections from some sites.
- Choice of DNS server: Cloudflare, Google, the host's own resolver (for internal company names) or an IP address.
- Availability per site (home page) and per URL, median, trimmed mean, p95 and p99.
- Per-phase latency charts, history over 1 h, 6 h, 24 h, 7 days or 30 days.
- Per-phase slowness thresholds, incidents opened and closed automatically.
- Outage alerts by email: anyone can subscribe to the domains they care about (confirmed by email), one email per domain when several URLs go down together, the step where the request got stuck stated in the email, and a warning when a large share of domains goes down at once (likely a problem on the monitoring side).
- Certificate expiry flagged in orange under 30 days, in red under 7.
- "Test" button to try a URL before saving it.
- Measurement export and a JSON API for your own scripts.
- "Favicons" view: one large rectangle with the icon of every site. The favicon is looked up automatically when a URL is added (the sharpest one is kept) and can also be entered by hand.
- Duplicate detection (`www.` included).

| Honeycomb | Favicons |
|---|---|
| ![Honeycomb view](docs/captures/ruche.png) | ![Favicons view](docs/captures/favicons.png) |

| Domain page | URL page |
|---|---|
| ![Domain page, with email alert subscription](docs/captures/domaine.png) | ![URL detail, raw data](docs/captures/url.png) |

## Quick start

You need Docker and Docker Compose.

```sh
git clone https://github.com/Tybbow/http-monitoring.git
cd http-monitoring
cp .env.example .env
docker compose up -d --build
```

Then open <http://localhost:3000> and add your first URL.

The **Documentation** page in the interface explains every indicator, every chart and the API.

## Configuration

Settings live in the `.env` file:

| Variable | Default | Purpose |
|---|---|---|
| `API_KEY` | *(required)* | Key shared between the interface and the API, never sent to the browser. |
| `WEB_PORT` | `3000` | Interface port. |
| `API_PORT` | `8080` | API port. |
| `DNS_SERVER` | `cloudflare` | `cloudflare`, `google`, `systeme` (host resolver) or an IP address (`10.0.0.53`). |
| `POSTGRES_PASSWORD` | `monitoring` | Database password. |
| `DB_MEMORY` | `1g` | PostgreSQL memory; its settings adapt automatically. |
| `CORS_ORIGIN` | `*` | Origin allowed to call the API directly. |
| `SMTP_HOST` | *(empty)* | Mail server for email alerts (OVH: `ssl0.ovh.net`). Empty: no email is sent. |
| `SMTP_PORT` | `465` | `465` (TLS from the start) or `587` (STARTTLS). |
| `SMTP_USER`, `SMTP_PASSWORD` | *(empty)* | Credentials of the sending mailbox. |
| `SMTP_FROM` | `SMTP_USER` | Sender, for example `Monitoring <notification@example.com>`. |
| `PUBLIC_URL` | `http://localhost:3000` | Interface address, used for links in emails. |
| `MAIL_TZ` | `Europe/Paris` | Time zone of the times written in emails. |

## Email alerts

Alerts are sent from an ordinary mailbox. The mail server is configured in `.env` only: the interface has no accounts, so a password typed into a page would be readable by everyone.

1. Create a sending mailbox, for example `notification@example.com`.
2. Add it to `.env` (OVH example):

   ```sh
   SMTP_HOST=ssl0.ovh.net
   SMTP_PORT=465
   SMTP_USER=notification@example.com
   SMTP_PASSWORD=mailbox-password
   SMTP_FROM="Monitoring <notification@example.com>"
   PUBLIC_URL=https://monitoring.example.com
   ```

   `PUBLIC_URL` is the address recipients use to open the interface; it is used for the links in emails.
3. Restart the API and the checker: `docker compose up -d api checker`.
4. Open **Paramètres** (Settings, the gear icon at the top right) and send a test email.

From then on, anyone can subscribe from a domain's page. The address receives nothing until it clicks the confirmation link, and every email contains a link to stop the alerts. The Settings page lists subscribers and can subscribe an address to every domain.

To keep emails out of spam folders, make sure the sender's domain publishes an SPF record and signs its mail with DKIM.

## PostgreSQL tuning

PostgreSQL ignores the memory given to its container: left alone, it keeps its defaults (128 MB of cache), even on a large machine. Here, the [`db/tune.sh`](db/tune.sh) script reads the container's memory at startup and derives the settings from it.

To change the memory, set `DB_MEMORY` in `.env` (`512m`, `1g`, `2g`, `4g`…), then restart the database:

```sh
docker compose up -d db
```

The value feeds `mem_limit` of the `db` service in `docker-compose.yml`:

```yaml
db:
  mem_limit: ${DB_MEMORY:-1g}
  shm_size: 1024mb
```

Settings derived from that memory:

| Parameter | Value | Purpose |
|---|---|---|
| `shared_buffers` | 25 % of memory | PostgreSQL's own cache. |
| `effective_cache_size` | 70 % of memory | Estimate of total cache (OS included), used to choose query plans. |
| `work_mem` | 40 % of memory ÷ 40 connections (4 to 64 MB) | Memory per sort or aggregate: p95 and series computations sort many rows. |
| `maintenance_work_mem` | 1/16 of memory (32 to 512 MB) | Cleanup (`VACUUM`) and index creation. |
| `max_connections` | 40 | API and checker, with headroom. |
| `random_page_cost`, `effective_io_concurrency` | 1.1, 200 | Suited to SSD storage. |
| `wal_compression` | `on` | More compact transaction log. |

To see the values in use:

```sh
docker compose logs db | grep tune.sh
```

The logs show a line like `tune.sh : 1024 Mo -> shared_buffers=256MB …`. Increase the memory if the 7- or 30-day pages get slow with many URLs.

## Architecture

```
browser ──► web (Nuxt, :3000) ──► api (Go, :8080) ──► PostgreSQL 17
                                                         ▲
                                   checker (Go) ─────────┘
                                   polls the URLs, stores the measurements
                                   and sends email alerts
```

- `cmd/checker`: schedules and runs the requests, opens incidents and sends alerts.
- `cmd/api`: JSON API read by the interface.
- `internal/probe`: the phase-by-phase measurement (`net/http` + `httptrace`).
- `internal/mail`: email sending (SMTP, TLS or STARTTLS).
- `web/`: the Nuxt 4 interface.

## Limitations of this version

- **No authentication.** Anyone who can reach the interface sees everything and can add URLs. The tool is meant for an internal network: do not expose it to the Internet as is.
- **Email alerts only**: no Slack, Discord or webhook yet. Slowness is only visible in the interface.
- HTTP probes only: no ping, raw TCP or direct database checks.

## License

[MIT](LICENSE)
