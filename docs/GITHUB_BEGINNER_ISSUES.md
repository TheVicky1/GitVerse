# 🌟 Open Issues & Contributor Catalog (29 Open Issues)

> GitVerse scopes contributor tasks into **self-contained micro-issues** with clear acceptance criteria and exact file pointers. Every issue below is currently **open** on [`TheVicky1/GitVerse`](https://github.com/TheVicky1/GitVerse/issues).

---

## 📊 Open Issues Summary by Category

| Category | Count | Labels | Target Areas |
| :--- | :---: | :--- | :--- |
| **Documentation & Playbooks** | 14 | `documentation`, `good first issue`, `markdown` | `docs/`, `docs/guides/` |
| **SEO & Web Performance** | 8 | `seo`, `webui`, `enhancement` | `layout.html`, `cmd/gendocs/`, `vercel.json`, `web/` |
| **Accessibility & WebUI** | 2 | `accessibility`, `webui`, `enhancement` | `check.html`, `callback.html`, `list.html`, `app.js` |
| **Go CLI & Core Engine** | 2 | `go`, `cli`, `enhancement` | `internal/official/`, `internal/cli/`, `internal/render/` |
| **Automated Testing** | 3 | `testing`, `go`, `webui` | `internal/official/`, `internal/progress/`, `internal/webui/jstest/` |
| **Total Open Issues** | **29** | — | — |

---

## 📝 Documentation & Playbooks (14)

- [#188](https://github.com/TheVicky1/GitVerse/issues/188) — `docs(guide): create Local Toolchain Guide for Makefile and verify-all scripts` (`docs/guides/LOCAL_TOOLCHAIN_GUIDE.md`)
- [#153](https://github.com/TheVicky1/GitVerse/issues/153) — `docs(playbook): create Quickdraw & YOLO single-tier GitHub badges guide` (`docs/guides/QUICKDRAW_AND_YOLO_GUIDE.md`)
- [#134](https://github.com/TheVicky1/GitVerse/issues/134) — `docs(playbook): create Starstruck achievement guide & open source star growth playbook` (`docs/guides/STARSTRUCK_GUIDE.md`)
- [#125](https://github.com/TheVicky1/GitVerse/issues/125) — `docs(guide): create GitHub Achievements FAQ & troubleshooting guide` (`docs/ACHIEVEMENTS_FAQ.md`)
- [#124](https://github.com/TheVicky1/GitVerse/issues/124) — `docs(playbook): create Pull Shark achievement guide & milestone playbook` (`docs/guides/PULL_SHARK_GUIDE.md`)
- [#57](https://github.com/TheVicky1/GitVerse/issues/57) — `docs(deploy): create Vercel Self-Hosting & Environment Variables deployment guide`
- [#53](https://github.com/TheVicky1/GitVerse/issues/53) — `docs(guide): create Static Site & Portfolio Integration guide (HTML/React/Next.js embeds)`
- [#52](https://github.com/TheVicky1/GitVerse/issues/52) — `docs(setup): create Windows (Winget, Scoop & PowerShell) installation walkthrough`
- [#50](https://github.com/TheVicky1/GitVerse/issues/50) — `docs(playbook): create Finishing Touch achievement guide & UI quality PR handbook`
- [#36](https://github.com/TheVicky1/GitVerse/issues/36) — `docs(setup): create Local Development Server & Hot-Reload Guide (cmd/devserver)`
- [#35](https://github.com/TheVicky1/GitVerse/issues/35) — `docs(architecture): create guide for adding new GitHub Achievements to internal/catalog`
- [#29](https://github.com/TheVicky1/GitVerse/issues/29) — `docs(ai): create guide to LLMs.txt & Generative Search Optimization (GEO/AEO)`
- [#25](https://github.com/TheVicky1/GitVerse/issues/25) — `docs(setup): create macOS (Homebrew) & Linux package installation walkthrough`
- [#15](https://github.com/TheVicky1/GitVerse/issues/15) — `docs(community): create Open Source Etiquette & PR Guidelines guide` (`docs/OPEN_SOURCE_ETIQUETTE.md`)

---

## 🔍 SEO & Web Performance (8)

- [#184](https://github.com/TheVicky1/GitVerse/issues/184) — `perf(webui): add preconnect and dns-prefetch hints for GitHub badge CDN`
- [#183](https://github.com/TheVicky1/GitVerse/issues/183) — `feat(seo): add OpenSearch XML descriptor (opensearch.xml) and search link in layout.html`
- [#182](https://github.com/TheVicky1/GitVerse/issues/182) — `feat(seo): add JSON-LD WebSite SearchAction structured data on homepage`
- [#181](https://github.com/TheVicky1/GitVerse/issues/181) — `feat(seo): add JSON-LD FAQPage structured data to /achievements/<slug>/ pages`
- [#150](https://github.com/TheVicky1/GitVerse/issues/150) — `feat(seo): emit X-Robots-Tag noindex on /api/* and /result routes to protect crawl budget`
- [#149](https://github.com/TheVicky1/GitVerse/issues/149) — `perf(deploy): add immutable Cache-Control headers for fonts and static assets in vercel.json`
- [#129](https://github.com/TheVicky1/GitVerse/issues/129) — `feat(seo): add dynamic user-specific OpenGraph title & description on /result?u=<username>`
- [#122](https://github.com/TheVicky1/GitVerse/issues/122) — `feat(webui): add "Copy as Markdown" and Profile README badge snippet builder on /result`

---

## ♿ Accessibility & WebUI (2)

- [#185](https://github.com/TheVicky1/GitVerse/issues/185) — `feat(a11y): add role=status and aria-live announcements on check and callback pages`
- [#121](https://github.com/TheVicky1/GitVerse/issues/121) — `feat(webui): add live search and category filter (Earnable, Retired, Disabled) on Explore page`

---

## ⚙️ Go CLI & Core Engine (2)

- [#151](https://github.com/TheVicky1/GitVerse/issues/151) — `perf(official): tune HTTP keep-alive connection pooling and bound response body size in official.Client`
- [#119](https://github.com/TheVicky1/GitVerse/issues/119) — `feat(cli): include direct GitHub source URLs for public milestones in --json and text output`

---

## 🧪 Automated Testing (3)

- [#187](https://github.com/TheVicky1/GitVerse/issues/187) — `test(progress): add boundary unit tests for Standing() tier thresholds and IsAhead`
- [#186](https://github.com/TheVicky1/GitVerse/issues/186) — `test(official): add table-driven unit tests for IsLogin() username validation edge cases`
- [#126](https://github.com/TheVicky1/GitVerse/issues/126) — `test(webui): add unit tests for callback.js OAuth error states using Node.js test runner`
