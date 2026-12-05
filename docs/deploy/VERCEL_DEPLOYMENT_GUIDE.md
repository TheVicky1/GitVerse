# Self-hosting GitVerse on Vercel

This guide explains how to fork GitVerse and deploy your own instance on Vercel,
including the GitHub OAuth App setup and the environment variables the serverless
functions read. It is aimed at developers who want a personal or team instance.

## Architecture on Vercel

- **Static frontend:** the generated site is served from `site/`
  (`"outputDirectory": "site"` in `vercel.json`).
- **Go serverless functions:** `api/login`, `api/private`, `api/result`,
  `api/markdown` and `api/stars` (matched by `api/**/*.go`, 60 s max duration).
- **Routing:** `vercel.json` rewrites `/auth/login` → `/api/login` and
  `/result` → `/api/result`, and routes markdown requests to `api/markdown`.
  Security and cache headers are also defined there; `/auth/callback` is
  `no-store` and `noindex`.

## Step 1: Register a GitHub OAuth App

1. In GitHub, go to **Settings → Developer settings → OAuth Apps → New OAuth App**.
2. Set **Homepage URL** to your deployment, for example
   `https://<your-app>.vercel.app`.
3. Set **Authorization callback URL** to
   `https://<your-app>.vercel.app/auth/callback/`.
   The trailing slash and the `/auth/callback/` path matter: the callback is a
   generated page that hands the one-time code to `/api/private`.
4. After creating the app, generate a client secret and copy the client ID and
   secret for Step 2.

For local development, `http://localhost:8080/auth/callback/` is handled by the
devserver (`cmd/devserver/main.go`).

## Step 2: Configure environment variables

Add these in the Vercel project's **Settings → Environment Variables** (and in a
local `.env.local` for `vercel dev`). `web.FromEnv()` reads them on startup and
refuses to start if any of the required ones is empty:

| Variable | Required | Purpose |
| --- | --- | --- |
| `GITHUB_CLIENT_ID` | yes | OAuth App client ID from Step 1. |
| `GITHUB_CLIENT_SECRET` | yes | OAuth App client secret from Step 1. |
| `STATE_SECRET` | yes | Secret used to sign the OAuth CSRF state. Use a long random value. |
| `GH_BOT_TOKEN` | yes | GitHub token used for API calls on the server side. Use a read-only token with the least scope that works for your instance. |
| `BASE_URL` | yes* | Public origin of the deployment, without a trailing slash, e.g. `https://<your-app>.vercel.app`. |

`*` `BASE_URL` is automatically derived from `VERCEL_PROJECT_PRODUCTION_URL` when
`BASE_URL` is unset and the app runs on Vercel; set it explicitly for previews
or custom domains.

A note on naming: older notes and the issue that requested this guide mention a
read-only `GITHUB_TOKEN`; the deployed code actually reads `GH_BOT_TOKEN` (and the
devserver's optional higher-rate-limit token is `GH_TOKEN`). Set `GH_BOT_TOKEN`
in Vercel — setting only `GITHUB_TOKEN` will fail the environment check.

> **Security:** never commit `.env`, `.env.local` or any of these values to the
> repository. Keep secrets in Vercel's environment settings, rotate them if they
> leak, and use a token with the minimum permissions needed. `.gitignore` excludes
> local env files; do not force-add them.

## Step 3: Deploy and verify

1. Fork the repository, then in Vercel choose **Add New → Project** and import
   your fork.
2. Keep the framework preset and build settings from the repository, add the
   variables from Step 2, then deploy.
3. Open `https://<your-app>.vercel.app/check/` — the check page should load and
   show a report form.
4. Open `https://<your-app>.vercel.app/auth/login` — you should be redirected to
   GitHub's OAuth consent screen. Approve it and confirm you return to
   `/auth/callback/` with a report instead of an error.
5. Check the function logs if a request fails: a missing variable produces a
   startup error listing all missing names.

## Troubleshooting

- **"missing environment: ..."** — one or more variables from Step 2 were not
  set for the relevant Vercel environment (production vs preview).
- **GitHub reports a redirect URI mismatch** — the callback URL in the OAuth App
  must be exactly `https://<your-app>.vercel.app/auth/callback/`.
- **Callback shows an error** — check that `STATE_SECRET` is stable between
  deployments; changing it invalidates an in-flight OAuth state.
