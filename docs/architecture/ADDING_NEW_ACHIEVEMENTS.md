# Adding a New GitHub Achievement to the Catalog

This guide walks core contributors through adding a badge to GitVerse when GitHub
releases a new achievement. The catalog in `internal/catalog` is the single source of
truth: the CLI, the web checker, the Playwright/static site, `achievements.json`,
`llms.txt` and the README table are all built from it.

## 1. Catalog architecture

The catalog lives in `internal/catalog`:

- `catalog.go` — the `Achievement` struct and the `Achievements` slice.
- `images.go` — the `Images` map that points each slug at GitHub's badge artwork.
- `Achievement` fields (all JSON-tagged):

| Field | Type | Purpose |
| --- | --- | --- |
| `Slug` | `string` | Lower-case URL id, for example `pull-shark`. Used in `/achievements/<slug>/` and `BySlug`. |
| `Name` | `string` | Display name shown in reports and headings. |
| `Kind` | `Kind` | `Earnable`, `Disabled`, `Retired` or `Internal`. `KindTitle` gives the readable label. |
| `Tiers` | `[]int` | Thresholds for x1, x2, x3, x4. A single-tier badge has one entry. `0` marks a threshold nobody has measured yet. |
| `Unit` | `string` | What the count measures, for example `merged pull requests`. |
| `HowToEarn` | `string` | One-line summary of how to unlock the badge. |
| `Details` | `string` | Longer description of the badge and its rules. |
| `Counter` | `Counter` | Live counting strategy: `CounterNone` (`none`), `CounterMergedPRs` (`merged-prs`), `CounterStars` (`stars`) or `CounterAnswers` (`answers`). |
| `NoCounterReason` | `string` | Optional note explaining why a tiered badge shows its official tier only. |
| `FAQ` | `[]QA` | Question/answer pairs rendered on the badge page and in `FAQPage` structured data. |

`IsTiered()` returns true when `len(Tiers) > 1`. `BySlug` looks up entries for the web
routes, and `Kinds` fixes the display order of the kind sections.

## 2. Step-by-step procedure

### Step 1: Add the achievement definition

Append an entry to `Achievements` in `internal/catalog/catalog.go`:

```go
{
    Slug:       "new-badge",
    Name:       "New Badge",
    Kind:       Earnable,
    Tiers:      []int{5, 25, 100, 500},
    Unit:       "completed tasks",
    Counter:    CounterNone,
    HowToEarn:  "Complete five tasks in a public repository",
    Details:    "New Badge recognises contributors who complete tasks across public repositories.",
    FAQ: []QA{
        {Q: "Why does the count show my official tier only?", A: "GitHub does not expose this count in its public API, so GitVerse uses the tier shown on your profile."},
        {Q: "Do private repositories count?", A: "GitHub counts qualifying work on private repositories, but the count is only visible to your authenticated session."},
    },
},
```

Keep entries grouped with the other achievements and match the surrounding wording style.
`Details` should state only what is verified; do not copy unverified thresholds.

### Step 2: Add badge artwork

Add the slug to `Images` in `internal/catalog/images.go`. The slice order is
**default, bronze, silver, gold** (drop tiers the badge does not have). Artwork is
referenced by URL, never copied into the repository. Entries normally point at GitHub's
CDN (`https://github.githubassets.com/assets/...`); disabled or retired badges whose art
GitHub deleted use `communityArt`, the pinned copy from
`Schweinepriester/github-profile-achievements`.

`Image(slug, tier)` returns the URL for the earned tier (`0` means not earned and shows
the default art). If the map has no entry for the slug, pages render without medal art.

### Step 3: Add live counting (only if the public API supports it)

If GitHub exposes the data, extend `internal/counters`:

1. Add a `Counter` constant in `catalog.go` if a new counting strategy is required.
2. Add the counting method to the `Source` interface in `internal/counters/counters.go`
   and implement it on both `authed` (authenticated, private-aware) and `public`
   clients. Return the observed count and any supporting facts you want displayed.
3. Update `Facts` and the progress/report rendering so the new counter feeds the next
   tier calculation.

If the count is not available, use `CounterNone`. Explain the limitation in
`NoCounterReason` and in an FAQ entry; the web and CLI will then show the official
tier floor (`official` provenance) instead of a live count.

### Step 4: Regenerate site, docs and agents metadata

All reader-facing artifacts are generated from the catalog by `cmd/gendocs`:

```bash
go run ./cmd/gendocs
```

This rewrites the README achievements table and demo image, everything under `site/`
(HTML pages, `achievements.json`, `llms.txt`, `llms-full.txt`, `sitemap.xml`,
`feed.xml`) and the Markdown twins under `web/markdown/`. Never edit those generated
files by hand: CI runs `go run ./cmd/gendocs -check` and fails when they are stale.

### Step 5: Run the verification suite

```bash
go test ./...
go run ./cmd/gendocs -check
```

Add or update tests in `internal/catalog`, `internal/counters`, `internal/webui` and
`cmd/gendocs` where the new badge affects counts, pages or generated output. If you
changed frontend assets or templates that are mirrored into `site/`, regenerate and
re-run the JavaScript tests as well:

```bash
node --test internal/webui/jstest/*.test.mjs
```

## 3. Common pitfalls

- **Editing `site/` or `web/markdown/` by hand.** Those files are generated; change the
  catalog or `cmd/gendocs` instead and regenerate.
- **Missing artwork.** Forgetting an `Images` entry is valid but leaves badge pages and
  README embeds without medal art.
- **Thin FAQ coverage.** Each badge should answer common questions: private repository
  visibility, why the count differs from GitHub, and whether the count is live or
  official-only.
- **Unverified numbers.** Never invent tier thresholds or eligibility rules. If a
  threshold is unknown, use `0` (for `Tiers`) rather than guessing.
- **Skipping `gendocs -check`.** A stale README table, sitemap or `llms.txt` fails CI.
- **Forgetting docs.** Update `docs/ACHIEVEMENTS_GUIDE.md` or `docs/FEATURES.md` when a
  badge changes the documented totals (currently 15 achievements and 6 highlights).
