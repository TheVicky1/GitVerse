# Static Site Generator (`cmd/gendocs`) & Golden Tests Guide

`cmd/gendocs` is the single generator behind the committed static website, the README tables and most machine-readable files in this repository. Everything it writes comes from `internal/catalog` and the shared templates, so the CLI, the site, `achievements.json`, `llms.txt`, the sitemap, the Atom feed and the README cannot drift apart.

Never edit a generated file by hand. Change the source (catalog, template or generator), regenerate, and commit the generated output with the source change.

---

## 1. Commands

Run these commands from the repository root:

```bash
# Regenerate every generated file in place
go run ./cmd/gendocs

# Fail (exit code 1) if any committed generated file is missing or out of date
go run ./cmd/gendocs -check

# Run the generator's own tests
go test ./cmd/gendocs

# Update the golden HTML files after an intended rendering change
go test ./web -update

# Run the whole Go test suite
go test ./...
```

- `go run ./cmd/gendocs` writes only files whose bytes differ from what is on disk and prints `wrote <path>` for each one.
- `go run ./cmd/gendocs -check` never writes; it collects stale paths and exits with `out of date, run 'go run ./cmd/gendocs'` followed by the list.
- CI (`.github/workflows/test.yml`) runs `go test -v -race ./...`, the Node tests, and `go run ./cmd/gendocs -check`. A stale generated file fails the pull request.

---

## 2. Source files in `cmd/gendocs/`

| File | Responsibility |
| :--- | :--- |
| [`doc.go`](../../cmd/gendocs/doc.go) | Package comment for the command. |
| [`main.go`](../../cmd/gendocs/main.go) | Entry point (`main()`, the `-check` flag), `generate()`, and the shared builders: `readmeTable()`, `readmeBadges()`, `catalogJSON()`, `webManifest()`, `robotsTxt()`, `llmsTxt()`, `llmsFull()`, `sitemapURLs()`, `sitemap()`, `openSearchXML()`, `verificationFiles()`, plus the README marker helper `replaceBetween()`. |
| [`site.go`](../../cmd/gendocs/site.go) | `sitePages()` builds every static HTML page from templates in `internal/webui/templates/` and adds Schema.org JSON-LD with `websiteLD()`, `organizationLD()`, `collectionPageLD()`, `achievementListLD()`, `techArticleLD()`, `faqLD()` and `breadcrumbLD()`. |
| [`agent.go`](../../cmd/gendocs/agent.go) | Trust page content (`trustPages`: `about`, `privacy`), `whenToUse()`, the Markdown twins (`markdownPages()`), `markdownNotFound()` and `markdownFooter()`. |
| [`feed.go`](../../cmd/gendocs/feed.go) | `atomFeed()`, which builds the Atom 1.0 catalog feed from `catalog.Achievements` and `catalog.LastVerified`. |
| [`svg.go`](../../cmd/gendocs/svg.go) | SVG artwork: `terminalSVG()` (README demo), `socialSVG()` (1280×640 social preview) and `checkButtonSVG()` (README button). |
| [`vercel.go`](../../cmd/gendocs/vercel.go) | `vercelJSON()`, which builds `vercel.json` from `web.SecurityHeaders()`, `web.MarkdownRoute` and `web.MarkdownAccept`; `redirectPages()` and `sitemapPaths()`. |

Tests live next to the sources: `readme_test.go`, `site_test.go`, `agent_test.go` and `vercel_test.go`.

---

## 3. What `generate()` writes

