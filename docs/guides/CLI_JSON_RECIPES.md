# CLI JSON Output & `jq` Automation Recipes

`gitverse <username> --json` prints the full report as indented JSON (two-space indent, trailing newline) for scripts, dashboards and CI checks. This guide documents the exact schema emitted by `internal/report/report.go` and shows copy-pasteable `jq` recipes for the most common automation tasks.

```bash
# Print the JSON report for a public profile
gitverse torvalds --json

# With no username, GitVerse uses the account signed in to GitHub CLI
gitverse --json

# Filter to one badge (achievements becomes a one-item array and highlights becomes null)
gitverse torvalds --badge pull-shark --json
```

- `--json` and `--markdown` cannot be combined; using both exits with `--json and --markdown cannot be used together`.
- Flags can appear before or after the username (`gitverse torvalds --json` and `gitverse --json torvalds` are the same).
- Errors (unknown user, unknown `--badge` slug, invalid login) go to stderr with a non-zero exit code and print no JSON.
- `--all` does not change the JSON output: the JSON report always includes every catalog row.

---

## 1. Schema

The JSON tags on the Go structs are the contract:

- [`internal/report/report.go`](../../internal/report/report.go) — `Report`, `Row`, `HighlightRow`
- [`internal/progress/progress.go`](../../internal/progress/progress.go) — `Standing` and the `Source` values
- [`internal/official/official.go`](../../internal/official/official.go) — `Detail` and `Milestone`

If another page shows a different flat shape (for example `achievements_hidden`, or a top-level `tier`/`count`), the output of `gitverse --json` follows the structs above.

### Top level

| Field | Type | Meaning |
| :--- | :--- | :--- |
| `user` | string | GitHub login the report is for. |
| `achievementsHidden` | boolean | `true` when the profile hides achievements; rows then carry `status: "unknown"`. |
| `authenticated` | boolean | `true` when GitVerse had a GitHub CLI/API identity that can calibrate counts against milestones. |
| `catalogVerified` | string | Date (`YYYY-MM-DD`) the catalog was last verified, from `catalog.LastVerified`. |
| `achievements` | array of objects | One row per catalog badge (or one row after `--badge`). |
| `highlights` | array of objects or `null` | Profile highlights as `{ "name": string, "earned": boolean }`. `null` when `--badge` is used. |

### Achievement row

| Field | Type | Present | Meaning |
| :--- | :--- | :--- | :--- |
| `slug` | string | Always | URL id, for example `pull-shark`. |
| `name` | string | Always | Display name. |
| `kind` | string | Always | `earnable`, `disabled`, `retired`, `internal`, or `new` for a badge GitHub shows that is not in the catalog yet. |
| `howToEarn` | string | Always | One-line rule. |
| `tiers` | array of integers | Always | Thresholds for x1, x2, x3, x4. Single-tier badges have one entry; `0` marks an unmeasured threshold. |
| `status` | string | Always | `earned`, `not-earned`, or `unknown` (profile hides achievements). |
| `officialTier` | integer | Always | Tier GitHub shows first-hand (`0` when not earned, hidden, or unknown). |
| `unlocked` | string | When known | First unlock date (`YYYY-MM-DD`). |
| `standing` | object | Tiered counted badges | Live count and position between tiers (see below). |
| `source` | string | When known | Provenance: `official`, `calibrated`, or `counted`. Omitted for non-earnable badges and hidden profiles. |
| `notes` | array of strings | When non-empty | Human-readable caveats, warnings and calibration details. Warnings start with `could not ` or `GitHub lists this badge but served no history`. |
| `official` | object | When GitHub supplied history | GitHub's own record for the badge: `slug`, `name`, `tier`, optional `unlocked`, optional `milestones`. |
| `counter` | string | Always | Counting strategy: `none`, `merged-prs`, `stars`, or `answers`. |

`standing` fields:

| Field | Type | Meaning |
| :--- | :--- | :--- |
| `tier` | integer | Effective tier: the higher of `officialTier` and the tier implied by `count`. |
| `count` | integer | Count shown, never below the floor of `tier`. |
| `floor` | integer | Threshold of `tier` (`0` below x1). |
| `target` | integer | Threshold of the next tier. Omitted when `isMax` is `true`. |
| `remaining` | integer | `target - count`; the number of additional items to the next tier. Omitted when `isMax` is `true`. |
| `isMax` | boolean | `true` at the highest tier. |
| `isAhead` | boolean | `true` when the visible count already implies a higher tier than GitHub shows. |

