# Local Development Server Guide (`cmd/devserver` & Node Preview)

GitVerse has two local servers for testing the web interface. This guide explains what each one does, how to start it, what environment it needs, and how to verify pages and OAuth sign-in locally.

| Server | Command | Address | Needs Go? | Needs `.env.local`? | Best for |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Go dev server | `go run ./cmd/devserver` | `http://localhost:8787` | Yes | Yes | Testing the real Go handlers (`/result`, `/auth/login`, `/api/private`, `/api/stars`) and Markdown content negotiation |
| Node preview server | `node scripts/serve-preview.cjs` | `http://localhost:5173` | No | Optional | Fast UI iteration on static `site/` assets with a mock report handler and in-memory OAuth state |

---

## 1. What is `cmd/devserver`?

`cmd/devserver` (`cmd/devserver/main.go`) is a small Go HTTP server that runs the same compiled web handlers used on Vercel, next to the static files in `site/`, on one port.

- It serves static assets from `site/` on disk, so edits to `site/style.css` or `site/app.js` are visible on refresh.
- It registers the serverless-equivalent routes: `/result`, `/auth/login`, `/auth/callback`, `/api/private` and `/api/stars`.
- It applies the same security headers as production (`web.SecurityHeaders()`), sets `Vary: Accept`, and honours `Accept: text/markdown` content negotiation locally, which `vercel dev` does not do.
- It does **not** rebuild Go templates on the fly. Templates under `internal/webui/templates/` are compiled into the Go binary and `site/` is generated from them. After a template or web-handler change, regenerate `site/` (see section 4) and restart the server.
- It silently loads credentials from `.env.local` in the repository root and never prints them.

> **Note:** Earlier drafts of this guide mentioned port `5173` and hot-reloaded templates. Those belong to the Node preview server (`scripts/serve-preview.cjs`), not `cmd/devserver`. The Go dev server listens on `127.0.0.1:8787`.

---

## 2. Running `cmd/devserver`

### 2.1 Create `.env.local`

The server exits with `devserver: open .env.local: no such file or directory (create .env.local, see CONTRIBUTING.md)` when the file is missing. Create `.env.local` in the repository root (it is gitignored; never commit it):

```env
GITHUB_CLIENT_ID=your_dev_oauth_client_id
GITHUB_CLIENT_SECRET=your_dev_oauth_client_secret
GH_BOT_TOKEN=ghp_your_local_personal_access_token
STATE_SECRET=replace_with_at_least_32_random_bytes
```

| Variable | Purpose |
| :--- | :--- |
| `GITHUB_CLIENT_ID` | Client ID of your local GitHub OAuth App. |
| `GITHUB_CLIENT_SECRET` | Client Secret of the same OAuth App (token exchange and revocation). |
| `GH_BOT_TOKEN` | GitHub token used for public report lookups (`/result`). |
| `STATE_SECRET` | HMAC key for the OAuth state cookie. Must be at least 32 bytes. |

Generate a secret with `openssl rand -base64 32` (Git Bash or WSL), or in PowerShell:

```powershell
[Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
```

For your GitHub OAuth App, set the callback URL to `http://localhost:8787/auth/callback` (Developer Settings → OAuth Apps → your app).

`cmd/devserver` sets `BASE_URL=http://localhost:8787` itself after loading `.env.local`, so you do not need to add `BASE_URL` to the file for the Go server. See [GitHub OAuth App & PKCE Flow](../auth/GITHUB_OAUTH_PKCE_GUIDE.md) for the full OAuth setup.

### 2.2 Start the server

```bash
go run ./cmd/devserver
```

Expected log line:

```text
devserver: http://localhost:8787 (dev OAuth App, site/ from disk)
```

Then open:

- `http://localhost:8787/` — static home page from `site/`
- `http://localhost:8787/result?u=torvalds` — public profile report (requires a valid `GH_BOT_TOKEN`; otherwise GitHub rate limits or errors may appear)
- `http://localhost:8787/auth/login` — starts the GitHub OAuth redirect with PKCE
- `http://localhost:8787/check/` — username lookup page

