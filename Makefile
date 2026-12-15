.DEFAULT_GOAL := help

# Local secrets/configuration are optional. `make` also reads variables from
# the invoking shell, so CI can provide these without a local secrets file.
-include $(HOME)/.config/secrets/calohub/.env
# Only the local URL reaches commands (server-local-run needs it). The Supabase
# URL is never exported: the API falls back to SUPABASE_DATABASE_URL when
# DATABASE_URL is empty, and only the *-supabase targets may use it.
export DATABASE_URL
unexport SUPABASE_DATABASE_URL

# Override these on the command line when using a different setup, e.g.
# `make migrate-up MIGRATIONS_DIR=server/migrations GOOSE=goose`.
GOOSE ?= goose
DB_DRIVER ?= postgres
MIGRATIONS_DIR ?= server/migrations
DB_URL ?= $(if $(strip $(DATABASE_URL)),$(DATABASE_URL),$(GOOSE_DBSTRING))
SUPABASE_DB_URL ?= $(SUPABASE_DATABASE_URL)
GO_VERSION_PACKAGE := ./...
SERVER_BINARY ?= dist/calo-hub

.PHONY: help server-local-run client-local-run client-install \
	compose compose-build compose-logs compose-ps down \
	migrate-create migrate-create-go migrate-up migrate-up-by-one migrate-up-to migrate-down \
	migrate-down-to migrate-down-all migrate-redo migrate-reset migrate-status \
	migrate-version migrate-validate migrate-fix install-goose \
	migrate-status-supabase migrate-up-supabase migrate-down-supabase \
	user-create user-passwd user-disable user-enable user-list \
	test test-race test-cover vet fmt fmt-check client-lint lint check \
	build build-server build-client clean

## Show the available development, build, test, and migration targets.
help:
	@echo 'Calo Hub development targets:'
	@echo '  server-local-run       Run the Go API locally (requires DATABASE_URL)'
	@echo '  client-local-run       Run the Next.js development server'
	@echo '  client-install         Install frontend npm dependencies'
	@echo '  compose                Build and start local Docker Compose services'
	@echo '  compose-build          Build Compose images without starting services'
	@echo '  compose-logs           Follow Compose service logs'
	@echo '  compose-ps             Show Compose service status'
	@echo '  down                   Stop Compose services'
	@echo '  migrate-create         Create SQL migration (use name=description)'
	@echo '  migrate-create-go      Create Go migration (use name=description)'
	@echo '  migrate-up             Apply all pending migrations (local DB)'
	@echo '  migrate-up-by-one      Apply the next pending migration'
	@echo '  migrate-up-to          Apply migrations through version (use version=N)'
	@echo '  migrate-down           Roll back the most recent migration (local DB)'
	@echo '  migrate-down-to        Roll back to version (use version=N)'
	@echo '  migrate-down-all       Roll back all migrations (destructive)'
	@echo '  migrate-redo           Re-run the most recent migration'
	@echo '  migrate-reset          Roll back and re-apply all migrations (destructive)'
	@echo '  migrate-status         Show applied and pending migrations'
	@echo '  migrate-version        Print the current database migration version'
	@echo '  migrate-validate       Validate migration files without changing the database'
	@echo '  migrate-fix            Renumber migration files to remove gaps'
	@echo '  migrate-status-supabase  Show Supabase migration status (read-only)'
	@echo '  migrate-up-supabase      Apply pending migrations to Supabase (asks to confirm)'
	@echo '  migrate-down-supabase    Roll back the latest Supabase migration (asks to confirm)'
	@echo '  install-goose          Install the pinned Goose CLI with go install'
	@echo '  user-create            Create a login (username=... [name="Display Name"]; prompts for password)'
	@echo '  user-passwd            Set a new password (username=...); signs out existing sessions'
	@echo '  user-disable           Block a login (username=...); signs out existing sessions'
	@echo '  user-enable            Allow a disabled login again (username=...)'
	@echo '  user-list              List accounts'
	@echo '  test / test-race       Run backend tests, optionally with the race detector'
	@echo '  test-cover             Run backend tests with coverage summary'
	@echo '  vet / client-lint      Run Go vet / frontend ESLint'
	@echo '  fmt / fmt-check        Format Go files / check Go formatting'
	@echo '  build                  Build Go API and Next.js frontend'
	@echo '  build-server           Build Go API binary to $(SERVER_BINARY)'
	@echo '  build-client           Build the Next.js frontend'
	@echo '  clean                  Remove generated Go build output'
	@echo ''
	@echo 'Migration connections: migrate-* use DATABASE_URL (or GOOSE_DBSTRING), local only;'
	@echo 'migrate-*-supabase use SUPABASE_DATABASE_URL. Pass CONFIRM=supabase to skip the prompt.'
	@echo 'Goose CLI: $(GOOSE); migration directory: $(MIGRATIONS_DIR).'