`official.milestones` items contain `label`, plus optional `n` (GitHub's ordinal, e.g. `16`), `pr` (`owner/repo#123` when public), `repo` (for repository milestones) and `url` (public milestone link; omitted for private milestones).

### Example output

```json
{
  "user": "octocat",
  "achievementsHidden": false,
  "authenticated": true,
  "catalogVerified": "2026-10-17",
  "achievements": [
    {
      "slug": "pull-shark",
      "name": "Pull Shark",
      "kind": "earnable",
      "howToEarn": "Open pull requests that get merged",
      "tiers": [2, 16, 128, 1024],
      "status": "earned",
      "officialTier": 2,
      "unlocked": "2024-02-09",
      "standing": {
        "tier": 2,
        "count": 80,
        "floor": 16,
        "target": 128,
        "remaining": 48,
        "isMax": false,
        "isAhead": false
      },
      "source": "calibrated",
      "notes": [
        "checked at GitHub's #16 octocat/hello-world#7: GitHub counts +2 vs what your gh login can see"
      ],
      "official": {
        "slug": "pull-shark",
        "name": "Pull Shark",
        "tier": 2,
        "unlocked": "2024-02-09",
        "milestones": [
          {
            "n": 2,
            "pr": "octocat/hello-world#3",
            "url": "https://github.com/octocat/hello-world/pull/3",
            "label": "2nd pull request merged"
          },
          {
            "n": 16,
            "pr": "octocat/hello-world#7",
            "url": "https://github.com/octocat/hello-world/pull/7",
            "label": "16th pull request merged"
          }
        ]
      },
      "counter": "merged-prs"
    },
    {
      "slug": "galaxy-brain",
      "name": "Galaxy Brain",
      "kind": "earnable",
      "howToEarn": "Have discussion answers accepted",
      "tiers": [2, 8, 16, 32],
      "status": "not-earned",
      "officialTier": 0,
      "standing": {
        "tier": 1,
        "count": 3,
        "floor": 2,
        "target": 8,
        "remaining": 5,
        "isMax": false,
        "isAhead": true
      },
      "source": "counted",
      "counter": "answers"
    },
    {
      "slug": "quickdraw",
      "name": "Quickdraw",
      "kind": "earnable",
      "howToEarn": "Close an issue or pull request within 5 minutes of opening it",
      "tiers": [1],
      "status": "not-earned",
      "officialTier": 0,
      "source": "official",
      "counter": "none"
    }
  ],
  "highlights": [
    {
      "name": "Developer Program Member",
      "earned": true
    }
  ]
}
```

The example omits optional fields that are absent in that row (for instance `unlocked`, `notes`, `official` and `standing` on `quickdraw`). Real output serializes omitted optional fields as absent keys, not as `null`.

---

## 2. Recipes

### List earned badges and current tier levels

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.status == "earned")
      | "\(.name): x\(.standing.tier // .officialTier)"'
```

`standing.tier` is the effective tier (live count or GitHub's tier, whichever is higher); `officialTier` is GitHub's own tier and applies when there is no `standing` object. To show both side by side:

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.status == "earned")
      | [.name, "x\(.officialTier)", (if .standing then "x\(.standing.tier)" else "-" end), .source]
      | @tsv'
```

### Find the closest next-tier unlock (`delta`)

```bash
gitverse octocat --json \
  | jq '[.achievements[]
      | select(.standing != null and (.standing.isMax | not))
      | {
          name: .name,
          tier: .standing.tier,
          count: .standing.count,
          target: .standing.target,
          delta: .standing.remaining,
          source: .source
        }]
    | sort_by(.delta)
    | .[0]'
```

`delta` is `standing.remaining` (`target - count`). Rows at the top tier have `isMax: true` and omit `target`/`remaining`, so they are excluded. To list every badge with remaining work, in ascending order:

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.standing != null and (.standing.isMax | not))
      | [.name, .standing.count, .standing.target, .standing.remaining]
      | @tsv' \
  | sort -k4,4n
```

### Filter by provenance (`official`, `calibrated`, `counted`)

```bash
# Count rows per provenance value
gitverse octocat --json \
  | jq -r '.achievements[].source // empty' \
  | sort | uniq -c

# Only rows read directly from GitHub's pages
gitverse octocat --json \
  | jq -r '.achievements[] | select(.source == "official") | .name'

# Only rows checked against a milestone (calibrated) or counted without one (counted)
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.source == "calibrated" or .source == "counted")
      | [.name, .source, (.standing.count // 0), (.standing.remaining // "-")]
      | @tsv'
```

Rows without a `source` key are non-earnable (disabled, retired, internal) or belong to a hidden profile.

### Extract milestone source URLs

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.official.milestones)
      | .name as $name
      | .official.milestones[]
      | select(.url)
      | [$name, (.pr // ""), .label, .url]
      | @tsv'
```

Milestones that GitHub keeps private (for example private-repository pull requests) have no `url` key and are skipped by `select(.url)`. To check which milestones are private:

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.official.milestones)
      | .name as $name
      | .official.milestones[]
      | select(.url | not)
      | [$name, .label]
      | @tsv'
```

### Show rows with notes or warnings

```bash
gitverse octocat --json \
  | jq -r '.achievements[]
      | select(.notes and (.notes | length > 0))
      | "\(.name): \(.notes | join("; "))"'
```

Warning notes start with `could not ` or `GitHub lists this badge but served no history`.

### Check one badge quickly

```bash
gitverse octocat --badge pull-shark --json \
  | jq '.achievements[0] | {name, status, officialTier, standing, official}'
```

With `--badge`, `achievements` has exactly one row and `highlights` is `null`; an unknown slug exits non-zero and lists valid slugs on stderr.

---

## 3. Verification

The JSON contract is covered by existing tests:

```bash
go test ./internal/render ./internal/cli ./internal/report
```

- `internal/render/render_test.go` serializes a report with `render.JSON`, decodes it back into `report.Report`, and checks that unlock metadata and public milestone `url` values survive.
- `internal/cli` tests check flag handling, `--json`/`--markdown` conflicts and `--badge` selection.

To check output by hand:

```bash
gitverse octocat --json | jq -e '.achievements | type == "array"'
gitverse octocat --json | jq -e '.user == "octocat"'
```

---

## 4. Related guides

- [CLI Reference](../CLI_REFERENCE.md)
- [CLI Terminal Output & Flags](CLI_OUTPUT_AND_FLAGS.md)
- [Data Model & Provenance](../DATA_MODEL.md)
- [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md)
- [GitHub Actions & Cron Badge Tracking](GITHUB_ACTIONS_BADGE_AUTOMATION.md)
