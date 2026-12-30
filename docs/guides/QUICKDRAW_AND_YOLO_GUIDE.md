# Quickdraw & YOLO: Single-Tier GitHub Achievements Guide

**Quickdraw** and **YOLO** are two of GitHub's single-tier profile achievements. Unlike progressive badges such as Pull Shark or Starstruck, each has only one tier (`x1`) and no Bronze, Silver or Gold milestones.

This guide explains how each badge is earned, how GitVerse tracks it, and the common pitfalls that keep accounts from unlocking them.

---

## 1. Quickdraw (`quickdraw`)

| Field | Value |
| :--- | :--- |
| Slug | `quickdraw` |
| Kind | Earnable |
| Tiers | `1` (single tier, `x1`) |
| GitVerse counter | `CounterNone` |
| Provenance | `official` |

**Requirement:** Close an issue or pull request within **5 minutes (300 seconds)** of opening it (`internal/catalog/catalog.go`).

- GitHub sometimes labels the badge **"Gitty up!"** — that is the same achievement.
- It is a binary unlock with no progressive rings or multipliers. Once earned, there is no higher tier to chase.
- Closing your **own** issue or pull request is enough. Opening an issue or PR and manually closing it inside the five-minute window triggers the achievement.

### Common pitfalls

- **Waiting too long:** The window is measured from creation to closure. If you park an accidental duplicate issue "to handle later", it will not qualify.
- **Reopening first:** Reopen-and-close sequences do not reset the original creation time; the clock still starts when the issue or PR was opened.
- **Merging instead of closing:** Merging a PR is a closure, but the merge itself must happen inside the window; closing without merging also counts.

---

## 2. YOLO (`yolo`)

| Field | Value |
| :--- | :--- |
| Slug | `yolo` |
| Kind | Earnable |
| Tiers | `1` (single tier, `x1`) |
| GitVerse counter | `CounterNone` |
| Provenance | `official` |

**Requirement:** Merge a pull request into a repository's default branch with **0 approving reviews** (`internal/catalog/catalog.go`).

- GitHub's badge text is **"You want it? You merge it."**
- The pull request must actually be **merged**, not closed without merging.
- It is most often unlocked on a personal repository where branch protection rules do not require peer review.

### Common pitfalls

- **Branch protection rules:** If a repository requires at least one approving review before merging, you cannot unlock YOLO there. Use a repository you control with review requirements relaxed.
- **An approving review already exists:** If a pull request receives an approving code review before merge, it counts as reviewed and will not award YOLO.
- **Merging someone else's reviewed PR:** The achievement is about merging without approvals; a PR that carries approvals from collaborators does not qualify even if you click merge.
- **Draft or unmerged PRs:** Only merged pull requests count; abandoned drafts do nothing.

---

## 3. How GitVerse tracks Quickdraw and YOLO

Both badges use **`CounterNone`** in `internal/catalog/catalog.go`. That means:

- There is **no live API counter** and no `calibrated` or `counted` standing bar.
- GitVerse reports the earned tier directly from GitHub's **profile and `/detail` HTML pages**, with provenance **`official`** (`internal/report/report.go`).
- If the profile hides achievements, GitVerse cannot read the official tier and reports the status as **unknown** rather than guessing.

### Check your progress

```sh
# Terminal CLI (install: go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest)
gitverse <username>
```

You can also look up any GitHub username in the browser at **[mygitverse.vercel.app/check/](https://mygitverse.vercel.app/check/)**.

Quickdraw and YOLO are listed in the report alongside the other earnable badges; see the [CLI Reference](../CLI_REFERENCE.md) for `--badge`, `--json` and `--markdown` output options.

---

## 4. Related reading

- [Complete GitHub Achievements Unlock Guide](../ACHIEVEMENTS_GUIDE.md) — short strategies for every active badge.
- [Galaxy Brain Guide](GALAXY_BRAIN_GUIDE.md) and [Pair Extraordinaire Guide](PAIR_EXTRAORDINAIRE_GUIDE.md) — examples of tiered and single-tier badges.
- [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md) — what `official`, `calibrated` and `counted` mean.
- [Achievements FAQ](../ACHIEVEMENTS_FAQ.md) — visibility, sync lag and verification questions.
