# Local Toolchain Guide

GitVerse ships a `Makefile` and cross-platform verification scripts (`scripts/verify-all.sh` and `scripts/verify-all.ps1`) so contributors on Linux, macOS, and Windows can run builds, tests, linting, and generated-docs checks locally before opening a pull request.

---

## Prerequisites

- **Go** (for building, vetting, testing, and `cmd/gendocs`)
- **Node.js** (for running `node --test "internal/webui/jstest/*.test.mjs"`)
- **Make** (optional, for `Makefile` targets)

---

## 1. Using the `Makefile`

The root `Makefile` defines the following targets:

| Target | Command(s) | Purpose |
| :--- | :--- | :--- |
| `make all` | `test` followed by `build` | Default target; runs the full test suite and builds the CLI. |
| `make build` | `go build -v ./cmd/gitverse` | Compiles the `gitverse` CLI binary. |
| `make test` | `go test -v -race ./...` and `node --test "internal/webui/jstest/*.test.mjs"` | Runs Go unit tests with the race detector and client-side JavaScript tests. |
| `make lint` | `gofmt -l .` and `go vet ./...` | Lists unformatted Go files and runs `go vet` across all packages. |
| `make gendocs` | `go run ./cmd/gendocs` | Regenerates `README.md`, `site/`, and related derived artifacts. |
| `make clean` | `rm -rf dist/` | Removes the `dist/` build output directory. |

Example usage:

```bash
make lint
make test
make build
```

---

## 2. One-Command Verification Scripts

Both verification scripts run the same four checks in order and stop immediately if any step fails:

1. `go vet ./...`
2. `go test ./...`
3. `go run ./cmd/gendocs -check`
4. `node --test "internal/webui/jstest/*.test.mjs"`

### Linux and macOS (`scripts/verify-all.sh`)

```bash
bash scripts/verify-all.sh
```

Or run it directly if executable (`set -euo pipefail` is enabled):

```bash
./scripts/verify-all.sh
```

### Windows PowerShell (`scripts/verify-all.ps1`)

```powershell
.\scripts\verify-all.ps1
```

The script sets `$ErrorActionPreference = "Stop"` so any failing command halts execution right away.

---

## 3. Keeping `site/` and `README.md` in Sync (`cmd/gendocs`)

Derived artifacts—including the `README.md` achievement table and demo SVG, the static site under `site/`, `achievements.json`, `llms.txt`, and the sitemap—are generated from the Go source (`internal/catalog` and `cmd/gendocs`) so documentation and site output stay in sync.

### Regenerate Derived Files

Run this after changing `internal/catalog` or any generator template/metadata:

```bash
go run ./cmd/gendocs
```

Or via `Makefile`:

```bash
make gendocs
```

### Check Without Writing (`-check`)

To verify that all generated files are up to date without modifying the working tree (the same check run by `verify-all` and CI):

```bash
go run ./cmd/gendocs -check
```

If any generated file is stale, `gendocs -check` exits with a non-zero status and lists the out-of-date paths, prompting you to run `go run ./cmd/gendocs`.
