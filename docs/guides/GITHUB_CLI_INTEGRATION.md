# GitHub CLI (`gh`) Integration & Authentication Guide

GitVerse automatically reuses an existing GitHub CLI (`gh`) authentication session so you can run private-repository-aware checks without manually copying or pasting personal access tokens.

---

## 1. Zero-Config Auth Flow

When GitVerse runs (`internal/cli/cli.go`, `internal/counters/counters.go`), it checks for an active `gh` CLI session:

1. **Authenticated (`gh auth login` or `GH_TOKEN`):** GitVerse detects your credentials automatically and uses them for GitHub REST and GraphQL requests, including bare `gitverse` (defaults to your signed-in account) and private repository metrics.
2. **Unauthenticated fallback (`gitverse <username>`):** If `gh` is not installed or not logged in, you must pass an explicit username (`gitverse <username>`). GitVerse falls back to unauthenticated public REST requests—merged PRs and owned repository stars still count, while GraphQL-only data (Galaxy Brain accepted answers, Public Sponsor, and highlight flags) is skipped. Running bare `gitverse` without a username or active session exits with an error.

---

## 2. Quick Setup

### Install `gh`

- **macOS (Homebrew):**
  ```bash
  brew install gh
  ```
- **Linux (Debian/Ubuntu):**
  ```bash
  sudo apt update && sudo apt install gh
  ```
- **Windows (winget):**
  ```powershell
  winget install --id GitHub.cli
  ```

### Authenticate and Verify

1. Log in to GitHub:
   ```bash
   gh auth login
   ```
   Follow the interactive prompts (select **GitHub.com**, **HTTPS**, and authenticate via browser or token).

2. Verify your active session:
   ```bash
   gh auth status
   ```
   You should see `Logged in to github.com account <your-username>`.

---

## 3. Why Authenticated Checks Matter

Using an authenticated `gh` session provides two major benefits:

- **Higher Rate Limits:** Lifts the anonymous GitHub REST API limit from **60 requests/hour** (per IP) to **5,000 requests/hour** (per account) for core REST/GraphQL endpoints. Search endpoints (used for `MergedPRs`) have a separate **30 requests/minute** limit.
- **Private & GraphQL Coverage:** Enables GitVerse to include private repository merged pull requests, owned repository stars, and GraphQL-only metrics (accepted discussion answers, sponsorships, and highlight flags) in your checks.

---

## 4. Troubleshooting

### Expired or Missing Scopes

If your session expires or lacks repository permissions, refresh your token with the `repo` scope:

```bash
gh auth refresh -s repo
```

### Overriding & Recovering `GH_TOKEN`

`GH_TOKEN` takes precedence over your stored `gh` CLI session. In CI/CD environments—or when you want to use a dedicated token without changing your local `gh` login—set `GH_TOKEN`:

```bash
export GH_TOKEN="ghp_your_token_here"
```

On Windows PowerShell:

```powershell
$env:GH_TOKEN = "ghp_your_token_here"
```

If an expired or stale `GH_TOKEN` is set in your environment and blocks your local `gh` session, unset it to restore `gh auth login`:

```bash
unset GH_TOKEN
```

On Windows PowerShell:

```powershell
Remove-Item Env:GH_TOKEN -ErrorAction SilentlyContinue
```

### Further Help

For additional authentication issues, see [docs/TROUBLESHOOTING_AUTH.md](../TROUBLESHOOTING_AUTH.md).
