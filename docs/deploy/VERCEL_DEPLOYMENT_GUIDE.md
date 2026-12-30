# Vercel Self-Hosting & Environment Variables Deployment Guide

This guide shows how to fork GitVerse and run your own instance on **Vercel**, including creating a GitHub OAuth App and setting every required environment variable.

GitVerse has no database and keeps no user data. Your Vercel deployment is just static files plus five stateless Go serverless functions.

---

## 1. Architecture on Vercel

| Piece | Location | Role |
| :--- | :--- | :--- |
| Static frontend | `site/` (`outputDirectory` in `vercel.json`) | Pre-rendered pages, assets, `/check/`, `/methodology/`, achievement pages. |
| OAuth login | `api/login` | Starts GitHub OAuth sign-in (`/auth/login` rewrites here). |
| Private report | `api/private` | Exchanges the OAuth code + PKCE verifier for a token held only in memory, builds the full report, then revokes the token. |
| Public result | `api/result` | Builds a report for a public username (`/result` rewrites here). |
| Stars lookup | `api/stars` | Star counts used by Starstruck. |
| Markdown negotiation | `api/markdown` | Serves `Accept: text/markdown` page variants. |

Routing is managed by `vercel.json`:

- **Functions:** `api/**/*.go` with `maxDuration: 60`.
- **Rewrites:** `/result` → `/api/result`, `/auth/login` → `/api/login`.
- **Routes:** page paths requested with `Accept: text/markdown` route to `/api/markdown?path=$1`.
- **Headers:** CSP, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, `Vary: Accept`, and `Cache-Control: no-store` on `/auth/callback` and `/auth/callback/(.*)`.

---

## 2. Step 1 — Register a GitHub OAuth App

Go to **GitHub → Settings → Developer settings → OAuth Apps → New OAuth App** and fill in:

| Field | Value |
| :--- | :--- |
| **Application name** | Any name, for example `GitVerse (My Deployment)` |
| **Homepage URL** | `https://<your-app>.vercel.app` |
| **Authorization callback URL** | `https://<your-app>.vercel.app/auth/callback` |

Notes:

- Replace `<your-app>` with the Vercel project domain (or custom domain) you will use.
- GitVerse builds the redirect URI as `BASE_URL + "/auth/callback"` (`web/handlers.go`). `vercel.json` also applies the no-store/no-referrer headers to `/auth/callback/`, so the trailing-slash form is accepted by the app routes.
- Copy the **Client ID** and generate a **Client Secret**. Never commit either value to the repository.

For details on the PKCE (`S256`) flow and local development setup, see the [GitHub OAuth App & PKCE Guide](../auth/GITHUB_OAUTH_PKCE_GUIDE.md).

---

## 3. Step 2 — Configure Vercel environment variables

Set these in **Vercel → Project → Settings → Environment Variables** (Production and Preview as needed). Names come from `web.FromEnv` (`web/handlers.go`).

| Variable | Required | Purpose |
| :--- | :---: | :--- |
| `GITHUB_CLIENT_ID` | Yes | Client ID of your GitHub OAuth App. |
| `GITHUB_CLIENT_SECRET` | Yes | Client Secret of your GitHub OAuth App (token exchange and best-effort revocation). |
| `STATE_SECRET` | Yes | Secret key for HMAC-SHA256 signing the OAuth `gha_oauth` state cookie. Must be **at least 32 bytes** (`minStateSecret` in `web/handlers.go`); generate with `openssl rand -base64 32` (44 characters). |
| `GH_BOT_TOKEN` | Optional | Optional read-only GitHub token used for public (unauthenticated) report lookups. When absent, public lookups run anonymously and are subject to stricter GitHub API rate limits. |
| `BASE_URL` | Optional | Public base URL, for example `https://<your-app>.vercel.app`. When empty on Vercel, GitVerse derives it from `https://$VERCEL_PROJECT_PRODUCTION_URL`. |

> **Naming note:** The GitHub token variable used by the code is **`GH_BOT_TOKEN`**, not `GITHUB_TOKEN`. Use `GH_BOT_TOKEN` so the public lookup token is picked up.

`PORT` and `VERCEL` are not needed on Vercel: `VERCEL` is injected automatically by the platform. If a required variable is missing or `STATE_SECRET` is shorter than 32 bytes, the OAuth endpoints fail fast and name the offending variable without printing its value.

---

## 4. Step 3 — Deploy and verify

1. **Fork** the repository on GitHub, then in Vercel choose **Add New → Project** and import your fork.
2. Vercel should detect `vercel.json` automatically: no build command is needed; the output directory is `site/` and functions live under `api/`.
3. Add the environment variables from Step 2 before the first production deploy (and to Preview if you use preview URLs).
4. Click **Deploy**.
5. Verify:
   - `https://<your-app>.vercel.app/check/` loads and can look up a public GitHub username.
   - `https://<your-app>.vercel.app/auth/login` redirects to GitHub and returns to `/auth/callback` after you approve.
   - `https://<your-app>.vercel.app/result?u=<username>` returns a public report.
6. If sign-in fails with a redirect URI error, confirm the OAuth App callback URL exactly matches `https://<your-app>.vercel.app/auth/callback` and that `BASE_URL` (or Vercel's `VERCEL_PROJECT_PRODUCTION_URL`) matches your domain.

After merging upstream updates, redeploy from Vercel. All functions are stateless, so there is nothing to migrate.

---

## 5. Security notes

- **Never commit secrets.** Keep `.env`, `.env.local`, OAuth client secrets and tokens out of git, screenshots, logs and issues. Configure them only in Vercel's Environment Variables UI or CLI (`vercel env add`).
- **Zero retention:** GitVerse stores no database and no user tokens. A signed-in token lives in memory for one `POST /api/private` pass and is revoked afterwards.
- **Rotate compromised values:** if a client secret or `STATE_SECRET` leaks, generate a new one in the OAuth App / `openssl rand -base64 32` and update Vercel (changing `STATE_SECRET` invalidates in-flight OAuth state cookies).
- For container-based self-hosting instead of Vercel, see the [Docker Containerization Guide](../DOCKER.md) and [Docker Self-Hosting Quickstart](../guides/DOCKER_SELF_HOSTING_GUIDE.md). For all environment variables, see [Environment Variables](../ENV_VARS.md) and [Security Architecture](../SECURITY.md).

---

## 6. Related reading

- [Environment Variables Specification](../ENV_VARS.md)
- [GitHub OAuth App & PKCE Flow Guide](../auth/GITHUB_OAUTH_PKCE_GUIDE.md)
- [Docker Containerization Guide](../DOCKER.md)
- [Security Architecture](../SECURITY.md)
- [Product Roadmap](../ROADMAP.md)
