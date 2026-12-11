# GitHub CLI (`gh`) Integration & Authentication Guide

GitVerse automatically reuses an existing GitHub CLI (`gh`) authentication session so you can run private-repository-aware checks without manually copying or pasting personal access tokens.

---

## 1. Zero-Config Auth Flow

When GitVerse runs, it checks for an active `gh` CLI session:

1. **Authenticated (`gh auth login`):** GitVerse detects your `gh` credentials automatically and uses them for GitHub API requests, including private repositories.
2. **Unauthenticated fallback:** If `gh` is not installed or not logged in, GitVerse falls back to unauthenticated public API requests.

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

## 3. Why Private Checks Matter

Using an authenticated `gh` session provides two major benefits:

- **Higher Rate Limits:** Lifts the anonymous GitHub API limit from **60 requests/hour** to **5,000 requests/hour**.
- **Private Repository Access:** Enables GitVerse to include private repository pull requests, issues, and milestones in your checks.

---

## 4. Troubleshooting

### Expired or Missing Scopes

If your session expires or lacks repository permissions, refresh your token with the `repo` scope:

```bash
gh auth refresh -s repo
```

### Overriding with `GH_TOKEN`

In CI/CD environments or when you want to use a dedicated token without changing your local `gh` session, set the `GH_TOKEN` environment variable:

```bash
export GH_TOKEN="ghp_your_token_here"
```

On Windows PowerShell:

```powershell
$env:GH_TOKEN = "ghp_your_token_here"
```

### Further Help

For additional authentication issues, see [docs/TROUBLESHOOTING_AUTH.md](../TROUBLESHOOTING_AUTH.md).
