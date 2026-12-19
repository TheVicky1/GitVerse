# Docker & Self-Hosted Container Quickstart

This guide covers building GitVerse with the repository's `Dockerfile`, running it with
`docker-compose.yml`, configuring the web application's environment variables, and
verifying the running services.

---

## 1. What the repository actually ships

| File | Behavior |
| :--- | :--- |
| `Dockerfile` | Two-stage build. The `golang:1.24-alpine` builder downloads modules and compiles `./cmd/gitverse` with `CGO_ENABLED=0 GOOS=linux` into a static binary. The runtime stage is `scratch`, holding only the binary and CA certificates, with `ENTRYPOINT ["/bin/gitverse"]`. |
| `docker-compose.yml` | Builds the same image, runs it with `command: ["/bin/gitverse", "--help"]`, passes `PORT=8080`, and publishes port `8080:8080`. |
| `web/handlers.go` (`FromEnv`) | Reads and validates the environment variables required by the web application (see section 5). |

The container image runs the GitVerse **CLI**. The website is the static `site/`
directory plus the Go functions under `api/`, deployed to Vercel. For local web
development the repository provides `cmd/devserver`. The shipped container does not
serve the website, so container web verification is out of scope. The only web check
is against the local development server in section 6.

---

## 2. Prerequisites

- Docker Engine 20.10+ or Docker Desktop.
- Docker Compose v2 (the `docker compose` command).
- Go 1.27+ only if you want to run the web application locally: that is the version
  `go.mod` requires, and CI installs it from `go.mod`. Older Go releases can
  auto-download the matching toolchain when `GOTOOLCHAIN=auto` (the default).
- A GitHub OAuth App and a GitHub token if you want to exercise the web sign-in and
  `/result` endpoints.

Confirm the tooling:

```bash
docker --version
docker compose version
go version   # optional, web app only
```

---

## 3. Build and run the CLI container

Build the image from the repository root:

```bash
docker build -t gitverse .
```

Run the CLI:

```bash
docker run --rm gitverse --help
docker run --rm gitverse torvalds
docker run --rm gitverse torvalds --json
docker run --rm gitverse torvalds --markdown
```

To raise GitHub API rate limits, pass a token at runtime:

```bash
export GH_TOKEN=ghp_your_token_here
docker run --rm -e GH_TOKEN gitverse torvalds
```

The runtime is a `scratch` image: there is no shell and no package manager inside it.
Do not try `docker run --rm -it gitverse sh`. The CA certificates are copied in the
`Dockerfile`, so HTTPS requests from the binary work out of the box.

---

## 4. Docker Compose

Build and start the service:

```bash
docker compose build
docker compose up
```

Because the compose command is `["/bin/gitverse", "--help"]`, the container prints
the CLI usage and exits. That is expected; `docker compose up` is not a long-running
web server with the current compose file. Compose v2 may warn that the `version` key in
`docker-compose.yml` is obsolete; the file still works.

Run one-off CLI commands through the same service (pass `GH_TOKEN` to respect rate limits):

```bash
docker compose run --rm -e GH_TOKEN gitverse torvalds
docker compose run --rm -e GH_TOKEN gitverse torvalds --markdown
```

`PORT=8080` and the `8080:8080` mapping are declared for a web listener. The CLI never
binds a port, so nothing answers on <http://localhost:8080> while the command is
`--help`.

To make `docker compose up` run something else, override the command in a
`docker-compose.override.yml`. The image already sets `/bin/gitverse` as its
entrypoint, so pass only the arguments:

```yaml
services:
  gitverse:
    command: ["torvalds"]
```

---

## 5. Environment configuration for the web application

`web.FromEnv` requires all of the following variables. They are consumed by the web
handlers (`api/*` on Vercel, or `cmd/devserver` locally), not by the CLI container.

