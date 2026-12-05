# Local Development Server Guide

Two local servers cover two different jobs in GitVerse. Use the preview server when you are changing the
browser-facing `site/` assets, and the Go dev server when you are changing the serverless functions or the
routing that `web` provides. Both are read-only extras: neither needs a production token.

## 1. Preview server (static site, port 5173)

From the repository root:

```bash
node scripts/serve-preview.cjs
```

Open <http://localhost:5173>. This serves the checked-in preview assets; it is the quickest way to check a
Markdown or UI edit before touching the Go side.

## 2. Go dev server (`cmd/devserver`, port 8787)

`cmd/devserver` is a small Go HTTP server that runs the same handlers used by the Vercel functions and serves
the site from disk. It reads credentials from `.env.local`, sets `BASE_URL` to `http://localhost:8787`, and
never prints the credentials.

### Create `.env.local`

Copy the documented development OAuth variables into a `.env.local` file in the repository root (see
`docs/ENV_VARS.md` and `CONTRIBUTING.md`). Use the **development OAuth App** credentials, not production
ones. `.env.local` is local configuration: do not commit it.

Each line is `KEY=value`; blank lines and `#` comments are ignored, and matching surrounding quotes are
stripped. A missing `.env.local` makes the server exit with a message pointing you at `CONTRIBUTING.md`.

### Run it

```bash
go run ./cmd/devserver
```

The log line confirms the address:

```text
devserver: http://localhost:8787 (dev OAuth App, site/ from disk)
```

Assets are served from `site/` on each request, so a change to a checked-in page or template shows on the next
browser reload without rebuilding the binary. Changes to Go source still require restarting the server.

### Routes you can exercise

| URL | What it does |
|---|---|
| <http://localhost:8787/> | The static site from `site/`, with the same security headers as production |
| <http://localhost:8787/result?u=torvalds> | Public profile check for a GitHub user, using the local OAuth App configuration |
| <http://localhost:8787/auth/login> | Login handler (OAuth callback simulation) |
| <http://localhost:8787/api/private> | Private API handler |
| <http://localhost:8787/auth/callback...> | Callback path; served with `Referrer-Policy: no-referrer` and `Cache-Control: no-store` |

A request that asks for Markdown is routed through the same Markdown renderer as the deployed `vercel.json`
route, with `path` taken from the request URL.

## 3. Useful checks while iterating

```bash
go test ./...                            # Go unit tests
node --test internal/webui/jstest/*.test.mjs   # browser-side behaviour tests
go run ./cmd/gendocs -check              # generated docs/site are up to date
```

Run `go run ./cmd/gendocs` (without `-check`) after changing catalog data, then commit the generated files;
do not hand-edit generated pages under `site/`.

## Troubleshooting

- **`devserver: open .env.local: no such file or directory`** — create the file in the repository root.
- **401 or empty profile result** — the development OAuth App credentials are missing or wrong; the server
  does not fabricate data and does not print the values it loaded.
- **404 on a page you just edited** — confirm the file is under `site/`, then reload; the dev server does not
  bundle assets at startup.
