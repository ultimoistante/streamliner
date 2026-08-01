# Streamliner

A simplified, self-hosted IPTV stream manager — import M3U/M3U8 sources, build a custom channel list, and expose it as a clean M3U playlist.

Directly inspired by **Dispatcharr** (**https://github.com/Dispatcharr/Dispatcharr**), but designed to be very lightweight, and just handle M3U channels list, and nothing else.
Written using IA assistance.

## Features

- **Import sources** — load streams from remote M3U/M3U8 URLs or uploaded files
- **Auto-refresh** — schedule periodic source re-fetching via hourly interval or custom cron expression, with per-source User-Agent override
- **Browse streams** — search and filter all imported streams by name or group, with configurable page size
- **Manage channels** — create, edit and reorder channels, each backed by a picked stream
- **M3U output** — `GET /output/m3u` returns your channel list as a standard M3U playlist
- **HLS video player** — floating overlay player with HLS support (via hls.js) and native fallback, accessible from streams, channels and source preview
- **Light / dark theme** — toggle in the sidebar; preference is persisted in `localStorage`
- **Authentication** — first-run setup wizard creates an admin account; all API routes are protected by session tokens; "Remember me" persists the session across browser restarts
- **Backup & restore** — export all sources, streams and channels as a ZIP archive; restore from a previously downloaded backup (credentials are never included)
- **Factory reset** — `make reset` wipes the database and uploads directory after confirmation


## Screenshots

<div align="center">
  <img src="docs/images/channels.jpg" alt="Channels" width="750"/>
  <img src="docs/images/channels-dark_mode.jpg" alt="Channels (dark mode)" width="750"/>
</div>

## Stack

| Layer | Tech |
|-------|------|
| Backend | Go + Gin + GORM |
| Database | SQLite (pure Go, no CGO) |
| Frontend | SvelteKit + Svelte 4 + Tailwind CSS 3 |
| UI style | shadcn-inspired components |
| Video | hls.js |
| Scheduling | robfig/cron v3 |

## Quick start

### Prerequisites

- Go 1.22+
- Node.js 20+ / npm

### Install dependencies

```bash
make install
```

### Development

Run the backend (`:8080`) and frontend dev server (`:5173`) concurrently:

```bash
make dev
```

Open **http://localhost:5173** — API calls are proxied to the Go backend.

### Production build

Build the frontend and embed it into a single Go binary:

```bash
make build
./bin/streamliner        # serves everything on :8080
```

On first visit you will be prompted to create an admin username and password.

### Factory reset

Wipes the database and the `uploads/` directory (asks for confirmation):

```bash
make reset
```

### Running as a service

After `make build`, install Streamliner as a background service that starts on boot.

**Debian / Ubuntu (systemd):**

```bash
sudo scripts/service-debian.sh install   # writes /etc/systemd/system/streamliner.service
sudo scripts/service-debian.sh enable    # start on boot
sudo scripts/service-debian.sh start
scripts/service-debian.sh status
sudo scripts/service-debian.sh stop
sudo scripts/service-debian.sh disable
sudo scripts/service-debian.sh uninstall
```

**Alpine Linux (OpenRC):**

```bash
sudo scripts/service-alpine.sh install   # writes /etc/init.d/streamliner
sudo scripts/service-alpine.sh enable    # start on boot
sudo scripts/service-alpine.sh start
scripts/service-alpine.sh status
sudo scripts/service-alpine.sh stop
sudo scripts/service-alpine.sh disable
sudo scripts/service-alpine.sh uninstall
```

Both scripts accept the same environment overrides: `STREAMLINER_BIN` (default `bin/streamliner`), `STREAMLINER_USER` (default `root`), `LISTEN_ADDR` (default `:8080`), `DATABASE_PATH` (default `streamliner.db`). Example, running as a dedicated `streamliner` user on a custom port:

```bash
sudo STREAMLINER_USER=streamliner LISTEN_ADDR=:9000 scripts/service-debian.sh install
```

## API reference

### Authentication

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/auth/status` | Check whether setup has been completed |
| `POST` | `/api/auth/setup` | Create the initial admin account `{username, password}` |
| `POST` | `/api/auth/login` | Log in `{username, password}` → `{token, username}` |
| `POST` | `/api/auth/logout` | Invalidate the current session token |

All routes below require the header `Authorization: Bearer <token>`.

### Sources

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/sources` | List all sources |
| `POST` | `/api/sources` | Add source (JSON `{name,url,user_agent,refresh_interval_hours,refresh_cron}` or multipart `file+name`) |
| `PUT` | `/api/sources/:id` | Update source settings |
| `DELETE` | `/api/sources/:id` | Delete source and its streams |
| `POST` | `/api/sources/:id/refresh` | Re-fetch/re-parse source immediately |

### Streams

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/streams` | Paginated stream list (`page`, `limit`, `search`, `group`, `source_id`) |
| `GET` | `/api/streams/groups` | All unique group names |

### Channels

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/channels` | List all channels |
| `POST` | `/api/channels` | Create channel |
| `PUT` | `/api/channels/:id` | Update channel |
| `DELETE` | `/api/channels/:id` | Delete channel |

### Backup & restore

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/backup` | Download a ZIP backup of all data |
| `POST` | `/api/restore` | Restore from a ZIP backup (`multipart/form-data`, field `file`) |

### Output

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/output/m3u` | Download M3U playlist of your channels |

## Configuration

| Environment variable | Default | Description |
|----------------------|---------|-------------|
| `LISTEN_ADDR` | `:8080` | TCP address to listen on |
| `DATABASE_PATH` | `streamliner.db` | Path to the SQLite database file |

## Backup format

The ZIP archive contains four JSON files:

| File | Contents |
|------|----------|
| `manifest.json` | Version number and creation timestamp |
| `sources.json` | All sources (without credentials) |
| `streams.json` | All streams with source references |
| `channels.json` | All channels with stream references |

IDs are remapped automatically on restore, so backups are portable across fresh installs.

## Project structure

```
streamliner/
├── main.go                      # Entry point, embeds frontend/dist
├── go.mod
├── Makefile
├── scripts/
│   ├── reset.sh                 # Factory reset helper
│   ├── service-debian.sh        # systemd service install/start/stop/status/enable
│   └── service-alpine.sh        # OpenRC service install/start/stop/status/enable
├── internal/
│   ├── api/                     # HTTP handlers
│   │   ├── auth.go              # Setup / login / logout
│   │   ├── backup.go            # Backup & restore (ZIP)
│   │   ├── channels.go
│   │   ├── middleware.go        # Auth middleware
│   │   ├── output.go            # M3U playlist output
│   │   ├── router.go
│   │   ├── scheduler.go         # Background cron scheduler
│   │   └── sources.go
│   ├── database/                # SQLite initialisation
│   ├── models/                  # GORM models
│   └── m3u/                     # M3U/M3U8 parser
├── frontend/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── api.ts           # Typed API client (auto-attaches auth header)
│   │   │   ├── types.ts         # Shared TypeScript types
│   │   │   ├── utils.ts         # Class-name helper (cn)
│   │   │   ├── stores/
│   │   │   │   ├── auth.ts      # Session token store
│   │   │   │   ├── player.ts    # Floating video player store
│   │   │   │   └── toast.ts     # Toast notification store
│   │   │   └── components/ui/   # shadcn-style UI components
│   │   └── routes/              # SvelteKit pages
│   └── dist/                    # Built output (embedded by Go)
└── uploads/                     # Uploaded M3U files
```

