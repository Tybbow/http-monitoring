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
- **Protected.** Anyone can look; adding, changing or deleting a URL goes through an administration area (secret address and password).
- **Internal or public.** One setting chooses the home page: the domain list (a company tool) or a presentation page for the web.
- **Lightweight.** A Go checker and API, PostgreSQL, a Nuxt interface. Everything starts with Docker Compose.

## Features

- HTTP and HTTPS probes (`GET`, `HEAD`, `POST`, `PUT`, `PATCH`): editable headers, JSON, form or text body, forced IP (like `curl --resolve`, with the right `Host` and certificate name), forced IPv4 or IPv6, ignorable certificate errors for an internal server, authentication through encrypted credentials (Basic, Bearer, header).
- Success checked on: maximum delay, expected HTTP codes (any 2xx/3xx by default, or a list, a class or a range: `200,204`, `2xx`, `200-299`), expected or forbidden text, regular expression, JSON conditions (`$.status == "ok"`) and expected response headers. Expected text lets you monitor a database, for example, through a page that connects to it and replies "OK".
- Requests look like a browser (Chrome, HTTP/2) to avoid 403 or 429 rejections from some sites.
- Choice of DNS server: Cloudflare, Google, the host's own resolver (for internal company names) or an IP address.
- Availability per site (home page) and per URL, median, trimmed mean, p95 and p99.
- Per-phase latency charts, history over 1 h, 6 h, 24 h, 7 days or 30 days, averaged or as raw data (one request, one point).
- **Report** page: two scripts (Python and PowerShell) that fetch every domain and URL with their availability and measurements for yesterday and last month through the API, as CSV files for Power BI, and the steps to build a report from them.
- CSV or JSON export of every request, or of hourly and daily summaries (`precision=hour` or `day`) for periods older than the raw measurements.
- Three-level retention, adjustable: raw measurements for 40 days (enough to export the previous month with `range=last_month`), hourly summaries for 6 months, daily summaries without limit.
- Per-phase slowness thresholds, incidents opened and closed automatically. A URL can also alert when it becomes clearly slower than usual: its usual time (median and spread over the last 7 days) is computed automatically, with no threshold to set.
- Maintenance: a word to enter in "Expected response"; if the response contains it, the URL is in maintenance (no incident, no alert, page kept, shown in the interface).
- Outage alerts by email: anyone can subscribe to the domains they care about (confirmed by email), one email per domain when several URLs go down together, the step where the request got stuck stated in the email, and a warning when a large share of domains goes down at once (likely a problem on the monitoring side).
- Certificate expiry flagged in orange then red, with adjustable thresholds (30 and 7 days by default), and one alert per threshold and per certificate.
- "Test" button to try a URL before saving it.
- Measurement export and a JSON API for your own scripts (reading is open, writing needs the API key).
- Administration area: dashboard, URL management, email alerts, site settings. 8-hour session, rate-limited password attempts.
- Presentation page for a public site, with its search-engine tags (title, description, Open Graph, structured data, `sitemap.xml`).
- "Favicons" view: one large rectangle with the icon of every site. The favicon is looked up automatically when a URL is added (the sharpest one is kept) and can also be entered by hand.
- Duplicate detection (`www.` included).

| Honeycomb | Favicons |
|---|---|
| ![Honeycomb view](docs/captures/ruche.png) | ![Favicons view](docs/captures/favicons.png) |

| Domain page | URL page |
|---|---|
| ![Domain page, with email alert subscription](docs/captures/domaine.png) | ![URL detail, raw data](docs/captures/url.png) |

## Quick start

