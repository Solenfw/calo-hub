# Calo Hub API (Go)

The backend for Calo Hub: a JSON API over PostgreSQL for the catalog, brand code conversion, instrument reports, and instrument sets, plus PDF generation. Setup, accounts and production operations are in the [root README](../README.md).

## Layout

```text
server/
├── cmd/
│   ├── app/            HTTP server (make server-local-run)
│   ├── user/           account CLI: create, passwd, disable, enable, list (make user-*)
│   └── sets/           instrument set importer for the KLS Martin workbook (make sets-import)
├── internal/
│   ├── auth/           password hashing (bcrypt), session tokens, cookie constants
│   ├── config/         environment configuration
│   ├── db/             pgx pool
│   ├── handler/        HTTP handlers, one per area, plus RequireAuth
│   ├── router/         chi route table: auth routes public, everything else behind RequireAuth
│   ├── repository/     PostgreSQL access, one repository per area
│   ├── models/         database records
│   ├── dto/            JSON request/response shapes (mirrored in client/src/types)
│   ├── productsets/    .xlsx parser for the set list
│   └── service/pdf/    PDF renderer (embedded Roboto font)
├── migrations/         goose SQL migrations
└── data/
    ├── csv/            catalog reference CSVs; csv/tmp/ (ignored) is for local exports
    └── sheet/template.xlsx   report import template served by GET /report/template
```

## Running

```bash
make server-local-run          # from the repo root; reads ~/.config/secrets/calohub/.env
# or
cd server && DATABASE_URL=postgres://... go run ./cmd/app
```

Environment: `DATABASE_URL` (required), `PORT` (default `8080`), `COOKIE_SECURE` (default `true`), `CORS_ALLOWED_ORIGINS` (default empty). See the root README for details. If `DATABASE_URL` is empty the server falls back to `SUPABASE_DATABASE_URL`; the Makefile never passes that variable through, so `make server-local-run` cannot reach production by accident.

The server logs every request as `[status] METHOD /path (duration)`.

## Authentication

- Accounts are created with `cmd/user`; there is no signup endpoint.
- `POST /auth/login` checks the bcrypt hash (cost 12). Unknown users, disabled users and wrong passwords get the same 401 `invalid username or password`, and take the same time.
- A successful login sets `calo_session`: an `HttpOnly`, `SameSite=Lax` cookie (`Secure` unless `COOKIE_SECURE=false`) holding a random 32-byte token, valid for 7 days. The `sessions` table stores only its SHA-256 hash.
- `RequireAuth` guards every route except `/auth/login` and `/auth/logout`. An expired, revoked or disabled-user session gets a 401 and has its cookie cleared.
- Changing a password or disabling an account deletes that user's sessions immediately.

## API

All routes except login and logout need a session. Errors are JSON: `{"error": "message"}`, with 400 for bad input, 401 without a valid session, 404 for missing records, and 500 for anything else.

### Auth

| Method | Path | |
|---|---|---|
| POST | `/auth/login` | `{"username", "password"}` → user, sets the session cookie |
| POST | `/auth/logout` | ends the session, clears the cookie (always 200) |
| GET | `/auth/me` | the logged-in user: `{id, username, display_name}` |

### Catalog

| Method | Path | |
|---|---|---|
| GET | `/catalog/products?q=...` | products whose English or Vietnamese text contains every word of `q` |
| GET | `/catalog/products/{code}` | one product |
| GET | `/catalog/images/{code}` | image URLs for a product |

### Code conversion

| Method | Path | |
|---|---|---|
| GET | `/convert/brands` | registered brands `{code, name}` |
| POST | `/convert` | `{"codes": [...], "to": "<brand code>"}` → one result per distinct code |

Codes are trimmed, uppercased and de-duplicated, with at most 1,000 per request. The source brand is looked up per code. Each result has a `status`: `converted` (with `matches`), `no_match`, `same_brand`, or `not_found`.

### Reports

| Method | Path | |
|---|---|---|
| GET | `/report` (or `/report/`) | all reports |
| POST | `/report` (or `/report/`) | `{"name"}` → create |
| GET | `/report/{name}` | report by name |
| GET | `/report/all/{report_id}` | a report's rows; rows without an image get the first catalog image |
| PUT | `/report/{report_id}/products` | `{"products": [...]}` replaces all rows |
| DELETE | `/report/{report_id}` | delete with its rows |
| GET | `/report/{name}/pdf` | report as PDF |
| GET | `/report/template` | the import template (`.xlsx`) |

List and create accept both slash forms because the frontend's Next.js proxy strips trailing slashes.

### Instrument sets

| Method | Path | |
|---|---|---|
| GET | `/sets/categories` | categories with their sets (no items) |
| GET | `/sets/{id}` | one set with its items |
| GET | `/sets/{id}/pdf?lang=en\|vi` | set as PDF in English (default) or Vietnamese |

Set and item names prefer the catalog text when the code exists in `products`; otherwise they come from the imported workbook. A catalog English description that is empty or the literal `None` also falls back to the workbook.

## Data model

| Table | Holds |
|---|---|
| `products`, `images` | the catalog. `products.brand` references `brands`; `images.images` is a `text[]` of URLs. |
| `brands` | registered brands: `code` (value in `products.brand`) and display `name` |
| `code_conversions` | one-way pairs `source_code → target_code` |
| `report_list`, `report_products` | reports and their rows (row snapshots; codes need not be in the catalog) |
| `users`, `sessions` | accounts and login sessions |
| `product_categories`, `product_sets`, `product_set_items` | the instrument set list; item quantity is 1–9, one row per code per set |

Migrations are in `migrations/`. Create one with `make migrate-create name=...` and apply with `make migrate-up` (local) or `make migrate-up-supabase` (production).

## PDF generation

`internal/service/pdf` draws reports and sets on A4 with go-pdf/fpdf. Each row shows No., Code, Description, Quantity and the product image, starting a new page when the next row does not fit. The embedded Roboto font covers Vietnamese. Images are downloaded concurrently (10 at a time, 15-second timeout); an image that fails is left out rather than failing the PDF. The column headings are always English.

## Testing

```bash
make test     # or: cd server && go test ./...
make vet
```

- Handler and router tests use in-memory fakes.
- Repository tests run against a throwaway PostgreSQL started by testcontainers and migrated with goose. They need Docker/OrbStack and are skipped without it.
- `internal/productsets` tests build small workbooks in memory to cover each row type.

## Known issues

- `GET /catalog/products/{code}` answers 200 with an empty body when the code does not match the expected code pattern (some real codes, such as `BA215-1`, do not). `GET /catalog/images/{code}` also answers 200 with an empty body on any store error. The handler tests currently assert this behaviour.
- The PDF renderer only embeds JPEG images; PNG images are skipped. A description longer than a page is not split across pages.
- Several older Go files are not gofmt-formatted, so `make fmt-check` fails; `gofmt -l server` lists them and `make fmt` fixes them.
