# Static Site & Portfolio Integration Guide: Showcase GitVerse Achievements on HTML, React and Next.js Sites

This guide shows how to display your GitHub achievements and link live GitVerse data from your personal portfolio, resume site or blog built with plain HTML, React, Next.js or Astro. Every snippet is ready to copy and paste; replace `YOUR_USERNAME` with your GitHub login.

---

## 1. Integration Approaches

There are three ways to put GitVerse data on a site. Pick the one that matches how often your portfolio rebuilds.

| Approach | Best for | Freshness | Extra requests to GitHub |
| :--- | :--- | :--- | :--- |
| **Static link card** | Any stack, zero JavaScript | Always live when clicked | None until the visitor opens the link |
| **Catalog metadata (`achievements.json`)** | Building badge pickers or labels | Cached by the browser/CDN | None to GitHub; one small JSON file |
| **CLI build-time export** | Next.js, Astro, Hugo, any static generator | Updates on each deploy | One CLI run per build from your machine or CI |

### 1.1 Static link card

Every public GitHub account has a shareable report at:

```text
https://mygitverse.vercel.app/result?u=<username>
```

For example, the report for `octocat` is `https://mygitverse.vercel.app/result?u=octocat`. The page is server-rendered HTML, so a plain link works even with JavaScript disabled. You can also point visitors at the lookup page `https://mygitverse.vercel.app/check/` to search for any username.

### 1.2 Catalog metadata (`achievements.json`)

GitVerse publishes its achievement catalog as static JSON at:

```text
https://mygitverse.vercel.app/achievements.json
```

Top-level keys are `name`, `description`, `url`, `license`, `source`, `lastVerified`, `achievements` and `highlights`. Each achievement entry has:

| Field | Meaning |
| :--- | :--- |
| `slug` | Stable identifier such as `pull-shark`, `starstruck`, `finishing-touch` |
| `name` | Display name |
| `kind` | `earnable`, `disabled`, `retired` or `staff` |
| `tiers` | Threshold list from base to gold, for example `[2, 16, 128, 1024]` |
| `unit` | What the thresholds count, for example `merged pull requests` |
| `howToEarn` / `details` | Short and long descriptions |
| `counter` | Live counter type used by the CLI, or `none` when GitHub gives no live count |
| `faq` | Question/answer pairs rendered on the public badge pages |

Use this file when you want badge names, tier numbers or descriptions on your own site without hard-coding them. Fetch it at build time or cache it; it changes only when the catalog is regenerated.

### 1.3 CLI build-time export

The GitVerse CLI can export a full report as JSON:

```bash
gitverse YOUR_USERNAME --json > src/data/achievements.json
```

The command accepts flags before or after the username (`gitverse YOUR_USERNAME --json` and `gitverse --json YOUR_USERNAME` are equivalent). `--json` cannot be combined with `--markdown`. With no username, it checks the account signed in to GitHub CLI (`gh auth login`). Set `GH_TOKEN` in CI for higher rate limits.

The JSON report has this shape (see `internal/report/report.go`):

```json
{
  "user": "octocat",
  "achievementsHidden": false,
  "authenticated": false,
  "catalogVerified": "...",
  "achievements": [
    {
      "slug": "pull-shark",
      "name": "Pull Shark",
      "kind": "earnable",
      "howToEarn": "Open pull requests that get merged",
      "tiers": [2, 16, 128, 1024],
      "status": "earned",
      "officialTier": 1,
      "unlocked": "...",
      "counter": "merged-prs"
    }
  ],
  "highlights": [
    { "name": "...", "earned": true }
  ]
}
```

`status` is `earned`, `not-earned` or `unknown` (when the profile hides achievements). `officialTier` is GitHub's verified tier, `0` when not earned or hidden. Optional fields such as `standing`, `notes`, `source` and `official` appear when present.

Because the CLI runs on your machine or in CI, it is also useful for a profile repository README or a scheduled GitHub Action; see [GitHub Actions Badge Automation](GITHUB_ACTIONS_BADGE_AUTOMATION.md) and [Profile README Embeds](PROFILE_README_EMBEDS.md).

---

## 2. Copy-Paste Examples

### 2.1 Plain HTML + CSS card

Save this as `index.html` or paste the `<section>` into an existing page. It needs no build step and no JavaScript; the counts shown are catalog thresholds, while the link opens the live report.

