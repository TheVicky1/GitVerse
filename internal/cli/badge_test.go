package cli

import (
	"reflect"
	"strings"
	"testing"

	"github.com/TheVicky1/GitVerse/internal/report"
)

func TestBadgeSelection(t *testing.T) {
	if got := Reorder([]string{"octocat", "--badge", "pull-shark", "--json"}); !reflect.DeepEqual(got, []string{"--badge", "pull-shark", "--json", "octocat"}) {
		t.Fatalf("unexpected args: %v", got)
	}
	if err := validateBadge("pull-shark"); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"octocat", "--badge", "not-a-real-badge"}, "test"); err == nil || !strings.Contains(err.Error(), "valid badges: pull-shark") {
		t.Fatalf("unexpected error: %v", err)
	}
	r := &report.Report{Achievements: []report.Row{{Slug: "starstruck"}, {Slug: "pull-shark"}}, Highlights: []report.HighlightRow{{Name: "unrelated"}}}
	selectBadge(r, "pull-shark")
	if len(r.Achievements) != 1 || r.Achievements[0].Slug != "pull-shark" || len(r.Highlights) != 0 {
		t.Fatalf("unexpected report: %+v", r)
	}
}

func TestTrailingBadgeRequiresSlug(t *testing.T) {
	for _, flag := range []string{"--badge", "-badge"} {
		t.Run(flag, func(t *testing.T) {
			err := Run([]string{"octocat", flag}, "test")
			if err == nil || err.Error() != "--badge requires a slug" {
				t.Fatalf("expected missing badge slug, got %v", err)
			}
		})
	}
}