| Output path | Built by | Notes |
| :--- | :--- | :--- |
| `README.md` | `replaceBetween()` + `readmeTable()` + `readmeBadges()` | Replaces only the text between `<!-- catalog:start -->` / `<!-- catalog:end -->` and `<!-- badges:start -->` / `<!-- badges:end -->`. The rest of the README is hand-written. |
| `docs/demo.svg` | `terminalSVG()` | Colored terminal rendering of the demo report for `torvalds`. |
| `docs/social.svg` | `socialSVG()` | Source for the social preview image. `docs/social.png` is rendered separately by `scripts/social-png.sh` and is not checked by `-check`. |
| `docs/check-button.svg` | `checkButtonSVG()` | Self-contained README call-to-action artwork. |
| `site/index.html`, `site/achievements/index.html`, `site/achievements/<slug>/index.html`, `site/methodology/index.html`, `site/check/index.html`, `site/about/index.html`, `site/privacy/index.html`, `site/auth/callback/index.html`, `site/404.html` | `sitePages()` | Rendered through the shared layout in `internal/webui/templates/`. |
| `site/achievements.json` | `catalogJSON()` | Complete catalog as JSON. |
| `site/site.webmanifest` | `webManifest()` | PWA manifest. |
| `site/opensearch.xml` | `openSearchXML()` | OpenSearch descriptor for `/result?u={searchTerms}`. |
| `site/feed.xml` | `atomFeed()` | Atom 1.0 feed of every catalog badge. |
| `site/llms.txt`, `site/llms-full.txt` | `llmsTxt()`, `llmsFull()` | Agent-facing guides. |
| `site/robots.txt`, `site/sitemap.xml` | `robotsTxt()`, `sitemap()` | Crawl rules and sitemap, using `catalog.LastVerified` as `lastmod`. |
| `site/google398fb29c0f7ca94a.html` | `verificationFiles()` | Google Search Console ownership proof. |
| `site/.nojekyll` | `generate()` | Empty file. |
| `web/markdown/**/index.md`, `web/markdown/404.md` | `markdownPages()`, `markdownNotFound()` | Markdown twins embedded in `web/markdown.go` for `Accept: text/markdown`. |
| `vercel.json` | `vercelJSON()` | Rewrites, Markdown route, headers and security headers. |
| `pages/**/index.html`, `pages/404.html`, `pages/.nojekyll` | `redirectPages()` | Old GitHub Pages URLs that redirect to the same path on Vercel. |

`sitePages()` keys are prefixed with `site/`; the Markdown twins are written under `web/markdown/` so the `//go:embed markdown` directive in `web/markdown.go` picks them up.

---

## 4. Golden tests

The `web` package compares rendered result HTML against committed golden files:

- Golden files: [`web/testdata/result-public.html`](../../web/testdata/result-public.html) and [`web/testdata/result-private.html`](../../web/testdata/result-private.html).
- Tests: `TestRenderResult_golden` in [`web/render_test.go`](../../web/render_test.go). It calls `RenderResultPage` for the public page and `RenderResultFragment` for the signed-in fragment, then compares each result byte for byte with the golden file.
- The `golden()` helper registers a package test flag:

```go
var update = flag.Bool("update", false, "rewrite golden files")
```

When the flag is set, the helper writes the current output to `web/testdata/<name>` before comparing. A mismatch without `-update` fails with `result-public.html differs (run with -update if intended)`.

Update the golden files only for an intended rendering change:

```bash
# Regenerate both golden files
go test ./web -update

# Or update only the golden test
go test ./web -run TestRenderResult_golden -update
```

Review the diff in `web/testdata/` before committing. If the change was not intended, fix the template or handler instead of updating the golden file.

The rest of the `web` package (`handlers_test.go`, `headers_test.go`, `markdown_test.go`, `oauth_test.go`, `share_test.go`, `view_test.go`) and the `cmd/gendocs` tests check contracts around the rendered output: security headers, Markdown negotiation, routing in `vercel.json`, one `<h1>` per page, canonical URLs, JSON-LD and the Atom/OpenSearch links.

---

## 5. Typical workflow

1. Change the source: `internal/catalog`, `internal/webui/templates/`, or a file in `cmd/gendocs/`.
2. Run `go run ./cmd/gendocs`.
3. Run `go test ./...` and `node --test internal/webui/jstest/*.test.mjs`.
4. If result HTML changed on purpose, run `go test ./web -update` and review `web/testdata/`.
5. Run `go run ./cmd/gendocs -check` to confirm nothing is stale.
6. Commit the source and the regenerated files together.

---

## 6. Related guides

- [Technical SEO, Structured Data & Search Indexing Guide](TECHNICAL_SEO_GUIDE.md)
- [Atom Feed (`feed.xml`) & OpenSearch Integration Guide](FEED_AND_OPENSEARCH_GUIDE.md)
- [Content-Negotiated Markdown (`Accept: text/markdown`)](MARKDOWN_CONTENT_NEGOTIATION.md)
- [Adding New Achievements to `internal/catalog`](../architecture/ADDING_NEW_ACHIEVEMENTS.md)
- [WebUI JavaScript Testing Guide](WEBUI_TESTING_GUIDE.md)