## Run the API using the current shell environment and local Go modules.
server-local-run:
	cd server && go run ./cmd/app

## Start the frontend in Next.js development mode.
client-local-run:
	cd client && npm run dev

## Install frontend dependencies from package-lock.json.
client-install:
	cd client && npm install

## start the local database container.
compose:
	docker compose up -d

## Build the images declared by docker-compose.yml without starting containers.
compose-build:
	docker compose build

## Follow logs from all local Compose services.
compose-logs:
	docker compose logs -f

## Display local Compose service/container status.
compose-ps:
	docker compose ps

## Stop and remove local Compose containers and networks (keeps named volumes).
down:
	docker compose down

# Migration targets are split by database so a local command can never touch
# Supabase:
#   migrate-*           local database only: DATABASE_URL (or GOOSE_DBSTRING)
#   migrate-*-supabase  Supabase only: SUPABASE_DATABASE_URL; up/down ask for a
#                       typed confirmation (CONFIRM=supabase skips it in scripts)
# Goose commands are silenced with @ so database URLs are never echoed.

# Goose treats GOOSE_DRIVER/GOOSE_DBSTRING in the environment as the whole
# connection and stops accepting them as arguments, so clear them and always
# use the URL passed explicitly below.
GOOSE_RUN = env -u GOOSE_DRIVER -u GOOSE_DBSTRING -u GOOSE_MIGRATION_DIR $(GOOSE) -dir "$(MIGRATIONS_DIR)"

# Refuse a local target without a local URL, or with one that points at Supabase.
define require-local-db
@test -n "$(strip $(DB_URL))" || { echo 'Set DATABASE_URL (local Compose DB) or GOOSE_DBSTRING before running migrations.' >&2; exit 2; }
@test "$(DB_URL)" != "$(SUPABASE_DB_URL)" || { echo 'DATABASE_URL equals SUPABASE_DATABASE_URL; refusing to run a local migration target.' >&2; exit 2; }
@case "$(DB_URL)" in *supabase*) echo 'DATABASE_URL points at Supabase; refusing to run a local migration target.' >&2; exit 2;; esac
endef

# Require SUPABASE_DATABASE_URL before any Supabase target.
define require-supabase-db
@test -n "$(strip $(SUPABASE_DB_URL))" || { echo 'Set SUPABASE_DATABASE_URL before running Supabase migrations.' >&2; exit 2; }
endef

# Ask for a typed confirmation before a Supabase write; $(1) is the goose command.
define confirm-supabase
$(require-supabase-db)
@test "$(CONFIRM)" = supabase || { printf 'About to run goose $(1) against SUPABASE. Type "supabase" to continue: ' >&2; read answer && test "$$answer" = supabase; } || { echo 'Aborted; nothing was run against Supabase.' >&2; exit 1; }
endef

## Create a timestamped SQL migration; provide the suffix with `name=...`.
migrate-create:
	@test -n "$(strip $(name))" || { echo 'Usage: make migrate-create name=add_products' >&2; exit 2; }
	@$(GOOSE_RUN) create "$(name)" sql

## Create a timestamped Go migration; provide the suffix with `name=...`.
migrate-create-go:
	@test -n "$(strip $(name))" || { echo 'Usage: make migrate-create-go name=backfill_products' >&2; exit 2; }
	@$(GOOSE_RUN) create "$(name)" go

## Apply all pending migrations to the local database.
migrate-up:
	$(require-local-db)
	@echo 'Applying migrations to local PostgreSQL...'
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" up

## Apply only the next pending migration to the local database.
migrate-up-by-one:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" up-by-one

## Apply local migrations through the requested version; provide `version=N`.
migrate-up-to:
	@test -n "$(strip $(version))" || { echo 'Usage: make migrate-up-to version=20260907221330' >&2; exit 2; }
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" up-to "$(version)"

## Roll back the most recently applied migration on the local database.
migrate-down:
	$(require-local-db)
	@echo 'Rolling back the latest migration on local PostgreSQL...'
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" down

