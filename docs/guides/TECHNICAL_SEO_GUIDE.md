# Technical SEO, Structured Data & Search Indexing Guide

GitVerse generates its static website and the files that search engines use to discover it.
This guide shows where those files come from and how to check changes to them.

## Static generation workflow

Run these commands from the repository root:

```bash
# Regenerate the site, search metadata and deployment configuration
go run ./cmd/gendocs

# Fail if any committed generated file is missing or out of date
go run ./cmd/gendocs -check
```

Change the generator, not the generated output, and commit both the source change and the regenerated files.

| File | Responsibility |
| --- | --- |
| [`cmd/gendocs/main.go`](../../cmd/gendocs/main.go) | Collects and writes every generated file in `generate()`. Also builds `site/sitemap.xml`, `site/robots.txt` and `site/opensearch.xml`. |
| [`cmd/gendocs/site.go`](../../cmd/gendocs/site.go) | Defines the static pages in `sitePages()`, with their titles, descriptions and JSON-LD data. The shared layout is [`internal/webui/templates/layout.html`](../../internal/webui/templates/layout.html). |
| [`cmd/gendocs/vercel.go`](../../cmd/gendocs/vercel.go) | Generates `vercel.json`, including response headers and routes. `redirectPages()` generates the old GitHub Pages files under `pages/`, which redirect to the Vercel site. |

Vercel serves the static site from the `site/` directory.

## Crawl control and indexing

### Sitemap

`sitemapURLs()` lists the home page, `/achievements/`, `/methodology/`, `/check/`, every trust page and every achievement page.
`sitemap()` writes each URL with `catalog.LastVerified` as its `lastmod` value.
`robots.txt` points crawlers to this sitemap.
When you add an indexable static page, add its URL to `sitemapURLs()` as well.

### robots.txt

`robotsTxt()` generates `site/robots.txt`.
The default rule allows `/` and disallows `/auth/` and `/api/`.
Separate rules allow several search and AI crawlers.

### Noindex responses

`vercelJSON()` sets the `X-Robots-Tag: noindex` response header for:

- `/api/(.*)`
- `/result`, the user-specific results page
- `/auth/callback` and `/auth/callback/(.*)`

These routes are not included in the sitemap.

### Canonical URLs

The shared layout renders a canonical link from the page's `URL` field.
If a page sets `NoIndex`, the layout renders `<meta name="robots" content="noindex">` instead.
The sign-in callback page and the 404 page use this setting.
Every indexable static page must have exactly one canonical URL, and that URL must appear in the sitemap.

## Structured data

The builders in [`cmd/gendocs/site.go`](../../cmd/gendocs/site.go) use `ld()`, which encodes Schema.org data as JSON and escapes `<`, `>` and `&` so the result is safe inside a script element.
The layout writes each entry of the page's `JSONLD` field as an `application/ld+json` script.

| Schema | Builder | Used on |
| --- | --- | --- |
| `WebSite` with `SearchAction` | `websiteLD()` | Home page. The search action sends a username to `/result?u={search_term_string}`. |
| `CollectionPage` with `ItemList` | `collectionPageLD()`, `achievementListLD()` | `/achievements/`. The list uses the same badge groups shown on Explore, with positions starting at 1. |
| `TechArticle` | `techArticleLD()` | `/methodology/` and individual achievement pages. |
| `BreadcrumbList` | `breadcrumbLD()` | Explore, methodology, Track, trust pages and individual achievement pages. |
| `FAQPage` | `faqLD()` | Home page, and achievement pages that have FAQ entries. |

The home page also describes the application and its publisher with `SoftwareApplication` and `Organization` data, and `/check/` uses `WebApplication` data.

## OpenSearch

`openSearchXML()` in `cmd/gendocs/main.go` generates `site/opensearch.xml`.
It lets browsers add GitVerse as a search provider and sends the entered text to `/result?u={searchTerms}`.
The shared layout advertises the file with a link whose `rel` attribute is `search` and whose type is `application/opensearchdescription+xml`.

## Verification

Run the SEO tests from the repository root:

```bash
go test ./cmd/gendocs -run 'TestSitePages_(exploreAchievementItemList|jsonLDAndCanonicalIntegrity|homeWebSiteSearchActionJSONLD)|TestOpenSearchXMLAndLink' -v
node --test internal/webui/jstest/vercel-routes.test.mjs
go run ./cmd/gendocs -check
```

[`cmd/gendocs/site_test.go`](../../cmd/gendocs/site_test.go) contains these checks:

- `TestSitePages_jsonLDAndCanonicalIntegrity`: indexable pages have valid JSON-LD, one canonical URL that is in the sitemap, a title of at most 65 characters and a non-empty description.
- `TestSitePages_exploreAchievementItemList`: Explore describes its achievements as a collection.
- `TestSitePages_homeWebSiteSearchActionJSONLD`: the home page has the `WebSite` and `SearchAction` data.
- `TestOpenSearchXMLAndLink`: checks the OpenSearch descriptor and its link.

[`internal/webui/jstest/vercel-routes.test.mjs`](../../internal/webui/jstest/vercel-routes.test.mjs) checks that `X-Robots-Tag: noindex` applies to `/api/*`, `/result` and `/auth/callback*`, but not to the pages meant for search engines.
It also checks Markdown routing and caching headers.
