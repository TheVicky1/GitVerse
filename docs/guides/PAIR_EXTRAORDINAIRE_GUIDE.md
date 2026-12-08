# Pair Extraordinaire Guide

This guide explains GitHub's **Pair Extraordinaire** achievement: how its tiers work, how to credit a co-author with a `Co-authored-by:` commit trailer, and why GitVerse shows the official tier for this badge without a live counter.

It is written for pair-programming collaborators and open-source contributors who want their shared work credited correctly.

---

## 1. Achievement tiers

Pair Extraordinaire is earned by co-authoring commits that are part of **merged pull requests**. GitHub awards a new tier at each milestone of co-authored merged pull requests:

| Tier | Label | Co-authored merged pull requests |
| :--- | :---: | :---: |
| Base | x1 | 1 |
| Bronze | x2 | 10 |
| Silver | x3 | 24 |
| Gold | x4 | 48 |

In short: `1 · 10 · 24 · 48`.

Two things to keep in mind:

- The pull request has to be **merged**. A co-authored commit in an open or closed-without-merging pull request does not count.
- Both the commit author and the credited co-author take part in the collaboration GitHub records for this achievement.

---

## 2. Commit trailer syntax

A co-author is credited with a **trailer**: a line at the very end of the commit message, separated from the rest of the message by **one blank line**.

```text
Fix contrast of secondary text on cards

Co-authored-by: Jane Doe <jane@example.com>
```

Rules that make the trailer work:

- The line starts exactly with `Co-authored-by:`, followed by a name and an email address in angle brackets.
- There must be a **blank line** between the commit description and the trailer.
- Use **one line per co-author**. Several trailers can follow each other:

  ```text
  Add weekly scheduled test run

  Co-authored-by: Jane Doe <jane@example.com>
  Co-authored-by: Sam Lee <sam@example.com>
  ```

- The email must belong to the co-author's GitHub account. Use either:
  - an email address the co-author has **verified** on GitHub, or
  - their **GitHub no-reply address**, in the form `<id>+<username>@users.noreply.github.com`:

    ```text
    Co-authored-by: Octocat <583231+octocat@users.noreply.github.com>
    ```

    The numeric `<id>` is the user's account ID. You can find it in the `"id"` field of `https://api.github.com/users/<username>`.

If the email is not linked to a GitHub account, the commit still works, but GitHub cannot connect it to the co-author's profile, so it will not count toward their achievement.

---

## 3. How to co-author

### Git CLI

Each `-m` flag adds a separate paragraph, so the trailer automatically ends up after a blank line:

```bash
git commit -m "Fix contrast of secondary text on cards" -m "Co-authored-by: Jane Doe <jane@example.com>"
```

For several co-authors, put each trailer on its own line in the last paragraph:

```bash
git commit -m "Add weekly scheduled test run" -m "Co-authored-by: Jane Doe <jane@example.com>
Co-authored-by: Sam Lee <sam@example.com>"
```

You can also run `git commit` without `-m`, write the message in your editor, and add the trailer at the end after a blank line.

### VS Code

1. Open the **Source Control** view.
2. In the commit message box, type the commit title.
3. Press **Enter** twice to leave a blank line.
4. Add the trailer, for example `Co-authored-by: Jane Doe <jane@example.com>`.
5. Commit as usual.

### GitHub web UI

When you edit a file on GitHub and click **Commit changes**:

1. Write the commit title in **Commit message**.
2. Put the trailer in **Extended description**, for example:

   ```text
   Co-authored-by: Jane Doe <jane@example.com>
   ```

GitHub places the extended description after a blank line, so the trailer is formatted correctly.

---

## 4. Why GitVerse shows the tier only

For most achievements, GitVerse shows both the official tier and a live count (for example merged pull requests for Pull Shark). Pair Extraordinaire is different: GitVerse shows **only the official tier, with no counter**.

The reason is that GitHub's rule for which co-authored commits count is **not public**, and it cannot be reliably reproduced through public search:

- Counting merged pull requests that contain a `Co-authored-by:` trailer gives numbers that do not match the tier GitHub actually awards.
- The `co-author:` qualifier in GitHub's commit search also returns commits co-authored by other people, so it cannot be used to count one user's qualifying pull requests.

Showing an estimate would therefore be misleading. Instead, GitVerse reports the verified tier GitHub has granted. In the badge catalog this is marked as `CounterNone`, with the reason: *"GitHub's counting rule is not public: tier only, no counter"*.

See the [GitVerse methodology](https://mygitverse.vercel.app/methodology/) for how GitVerse calibrates counts against official tiers and for the details behind this decision.

---

## Quick checklist

- [ ] The co-authored commit is part of a pull request that gets **merged**.
- [ ] The trailer is at the end of the commit message, after **one blank line**.
- [ ] The trailer reads exactly `Co-authored-by: Name <email>`.
- [ ] The email is verified on the co-author's GitHub account, or is their no-reply address.
- [ ] Each co-author has their own trailer line.
