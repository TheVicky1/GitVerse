# Live Canary & Gzipped HTML Fixtures Testing Guide

GitVerse parses GitHub's public profile and achievement detail HTML in `internal/official` because GitHub does not expose a public achievements API. To detect upstream HTML schema changes early while keeping regular unit tests fast and deterministic, GitVerse uses a two-layer strategy:

1. **Weekly Live Canary** (`.github/workflows/canary.yml` + `internal/official/canary_test.go`)
2. **Offline Gzipped HTML Fixtures** (`internal/official/testdata/*.html.gz` + `internal/official/fixtures_test.go`)

---

## 1. Why GitVerse Uses a Weekly Canary

Because `github.com` can change its achievement markup or CSS classes at any time, offline tests alone cannot catch live schema drift.

- `.github/workflows/canary.yml` runs on a weekly Monday schedule (and can be triggered manually via `workflow_dispatch`).
- If the canary fails, the workflow automatically opens a `canary` issue (if one is not already open) so maintainers are alerted immediately.

---

## 2. Running Canary Tests Locally

Canary tests are guarded behind the `canary` build tag so `go test ./...` stays offline by default.

Run the live canary suite:

```bash
go test -tags canary ./internal/official -run Canary -v
```

Test failure-handling behavior without waiting for a real GitHub outage:

```bash
CANARY_SIMULATE_FAILURE=true go test -tags canary ./internal/official -run Canary -v
```

---

## 3. Offline Gzipped Fixtures (`internal/official/testdata/`)

`internal/official/fixtures_test.go` loads compressed `.html.gz` snapshots from `internal/official/testdata/` and verifies:

- `ParseEarned`
- `ParseHighlights`
- `ParseDetail`

Running `go test ./internal/official/...` executes these fixture tests deterministically offline without making any network requests.