You need Docker and Docker Compose. The [INSTALL.md](INSTALL.md#english) guide walks through installation step by step, from configuration to going online.

```sh
git clone https://github.com/Tybbow/ntwrkperf.git
cd ntwrkperf
cp .env.example .env     # then fill in API_KEY, ADMIN_PATH and ADMIN_PASSWORD
docker compose up -d --build
```

Then open <http://localhost:3000>. To add a first URL, go to the secret address of the administration area, `http://localhost:3000/<ADMIN_PATH>`, and enter `ADMIN_PASSWORD`.

The **Documentation** page in the interface explains every indicator, every chart and the API.

## Configuration

Settings live in the `.env` file:

| Variable | Default | Purpose |
|---|---|---|
| `API_KEY` | *(required)* | Key shared between the interface and the API, never sent to the browser. Scripts also use it (`X-API-Key` header). |
| `ADMIN_PATH` | *(required)* | Secret address of the administration area (`/<ADMIN_PATH>`): 6 to 40 characters, lowercase letters, digits, `-` and `_`. |
| `ADMIN_PASSWORD` | *(required)* | Administration password: at least 12 characters. |
| `WEB_PORT` | `3000` | Interface port. |
| `WEB_HOST` | `0.0.0.0` | Interface listen address. `127.0.0.1` behind an HTTPS server on the same machine. |
| `API_PORT` | `8080` | API port. |
| `API_HOST` | `127.0.0.1` | API listen address: this machine only by default. |
| `SECRETS_KEY` | *(empty)* | Encrypts the credentials (passwords, tokens) saved in the administration area: at least 16 characters (`openssl rand -base64 32`). Optional until you save a credential; back it up with the `.env` (without it, saved credentials are unreadable). |
| `DNS_SERVER` | `cloudflare` | `cloudflare`, `google`, `systeme` (host resolver) or an IP address (`10.0.0.53`). A comma-separated list adds up to two fallback servers (`systeme,cloudflare`): they are only used when the primary does not answer, never for a name that does not exist. Also adjustable in the administration area. |
| `POSTGRES_PASSWORD` | *(required)* | Database password, set on the database's first start. A database created before 1.8.3 with the old default password: `POSTGRES_PASSWORD=monitoring`. |
| `DB_MEMORY` | `1g` | PostgreSQL memory; its settings adapt automatically. |
| `CORS_ORIGIN` | `*` | Origin allowed to call the API directly. |
| `SMTP_HOST` | *(empty)* | Mail server for email alerts (OVH: `ssl0.ovh.net`). Empty: no email is sent. These `SMTP_*`, `PUBLIC_URL` and `MAIL_TZ` settings apply as long as nothing is saved in the administration area. |
| `SMTP_PORT` | `465` | `465` (TLS from the start) or `587` (STARTTLS). |
| `SMTP_USER`, `SMTP_PASSWORD` | *(empty)* | Credentials of the sending mailbox. |
| `SMTP_FROM` | `SMTP_USER` | Sender, for example `ntwrkperf <notification@example.com>`. |
| `PUBLIC_URL` | `http://localhost:3000` | Site address: links in emails, search-engine tags, `sitemap.xml`. |
| `MAIL_TZ` | `Europe/Paris` | Time zone of the times written in emails. |

## Email alerts

Alerts are sent from an ordinary mailbox. The mail server is set in the administration area, **Settings > Notifications > Sending emails**: server, port, login, password, sender, with a test button that tries the form's values before saving them. The password is encrypted in the database with `SECRETS_KEY` and is never shown again; changes apply within seconds, with no restart. While nothing is saved there, the variables of the `.env` file apply, and "Revenir au .env" (back to .env) removes the administration setting.

1. Create a sending mailbox, for example `notification@example.com`.
2. Enter it in the administration area, or in `.env` (OVH example):

   ```sh
   SMTP_HOST=ssl0.ovh.net
   SMTP_PORT=465
   SMTP_USER=notification@example.com
   SMTP_PASSWORD=mailbox-password
   SMTP_FROM="ntwrkperf <notification@example.com>"
   PUBLIC_URL=https://monitoring.example.com
   ```

   `PUBLIC_URL` is the address recipients use to open the interface; it is used for the links in emails.
3. With `.env`, restart the API and the checker: `docker compose up -d api checker`.
4. Open the administration area, **Paramètres > Notifications > Envoi des mails** (Settings > Notifications > Mail sending), and send a test email.

From then on, anyone can subscribe from a domain's page. The address receives nothing until it clicks the confirmation link, and every email contains a link to stop the alerts. The administration's email alerts page lists subscribers and can subscribe an address to every domain.

To keep emails out of spam folders, make sure the sender's domain publishes an SPF record and signs its mail with DKIM.

## Outages, slowness, certificates and domain names

Every URL has two checkboxes in **URL surveillées** (monitored URLs): **Panne** (outage: the URL stops answering) and **Lenteur** (slowness: it answers, but too slowly). The checkboxes at the top of the list set them for every displayed URL at once (search and filter included). The same settings are in the URL's form, and their defaults in **Settings > Valeurs par défaut**.

- **Slowness**: beyond the thresholds set on the URL per phase. With no Total threshold, the URL is compared to its usual time: median and spread of its successful requests over the last 7 days, recomputed every hour, with no alert before 24 hours of measurements. In **Settings > Notifications > Alertes**, the *sensitivity* (3 usual spreads by default) and the *minimum gap* (300 ms) tune the trigger.
- **Certificate**: one alert when it goes under the orange threshold, one under the red threshold (30 and 7 days by default, adjustable in the same place, and the colours in the interface). A renewed certificate starts over.
- **Domain name**: one alert when the domain name approaches its end (30 and 7 days by default). The end date is read once a day from the registry's public directory (RDAP): only the domain name is sent to it, and the alert can be turned off in **Settings > Notifications > Alerts**. Some extensions do not publish this date. It shows on the domain page.
- **Maintenance**: in the URL form's "Expected response", a word that appears on the maintenance page. If the response contains it, whatever the status code, there is no incident and no alert, and the received page is kept.

## Monitoring reliability

- **"My network is down" guard**: when a measurement fails, the checker checks that it can still reach the Internet (a TCP connection to 1.1.1.1, 8.8.8.8 and 9.9.9.9, or your own addresses). If it cannot, its own connection is down, not your sites: the measurement is ignored, with no incident or alert, instead of declaring every site down. It only applies once those addresses have answered at least once, so an installation without Internet access keeps all its alerts. Adjustable in **Settings > Notifications > Alerts**. If the interruption lasts more than 2 minutes, the API warns (same addresses and connectors as for the heartbeat), then again when the network is back, with its duration.
- **Checker heartbeat**: the checker writes a heartbeat every 15 seconds. With no news for 3 minutes, the API warns by email (addresses set on the same page) and through the connectors that follow every domain, then once more when it resumes. **Settings > System and security > Version and status** shows its state.

## Alert connectors

Outages and recoveries can also go to a messaging service, with no mail server: **webhook** (a JSON POST, with an optional HMAC signature, for a monitoring tool or a script), **Slack**, **Discord**, **Microsoft Teams** ("Workflows" flow), **Telegram** and **ntfy**.

In the administration area, **Settings > Notifications > Connecteurs**: add a connector, choose all domains or only some, and the **Tester** (Test) button sends a real message before you save. The webhook address and tokens are encrypted in the database with `SECRETS_KEY` (the same key as the credentials: without it, a connector cannot be saved) and are never shown again. A message groups the URLs of one domain, like the email does. A failed delivery is retried (from 30 seconds up to 15 minutes) for 24 hours, and never arrives twice.

A webhook receives:

```json
{"source": "ntwrkperf", "status": "down", "title": "Panne : exemple.fr", "text": "…", "link": "https://…/monitors/…",
 "mass": false, "sent_at": "2026-12-07T20:05:36Z",
 "alerts": [{"event": "down", "domain": "exemple.fr", "monitor_id": "JQnOb8zykC", "name": "Accueil",
             "url": "https://exemple.fr/", "cause": "timeout", "started_at": "…"}]}
```

`status` is `down`, `resolved` or `test`. With a signing key, the `X-Ntwrkperf-Signature: sha256=…` header carries the HMAC-SHA256 of the body.

## Administration area

The administration area is at `/<ADMIN_PATH>`. That address is linked from no page, is not in `robots.txt`, and any other address gets a 404: a first protection, on top of the password.

![Administration settings, grouped by theme](docs/captures/parametres.png)

- **Dashboard**: domains, active or paused URLs, requests, open incidents, subscribers, database size. A banner warns when the checker stops answering.
- **Monitored URLs**: add, edit, pause, delete. Each URL has its **Outage** and **Slowness** checkboxes, with a "check all" box at the top of each column. Public pages have no write button at all.
- **Settings**: the summary above, one block per theme, then one page per setting with its help on the right and the menu of every theme on the left. What you can do there:
  - *Monitoring*: **credentials** (Basic, Bearer or custom header, picked in each URL's form, values encrypted in the database with AES-256-GCM and `SECRETS_KEY`, never shown again, and changing a value updates every URL that uses it), the **defaults** for adding a URL (frequency, timeout, redirects, alerts) and **DNS resolution** (a primary server and up to two fallbacks, chosen here: they override `DNS_SERVER` without a restart).
  - *Notifications*: **alerts** (slowness sensitivity, certificates, domain names, the checker network guard, addresses warned when the checker stops), **sending emails** (SMTP server and test email), **connectors** (webhook, Slack, Discord, Teams, Telegram, ntfy) and **subscribers** (who receives what).
  - *Public site*: the Public or Internal **mode** (see below), the **public address** and search-engine settings.
  - *Data*: the **database** (size of each table, three-level retention of measurements) and **kept pages** (how long the page of a successful request is kept).
  - *System and security*: administration **access**, **keys** (presence only, never the value), **version** and checker state (last heartbeat, network).

  Settings that come from `.env` are shown read-only. The others apply within seconds, without a restart.

Sign-in uses `ADMIN_PASSWORD` alone. After 5 wrong attempts it is blocked for a quarter of an hour. The session lasts 8 hours (`HttpOnly`, `SameSite=Strict` cookie, limited to the administration area); changing `ADMIN_PASSWORD` or `API_KEY` closes every session. Writes are only accepted from the site's own pages (an `Origin` check on top of the cookie).

**Scripts** use the API key in the `X-API-Key` header, at the same address as the interface:

```sh
curl -X POST http://localhost:3000/api/monitors \
  -H "X-API-Key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/", "name": "Home"}'
```

Identifiers (`id`, `domain_id`, `monitor_id`…) are 10-character strings (`JQnOb8zykC`), not numbers: they cannot be guessed or enumerated. Reading public data needs no key. Subscriber addresses, the mail configuration and the request settings of URLs (headers, body, forced IP, credential, response checks) are only returned with the key.

## Public or internal

The **Page d'accueil** (home page) setting in the administration's Settings chooses what visitors see:

- **Internal** (default): `/` is the domain list, with no presentation page. The site asks search engines not to index it.
- **Public**: `/` is a presentation page, with its search-engine tags and a `sitemap.xml` (the presentation, the list, the documentation, the incidents and each domain's page, not the URL pages); the domain list moves to `/domaines`. The footer is the full one (description, views, resources) and links to the legal pages (legal notice, privacy, terms of use) written in French for a French site. Their content (publisher, contact, host) is in `web/app/utils/legal.ts`: replace it with your own and have the texts reviewed for your situation. In internal mode the footer stays a single line.

## Going online

The administration password must never travel in clear text: on the Internet, put an HTTPS server in front of the interface. With nginx (the certificate comes from Let's Encrypt, for example with `certbot --nginx`):

```nginx
server {
    listen 443 ssl;
    server_name monitoring.example.com;
    # ssl_certificate and ssl_certificate_key: see certbot

    gzip on;                 # the interface does not compress its own responses
    gzip_vary on;
    gzip_types text/css application/javascript application/json application/xml image/svg+xml;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

The three `proxy_set_header` lines matter: `X-Forwarded-Proto` makes the session cookie `Secure`, `X-Forwarded-For` gives the visitor's real address to the password attempt limit (only its last value counts, and only when the connection comes from a local or private address: a visitor who writes this header themselves does not change address), and `Host` allows the origin check on writes. With Caddy, `encode zstd gzip` and `reverse_proxy 127.0.0.1:3000` are enough.

In `.env`: `WEB_HOST=127.0.0.1` (the interface only listens on the machine), `PUBLIC_URL=https://monitoring.example.com`, and a long `ADMIN_PASSWORD`. The API already listens on the machine only (`API_HOST`), and so does the database.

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

- **A single administrator.** One password opens the administration area: no accounts or roles. Anyone who can reach the site can look at it; on the Internet, put it behind HTTPS (see "Going online").
- **Alerts**: outages, slowness (a per-URL checkbox, off by default), certificate and domain name expiry, by email and to connectors (webhook, Slack, Discord, Teams, Telegram, ntfy). No ping, TCP or multi-DNS comparison.
- HTTP probes only: no ping, raw TCP or direct database checks.

## License

Copyright (C) 2026 Tybbow. Released under the [GNU AGPL 3.0](LICENSE).

You may use ntwrkperf, install it at home or in a company, modify it and redistribute it. If you distribute a modified version, or offer it to other people as an online service, you must publish its complete source code under the same license and state what you changed. Versions published up to and including 1.6.3 remain under the MIT license.

The name "ntwrkperf" and its logo are not covered by the license: a modified version must use another name.
