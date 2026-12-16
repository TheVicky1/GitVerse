# Third-Party Notices and Attributions

**GitVerse** is distributed under the [MIT License](LICENSE). This file documents upstream software, third-party assets, and dependencies incorporated into or referenced by this repository.

---

## 1. Upstream Codebase Attribution

- **Project:** [`nmloc/gh-achievements`](https://github.com/nmloc/gh-achievements)
- **License:** MIT License
- **Copyright:** `Copyright (c) 2026 nmloc`

Portions of GitVerse are derived from `nmloc/gh-achievements`, including the core achievement catalog structure, GitHub profile/detail HTML parsing and test fixtures (`internal/official/testdata/`), progress calibration/reporting logic, terminal/web rendering, OAuth PKCE/revocation handlers, `cmd/devserver`, `cmd/gendocs`, `api/` handlers, `pages/`, `scripts/readme-screenshots.mjs`, `.github/` workflow/template foundations, `main.go`, `main_test.go`, `vercel_imports_test.go`, and `vercel.json` routing.

Original GitVerse additions and modifications by Vicky Patel (`@TheVicky1`) and contributors—including `cmd/gitverse`, `internal/cli` (`completion`, `--badge`, `--markdown`), `api/stars`, the Space Aurora UI overhaul, container/Kubernetes guides, and the extended `docs/` suite—are copyright `Copyright (c) 2026 Vicky Patel` and contributors under the MIT License.

---

## 2. Community Achievement References & Artwork

- **Project:** [`Schweinepriester/github-profile-achievements`](https://github.com/Schweinepriester/github-profile-achievements)
  - **License:** MIT License
  - **Usage:** Referenced in `internal/catalog/catalog.go` and `internal/catalog/images.go` (pinned image URLs for the switched-off `heart-on-your-sleeve` and `open-sourcerer` badges).
- **Project:** [`drknzz/GitHub-Achievements`](https://github.com/drknzz/GitHub-Achievements)
  - **License:** MIT License
  - **Usage:** Referenced in `internal/catalog/catalog.go` for community-documented achievement thresholds and behavior.
- **GitHub Badge Artwork (`github.githubassets.com`):** Official badge images are loaded at runtime from GitHub's CDN and are not redistributed inside this repository.

---

## 3. Bundled Fonts

The font files under `internal/webui/static/fonts/` and `site/fonts/` (`bricolage-grotesque.woff2`, `space-grotesk-400.ttf`, `space-grotesk-700.ttf`, `playfair-display-400.ttf`, `playfair-display-700.ttf`, `press-start-2p.ttf`) are licensed under the **SIL Open Font License, Version 1.1** (`OFL.txt` is bundled alongside the font files in both directories).

---

## 4. Go Dependencies

- [`github.com/cli/go-gh/v2`](https://github.com/cli/go-gh) — **MIT License** (along with its transitive dependencies tracked in `go.mod` and `go.sum`).
