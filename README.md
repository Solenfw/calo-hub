# Calo Hub

Calo Hub is an internal web app for KLS Martin / Aesculap medical instruments: a searchable product catalog, brand-to-brand code conversion, instrument set lists, and instrument reports exported as PDF or Excel. The backend is a Go API over PostgreSQL; the frontend is a Next.js app.

Every page requires a login. There is no self-service signup: accounts are created by whoever runs the server.

| Page | What it does |
|---|---|
| **Home** (`/`) | Entry points to every tool. |
| **Online Catalog** (`/catalog`) | Search products by code or description (English/Vietnamese), view images. |
| **Quick Convert** (`/convert`) | Convert product codes between brands (Martin ↔ Aesculap), one at a time or up to 1,000 at once, with `.xlsx` download. |
| **Report** (`/report`) | Create instrument reports, edit rows, import from a spreadsheet, export as PDF or `.xlsx`. |
| **Product Categories** (`/categories`) | Browse KLS Martin instrument sets by category, preview their contents, download as PDF (English or Vietnamese) or `.xlsx`. |

More detail: [server/README.md](server/README.md) (API, data model) and [client/README.md](client/README.md) (frontend).

## Stack

- **Backend:** Go 1.26, chi, pgx, PostgreSQL 17, goose migrations, go-pdf/fpdf (embedded Roboto font for Vietnamese), excelize
- **Frontend:** Next.js 16, React 19, TypeScript, Tailwind CSS 4, SheetJS (`xlsx`), Lucide icons
- **Databases:** a local PostgreSQL container for development; Supabase PostgreSQL in production
- **Tooling:** Docker / OrbStack, Make, goose CLI

## Configuration

Secrets live outside the repo, one env file per environment, both with the keys of [`.env.example`](.env.example):

| File | Used for |
|---|---|
| `~/.config/secrets/calohub/.env` | local development: `DATABASE_URL` points at the local container. The Makefile and Docker Compose read it. |
| `~/.config/secrets/calohub/prod.env` | production: `DATABASE_URL` points at Supabase. Only the `*-supabase` make targets read it. |

The Go API itself reads only these variables:

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | required | PostgreSQL connection string |
| `PORT` | `8080` | HTTP port |
| `COOKIE_SECURE` | `true` | Marks the session cookie `Secure`. Set `false` only for plain-`http://` testing in a browser that refuses Secure cookies on localhost (Safari). |
| `CORS_ALLOWED_ORIGINS` | empty | Comma-separated origins allowed to call the API directly. Not needed normally: the browser reaches the API through the frontend's `/api` proxy. |

The frontend reads `API_URL` (default `http://localhost:8080`): where its `/api/*` proxy forwards to.

## Local setup

Prerequisites: Go 1.26+, Node 22+, Docker or OrbStack, and the goose CLI (`make install-goose`, then make sure `~/go/bin` is on your `PATH`; in fish: `fish_add_path ~/go/bin`).

**1. Start PostgreSQL.** Pass the env file explicitly: the Compose file fills `POSTGRES_USER` and friends from `GOOSE_USER`, `GOOSE_PASSWORD` and `GOOSE_DB`, which Compose only substitutes from `--env-file` or the shell, not from `env_file:`.

```bash
docker compose --env-file ~/.config/secrets/calohub/.env up -d db
```

**2. Create the schema.**

```bash
make migrate-up
```

