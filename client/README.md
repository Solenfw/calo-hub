# Calo Hub frontend (Next.js)

The web app for Calo Hub. It talks to the Go API ([server/README.md](../server/README.md)); setup and operations are in the [root README](../README.md).

## Stack

- Next.js 16 (App Router), React 19, TypeScript 5
- Tailwind CSS 4, with the colour tokens in `src/app/index.css`
- SheetJS (`xlsx`) for reading and writing spreadsheets in the browser
- Lucide icons, `motion` for page transitions

This Next.js version renamed `middleware` to `proxy` (`src/proxy.ts`) and has other breaking changes. Check `node_modules/next/dist/docs/` before relying on older Next.js knowledge (see `AGENTS.md`).

## Running

```bash
npm install
npm run dev                              # http://localhost:3000
API_URL=http://localhost:8099 npm run dev   # if the API is not on :8080
```

or `make client-install` and `make client-local-run` from the repo root.

## How it talks to the API

The browser never calls the Go API directly. Code calls `/api/...`, and `next.config.ts` rewrites that to `API_URL` (default `http://localhost:8080`). This keeps the session cookie first-party, so the API needs no CORS. `API_URL` is read when `next dev` starts and **baked in by `next build`**, so set it at build time for deployments.

- `src/lib/api.ts`: `apiRequest` (JSON), `apiBlob` (file downloads) and `apiFetch`. Failed requests throw `ApiError` with the server's message. A 401 sends the browser to `/login?next=<current page>`.
- Each feature has a `*Handlers.ts` file with its API calls (`reportHandlers.ts`, `convertHandlers.ts`, …).
- `src/types/` mirrors the Go DTOs (`server/internal/dto`). Keep the two in step.

## Login

- `/login` (`src/app/login`, `src/auth/LoginForm.tsx`) signs in through `POST /auth/login`, then goes to the `next` page. Only same-site paths are allowed there.
- `src/proxy.ts` redirects to `/login` when the `calo_session` cookie is missing. It only checks that the cookie exists. The API checks the session itself, and clears the cookie when it is expired or revoked.
- `src/auth/CurrentUser.tsx` loads `GET /auth/me` once for the app shell; the top bar shows the user's name and a Log out button.
- There is no signup and no settings page: accounts and passwords are managed with `make user-*`.

## Pages

Everything under `src/app/(shell)` shares the navigation shell and requires a session.

| Route | Component | |
|---|---|---|
| `/` | `src/dashboard/Dashboard.tsx` | Home: a card per tool |
| `/catalog` | `src/catalog/Catalog.tsx` | Product search with brand filter and English/Vietnamese toggle, product details and image viewer |
| `/convert` | `src/convert/QuickConvert.tsx` | Brand code conversion. Single mode shows source and equivalent cards; bulk mode takes pasted codes (up to 1,000) and gives a results table plus `.xlsx` download. The brand list comes from the API. |
| `/report` | `src/report/Report.tsx` | Create and delete reports, edit rows, import a spreadsheet (template download included), export as PDF or `.xlsx` |
| `/categories` | `src/categories/ProductCategories.tsx` | Instrument sets by category with search (name or set code, accent-insensitive), an English/Vietnamese switch, set preview, and download as PDF (English or Vietnamese) or `.xlsx` |
| `/login` | `src/auth/LoginForm.tsx` | Sign-in |

### Spreadsheets

- **Report and set `.xlsx` exports** use the report import template's columns (`stt, code, description, qty`; sets add `description_vi`). So an exported report or set can be imported into a report.
- **Conversion `.xlsx`** has one row per equivalent code (`input, source_brand, source_description, target_brand, target_code, target_description, status`).
- **Builders:** the workbook builders (`reportWorkbook.ts`, `conversionResults.ts`, `productSetView.ts`) are plain functions with no React. `src/lib/download.ts` saves a Blob or workbook as a download.

### Shared components

- `src/components/navigation/`: top bar, left menu, bottom menu (mobile). Add pages to `navItems.ts`.
- `src/components/ConfirmDialog.tsx`: confirmation dialog built on `<dialog>`. Use it instead of `window.confirm`, which browsers let users switch off for a site.

## Layout

```text
src/
├── app/                  routes (App Router): (shell)/ pages, login/, root layout, global CSS
├── proxy.ts              signed-out redirect to /login
├── auth/                 login form, current-user context, auth API calls
├── catalog/ convert/ report/ categories/ dashboard/
│                         one folder per feature: page component, API calls, helpers
├── components/           shared UI (navigation, ConfirmDialog, LoadingSkeleton)
├── lib/                  api.ts, download.ts, utils.ts (cn)
└── types/                API types mirroring server/internal/dto
```

## Scripts

```bash
npm run dev      # development server
npm run build    # production build (also type-checks)
npm start        # serve the production build
npm run lint     # ESLint
```

There is no frontend test suite yet; `npm run lint` and `npm run build` are the checks (`make check` runs them with the backend tests).
