# Finishing Touch Achievement Guide & UI Quality PR Handbook

**Finishing Touch** is a GitHub achievement for contributors who improve GitHub's interface and frontend quality. This guide explains what the badge represents, its milestone tiers, how GitVerse tracks it, and how to earn it with meaningful UI and accessibility pull requests.

---

## 1. Achievement Overview

In the GitVerse catalog ([`internal/catalog/catalog.go`](../../internal/catalog/catalog.go)), Finishing Touch (`finishing-touch`) improves the interface polish of GitHub itself:

| Field | Value |
| :--- | :--- |
| Slug | `finishing-touch` |
| Kind | Earnable |
| Tiers | `1`, `4`, `16`, `32` merged UI quality pull requests |
| Counter in GitVerse | `none` (official tier only, no live counter) |
| How to earn | Get pull requests that improve GitHub's UI quality merged |

### Milestone tiers

| Tier | Badge level | Merged UI quality PRs |
| :--- | :--- | :--- |
| Base | x1 | **1** |
| Bronze | x2 | **4** |
| Silver | x3 | **16** |
| Gold | x4 | **32** |

These numbers match `Tiers: []int{1, 4, 16, 32}` in `internal/catalog/catalog.go`. GitHub decides which merged pull requests count as UI quality, so there is no live "3 of 4" counter: GitVerse reads your official badge tier from your GitHub profile.

---

## 2. What Qualifies as a UI Quality PR

GitHub classifies Finishing Touch contributions from pull requests that visibly improve the user interface. Real examples tend to share a few traits:

- **Layout and responsive fixes:** repairing overflow, misaligned grids, cramped mobile layouts, or broken keyboard focus order.
- **Visual polish:** consistent spacing, typography, dark/light theme contrast, hover and focus states, loading and empty states.
- **Accessibility (a11y) improvements:** correct ARIA labels and roles, visible focus rings, screen-reader announcements, reduced-motion support, and color contrast that meets WCAG.
- **Interaction refinements:** clearer buttons, better tooltips, undo feedback, copy buttons, and small usability fixes on existing screens.
- **Documentation visuals:** diagrams, screenshots, or rendered examples that make documentation easier to scan.

The pull request should improve the experience for real users. Whitespace-only edits, formatting-only commits, and trivial README typos are not what this badge rewards.

### What to avoid

- Do not open many tiny cosmetic PRs to the same repository just to raise a count; maintainers recognize and often reject low-value changes.
- Do not mix a UI fix with unrelated refactors, so reviewers can see the visual change clearly.
- Do not claim a visual fix without evidence. Include before/after screenshots or a short recording, and check keyboard access and a narrow viewport.

---

## 3. How GitVerse Tracks Finishing Touch

GitVerse treats Finishing Touch as an **official-only** badge:

- **Kind:** `Earnable` in `internal/catalog/catalog.go`.
- **Counter:** `none`. The catalog records the reason: *"GitHub decides which pull requests count as UI quality: tier only, no counter."*
- **Where the tier comes from:** GitVerse reads the badges shown on your GitHub profile and their detail pages (`official` provenance). If your profile shows the badge, your verified tier (`officialTier`, 0 when not earned or hidden) is the badge level from that data.
- **Hidden profiles:** if your GitHub profile hides achievements, GitVerse reports the badge status as `unknown` because no official tier is visible.
- **No progress estimate:** because `CounterNone` applies, GitVerse does not estimate progress toward the next Finishing Touch tier the way it does for counted badges such as Pull Shark or Galaxy Brain.

You can check your own tier with:

```bash
gitverse YOUR_USERNAME --badge finishing-touch
```

---

## 4. Best Practices & Etiquette

1. **Start from a reported issue.** Fix a documented layout bug, accessibility failure, or UX complaint, or open an issue first describing the visual problem with a screenshot.
2. **Keep one change per PR.** A focused diff is easier to test and review, and more likely to be merged.
3. **Show the change working.** Add before/after screenshots (light and dark themes where relevant), test at a narrow mobile width, and confirm keyboard navigation and screen-reader labels.
4. **Check real accessibility rules.** Use semantic elements, label icon-only buttons, keep focus visible, and respect `prefers-reduced-motion` when adding animation.
5. **Follow the project's contribution guide.** Respect branch names, commit style, tests, and review comments.
6. **Be patient and genuine.** Earning Finishing Touch takes one merged UI PR for the base tier and a steadily growing body of accepted interface work for the higher tiers. Focus on helping projects ship better interfaces rather than chasing the badge.

---

## 5. Related Documentation

- [Achievements Guide](../ACHIEVEMENTS_GUIDE.md)
- [Feature Inventory](../FEATURES.md)
- [Galaxy Brain Guide](GALAXY_BRAIN_GUIDE.md)
- [Public Sponsor Guide](PUBLIC_SPONSOR_GUIDE.md)
- [Accessibility Baseline](../ACCESSIBILITY.md)
- [Design System Specification](../DESIGN_SYSTEM.md)
