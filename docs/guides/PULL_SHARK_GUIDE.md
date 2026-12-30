# Pull Shark Achievement Guide & Milestone Playbook

**Pull Shark** is GitHub's badge for developers whose pull requests get merged. It is the most commonly unlocked profile achievement, but its tier thresholds, private-repository behaviour and the 1,000-result API search limit cause plenty of confusion.

This playbook covers the four tiers, what counts as a merged pull request, how GitVerse calibrates your progress against GitHub's own milestone history, and how to check your standing.

---

## 1. Pull Shark tiers

GitHub awards progressive Pull Shark tiers at each merged-PR milestone:

| Tier | Label | Merged pull requests |
| :--- | :---: | :---: |
| Base | x1 | **2** |
| Bronze | x2 | **16** |
| Silver | x3 | **128** |
| Gold | x4 | **1024** |

In short: **`2 · 16 · 128 · 1024`** (defined in `internal/catalog/catalog.go`).

---

## 2. What counts

- **Public repositories:** every merged pull request authored by you counts.
- **Private repositories:** they count too. GitHub's Pull Shark history records private milestones as **`inaccessible`**, which confirms the PR is counted even though public visitors cannot open it. GitVerse preserves the official tier floor from those inaccessible milestones instead of undercounting.
- **Your own repositories:** merging pull requests on personal or organisation repositories you own counts toward Pull Shark.
- **Self-merged pull requests:** opening a PR and merging it yourself still increments the counter.
- **Draft or closed-without-merge PRs:** these do **not** count. Only merged pull requests (`is:pr is:merged`) are included.

---

## 3. How GitVerse calibrates Pull Shark

Pull Shark uses the `CounterMergedPRs` counter and is the main example of GitVerse's **calibrated** provenance (`internal/report/report.go`, `pullShark`):

1. GitVerse lists your merged pull requests through GitHub's GraphQL search (`author:<user> is:pr is:merged`), using `issueCount` as the total. GitHub's search returns at most **1,000** results, so when you have more than 1,000 merged PRs the list is incomplete (`IsComplete()` is false).
2. It reads the official tier and the named milestone ordinals (your 2nd, 16th, 128th, 1024th merged PR, where GitHub publishes them) from the `/detail` page.
3. **With a signed-in CLI session (`gh auth login`) and a complete list**, GitVerse runs `progress.Calibrate` to compare GitHub's named milestone PRs against what your token can see. The difference is an offset applied to the API total so the reported count never drops below your earned tier threshold. The report is marked **`calibrated`** and adds a note such as `checked at GitHub's #16 owner/repo#123: GitHub counts +2 vs what your gh login can see`.
4. When a milestone is private, GitVerse still reports the count and adds a note like `GitHub's #128 is private, most likely owner/repo#456` (matched from the offset list).
5. **Without a signed-in session**, or when the list exceeds 1,000 PRs and cannot be completed, calibration is skipped. The standing is then marked **`counted`** with a note: `run gh auth login to check this against GitHub's milestones`, or `more than 1000 PRs: search cannot list them all, so this is not checked`.

Without a calibrated offset, GitVerse does not guess a milestone position — it shows the API count only. See [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md) for the full provenance model.

---

## 4. Checking progress

```sh
# Terminal CLI (install: go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest)
gitverse <username>

# Single badge focus
gitverse <username> --badge pull-shark

# Web checker
# https://mygitverse.vercel.app/check/
```

If your account hides achievements, the report marks Pull Shark as unknown rather than showing a misleading tier. See the [CLI Reference](../CLI_REFERENCE.md) for output flags.

---

## 5. Tips and pitfalls

- **First PR to 2 merged PRs is quick:** fixing a typo or documentation issue in a project you use is often enough for the base badge.
- **Don't chase PR counts with noise:** maintainers close low-value PRs, and closed PRs never count toward Pull Shark.
- **Search cap at 1,000 PRs:** prolific contributors above 1,000 merged PRs will see a `counted` standing instead of a calibrated one. That is a GitHub search limit, not a GitVerse error.
- **Private milestones:** if GitHub's history shows `inaccessible` for a milestone, your tier floor still applies.
- **Protected branches and stale PRs:** a PR only counts once merged; rebasing or reopening does not reset anything.

---

## 6. Related reading

- [Complete GitHub Achievements Unlock Guide](../ACHIEVEMENTS_GUIDE.md)
- [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md)
- [FAQ](../FAQ.md) — visibility, sync lag and provenance labels.
- [CLI Reference](../CLI_REFERENCE.md)
