# Reverse-Calibration & Provenance Model

GitVerse never guesses achievement progress. Every metric reported by `internal/progress/progress.go` and `internal/report/report.go` carries an explicit **provenance** (`source`) so users and contributors know exactly how the number was derived.

---

## 1. The Three Provenance Categories (`internal/progress/progress.go`)

- **`official`**: Extracted directly from GitHub's profile and `/detail` HTML pages.
- **`calibrated`**: Counted via the GitHub API and reconciled against an official milestone named by GitHub.
- **`counted`**: Counted via the GitHub API where no public calibration milestone exists.

---

## 2. How Pull Shark Calibration Works (`internal/report/report.go`)

When calibrating **Pull Shark** (merged pull requests):

1. GitVerse inspects the official tier and milestone ordinals from GitHub's `/detail` page.
2. If a milestone is private or inaccessible (`"inaccessible"`), GitVerse preserves the official tier floor rather than undercounting.
3. API search totals are reconciled with official milestone ordinals so the reported count never falls below the earned tier threshold.

---

## 3. Why Starstruck & Galaxy Brain Differ

- **Starstruck**: Checks the highest-starred owned repository via the GitHub API and compares it against the official tier thresholds.
- **Galaxy Brain**: Marked as `counted` using GraphQL `AcceptedAnswers` (answered discussions), since GitHub does not expose an exact public milestone count on the detail page.
