# Starstruck Achievement Guide & Open Source Star Growth Playbook

**Starstruck** rewards repository creators whose open-source projects earn community stars. This guide explains GitHub's four Starstruck tiers, the single-repository rule, how GitVerse tracks your progress, and ethical ways to grow a project's audience.

It is written for open-source maintainers, creators and developers who want to understand exactly where their stars count.

---

## 1. Starstruck tiers

GitHub awards a new Starstruck tier at each star milestone on a **single repository**:

| Tier | Label | Stars on one repository |
| :--- | :---: | :---: |
| Base | x1 | **16** |
| Bronze | x2 | **128** |
| Silver | x3 | **512** |
| Gold | x4 | **4096** |

In short: **`16 · 128 · 512 · 4096`** (defined in `internal/catalog/catalog.go`).

---

## 2. GitHub's rules

Two rules decide which stars count:

- **One repository only.** Thresholds are evaluated per individual repository, not aggregated across your projects. Two repositories with 10 stars each do **not** add up to the 16-star base tier. GitHub's badge history records one specific repository for each threshold unlock.
- **Forks do not count.** Stars on forked repositories are ignored. GitVerse mirrors this in `internal/counters/counters.go`: when it picks your most-starred owned repository (`maxStars`), a repository with `fork: true` is skipped.

GitHub's history can name an **organisation repository you created** (for example `enzymejs/enzyme`), not only repositories under your personal account. GitVerse therefore considers both the repositories named in your official badge history and the repositories your account owns.

---

## 3. How GitVerse tracks Starstruck

Starstruck uses the `CounterStars` counter. In `internal/report/report.go` (`starstruck`):

1. GitVerse reads the repositories named in GitHub's official `/detail` history for the badge and fetches their current star counts through the API.
2. It also finds your most-starred **non-fork** owned repository (`MaxOwnedStars`) and compares the two.
3. The highest star count wins, and the report shows a live progress bar with provenance **`counted`** — the star number is live API data even when GitHub's history names the repository. A note names the repository, for example `owner/repo has 120 stars` or `owner/repo (named in GitHub's history) has 120 stars`.
4. If a history-named repository was deleted or cannot be read, GitVerse notes `could not read <repo>: ...` and still uses the other repositories.

The official tier you already unlocked (if any) comes from GitHub's own profile and detail pages, and GitVerse never shows a standing below that earned tier floor. For the general model, see [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md).

### Check your progress

```sh
# Terminal CLI
gitverse <username>

# Web checker
# https://mygitverse.vercel.app/check/
```

---

## 4. Ethical ways to grow stars

Starstruck is a long game, especially past Bronze. These practices work because they make a project genuinely useful:

1. **Write a README that answers "what is this and why should I care?"** Lead with a one-line description, a screenshot or short demo, and a minimal quick-start command. Add topics/tags so GitHub search and topic pages can find it.
2. **Show the result, not just the code.** A GIF, screenshot or live demo link raises confidence far more than a feature list.
3. **Make the first contribution easy.** Label beginner-friendly issues, keep a short `CONTRIBUTING.md`, and respond to first-time PRs quickly.
4. **Ship visible releases.** Clear changelogs and tagged releases give people something concrete to share.
5. **Share where the audience already is.** Relevant awesome-lists, developer communities, forums and social posts — with an honest description of the project's purpose, not clickbait.
6. **Ask for feedback, not stars.** "Try it and tell me what breaks" produces more long-term adopters than "please star".

Avoid star exchanges, purchased stars, bot accounts and giveaways tied to starring. They violate GitHub's terms and can get your account or repository restricted — and fake stars disappear when GitHub cleans them up.

---

## 5. Related reading

- [Complete GitHub Achievements Unlock Guide](../ACHIEVEMENTS_GUIDE.md)
- [FAQ](../FAQ.md) — privacy, sync lag and the `official` / `calibrated` / `counted` labels.
- [Reverse-Calibration & Provenance Model](REVERSE_CALIBRATION_AND_PROVENANCE.md) — how Pull Shark, Starstruck and Galaxy Brain are counted.
- [CLI Reference](../CLI_REFERENCE.md)
