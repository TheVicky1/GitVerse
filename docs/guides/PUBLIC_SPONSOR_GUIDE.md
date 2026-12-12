# Public Sponsor Achievement Guide & GitHub Sponsors Handbook

The **Public Sponsor** achievement (`public-sponsor`) is awarded on GitHub when you financially back an open-source maintainer or organization through **GitHub Sponsors** with **public** visibility. This guide explains what qualifies, why private sponsorships do not unlock the badge, and how GitVerse detects the badge.

---

## 1. How to Earn Public Sponsor

In the GitVerse catalog ([`internal/catalog/catalog.go`](../../internal/catalog/catalog.go)), Public Sponsor is defined as:

| Field | Value |
| :--- | :--- |
| Slug | `public-sponsor` |
| Status | Earnable |
| How to earn | Sponsor someone publicly through GitHub Sponsors |
| Tiers | One tier (`x1` only) |
| Progress in GitVerse | Earned or not (official), no live counter |

What qualifies, in the catalog's own words:

> Any active public monthly or one-time sponsorship to an open-source maintainer or organization through GitHub Sponsors.

To earn it:

1. Find a maintainer or organization that accepts sponsorships through GitHub Sponsors.
2. Choose a monthly or one-time sponsorship.
3. Set the sponsorship visibility to **public** (not private) on your profile.
4. Keep the sponsorship active. GitVerse does not process sponsorships or payments; sponsorship itself happens on GitHub.

There are no higher tiers to work toward for this badge in the catalog. The tier list contains a single entry, so GitVerse reports it as earned or not earned rather than as progress toward a next tier.

### Why public visibility is required

Public Sponsor is a public profile achievement. A private sponsorship intentionally withholds sponsorship visibility, so it does not display this badge on your profile. That is why the catalog entry states that sponsorship must have public visibility enabled on your profile to unlock this recognition, and why its FAQ answers "No" to whether private sponsorships unlock the badge.

In short: sponsoring someone privately can still support a maintainer, but only a public sponsorship earns Public Sponsor.

---

## 2. How GitVerse Detects It

GitVerse uses two different signals for this badge. Only the first one decides whether the badge is earned.

### 2.1 Official profile badge (authoritative)

GitVerse reads the badges GitHub lists on a user's profile. For Public Sponsor:

- If `public-sponsor` is listed as earned on the profile, GitVerse reports it as **earned** at `x1`.
- If it is not listed, GitVerse reports it as **not earned**.
- The source shown for the row is **official**, because the catalog counter for this badge is `CounterNone`: there is no live count of sponsorships to display.

If a profile hides its achievements, GitVerse reports the badge as **unknown** instead and claims nothing official for it.

### 2.2 GraphQL `Sponsoring` field (supplementary hint only)

When GitVerse runs with a token, it also queries GitHub's GraphQL API for a user's sponsorship count. In [`internal/counters/counters.go`](../../internal/counters/counters.go), the authenticated `Facts` query includes the `sponsoring` field, and its `totalCount` is stored as `Facts.Sponsoring`:

```graphql
query($login: String!) {
  user(login: $login) {
    sponsoring { totalCount }
  }
}
```

(The real query also fetches accepted discussion answers and profile highlight flags in the same request.)

This count does **not** award the badge by itself. In [`internal/report/report.go`](../../internal/report/report.go), the count is only used to add an explanatory note when both of these are true:

- Public Sponsor is **not earned**, and
- `Facts.Sponsoring` is greater than 0.

The note reads:

> sponsors someone, but no badge: only a public sponsorship earns it

So a positive `Sponsoring` count with no official badge is a reason to *check* the sponsorship's visibility, not proof that the sponsorship is private: [`internal/report/report.go`](../../internal/report/report.go) adds the note based only on the count and the badge status, and does not check sponsorship visibility. If the profile hides its achievements, GitVerse adds no such note and leaves the badge unknown.

### 2.3 Why CLI users need `gh auth login` (or `GH_TOKEN`)

The GraphQL `Sponsoring` field is only available to the authenticated counters source. The CLI reuses the token your `gh auth login` already stored, or a `GH_TOKEN` from the environment, through the `go-gh` clients. Nobody needs to create a token just for GitVerse.

Without a login, GitVerse falls back to unauthenticated public REST requests:

- The official profile badge can still be read when the profile shows its achievements publicly.
- GraphQL-only data, including the `Sponsoring` count, is unavailable (the public source returns no facts), so the "sponsors someone, but no badge" hint cannot appear.

