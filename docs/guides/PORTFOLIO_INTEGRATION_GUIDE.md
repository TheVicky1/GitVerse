# Portfolio Integration Guide: Show GitVerse Achievements on Your Site

This guide shows four ways to display your GitHub achievements in a personal portfolio: a live link card, official catalog metadata, a build-time JSON export, and a small React component. Pick the approach that fits how your site is built.

All examples use `YOUR_USERNAME` as a placeholder. Replace it with your GitHub login before publishing.

---

## 1. Choose an integration approach

| Approach | Best for | Updates | Network calls at page load |
| :--- | :--- | :--- | :--- |
| Static link card | Any site, including a GitHub profile README | Whenever you open the link | None |
| Catalog metadata | Sites that want official badge names and tiers | When the catalog is republished | One JSON fetch, or none if copied |
| CLI build-time export | Next.js, Astro, Hugo, Jekyll and other static builders | On every rebuild | None |
| Live JSON endpoint | A page that must always be current | Every request | One fetch per visitor |

For most portfolios, prefer the link card or the build-time export. Generating data at build time avoids client-side polling and respects GitHub API rate limits.

---

## 2. Static link card (plain HTML + CSS)

This card needs no JavaScript and works on any static host:

```html
<a class="achievement-card" href="https://mygitverse.vercel.app/result?u=YOUR_USERNAME">
  <span class="achievement-card__title">🏆 GitHub Achievements</span>
  <span class="achievement-card__subtitle">View my verified badges on GitVerse</span>
</a>
```

```css
.achievement-card {
  display: block;
  max-width: 22rem;
  padding: 1rem 1.25rem;
  border: 1px solid #e2b53a;
  border-radius: 0.75rem;
  background: #142430;
  color: #f5f5f5;
  text-decoration: none;
  font-family: system-ui, sans-serif;
}
.achievement-card__title { display: block; font-weight: 700; }
.achievement-card__subtitle { display: block; margin-top: 0.25rem; font-size: 0.9rem; opacity: 0.85; }
.achievement-card:hover { border-color: #f5d678; }
```

The link opens the shareable report at `https://mygitverse.vercel.app/result?u=<username>`. See [Profile README Embeds](PROFILE_README_EMBEDS.md) for Markdown-only badge recipes.

---

## 3. Catalog metadata (`achievements.json`)

GitVerse publishes badge names, descriptions and tier thresholds as JSON:

```text
https://mygitverse.vercel.app/achievements.json
```

You can read it at build time and bake the facts into your site, or fetch it in the browser. A minimal fetch example:

```js
async function loadCatalog() {
  const response = await fetch('https://mygitverse.vercel.app/achievements.json');
  if (!response.ok) throw new Error(`Catalog request failed: ${response.status}`);
  return response.json();
}

loadCatalog().then((catalog) => {
  console.log(catalog.length, 'achievements in the catalog');
});
```

The catalog contains no personal data, so it is safe to cache for a long time. Copy the fields you need into your own data file if you would rather make zero runtime requests.

---

## 4. CLI build-time export

The CLI prints the full report for a user as JSON. Generate it during your site build and commit or upload the resulting file:

```bash
mkdir -p src/data
gitverse YOUR_USERNAME --json > src/data/achievements.json
```

In `package.json` (or your build script):

```json
{
  "scripts": {
    "prebuild": "gitverse YOUR_USERNAME --json > src/data/achievements.json",
    "build": "next build"
  }
}
```

The JSON report has a `user` field and an `achievements` array. Each row includes `slug`, `name`, `status` (`earned`, `not-earned` or `unknown`), `officialTier`, and `tiers`. A badge you have earned with a higher ring has a larger `officialTier`.

> **Note:** Generate this file on your machine or CI runner at build time. Do not call the GitHub API from every visitor's browser. The shared `result?u=` page already handles public data and the API documents a JSON response via `Accept: application/json` for users who need a live endpoint.

---

## 5. React / Next.js component reading the export

This component reads the exported file as a local import, so it renders without any client-side API calls:

```jsx
import report from '../src/data/achievements.json';

export default function AchievementBadges() {
  const earned = (report.achievements || []).filter((row) => row.status === 'earned');

  return (
    <section aria-labelledby="achievements-heading">
      <h2 id="achievements-heading">GitHub achievements</h2>
      <p>{earned.length} badges earned by {report.user || 'this developer'}.</p>
      <ul>
        {earned.map((row) => (
          <li key={row.slug}>
            <a href={`https://mygitverse.vercel.app/achievements/${row.slug}/`}>
              {row.name}
            </a>
            {Array.isArray(row.tiers) && row.tiers.length > 1 && (
              <span> · tier {row.officialTier || 1} of {row.tiers.length}</span>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
```

For Astro or Hugo, use the same `achievements.json` file as local data and render the list in the template language of your choice.

---

## 6. Attribution, caching and rate limits

- **Attribution:** Link back to the GitVerse report or badge page so visitors can verify the result themselves. You do not need to display the GitVerse logo.
- **Cache the catalog:** It changes only when badge facts are verified, so a long cache lifetime is fine.
- **Generate reports at build time:** Each report can involve many GitHub API calls. Running `gitverse --json` during a build keeps those calls off your visitors' devices and away from shared client-side rate limits.
- **Respect privacy:** The shareable report only shows public data. If your profile hides achievements, the report marks them `unknown`; do not attempt to work around that setting.
- **Handle failures:** If a build step cannot reach GitHub, keep the previously generated JSON and let the site build finish with slightly stale data.

---

## 7. Verification checklist

- [ ] Every `YOUR_USERNAME` placeholder has been replaced.
- [ ] The link card opens your own report.
- [ ] The exported JSON parses and contains an `achievements` array.
- [ ] The React component renders without a network request in the browser.
- [ ] Attribution links point to `mygitverse.vercel.app`.