```html
<section class="gv-card" aria-labelledby="gv-title">
  <style>
    .gv-card {
      max-width: 420px;
      padding: 1.25rem 1.5rem;
      border-radius: 14px;
      background: #0b0f1a;
      color: #e6edf3;
      font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
      border: 1px solid rgba(255, 255, 255, 0.12);
    }
    .gv-card h2 { margin: 0 0 0.25rem; font-size: 1.15rem; }
    .gv-card p { margin: 0 0 1rem; color: #9aa7b8; font-size: 0.9rem; }
    .gv-card ul { list-style: none; margin: 0 0 1rem; padding: 0; display: grid; gap: 0.4rem; }
    .gv-card li { display: flex; justify-content: space-between; gap: 0.75rem; font-size: 0.95rem; }
    .gv-card .gv-tier { color: #7ee787; }
    .gv-card a {
      display: inline-block; padding: 0.5rem 0.9rem; border-radius: 8px;
      background: #2f81f7; color: #fff; text-decoration: none; font-weight: 600;
    }
  </style>
  <h2 id="gv-title">GitHub Achievements</h2>
  <p>Verified badges for YOUR_USERNAME on GitVerse.</p>
  <ul>
    <li><span>Pull Shark</span> <span class="gv-tier">x1 at 2 merged PRs</span></li>
    <li><span>Pair Extraordinaire</span> <span class="gv-tier">x1 at 1 co-authored PR</span></li>
    <li><span>Quickdraw</span> <span class="gv-tier">x1 at 1 quick PR</span></li>
  </ul>
  <a href="https://mygitverse.vercel.app/result?u=YOUR_USERNAME">View live report</a>
</section>
```

Replace the threshold text with values from `https://mygitverse.vercel.app/achievements.json` or from the export in section 2.2 if you want it generated automatically.

### 2.2 React / Next.js component from the CLI export

Generate the data file at build time (or in a prebuild script):

```bash
# package.json: "prebuild": "gitverse YOUR_USERNAME --json > src/data/achievements.json"
gitverse YOUR_USERNAME --json > src/data/achievements.json
```

Import the file statically so no client-side request to GitHub is needed:

```jsx
// src/components/AchievementsCard.jsx
import report from "../data/achievements.json";

export default function AchievementsCard() {
  const earned = report.achievements.filter((a) => a.status === "earned");

  return (
    <section className="gv-card">
      <h2>GitHub Achievements</h2>
      {report.achievementsHidden ? (
        <p>This profile hides achievements on GitHub.</p>
      ) : earned.length === 0 ? (
        <p>No public badges yet.</p>
      ) : (
        <ul>
          {earned.map((badge) => (
            <li key={badge.slug}>
              <strong>{badge.name}</strong>
              {badge.officialTier > 0 && <span> (tier x{badge.officialTier})</span>}
              <span> — {badge.howToEarn}</span>
            </li>
          ))}
        </ul>
      )}
      <a href={`https://mygitverse.vercel.app/result?u=${report.user}`}>
        View live report
      </a>
    </section>
  );
}
```

In Next.js (App Router), put the JSON file under `src/data/` and import it from a Server Component, or read it with `fs` at build time. In Astro, import the JSON at the top of the frontmatter and map over `report.achievements` in the template. In Hugo, place the CLI output in `data/achievements.json` and read it with `.Site.Data.achievements`.

### 2.3 Next.js App Router: live link card with catalog metadata

If you prefer not to commit a CLI export, fetch the public catalog at build/revalidate time and link to the live report:

```jsx
// app/achievements/page.jsx (Next.js App Router)
export const revalidate = 86400; // rebuild this page at most once a day

export default async function AchievementsPage() {
  const res = await fetch("https://mygitverse.vercel.app/achievements.json", {
    next: { revalidate },
  });
  const catalog = res.ok ? await res.json() : { achievements: [] };

  return (
    <main>
      <h1>GitHub Achievements</h1>
      <p>
        <a href="https://mygitverse.vercel.app/result?u=YOUR_USERNAME">
          Open the live GitVerse report for YOUR_USERNAME
        </a>
      </p>
      <ul>
        {catalog.achievements
          .filter((badge) => badge.kind === "earnable")
          .map((badge) => (
            <li key={badge.slug}>
              {badge.name}: {badge.tiers.join(" · ")} {badge.unit}
            </li>
          ))}
      </ul>
    </main>
  );
}
```

---

## 3. Attribution & Best Practices

- **Generate JSON at build time instead of polling GitHub from the browser.** The CLI calls the GitHub API on every run. Running it once per deploy (or in a scheduled workflow that commits `achievements.json`) avoids exposing tokens in client code and keeps your site inside GitHub's rate limits. Anonymous API requests are limited to 60 per hour; a `GH_TOKEN` raises that limit.
- **Link live, cache static.** The `/result?u=` page is rendered by GitVerse on each request. Put a plain link or small card on your homepage and let GitVerse do the live fetch; cache the catalog JSON (`achievements.json`) and CLI exports in your build.
- **Do not scrape the HTML report.** Parse `achievements.json` or the CLI `--json` output instead of relying on page markup, which can change between releases.
- **Show provenance honestly.** The CLI report keeps GitHub's `officialTier` separate from live counters (`standing`). Display the official tier as verified and label any "progress toward next tier" as an estimate.
- **Attribute GitVerse.** A short line such as "Badge data by [GitVerse](https://mygitverse.vercel.app)" is appreciated and helps visitors find their own report.
- **Respect privacy.** The `/result?u=` link shows public data only. Private contributions require signing in on GitVerse and are never part of a public export.

---

## 4. Related Guides

- [Profile README Embeds](PROFILE_README_EMBEDS.md)
- [GitHub Actions & Cron Badge Tracking](GITHUB_ACTIONS_BADGE_AUTOMATION.md)
- [CLI Reference](../CLI_REFERENCE.md)
- [API Reference](../API.md)
