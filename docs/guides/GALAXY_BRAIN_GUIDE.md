# Galaxy Brain Achievement Guide & GitHub Discussions Handbook

The **Galaxy Brain** achievement is awarded on GitHub when your replies in **GitHub Discussions** (specifically categories using the **Question and answer** format) are marked as **Accepted Answer**.

---

## 1. Galaxy Brain Tiers

| Tier | Badge Level | Accepted Discussion Answers |
|---|---|---|
| Base | x1 | **2** |
| Bronze | x2 | **8** |
| Silver | x3 | **16** |
| Gold | x4 | **32** |

---

## 2. How Q&A Discussions Work

- **Issues vs. Discussions:** GitHub Issues track actionable bugs, tasks, and feature requests. GitHub Discussions provide a forum for open-ended questions, design conversations, and community Q&A.
- **Q&A Categories:** Only discussions in a category configured with the **Question and answer** discussion format support marking a reply as an **Accepted Answer**. General or Announcement categories do not count toward Galaxy Brain.
- **Marking an Accepted Answer:** The discussion author or any user with triage access or greater on the repository can click **Mark as answer** on the reply that best resolves the question. Self-answers do not count toward the achievement.

---

## 3. GitVerse Calibration & Known Limits

In GitVerse (`internal/catalog/catalog.go`, `internal/report/report.go`, and `cmd/gendocs/site.go`), Galaxy Brain is classified as **`counted`** (not calibrated):

- **GraphQL Auth Requirement:** Accepted discussion answers are queried through GitHub's GraphQL API (`internal/counters/counters.go`). In the CLI, you must be signed in (`gh auth login` or `GH_TOKEN`) to count accepted answers; otherwise GitVerse prints `run gh auth login to count accepted answers`.
- **GitHub Community Discussions Cutoff (`2024-02-06`):** GitHub paused achievement qualification in `github.com/orgs/community` starting February 6, 2024 to deter automated spam. Because the GraphQL API cannot filter out those answers, GitVerse's counted total includes them and can run higher than what GitHub counts toward the badge.
- **Official Tier Floor:** When achievements are visible on the profile, GitVerse reads your unlocked badge tier from GitHub's profile and detail pages (`official`) and preserves that verified tier floor even if live API counts differ. If a user hides achievements on their profile, no official tier floor applies.

---

## 4. Tips for Helpful Answers

1. **Provide a Minimal Reproducible Example (MRE):** Include a small, self-contained snippet that demonstrates the fix.
2. **Use Clear Formatting:** Use fenced code blocks, headings, and bullet points so readers can scan the solution quickly.
3. **Explain the "Why":** Briefly explain *why* the solution works, not just *what* to paste.
4. **Follow Community Etiquette:** Stay respectful, avoid duplicate replies, and link relevant documentation or issues when helpful.
