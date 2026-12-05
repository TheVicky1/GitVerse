# Finishing Touch: Earn the UI Quality Achievement

Finishing Touch is a GitHub achievement for developers who improve an interface. It recognises merged pull requests that make a project's UI clearer, more consistent and more usable. This playbook explains the verified milestone tiers, what kind of work counts, and how GitVerse reports progress toward the badge.

---

## 1. Achievement overview

GitHub awards Finishing Touch in milestone rings, each with a higher multiplier. The verified thresholds are:

| Ring | Multiplier | Merged UI quality pull requests |
| :--- | :---: | ---: |
| Base | x1 | 1 |
| Bronze | x2 | 4 |
| Silver | x3 | 16 |
| Gold | x4 | 32 |

These numbers come from GitVerse's catalogue entry for `finishing-touch` in [`internal/catalog/catalog.go`](../../internal/catalog/catalog.go), which records the tiers as `1, 4, 16, 32`. GitVerse deliberately shows the verified official tier only: GitHub does not publish a public counter for which pull requests qualify, so any live "progress toward next ring" estimate would be guesswork.

A related achievement, Pull Shark, counts merged pull requests in general. Finishing Touch is different: GitHub decides which merged pull requests count as UI quality work, and that decision is not exposed as a public number.

---

## 2. What qualifies as a UI quality pull request

Good candidates are small, genuine improvements to how an interface looks, reads or behaves:

- **Layout and responsiveness:** fix an overlapping toolbar, a clipped label, or a breakpoint that breaks a page on narrow screens.
- **Dark and light mode contrast:** raise text contrast, or fix a colour token that is unreadable in one theme.
- **Accessibility:** add a descriptive `aria-label` to an icon-only control, restore keyboard focus order, or make a dialog reachable by keyboard.
- **Documentation visuals and typography:** correct a diagram that misrepresents the UI, fix heading hierarchy, or make a screenshot match the current interface.
- **Interactive controls:** fix a button state, tooltip, or focus ring that confuses users.

Prefer one focused change per pull request. A reviewer can confirm a small visual or accessibility fix quickly, which makes it far more likely to count and to merge.

What tends **not** to help: whitespace-only edits, reformatting whole files, generated files, bulk typo sweeps with no user-facing effect, or changes that only touch build tooling. Those are useful in their own right, but they are not UI polishing.

---

## 3. How GitVerse tracks Finishing Touch

GitVerse reads the official badge catalogue and renders the verified tier for the badge. For Finishing Touch that means:

- the badge name, description and tier rings come from the catalogue, not from a local guess;
- the counter is intentionally omitted, because GitHub does not publish one for this achievement;
- the report shows the tier you have reached, not an estimated percentage toward the next ring.

If you want to see the underlying data, open the catalogue JSON at [mygitverse.vercel.app/achievements.json](https://mygitverse.vercel.app/achievements.json) and look for the `finishing-touch` entry. For a shareable summary of your own badges, use [your GitVerse report](https://mygitverse.vercel.app/result?u=<username>) and replace `<username>` with your GitHub login. See [Profile README Embeds](PROFILE_README_EMBEDS.md) for ready-to-paste badge snippets.

---

## 4. Best practices and etiquette

1. **Solve a real problem.** Describe the user-visible issue in the pull request and include a before/after screenshot when the change is visual.
2. **Keep the diff small.** One component or one stylesheet rule per pull request is easier to review and verify.
3. **Respect the project's process.** Read its contributing guide, use its issue templates, and link the issue your change addresses.
4. **Test what you can.** Run the project's lint and build commands, and check the affected page in both themes where applicable.
5. **Be patient.** GitHub decides which merged pull requests count. GitVerse reports the resulting official tier rather than promising progress guarantees.

---

## 5. Quick checklist

- [ ] The change fixes a visible layout, contrast, typography or accessibility problem.
- [ ] The pull request has a clear title and a short explanation of the user impact.
- [ ] Local lint/build checks pass.
- [ ] Screenshots or a short recording are included for visual changes.
- [ ] The linked issue is referenced in the pull request description.

Finish these steps and your merged pull requests become eligible for GitHub's own Finishing Touch evaluation. GitVerse will then show the verified tier you have earned.
