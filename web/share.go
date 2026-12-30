package web

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/TheVicky1/GitVerse/internal/webui"
)

var markdownText = strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "*", "\\*", "^", "\\^", "_", "\\_", "<", "\\<", ">", "\\>", "&", "\\&", "#", "\\#", "~", "\\~", "|", "\\|", "`", "\\`")

func (v ResultView) publicURL() string {
	return webui.SiteURL + "result?u=" + url.QueryEscape(v.User)
}

// MarkdownSummary is the public report as Markdown, for copying from the results page.
// Private reports are not shareable.
func (v ResultView) MarkdownSummary() string {
	if v.Private {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## GitHub achievements for %s\n\n", markdownText.Replace(v.User))
	fmt.Fprintf(&b, "%d of %d earnable badges · %d tiers unlocked\n", v.Earned, v.EarnableTotal, v.TierTotal)
	if v.Hidden {
		b.WriteString("\nThis profile hides its achievements.\n")
	}
	if len(v.Display) > 0 {
		b.WriteString("\n")
		for _, c := range v.Display {
			name := markdownText.Replace(c.Name)
			if c.BadgeURL != "" {
				name = "[" + name + "](" + webui.SiteURL + "achievements/" + url.PathEscape(c.Slug) + "/)"
			}
			b.WriteString("- " + name)
			if strings.HasPrefix(c.TierLabel, "x") {
				b.WriteString(" (" + markdownText.Replace(c.TierLabel) + ")")
			}
			b.WriteString("\n")
		}
	} else if !v.Hidden {
		b.WriteString("\nNo earned badges yet.\n")
	}
	fmt.Fprintf(&b, "\n[View on GitVerse](%s)", v.publicURL())
	return b.String()
}

// ReadmeSnippet is a linked badge that can be pasted into a GitHub profile README.
func (v ResultView) ReadmeSnippet() string {
	if v.Private {
		return ""
	}
	return "[![GitHub Achievements](https://img.shields.io/badge/GitHub-Achievements-blue?logo=github)](" + v.publicURL() + ")"
}
