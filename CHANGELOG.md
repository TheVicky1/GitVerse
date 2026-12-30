## [Unreleased]
### Added
- **Explore Search & Result Sharing:** Added live search, category filters, URL query synchronization (`?q=&category=`), Clear Filters button, and `Escape`-to-clear shortcut on `/achievements/`, plus "Copy as Markdown" and Profile README badge snippet builder on `/result`.
- **Result link previews:** Public result pages now summarize earned badges in their Open Graph (`og:title`, `og:description`) and Twitter (`twitter:title`, `twitter:description`) metadata.
- **Atom feed:** Added `site/feed.xml` with one entry per achievement, and an autodiscovery link in the page layout.
- **CLI Enhancements:** Added `gitverse completion <bash|zsh|fish|powershell>`, `--badge <slug>` filter, `--markdown` table export, direct GitHub source URLs for public milestones (`--json` and text output), and expanded `internal/cli/cli_test.go` validation coverage.
- **SEO & Web Performance:** Added `hreflang="en"` and `x-default` alternate links, `og:image:type="image/png"` and `twitter:card="summary"` for badge pages, `og:type` (`article` vs `website`) and `og:locale` metadata, `Disallow: /result` in `robots.txt`, `Cache-Control` headers for `.css`/`.js`/`.xml`/`.txt`/`.json` static assets, `site/site.webmanifest` + `theme-color`/`apple-touch-icon` metadata, `site/opensearch.xml` + layout autodiscovery link, `X-Robots-Tag: noindex` on `/api/*` and `/result`, immutable `Cache-Control` headers for `/fonts/*` and static image assets, `preconnect`/`dns-prefetch` hints for GitHub badge CDN, per-badge `og:image`/`twitter:image`, explicit `twitter:*` card tags, `ItemList` JSON-LD on `/achievements/`, `bricolage-grotesque.woff2` font preload, and `decoding="async"`/`fetchpriority="high"` image attributes.
- **Accessibility & Testing:** Added Skip-to-Main-Content link, `role="status"` and `aria-live="polite"` announcements on check and callback pages, `Accept` quality-factor parsing in `web/markdown.go` + header tests, `internal/catalog/catalog_test.go` (`BySlug`, `KindTitle`, `IsTiered`, invariants), `web/headers_test.go` for `SecurityHeaders()`, `explore.test.mjs`, `callback.js` OAuth error state tests, `SearchAction` JSON-LD tests, `IsLogin` boundary tests, and `Standing()`/`IsAhead` boundary tests.
- **Documentation & Attribution:** Added guides for Technical SEO, Local Toolchain, WebUI Testing, Shell Completions, Local Dev Server, Portfolio Integration, Windows/macOS/Linux Installation, Adding New Achievements, LLMs.txt & GEO, Vercel Deployment, Achievements FAQ, Open Source Etiquette, Pull Shark, Starstruck, Quickdraw & YOLO, Finishing Touch, Galaxy Brain, Pair Extraordinaire, Public Sponsor, Retired/Disabled/Staff Badges, GitHub CLI (`gh`), OAuth PKCE, Rate Limit Cookbook, GitHub Actions automation, Reverse-Calibration & Provenance, Live Canary & Fixtures, Content-Negotiated Markdown, and Docker Self-Hosting, along with `NOTICE.md` and updated `LICENSE` attributions.

## [1.3.2] - 2026-11-18
### Added
- Complete infrastructure guides (Docker, Kubernetes, Environment Variables, Rate Limits).
- Automated GitHub Actions security scanning with `govulncheck` and Dependency Review.
- Full WCAG 2.1 AA accessibility audit and threat model documentation.
- Expanded developer tooling with Makefile, Docker Compose, and Windows verification scripts.

# Changelog

All notable changes to **GitVerse** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [v1.3.1] - 2026-11-18

### Added
- **Automated CI Security & Quality Workflows**: Added CodeQL static analysis and automated markdown link verification actions.
- **Structured Community Templates**: Added dedicated YAML issue templates for Feature Requests and Documentation Improvements, plus a standardized PR verification template.
- **Extended Technical Documentation Suite**: Added `docs/FAQ.md`, `docs/GLOSSARY.md`, `docs/API.md`, `docs/BENCHMARKS.md`, and `docs/ACHIEVEMENTS_GUIDE.md`.

---

## [v1.3.0] - 2026-10-31

### Added
- **Concurrent Concurrency Pipeline**: Refactored detail fetching so all badge detail requests, PR queries, and stargazer metrics execute concurrently in parallel via `Promise.all`.
- **Persistent Connection Pooling**: Integrated HTTP Keep-Alive agent (`https.Agent`) with connection reuse, cutting network roundtrip latency by up to 60%.
- **Request Coalescing & In-Memory Caching**: Added in-flight request deduplication and 5-minute memory caching, dropping cached response times down to 17ms.
- **Interactive Button Loading States**: Immediate button state transition (`[ ⟳ Checking… ]`) with locked width and `aria-busy` feedback on form submit.
- **Predictive Background Prefetching**: Debounced background prefetching on username typing and button hover.
- **Complete Open-Source Ecosystem**: Added comprehensive `docs/` folder, `CONTRIBUTORS.md`, `SUPPORT.md`, beginner zero-to-PR guide, and Windows development guide.

### Changed
- Replaced legacy author attributions with lead maintainer Vicky Patel ([@TheVicky1](https://github.com/TheVicky1)).
- Enhanced About page copy to executive technical prose with provenance categories: Official, Calibrated, and Counted.

---

## [v1.2.0] - 2026-10-18

### Added
- **Space Aurora Design System**: Complete luxury OLED dark mode overhaul (`#0a0a0b`) with mathematical orbital topographic contour backdrop.
- **Precious Metallic Tier Shelves**: Dedicated styles for Gold (`#c9971f`), Silver (`#e2e8f0`), Bronze (`#d97706`), and Base (`#71717a`) tiers.
- **Categorized Drawer Shelves**: Structured result layout dividing badges into *On display*, *Still to collect*, and *Archive*.
- **Mobile Responsive Drawer Menu**: Accessible keyboard navigation and mobile drawer toggle.

---

## [v1.1.0] - 2026-09-20

### Added
- **Vercel Web Intelligence Platform**: Cloud-deployed web checker hosted at `mygitverse.vercel.app`.
- **Zero-Retention OAuth**: "Sign in with GitHub" integration enabling private repository milestone calculation.
- **Instant Token Revocation**: Automatic serverless revocation of OAuth credentials upon request completion.
- **Content Negotiation**: Support for raw Markdown responses when requesting with `Accept: text/markdown`.

---

## [v1.0.0] - 2026-09-01

### Added
- **Initial Release of GitVerse**: Independent compiled Go command-line interface (`gitverse`).
- **Comprehensive Achievement Catalog**: Tracking 15 known GitHub badges and 6 profile highlights.
- **Reverse-Calibration Engine**: Accurate tier floor calculations for Pull Shark and Starstruck.
- **ANSI Terminal Shelves**: Stylized terminal formatting and machine-readable `--json` output mode.
- **Multi-Platform Binaries**: Pre-compiled binaries for Linux, macOS, and Windows (amd64, arm64).
