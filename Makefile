.PHONY: all build build-frontend build-backend dev dev-backend dev-frontend clean install

# ── Build ─────────────────────────────────────────────────────────────────────

all: build

## Build the production binary (frontend must be built first)
build: build-frontend build-backend

## Build only the SvelteKit frontend to frontend/dist/
build-frontend:
	@echo "→ Building frontend…"
	cd frontend && npm run build

## Build only the Go backend binary (embeds frontend/dist/)
build-backend:
	@echo "→ Building backend…"
	mkdir -p bin
	go build -o bin/streamliner .

# ── Install dependencies ──────────────────────────────────────────────────────

## Install all dependencies (Go modules + npm packages)
install: install-backend install-frontend

install-backend:
	@echo "→ Installing Go dependencies…"
	go mod download

install-frontend:
	@echo "→ Installing npm dependencies…"
	cd frontend && npm install

# ── Development ───────────────────────────────────────────────────────────────

## Run backend and frontend dev servers concurrently
dev:
	@echo "→ Starting dev servers (backend :8080, frontend :5173)…"
	$(MAKE) -j2 dev-backend dev-frontend

## Run only the Go backend in development mode
dev-backend:
	go run .

## Run only the Vite frontend dev server (proxies /api to :8080)
dev-frontend:
	cd frontend && npm run dev

# ── Run production binary ─────────────────────────────────────────────────────

## Run the built binary
run: build
	./bin/streamliner

# ── Clean ─────────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/ frontend/dist/ frontend/node_modules/ frontend/.svelte-kit/
	rm -f streamliner.db

## Interactively wipe the database and uploads to restore factory state
reset:
	@bash scripts/reset.sh
