# `llms.txt` and Generative Engine Optimization in GitVerse

This guide explains how GitVerse exposes its documentation to AI search engines and coding agents, what each machine-readable file contains, and how contributors should maintain the setup.

Generative Engine Optimization (GEO, sometimes called Answer Engine Optimization or AEO) is the practice of making content easy for LLM-driven citation engines such as ChatGPT Search, Perplexity, Claude and Gemini to find, read and quote. Unlike a classic search-result page, these engines look for authoritative, well-structured text they can summarise with a citation.

## The files GitVerse publishes

| File | Purpose |
| :--- | :--- |
| `site/llms.txt` | Short index: what GitVerse is, when to use it, how an agent should call it, and links to the main pages. |
| `site/llms-full.txt` | Full catalog in plain text, for agents that need deeper context than the index provides. |
| `site/achievements.json` | Structured catalog of achievements, tiers, kind and how each is earned. |
| Every site page | Also served as Markdown when requested with `Accept: text/markdown`. |

The two `llms` files live in `site/` next to the generated HTML and are reachable at `/llms.txt` and `/llms-full.txt` on the deployed site.

## What is in `llms.txt`

The index follows the common `llms.txt` convention: a level-one heading, a blockquote summary, then prose and link lists. GitVerse's version includes:

- **Summary** — what the project does, who it is for, and its licence (MIT).
- **When to use GitVerse** — concrete questions the tool answers, such as "which badges do I have?" or "how many merged pull requests until the next tier?". It also says what GitVerse is *not* for (contribution graphs, follower counts, repository analytics).
- **How an agent should call it** — the Go CLI (`go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest`), the web checker, the public `achievements.json` catalog, and the methodology page for accuracy questions.
- **Core capabilities and semantic entities** — the tracked achievements, their categories (earnable, switched off, retired, internal), and the verification model (official, calibrated, counted).
- **An index of achievement pages** with one-line descriptions.

`llms-full.txt` begins with the same summary and then carries the complete catalog so an agent does not have to fetch dozens of pages.

## Markdown content negotiation

Each page has a Markdown representation. An agent that sends:

```http
GET /achievements/pull-shark/ HTTP/1.1
Accept: text/markdown
```

receives clean Markdown instead of HTML. The route is configured in `vercel.json` and implemented in `api/markdown/index.go`; the generated pages are kept in sync with the site generator. This matters for GEO because agents can consume the same facts without parsing HTML or JavaScript.

## Structured data on the pages

The generated HTML pages carry JSON-LD blocks (`<script type="application/ld+json">`) using Schema.org types:

- `BreadcrumbList` — the page's position in the site hierarchy.
- `TechArticle` — headline, description, author, publisher and canonical URL for achievement pages.
- `FAQPage` — the common questions and their accepted answers.

Keep these consistent with the visible page text: a schema answer that contradicts the prose is worse than no schema at all. Do not add claims to the JSON-LD that are not stated on the page.

## Maintaining the machine-readable files

`site/llms.txt`, `site/llms-full.txt` and the generated pages come from the docs generator:

```bash
go run ./cmd/gendocs
```

CI runs `go run ./cmd/gendocs -check` to confirm the committed output is current, so after changing generated content you must run the generator and commit the updated files. The `Makefile` target `make gendocs` does the same thing.

When adding a new achievement or changing how the catalog is described:

1. Update the source data and the generator in `cmd/gendocs/` rather than editing the generated files by hand.
2. Run `go run ./cmd/gendocs` and then `go run ./cmd/gendocs -check`.
3. Confirm the new page appears in both `llms.txt` and `llms-full.txt`.
4. If the change adds a question/answer, add the matching `FAQPage` entry through the generator.

## Best practices

- Write a factual summary near the top of any new document; that text is what an engine is most likely to quote.
- State concrete thresholds and dates instead of vague wording, and keep the "catalog last verified" date current.
- Use descriptive headings and stable canonical URLs so citations point at the right page.
- Prefer plain prose and tables over information that only exists in an image or client-side script.
- Do not stuff keywords or invent tiers; GitVerse's distinguishing feature is that its numbers are labelled official, calibrated or counted on the [methodology page](https://mygitverse.vercel.app/methodology/).

## Related documentation

- [API reference](../API.md) — REST endpoints and Markdown negotiation.
- [Architecture](../ARCHITECTURE.md) — how the generator, web checker and CLI fit together.
- [Troubleshooting authentication](../TROUBLESHOOTING_AUTH.md) — how `gh` credentials are reused.

This document is a documentation-only Hacktoberfest contribution; no payment is requested or claimed.
