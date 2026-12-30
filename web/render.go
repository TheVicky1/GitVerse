// web/render.go
package web

import (
	"fmt"
	"strings"

	"github.com/TheVicky1/GitVerse/internal/webui"
)

// RenderResultFragment is the result section alone, for /api/private.
func RenderResultFragment(v ResultView) ([]byte, error) { return webui.RenderFragment("result", v) }

// resultSharingText summarizes a public report for link previews.
// Private reports keep the existing generic metadata.
func resultSharingText(v ResultView) (string, string) {
	if v.Private {
		return "", ""
	}
	title := "@" + v.User + "'s GitHub achievements · GitVerse"
	if v.Hidden {
		return title, fmt.Sprintf("@%s hides their GitHub achievements. See their live counts on GitVerse.", v.User)
	}
	if len(v.Display) == 0 {
		return title, fmt.Sprintf("@%s has not earned any GitHub achievement badges yet. See their progress on GitVerse.", v.User)
	}
	n := len(v.Display)
	unit := "badges"
	if n == 1 {
		unit = "badge"
	}
	title = fmt.Sprintf("@%s earned %d GitHub achievement %s · GitVerse", v.User, n, unit)
	var names []string
	for i, c := range v.Display {
		if i == 3 {
			break
		}
		names = append(names, c.Name)
	}
	description := fmt.Sprintf("@%s has earned %s", v.User, strings.Join(names, ", "))
	if n > len(names) {
		description += fmt.Sprintf(" and %d more", n-len(names))
	}
	return title, description + "."
}

// RenderResultPage is the full /result page. Its <h1> is the @login in the result header.
func RenderResultPage(v ResultView) ([]byte, error) {
	v.Standalone = true
	ogTitle, ogDescription := resultSharingText(v)
	return webui.Render(webui.Page{
		OGTitle: ogTitle, OGDescription: ogDescription,
		Path: "result", URL: webui.SiteURL + "result", Title: "@" + v.User + "'s GitHub achievements · GitVerse",
		Description: "Every GitHub achievement, @" + v.User + "'s tier and how far to the next one.",
		Content:     "result-page.html", NoIndex: true, Data: v,
	})
}

// ErrorView is shown instead of a result.
type ErrorView struct {
	Status          int
	Reason, Message string
	User            string // pre-fills the username box
}

// RenderErrorPage renders the check form with one message.
func RenderErrorPage(status int, reason, message, user string) ([]byte, error) {
	return webui.Render(webui.Page{
		Path: "result", URL: webui.SiteURL + "check/", Title: "Track your GitHub achievements · GitVerse",
		Description: message, Heading: "", Content: "check.html", NoIndex: true,
		Data: ErrorView{Status: status, Reason: reason, Message: message, User: user},
	})
}