There is no port flag: `addr` is fixed to `127.0.0.1:8787` in `cmd/devserver/main.go`. If port `8787` is busy, stop the other process.

Useful checks with `curl`:

```bash
curl -sS -o /dev/null -w '%{http_code}\n' "http://localhost:8787/result?u=torvalds"
curl -sS -H "Accept: text/markdown" "http://localhost:8787/achievements/" | head
curl -sS -I "http://localhost:8787/result?u=torvalds" | grep -i "vary\|x-robots\|content-security"
```

---

## 3. Testing Features Locally

- **Public profile reports:** visit `/result?u=<username>`. The report uses `GH_BOT_TOKEN` for GitHub API calls. Without a valid token, requests are anonymous and limited to 60 per hour.
- **Dark Aurora theme and responsive layouts:** use browser DevTools device emulation at 390 px, 768 px and 1440 px widths and toggle the theme control in the header. The CSS lives in `site/style.css` and `internal/webui/static/style.css`.
- **OAuth callback simulation:** `/auth/login` redirects to GitHub with `redirect_uri=http://localhost:8787/auth/callback` and a PKCE `code_challenge`. Complete sign-in in the browser to land on `/auth/callback`, which exchanges the code and sets the signed `gha_oauth` cookie. `STATE_SECRET` must match between runs or existing cookies are rejected.
- **Content negotiation:** request any page with `Accept: text/markdown` to get the Markdown version (see [Markdown Content Negotiation](../guides/MARKDOWN_CONTENT_NEGOTIATION.md)).
- **Security headers:** responses include CSP, `X-Content-Type-Options`, `Referrer-Policy` and `Permissions-Policy` from `web.SecurityHeaders()`.

### Alternative: Node preview server (port 5173)

If you only edit static assets under `site/` and do not want to set up Go or an OAuth App, run the zero-dependency Node server:

```bash
node scripts/serve-preview.cjs
```

It serves `site/` at `http://localhost:5173`, implements a cached `/result?u=` mock using GitHub's public API (and `GH_TOKEN` from `.env.local` if present), handles `/auth/login`, `/auth/token` and `/auth/save-oauth` in memory, and reloads static assets on refresh. Its OAuth redirect uses `http://localhost:5173/auth/callback`. This is the server referenced by `docs/DEVELOPMENT.md` and `docs/CONTRIBUTING-WINDOWS.md`.

---

## 4. Refreshing `site/` After Template Changes

`site/` is generated from `internal/webui/templates/` and `internal/webui/static/`. After changing templates or handlers:

```bash
# Regenerate site/ from templates and catalog
go run ./cmd/gendocs

# Optional check used by CI
go run ./cmd/gendocs -check

# Restart the dev server
go run ./cmd/devserver
```

Then hard-refresh the browser (Ctrl+Shift+R) to bypass cached CSS/JS.

---

## 5. Troubleshooting

- **`missing environment: ...`** — one of `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GH_BOT_TOKEN`, `STATE_SECRET` or `BASE_URL` is empty. With `cmd/devserver`, `BASE_URL` is set automatically; the others must be in `.env.local`.
- **`STATE_SECRET must be at least 32 bytes`** — regenerate with a longer random value.
- **`/result` returns an error or rate limit** — check `GH_BOT_TOKEN` is valid and not expired.
- **`open .env.local: no such file`** — create `.env.local` in the repository root, not inside `cmd/`.
- **Assets look stale** — `cmd/devserver` serves `site/` from disk; if you edited templates, run `go run ./cmd/gendocs` first.

---

## 6. Related Documentation

- [Development Guide](../DEVELOPMENT.md)
- [OAuth PKCE Guide](../auth/GITHUB_OAUTH_PKCE_GUIDE.md)
- [Environment Variables](../ENV_VARS.md)
- [Docker Self-Hosting Quickstart](../guides/DOCKER_SELF_HOSTING_GUIDE.md)
- [VS Code Setup Guide](VSCODE_SETUP_GUIDE.md)