| Variable | Purpose | Notes |
| :--- | :--- | :--- |
| `GITHUB_CLIENT_ID` | OAuth App client ID | Used for the sign-in redirect. |
| `GITHUB_CLIENT_SECRET` | OAuth App client secret | Used for the token exchange and revoke. |
| `GH_BOT_TOKEN` | GitHub token for public reports | Used by `/result` and `/api/stars`. |
| `STATE_SECRET` | Signs the OAuth state cookie | Must be at least 32 bytes. `openssl rand -base64 32` produces 44 characters. |
| `BASE_URL` | Public origin of the deployment | Must include the scheme, for example `http://localhost:8787`. A trailing `/` is trimmed. If empty, `FromEnv` falls back to `https://$VERCEL_PROJECT_PRODUCTION_URL` when that is set. |

Create a local file (never commit it):

```bash
umask 077
cat > .env.local <<EOF
GITHUB_CLIENT_ID=your_client_id
GITHUB_CLIENT_SECRET=your_client_secret
GH_BOT_TOKEN=ghp_your_bot_token
STATE_SECRET=$(openssl rand -base64 32)
BASE_URL=http://localhost:8787
EOF
```

Restrict the file's permissions if it already exists:

```bash
chmod 600 .env.local
```

`.gitignore` already excludes `.env.local` and `.env*.local`. Do not bake secrets into
the image with `docker build --build-arg`; they would persist in the image layers. Pass
them at runtime instead.

These variables are for the web application, not the `gitverse` CLI container, so
do not inject `.env.local` into the compose service. `cmd/devserver` loads it
directly when you run the web app locally (see section 6).

The OAuth App callback URL must be `${BASE_URL}/auth/callback`, for example
`http://localhost:8787/auth/callback`.

If a required value is empty, `FromEnv` fails with the missing names, sorted, and never
the values:

```text
missing environment: BASE_URL, GH_BOT_TOKEN
```

If `STATE_SECRET` is too short:

```text
STATE_SECRET must be at least 32 bytes (openssl rand -base64 32)
```

---

## 6. Run and verify the web application locally

Start the development server:

```bash
go run ./cmd/devserver
```

It loads `.env.local`, forces `BASE_URL=http://localhost:8787`, and listens on
`127.0.0.1:8787`, serving the static site from `site/` plus the web handlers.

In another terminal, check the endpoints:

```bash
curl -sS -o /dev/null -w '%{http_code}\n' http://localhost:8787/
curl -sS -o /dev/null -w '%{http_code}\n' "http://localhost:8787/result?u=torvalds"
```

Expected results:

- `/` returns `200` and serves the static site from `site/`.
- `/result?u=torvalds` returns `200` with the HTML report when `GH_BOT_TOKEN` is valid
  and GitHub is reachable. The handler has a 50 second budget, so a very large account
  can return `504`, an unknown user returns `404`, and an invalid username returns `400`.
- `/auth/login` returns `302` to GitHub. It requires a real OAuth App whose callback is
  `${BASE_URL}/auth/callback`.

To inspect the report body:

```bash
curl -sS "http://localhost:8787/result?u=torvalds" | head -n 20
```

---

## 7. Container verification checklist

```bash
# Build the image
docker build -t gitverse .

# Confirm the binary runs
docker run --rm gitverse --version

# Confirm a real report renders
docker run --rm gitverse torvalds --json | head -n 5

# Confirm the compose service builds and runs its configured command
docker compose up
```

The compose command exits after printing the help text. Use
`docker compose run --rm gitverse <command>` for anything that should keep running or
produce a report.

---

## 8. Troubleshooting

| Symptom | Cause and fix |
| :--- | :--- |
| `exec format error` | The image was built for a different CPU architecture. Rebuild with `docker build --platform linux/amd64 -t gitverse .` (or `linux/arm64`). |
| `missing environment: ...` | One or more of the five `FromEnv` variables is empty. Set every name listed in the error. |
| `STATE_SECRET must be at least 32 bytes` | Regenerate with `openssl rand -base64 32`. |
| `docker compose up` exits immediately | Expected: the compose command is `--help`. Override it or use `docker compose run`. |
| Nothing responds on port 8080 | The CLI does not listen on a port. The mapping is reserved for a web server, which the current image does not contain. |
| GitHub rate limit errors | Pass `GH_TOKEN` (or `GITHUB_TOKEN`) at runtime for a higher limit. |
| TLS or certificate errors | The `Dockerfile` copies the builder's CA bundle. To trust a private CA, rebuild the image with your certificate added. |