## Roll back the local database to the requested migration version.
migrate-down-to:
	@test -n "$(strip $(version))" || { echo 'Usage: make migrate-down-to version=20260907221330' >&2; exit 2; }
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" down-to "$(version)"

## Roll back every applied local migration. This drops the project schema/data.
migrate-down-all:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" down-to 0

## Roll back and then re-apply the latest local migration.
migrate-redo:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" redo

## Roll back all local migrations and apply them again; all schema data is lost.
migrate-reset:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" reset

## List local migration status, including pending files.
migrate-status:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" status

## Print the local database's current migration version.
migrate-version:
	$(require-local-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(DB_URL)" version

## List Supabase migration status (read-only, no confirmation).
migrate-status-supabase:
	$(require-supabase-db)
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(SUPABASE_DB_URL)" status

## Apply all pending migrations to Supabase after a typed confirmation.
migrate-up-supabase:
	$(call confirm-supabase,up)
	@echo 'Applying migrations to Supabase PostgreSQL...'
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(SUPABASE_DB_URL)" up

## Roll back the latest Supabase migration after a typed confirmation.
migrate-down-supabase:
	$(call confirm-supabase,down)
	@echo 'Rolling back the latest migration on Supabase PostgreSQL...'
	@$(GOOSE_RUN) "$(DB_DRIVER)" "$(SUPABASE_DB_URL)" down

## Validate migration SQL/Go files without connecting to the database.
migrate-validate:
	@$(GOOSE_RUN) validate

## Renumber migration files to remove gaps in their version sequence.
migrate-fix:
	@$(GOOSE_RUN) fix

# Accounts are provisioned here; the app has no signup. These targets use the
# local database only (same guard as migrate-*). For another database, run the
# CLI directly: `cd server && DATABASE_URL=... go run ./cmd/user create ...`.
USER_CLI = cd server && DATABASE_URL="$(DB_URL)" go run ./cmd/user

define require-username
@test -n "$(strip $(username))" || { echo 'Usage: make $@ username=alice' >&2; exit 2; }
endef

## Create a login; provide `username=...` and optionally `name="Display Name"`.
user-create:
	$(require-username)
	$(require-local-db)
	@$(USER_CLI) create -username "$(username)" -name "$(name)"

## Set a new password for `username=...` and sign out its sessions.
user-passwd:
	$(require-username)
	$(require-local-db)
	@$(USER_CLI) passwd -username "$(username)"

## Block a login for `username=...` and sign out its sessions.
user-disable:
	$(require-username)
	$(require-local-db)
	@$(USER_CLI) disable -username "$(username)"

## Allow a disabled login for `username=...` again.
user-enable:
	$(require-username)
	$(require-local-db)
	@$(USER_CLI) enable -username "$(username)"

## List accounts.
user-list:
	$(require-local-db)
	@$(USER_CLI) list

## Install the Goose CLI matching the version used by the Go module.
install-goose:
	cd server && go install github.com/pressly/goose/v3/cmd/goose@v3.28.0

## Run all Go backend tests.
test:
	cd server && go test $(GO_VERSION_PACKAGE)

## Run backend tests with Go's race detector.
test-race:
	cd server && go test -race $(GO_VERSION_PACKAGE)

## Run backend tests and print package coverage summaries.
test-cover:
	cd server && go test -cover $(GO_VERSION_PACKAGE)

## Run Go static analysis over backend packages.
vet:
	cd server && go vet $(GO_VERSION_PACKAGE)

## Format Go source files in the backend.
fmt:
	cd server && go fmt ./...

## Fail if any Go source file is not gofmt-formatted.
fmt-check:
	cd server && files=$$(find . -type f -name '*.go' -not -path './vendor/*'); test -z "$$(gofmt -l $$files)" || { echo 'Go files need formatting; run make fmt.' >&2; exit 1; }

## Run the frontend ESLint script.
client-lint:
	cd client && npm run lint

## Run Go vet and frontend lint checks.
lint: vet client-lint

## Run backend tests, lint checks, and both production builds.
check: test lint build

## Build both the API binary and the frontend production bundle.
build: build-server build-client

## Compile the Go API to the configured output path.
build-server:
	mkdir -p "$(dir $(abspath $(SERVER_BINARY)))"
	cd server && go build -o "$(abspath $(SERVER_BINARY))" ./cmd/app

## Build the Next.js production frontend.
build-client:
	cd client && npm run build

## Remove generated Go build output.
clean:
	rm -f "$(SERVER_BINARY)"