See [GitHub CLI Integration](GITHUB_CLI_INTEGRATION.md) for setup, `GH_TOKEN` precedence, and troubleshooting.

---

## 3. Checking Your Status

### CLI

```bash
gitverse <username>
```

To focus on this badge only:

```bash
gitverse <username> --badge public-sponsor
```

The bare `gitverse <username>` text report hides this note even when an authenticated query returns a positive count, and signing in alone does not make it visible. Use `--badge public-sponsor` (above) or `gitverse <username> --all` to display it. Run `gh auth login` beforehand (or set `GH_TOKEN`) if you also want the GraphQL sponsorship hint described in [section 2.2](#22-graphql-sponsoring-field-supplementary-hint-only): authentication supplies the count, but `--badge public-sponsor` or `--all` is what displays the note.

### Web

Open [mygitverse.vercel.app/check/](https://mygitverse.vercel.app/check/), enter a username, and look for **Public Sponsor** in the report. The badge also has its own page at [mygitverse.vercel.app/achievements/public-sponsor/](https://mygitverse.vercel.app/achievements/public-sponsor/).

### Reading the result

| Result | Meaning |
| :--- | :--- |
| **Earned (x1)** | GitHub lists `public-sponsor` on the profile. |
| **Not earned, with the note** "sponsors someone, but no badge: only a public sponsorship earns it" | The GraphQL `Sponsoring` count is above 0, but no official badge is listed. GitVerse does not check sponsorship visibility from this alone, so treat it as a reason to check that visibility is public rather than proof that it is private. |
| **Not earned, with no note** | No official badge is listed, and no positive sponsorship hint was available. Without a login, the hint cannot be produced at all. |
| **Unknown** | The profile hides its achievements, so GitVerse claims nothing official. |

---

## 4. Troubleshooting

- **I sponsor someone but have no badge.** Check that the sponsorship is **active** and its visibility is **public**. A private sponsorship does not unlock Public Sponsor, no matter the amount or duration.
- **GitVerse shows the "sponsors someone, but no badge" note.** GitVerse can see a sponsorship count through GraphQL but cannot see the official badge on the profile. That is a reason to check the sponsorship's visibility, not proof that it is private: check that it is public and active, then run the check again.
- **I see no note at all on the CLI.** Without `gh auth login` or `GH_TOKEN`, GitVerse has no GraphQL facts, so it cannot add the hint. An authenticated GraphQL failure has the same effect, because the `Sponsoring` count comes from the shared facts query. Check your authentication and inspect the full report (without `--badge public-sponsor`) for a `could not count` warning: the focused `--badge public-sponsor` view omits the Galaxy Brain row, which can report that shared facts-query error. Log in (or fix the login) and re-run; see [GitHub CLI Integration](GITHUB_CLI_INTEGRATION.md).
- **The badge shows as unknown.** The profile hides achievements. GitVerse does not guess an official status or a sponsorship hint for hidden profiles.
- **I look for a "GitHub Sponsor" highlight instead.** Public sponsorship is tracked as the Public Sponsor **achievement**, not as a profile highlight. See [Profile Highlights](PROFILE_HIGHLIGHTS_GUIDE.md) for the difference.

---

## Quick checklist

- [ ] The sponsorship is through GitHub Sponsors, to a maintainer or organization.
- [ ] It is monthly or one-time, and still active.
- [ ] Its visibility on your profile is **public**, not private.
- [ ] For the CLI hint, you are signed in with `gh auth login` or have `GH_TOKEN` set.
- [ ] You checked with `gitverse <username> --badge public-sponsor` or [mygitverse.vercel.app/check/](https://mygitverse.vercel.app/check/).

---

## See also

- [Complete GitHub Achievements Unlock Guide](../ACHIEVEMENTS_GUIDE.md) for the short Public Sponsor summary alongside the other badges.
- [GitHub CLI Integration](GITHUB_CLI_INTEGRATION.md) for `gh auth login` and `GH_TOKEN` setup.
- [Profile Highlights](PROFILE_HIGHLIGHTS_GUIDE.md) for how highlights differ from achievements.
- [`internal/catalog/catalog.go`](../../internal/catalog/catalog.go) for the `public-sponsor` definition (slug, single tier, FAQ).
- [`internal/counters/counters.go`](../../internal/counters/counters.go) for the GraphQL `sponsoring { totalCount }` query behind `Facts.Sponsoring`.
