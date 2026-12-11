# Galaxy Brain Achievement Guide & GitHub Discussions Handbook

The **Galaxy Brain** achievement is awarded on GitHub when your replies in **GitHub Discussions** (specifically Q&A-enabled categories) are marked as **Accepted Answer**.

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
- **Q&A Categories:** Only discussions in a **Q&A** category support marking a reply as an **Accepted Answer**. General or Announcement categories do not count toward Galaxy Brain.
- **Marking an Accepted Answer:** The discussion author or a repository maintainer can click **Mark as answer** on the reply that best resolves the question. Self-answers do not count toward the achievement.

---

## 3. GitVerse Calibration & Known Limits

In GitVerse (`internal/catalog/catalog.go` and `cmd/gendocs/site.go`), Galaxy Brain is classified as **`counted`** (not calibrated):

- **Direct Count:** GitVerse counts accepted discussion answers directly from GitHub's API.
- **Pre-2024 Community Discussions:** Counts can run high for older, pre-2024 GitHub Community discussions where historical Q&A threads were migrated or bulk-archived.

---

## 4. Tips for Helpful Answers

1. **Provide a Minimal Reproducible Example (MRE):** Include a small, self-contained snippet that demonstrates the fix.
2. **Use Clear Formatting:** Use fenced code blocks, headings, and bullet points so readers can scan the solution quickly.
3. **Explain the "Why":** Briefly explain *why* the solution works, not just *what* to paste.
4. **Follow Community Etiquette:** Stay respectful, avoid duplicate replies, and link relevant documentation or issues when helpful.