**3. Load data.** See [Loading data into a new database](#loading-data-into-a-new-database).

**4. Create your account.**

```bash
make user-create username=alice name="Alice Nguyen"   # prompts for the password twice
```

**5. Run the API and the frontend** (two terminals):

```bash
make server-local-run     # API on http://localhost:8080
make client-install       # first time only
make client-local-run     # app on http://localhost:3000
```

Open <http://localhost:3000> and sign in.

## Accounts

```bash
make user-create username=alice name="Alice Nguyen"
make user-list
make user-passwd username=alice      # new password; signs out alice everywhere
make user-disable username=alice     # blocks login; signs out alice everywhere
make user-enable username=alice
```

Passwords are typed at a hidden prompt (at least 8 characters), never passed as arguments, and stored only as bcrypt hashes. Users cannot change their own password in the app; ask whoever runs the server. Sessions last 7 days.

## Production (Supabase)

Every database command has a `-supabase` twin that uses `DATABASE_URL` from `prod.env`. Anything that writes asks you to type `supabase` first (`CONFIRM=supabase` skips the prompt in scripts):

```bash
make migrate-status-supabase                       # read-only
make migrate-up-supabase
make user-create-supabase username=alice name="Alice Nguyen"
make user-list-supabase                            # read-only
make sets-import-supabase file=~/Downloads/kls_martin_product_all_sets.xlsx
```

The plain targets (`migrate-*`, `user-*`, `sets-import`) only ever touch the local database and refuse a URL that looks like Supabase. Use the session or direct connection (port 5432) in `prod.env`; the transaction pooler (6543) can break goose.

When building the frontend for deployment, set `API_URL` at **build** time; `next build` bakes it in.

## Loading data into a new database

Migrations create the tables but not the catalog data. The catalog (`products`, `images`) and reports come from a Supabase CSV export; the instrument sets come from the KLS Martin workbook.

**Catalog and reports.** Run with `psql "$DATABASE_URL"` after `make migrate-up`, from the folder holding the CSV export. Order matters: brands must exist before products, and the conversion pairs are built from the loaded products.

```sql
BEGIN;
-- Brands first: products.brand must reference one.
INSERT INTO brands (code, name) VALUES ('Martin', 'Martin'), ('BBraun', 'Aesculap (B. Braun)');

\copy products (code, eng, viet, alternative, brand) FROM 'products.csv' WITH (FORMAT csv, HEADER true)

-- images.csv stores the text[] column as a JSON array.
CREATE TEMP TABLE images_stage (code text, images text) ON COMMIT DROP;
\copy images_stage FROM 'images.csv' WITH (FORMAT csv, HEADER true)
INSERT INTO images (code, images)
SELECT code, ARRAY(SELECT e.v FROM jsonb_array_elements_text(images::jsonb) WITH ORDINALITY e(v, o) ORDER BY e.o)
FROM images_stage;

-- Brand-to-brand conversion pairs, from products.alternative
-- (placeholders such as 99-999-99-99 and unknown codes are skipped).
INSERT INTO code_conversions (source_code, target_code)
SELECT p.code, t.code FROM products p JOIN products t ON t.code = p.alternative AND t.brand <> p.brand;

\copy report_list (id, name) FROM 'report_list.csv' WITH (FORMAT csv, HEADER true)
\copy report_products (report_id, row_no, code, description, image, quantity) FROM 'report_products.csv' WITH (FORMAT csv, HEADER true)
SELECT setval(pg_get_serial_sequence('report_list', 'id'), (SELECT max(id) FROM report_list));
COMMIT;
```

Keep CSV exports out of git: `server/data/csv/tmp/` is ignored for this.

**Instrument sets.**

```bash
make sets-import file=~/Downloads/kls_martin_product_all_sets.xlsx DRY_RUN=1   # parse and summarize only
make sets-import file=~/Downloads/kls_martin_product_all_sets.xlsx
```

## Adding a brand

Conversions are data, not code: the Convert page lists the `brands` table and converts through `code_conversions` pairs (`source_code → target_code`, one-way; add both directions when both should work). To add a brand:

```sql
BEGIN;
INSERT INTO brands (code, name) VALUES ('Stema', 'Stema');
-- CSV header: code,eng,viet,alternative,brand
\copy products (code, eng, viet, alternative, brand) FROM 'stema_products.csv' WITH (FORMAT csv, HEADER true)
-- CSV header: source_code,target_code (every code must exist in products)
\copy code_conversions (source_code, target_code) FROM 'stema_conversions.csv' WITH (FORMAT csv, HEADER true)
COMMIT;
```

A bad row rolls the whole transaction back. The brand appears on the Convert page immediately, with no code change or redeploy.

## Instrument set workbook

`make sets-import` reads the KLS Martin set list (`kls_martin_product_all_sets.xlsx`). The header row starts with `NO`; the columns are NO, English, Vietnamese, CODE, and the row fill colour marks the structure:

| Fill | Row |
|---|---|
| dark yellow `FFC000` | category (NO = letter) |
| green `4EA72E` | set (NO = number; CODE = set code, optional) |
| light yellow `FFFF00` | sterilization container line: skipped |
| none | item of the current set |

An import replaces all categories, sets and items in one transaction; if anything fails, nothing changes. The workbook has no quantities, so each item gets one at import: mostly 1, about one in four between 2 and 8, never above 9 for a code within a set. Quantities are derived from the set and code, so importing the same file again gives the same numbers. Names and descriptions shown in the app and in downloads come from the catalog when the code exists there, otherwise from the workbook.

## Make targets

`make help` lists everything. The everyday ones:

| Target | |
|---|---|
| `server-local-run`, `client-local-run`, `client-install` | Run the API / the frontend locally |
| `migrate-up`, `migrate-down`, `migrate-status`, `migrate-create name=...` | Local migrations |
| `user-create`, `user-passwd`, `user-disable`, `user-enable`, `user-list` | Local accounts |
| `sets-import file=... [DRY_RUN=1]` | Local instrument set import |
| `*-supabase` | Production versions of the above (see [Production](#production-supabase)) |
| `test`, `vet`, `client-lint`, `check` | Tests and linters (`check` = test + lint + build) |
| `build` | Build the API binary (`dist/calo-hub`) and the frontend |

## Testing

```bash
make test           # go test ./... in server/
make vet
make client-lint
make check          # tests, linters and both builds
```

The repository tests start a throwaway PostgreSQL with testcontainers, so Docker/OrbStack must be running; without Docker they are skipped. The frontend has no test suite yet; lint and `next build` (type-checking) are the checks.

## Repository layout

```text
calo-hub/
├── client/                    Next.js frontend (see client/README.md)
├── server/                    Go API (see server/README.md)
│   ├── cmd/app/               API server
│   ├── cmd/user/              account CLI (make user-*)
│   ├── cmd/sets/              instrument set importer (make sets-import)
│   ├── internal/              handlers, repositories, auth, PDF, ...
│   ├── migrations/            goose SQL migrations
│   └── data/                  reference data (catalog CSV, report import template)
├── Dockerfile                 API image
├── docker-compose.yml         local PostgreSQL (+ API image)
├── docker-compose.prod.yml    production overrides (see Known issues)
├── Makefile
└── .env.example               keys for the secrets env files
```

## Known issues

- `docker-compose.prod.yml` overrides services (`api`, `frontend`) that the base compose file does not define, and maps port 8000 while the API listens on 8080. It does not work as is.
- `make compose` runs `docker compose up -d` without `--env-file`, so it hits the blank-password problem described in [Local setup](#local-setup). Use the command shown there.
- `client/Dockerfile` copies `package-lock.json`, which `.gitignore` excludes, so the client image cannot be built from a fresh clone.
- There is no login rate limiting yet. Each attempt costs about 250 ms of password hashing, but repeated attempts are not capped.
