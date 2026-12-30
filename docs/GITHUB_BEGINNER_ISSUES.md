# 🌟 Open Issues & Contributor Catalog (23 Open Issues)

> GitVerse scopes contributor tasks into **self-contained micro-issues** with clear acceptance criteria and exact file pointers. Every issue below is currently **open** on [`TheVicky1/GitVerse`](https://github.com/TheVicky1/GitVerse/issues).

---

## 📊 Open Issues Summary by Category

| Category | Count | Labels | Target Areas |
| :--- | :---: | :--- | :--- |
| **Documentation & Playbooks** | 4 | `documentation`, `good first issue`, `markdown` | `docs/guides/` |
| **SEO & Web Performance** | 9 | `seo`, `performance`, `webui`, `enhancement`, `go` | `layout.html`, `home.html`, `result.html`, `cmd/gendocs/`, `web/` |
| **Accessibility & WebUI** | 1 | `accessibility`, `webui`, `good first issue` | `layout.html`, `style.css` |
| **Go CLI & Core Engine** | 2 | `cli`, `performance`, `enhancement`, `go` | `internal/cli/`, `internal/render/`, `internal/official/` |
| **Automated Testing** | 7 | `testing`, `security`, `cli`, `webui`, `go` | `cmd/devserver/`, `internal/progress/`, `internal/webui/`, `web/`, `internal/render/` |
| **Total Open Issues** | **23** | - | - |

---

## 📝 Documentation & Playbooks (4)

- [#268](https://github.com/TheVicky1/GitVerse/issues/268) - `docs(architecture): create Static Site Generator (cmd/gendocs) & Golden Tests guide (docs/guides/GENDOCS_ARCHITECTURE_GUIDE.md)`
- [#267](https://github.com/TheVicky1/GitVerse/issues/267) - `docs(guide): create CLI JSON Output & jq Automation Recipes guide (docs/guides/CLI_JSON_RECIPES.md)`
- [#260](https://github.com/TheVicky1/GitVerse/issues/260) - `docs(guide): create Web API & Serverless Endpoints guide (docs/guides/WEB_API_ENDPOINTS_GUIDE.md)`
- [#259](https://github.com/TheVicky1/GitVerse/issues/259) - `docs(seo): create Atom Feed (feed.xml) & OpenSearch Integration guide (docs/guides/FEED_AND_OPENSEARCH_GUIDE.md)`

---

## 🔍 SEO & Web Performance (9)

- [#262](https://github.com/TheVicky1/GitVerse/issues/262) - `feat(seo): add sitemap.xml and opensearch.xml links to llms.txt Optional section`
- [#261](https://github.com/TheVicky1/GitVerse/issues/261) - `feat(seo): add speakable WebPage JSON-LD schema on homepage for AEO/voice search`
- [#253](https://github.com/TheVicky1/GitVerse/issues/253) - `feat(seo): emit HTTP Link rel=canonical header on /api/markdown responses`
- [#252](https://github.com/TheVicky1/GitVerse/issues/252) - `feat(seo): add author meta tag and llms.txt alternate discovery link in layout.html`
- [#251](https://github.com/TheVicky1/GitVerse/issues/251) - `feat(seo): add SoftwareSourceCode JSON-LD structured data to /about/ page`
- [#250](https://github.com/TheVicky1/GitVerse/issues/250) - `perf(webui): add decoding=async to home, result, and header images and set brand-wordmark dimensions`
- [#217](https://github.com/TheVicky1/GitVerse/issues/217) - `feat(seo): add dateModified and mainEntityOfPage to TechArticle JSON-LD in cmd/gendocs/site.go`
- [#200](https://github.com/TheVicky1/GitVerse/issues/200) - `feat(seo): add <lastmod> and <priority> metadata to sitemap.xml`
- [#181](https://github.com/TheVicky1/GitVerse/issues/181) - `feat(seo): add JSON-LD FAQPage structured data to /achievements/<slug>/ pages`

---

## ♿ Accessibility & WebUI (1)

- [#254](https://github.com/TheVicky1/GitVerse/issues/254) - `feat(a11y): set aria-current=page on active navigation links in layout.html`

---

## ⚙️ Go CLI & Core Engine (2)

- [#258](https://github.com/TheVicky1/GitVerse/issues/258) - `feat(cli): add --quiet (-q) flag to suppress promotional footer in text output`
- [#151](https://github.com/TheVicky1/GitVerse/issues/151) - `perf(official): tune HTTP keep-alive connection pooling and bound response body size in official.Client`

---

## 🧪 Automated Testing (7)

- [#266](https://github.com/TheVicky1/GitVerse/issues/266) - `test(oauth): add unit tests for GitHub.Authorize() PKCE params and Exchange() error responses`
- [#265](https://github.com/TheVicky1/GitVerse/issues/265) - `test(webui): add unit tests for webui.Rel() and RenderFragment() error handling`
- [#264](https://github.com/TheVicky1/GitVerse/issues/264) - `test(progress): add unit tests for Standing() with unknown thresholds (0 / -1) and negative counts`
- [#263](https://github.com/TheVicky1/GitVerse/issues/263) - `test(web): verify Cache-Control headers for /feed.xml and /opensearch.xml in vercel-routes.test.mjs`
- [#257](https://github.com/TheVicky1/GitVerse/issues/257) - `test(render): add unit tests for escapeMarkdownAlt and StarLine formatting edge cases`
- [#256](https://github.com/TheVicky1/GitVerse/issues/256) - `test(web): add unit tests for web.FromEnv() missing OAuth credentials and invalid BaseURL`
- [#255](https://github.com/TheVicky1/GitVerse/issues/255) - `test(devserver): expand cmd/devserver/main_test.go for /api/stars, /result, and static routes`
