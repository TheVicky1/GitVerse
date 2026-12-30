# GitHub Achievements FAQ & Troubleshooting Guide

Answers to the most common questions about GitHub profile achievements, why badges sometimes lag or stay hidden, how GitVerse verifies progress, and what its provenance labels mean.

All counts below are checked against `internal/catalog/catalog.go` and the verification methodology published at <https://mygitverse.vercel.app/methodology/>.

---

## 1. General questions

### How many GitHub achievements are there?

GitVerse catalogs **15 achievements** in `internal/catalog/catalog.go`:

| Kind | Count | Badges |
| :--- | :---: | :--- |
| **Earnable** | 8 | Pull Shark, Starstruck, Pair Extraordinaire, Galaxy Brain, Quickdraw, YOLO, Public Sponsor, Finishing Touch |
| **Disabled** | 2 | Heart On Your Sleeve, Open Sourcerer |
| **Retired** | 2 | Arctic Code Vault Contributor, Mars 2020 Contributor |
| **Internal (GitHub staff)** | 3 | Proxima Pioneer, Proxima Staffshipper, Proxima Staffuser |

### Are retired badges like Arctic Code Vault still earnable?

No. **Retired** badges (Arctic Code Vault Contributor, Mars 2020 Contributor) can no longer be earned, and **disabled** badges (Heart On Your Sleeve, Open Sourcerer) were switched off by GitHub. Existing unlocks may still show on old profiles. The **internal** Proxima badges are reserved for GitHub staff. GitVerse keeps them in the catalog for completeness and shows them separately from the earnable set — see [Retired, Disabled & Staff Badges Archive](guides/RETIRED_AND_DISABLED_BADGES.md).

### Which achievements can I still earn?

The 8 earnable badges: Pull Shark (merged PRs), Starstruck (stars on one repository), Pair Extraordinaire (co-authored merged PRs), Galaxy Brain (accepted Q&A discussion answers), Quickdraw and YOLO (single-tier binary badges), Public Sponsor (a public GitHub Sponsors sponsorship) and Finishing Touch (pull requests GitHub classifies as improving UI/frontend quality). See the [Complete GitHub Achievements Unlock Guide](ACHIEVEMENTS_GUIDE.md) for short strategies.

---

## 2. Unlock and sync lag

### Why didn't my badge appear right after a merge or star?

GitHub does not update profile achievements in real time. Newly merged pull requests, stars and accepted answers can take minutes to hours (sometimes longer) before GitHub's own profile and `/detail` pages show the new tier. This is GitHub-side lag, not a GitVerse problem.

### Why does GitVerse show progress past my current official tier?

GitVerse shows two things side by side:

- The **official tier** read from GitHub's profile and `/detail` HTML pages.
- The **live API standing** (recent merged PRs, stars, answers) that may already qualify for the next tier before GitHub updates its pages.

When the API count implies a higher tier than GitHub's pages currently show (`Standing.IsAhead` in `internal/progress/progress.go`), the CLI appends a hint such as **`(count says x2)`** (`internal/render/render.go`). That means "you already meet the next threshold; GitHub's badge pages have not caught up yet." Once GitHub refreshes its pages, the official tier catches up and the hint disappears.

### Why is my progress label sometimes `counted` instead of `calibrated`?

See [section 4](#4-how-gitverse-verifies-progress) below. Common reasons: you are not signed in with `gh auth login`, GitHub has not published a named milestone to compare against (for example private-repository milestones or more than 1,000 merged PRs), or the badge is not counted from the API at all.

---

## 3. Privacy and visibility

### Do pull requests in private repositories count for Pull Shark?

**Yes.** GitHub's Pull Shark history records private milestones as **`inaccessible`**, which confirms they count even though public visitors cannot open the repository. GitVerse preserves the tier floor from those inaccessible milestones, so private work is never undercounted. The rule in `internal/catalog/catalog.go` is explicit: *"GitHub's Pull Shark history records private repository milestones as 'inaccessible', confirming they are counted even when private from public visitors."*

### What happens if I turn on "Make profile private and hide activity"?

If achievements are hidden on your profile, GitHub's `/detail` history is unavailable to GitVerse. GitVerse detects the hidden profile (`Hidden` in `internal/official/official.go`), marks tiered achievements as **unknown**, and does **not** guess an official tier. For badges without a public counter rule it adds the note *`hidden on this profile, and GitHub's rule is not public: no data`* (`internal/report/report.go`). Live API counters such as merged PRs may still be displayed, but they are not an official tier.

### Does GitVerse store my data or token?

No. GitVerse uses a zero-retention model: a signed-in token lives in memory for one calculation pass and is revoked afterwards. See [Security Architecture](SECURITY.md) and the [FAQ](FAQ.md) for details.

---

## 4. How GitVerse verifies progress

Every reported number carries a provenance label defined in `internal/progress/progress.go`:

| Label | Meaning | Where it appears |
| :--- | :--- | :--- |
| **`official`** | Read directly from GitHub's profile and `/detail` HTML pages (tier, milestone PRs, named repositories). | Single-tier badges (Quickdraw, YOLO, Public Sponsor), Finishing Touch (GitHub decides what counts, so no API counter), and the tier floor of every badge GitHub shows. |
| **`calibrated`** | Counted via the GitHub API and reconciled against an official milestone named by GitHub (for example Pull Shark's 2nd/16th/128th/1024th merged PR). | Pull Shark when the CLI is signed in (`gh auth login`) and the full PR list is available. |
| **`counted`** | Counted via the GitHub API where no public calibration milestone is available or checked. | Starstruck live stars, Galaxy Brain accepted answers, and Pull Shark without a signed-in check or above 1,000 PRs. |

For the full calibration math and the 1,000-PR search cap, see [Reverse-Calibration & Provenance Model](guides/REVERSE_CALIBRATION_AND_PROVENANCE.md).

### Troubleshooting checklist

1. **Badge not showing on GitHub yet?** Wait for GitHub's profile/detail pages to refresh; look for the CLI's `(count says xN)` hint.
2. **Progress shows `counted` for Pull Shark?** Run `gh auth login` (or provide a token) so GitVerse can compare named milestones, unless you have more than 1,000 merged PRs.
3. **Tier shows unknown?** Check whether achievements are hidden on your GitHub profile.
4. **Different number than GitHub shows?** GitHub's pages can lag the live API; GitVerse never reports below the official tier floor. For Starstruck, remember only the single most-starred non-fork repository counts.

---

## 5. Related reading

- [FAQ](FAQ.md) — general GitVerse questions, privacy and CLI usage.
- [Complete GitHub Achievements Unlock Guide](ACHIEVEMENTS_GUIDE.md)
- [Reverse-Calibration & Provenance Model](guides/REVERSE_CALIBRATION_AND_PROVENANCE.md)
- [Feature Inventory](FEATURES.md) and [Data Model & Provenance](DATA_MODEL.md)
- [Methodology page](https://mygitverse.vercel.app/methodology/)
