# GitHub OAuth App Registration & PKCE Flow Guide

This guide walks contributors through registering a local GitHub OAuth App for `cmd/devserver` (`http://localhost:8787`) and explains how GitVerse implements PKCE (`S256`) and attempted token revocation.

---

## 1. Registering a Local Dev OAuth App

Create a dedicated GitHub OAuth App for local development at **GitHub → Settings → Developer settings → OAuth Apps → New OAuth App**:

| Field | Value |
|---|---|
| **Application name** | `GitVerse Local Dev` (or any name you prefer) |
| **Homepage URL** | `http://localhost:8787` |
| **Authorization callback URL** | `http://localhost:8787/auth/callback` |

> **Note:** `cmd/devserver/main.go` sets `BASE_URL` to `http://localhost:8787` and serves static files from `site/`. `web/handlers.go` passes `c.BaseURL + "/auth/callback"` as `redirect_uri`, which GitHub redirects to and `site/` serves with `Referrer-Policy: no-referrer` and `Cache-Control: no-store`.

After creating the app, copy the **Client ID** and generate a **Client Secret**.

---

## 2. Configuring `.env.local`

Create `.env.local` in the repository root (loaded by `cmd/devserver/main.go`; never commit this file):

```env
GITHUB_CLIENT_ID=your_dev_oauth_client_id
GITHUB_CLIENT_SECRET=your_dev_oauth_client_secret
GH_BOT_TOKEN=ghp_your_local_personal_access_token
STATE_SECRET=replace_with_at_least_32_random_bytes
```

### Variable Reference

| Variable | Purpose |
|---|---|
| `GITHUB_CLIENT_ID` | Client ID of your local GitHub OAuth App. |
| `GITHUB_CLIENT_SECRET` | Client Secret of your local GitHub OAuth App (used for token exchange and token revocation). |
| `GH_BOT_TOKEN` | GitHub token used for public/unauthenticated report lookups. |
| `STATE_SECRET` | Secret key (minimum 32 bytes) used to HMAC-SHA256 sign the `gha_oauth` state cookie. |

Generate a strong `STATE_SECRET` with:

```sh
openssl rand -base64 32
```

Start the local dev server:

```sh
go run ./cmd/devserver
```

The server listens on `127.0.0.1:8787` and exposes `http://localhost:8787`.

---

## 3. PKCE (`S256`) + Token Revocation Attempt

GitVerse never persists GitHub user tokens in a database, session store, or browser storage. Within GitVerse, the token is held only in volatile RAM for the duration of a single `POST /api/private` request and is then revoked on a best-effort basis via `defer` (if GitHub's revocation call fails, the token may remain valid on GitHub until it expires or is manually revoked).

```text
Browser                    GitVerse (/auth/login & /api/private)          GitHub
  |                                      |                                  |
  |-- GET /auth/login ------------------>|                                  |
  |                                      |-- NewState(): nonce + verifier   |
  |<-- 302 + Set-Cookie: gha_oauth ------|                                  |
  |    (HMAC-signed StateClaims)         |                                  |
  |                                                                         |
  |-- GET /login/oauth/authorize (state=nonce, code_challenge=S256) ------->|
  |<-- 302 /auth/callback?code=...&state=nonce -----------------------------|
  |                                      |                                  |
  |-- POST /api/private (code, state) -->|                                  |
  |                                      |-- VerifyState() + clear cookie   |
  |                                      |-- Exchange(code, code_verifier)->|
  |                                      |<-- access_token (in RAM only) ---|
  |                                      |-- Fetch user + compile report -->|
  |                                      |-- defer Revoke(access_token) --->|
  |<-- 200 HTML report ------------------|                                  |
```

### Step 1: `GET /auth/login` (`web/handlers.go`, `web/oauth.go`)

1. `NewState` (`web/oauth.go`) generates:
   - A random 18-byte base64url `Nonce`.
   - A random 32-byte base64url PKCE `Verifier` (43 characters, meeting the RFC 7636 minimum).
   - An `Issued` Unix timestamp.
2. `SignState` serializes `StateClaims` (`n`, `v`, `t`) and appends an HMAC-SHA256 signature using `STATE_SECRET` (`payload.signature`).
3. `Config.Login` (`web/handlers.go`) sets the `Cache-Control: no-store` HTTP response header and sets the `gha_oauth` cookie with:
   - `HttpOnly: true`
   - `SameSite: Lax`
   - `Secure: !isLocalhost(c.BaseURL)` (`false` only on `localhost` / `127.0.0.1`)
   - `MaxAge: 600` (`StateMaxAge = 10 * time.Minute`)
4. `GitHub.Authorize` redirects the user to `https://github.com/login/oauth/authorize` with `scope=repo`, `state=<nonce>`, `code_challenge=<Challenge(verifier)>`, `code_challenge_method=S256`, and `allow_signup=false`.

### Step 2: `POST /api/private` (`web/handlers.go`, `web/oauth.go`)

1. **Cookie & state verification:** `Config.Private` immediately clears the `gha_oauth` cookie (`MaxAge: -1`), validates `POST` with `application/x-www-form-urlencoded`, and calls `VerifyState` to check the HMAC signature, constant-time `Nonce` match, and `StateMaxAge` (`10 * time.Minute`).
2. **PKCE token exchange:** `GitHub.Exchange` sends `client_id`, `client_secret`, `code`, `redirect_uri`, and `code_verifier` to `https://github.com/login/oauth/access_token`. Any refresh token is ignored.
3. **Token revocation attempt:** Immediately after `Exchange` succeeds, `Config.Private` registers a `defer` block that calls `GitHub.Revoke` (`DELETE /applications/{client_id}/token` with Basic Auth). It uses a fresh `context.WithTimeout(context.Background(), revokeTimeout)` (`revokeTimeout = 8 * time.Second`) so revocation is attempted even if the client cancels the request or the report build times out. If GitHub rejects the request or the attempt fails, the error is logged and the token may remain valid.
4. **Report compilation:** `GitHub.Login` and the report builder use the token in volatile RAM only, render the response, and let the deferred `Revoke` attempt to delete the access token. The OAuth App grant remains and can be reused on a later sign-in.
