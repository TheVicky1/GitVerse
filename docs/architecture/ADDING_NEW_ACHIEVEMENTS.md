# Adding a New Achievement to the Catalog

GitVerse has one source of truth for badges: `internal/catalog/catalog.go`. The README table, the Pages site
under `site/`, `achievements.json`, `llms.txt`, the sitemap and the demo SVG are **generated** from it by
`cmd/gendocs`. Add a badge to the catalog; do not hand-edit generated files.

A badge GitHub adds later still appears in the CLI even before it is in the catalog, because earned badges are
read from the profile. The catalog entry is what makes GitVerse explain the badge, its tiers and how to earn it.

## The `Achievement` type

```go
type Achievement struct {
    Slug            string  `json:"slug"`
    Name            string  `json:"name"`
    Kind            Kind    `json:"kind"`
    Tiers           []int   `json:"tiers"`       // counts for x1..x4; 0 means not measured
    Unit            string  `json:"unit,omitempty"`
    HowToEarn       string  `json:"howToEarn"`
    Details         string  `json:"details"`
    Counter         Counter `json:"counter"`
    NoCounterReason string  `json:"noCounterReason,omitempty"`
    FAQ             []QA    `json:"faq,omitempty"`
}
```

`Kind` is one of `Earnable`, `Disabled` (tested by GitHub, switched off), `Retired` (a finished one-off event)
or `Internal` (GitHub staff only). `Tiers` holds the thresholds for the base badge and the three metals; a
binary badge has one entry. `Counter` names the live counter: `CounterNone` shows the official tier only,
while `CounterMergedPRs`, `CounterStars` and `CounterAnswers` can show progress. If a tiered badge has no
public counting rule, set `CounterNone` and explain why in `NoCounterReason`.

## Procedure

1. **Add the definition.** Append a new `Achievement` literal to `Achievements` in
   `internal/catalog/catalog.go`, in display order. Use a stable lowercase hyphenated `Slug`, write `HowToEarn`
   as a short sentence, and put the verifiable description in `Details`. Add `FAQ` entries for the questions
   contributors actually ask (whether it is still earnable, how eligibility was decided, what counts).

2. **Add counting only if it is real.** If GitHub exposes a public way to measure progress, add the new
   `Counter` constant next to the existing ones in `catalog.go` and implement it in `internal/counters`, which
   reuses the local `gh auth login` and falls back to the public REST API without a token. If it does not,
   keep `CounterNone` and a `NoCounterReason`; do not invent a counter.

3. **Regenerate everything.** From the repository root:

   ```bash
   go run ./cmd/gendocs
   ```

   This rewrites the README achievements table, `site/achievements.json`, `site/llms.txt`,
   `site/llms-full.txt`, the sitemap and the generated SVG assets. Commit the regenerated files together with
   the catalog change. There is no hand-maintained `Images` map — badge artwork and generated pages come from
   `cmd/gendocs`.

4. **Verify.** The same command in check mode fails if anything generated is stale:

   ```bash
   go test ./...
   go run ./cmd/gendocs -check
   node --test internal/webui/jstest/*.test.mjs
   ```

   Optional canary tests against live GitHub schemas: `go test -tags canary ./internal/official -run Canary -v`.

## Common pitfalls

- Editing `site/*.html`, `README.md`'s badge table or `docs/demo.svg` by hand: the next `gendocs` run overwrites
  them. Change the catalog, then regenerate.
- Adding a tiered badge with `CounterNone` but no `NoCounterReason`: readers will see a tier and assume there is
  a counter that was forgotten.
- Leaving FAQ empty for a badge whose rules are not obvious: GitVerse's value is explaining what GitHub's data
  actually proves.

No payout was stated for this badge/recognition documentation task and none is claimed (NON-PAYING FALLBACK).
