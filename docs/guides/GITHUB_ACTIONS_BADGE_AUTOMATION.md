# GitHub Actions & Cron Badge Tracking Guide

Automate GitHub achievement tracking in CI/CD or scheduled workflows using `gitverse --json <username>` and `jq`.

---

## 1. Using `gitverse --json` in Pipelines

Install the CLI in GitHub Actions:

```bash
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

Pass `${{ github.token }}` via `GH_TOKEN` to avoid anonymous GitHub API rate limits:

```bash
GH_TOKEN="${{ github.token }}" gitverse --json octocat > report.json
```

---

## 2. Parsing JSON Output with `jq`

The JSON report (`internal/report/report.go`) includes `user`, `achievements`, `officialTier`, `standing`, and `source` (`official`, `calibrated`, `counted`). Because `standing` and `source` use `omitempty` for non-counter or unearned badges, use `jq` fallbacks (`// "—"`) to avoid `null` values:

```bash
jq -r '
  "User: \(.user)",
  (.achievements[] | "- \(.name): tier=\(.officialTier) count=\(.standing.count // "—") source=\(.source // "official")")
' report.json
```

---

## 3. Example Scheduled Workflow (`.github/workflows/badge-tracker.yml`)

```yaml
name: Weekly Badge Tracker

on:
  schedule:
    - cron: '0 9 * * 1'
  workflow_dispatch:

jobs:
  track-badges:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/setup-go@v7
        with:
          go-version: '1.25'

      - name: Install GitVerse
        run: go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest

      - name: Generate Badge Summary
        env:
          GH_TOKEN: ${{ github.token }}
        run: |
          # Note: replace github.repository_owner with a personal username if running in an organization repo
          gitverse --json "${{ github.repository_owner }}" > report.json
          {
            echo "## GitHub Achievements Summary"
            jq -r '.achievements[] | "- **\(.name)**: tier `\(.officialTier)` (count: \(.standing.count // "—"), source: `\(.source // "official")`)"' report.json
          } >> "$GITHUB_STEP_SUMMARY"
```
