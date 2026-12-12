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

func TestExplicitEmptyBadgeRequiresSlug(t *testing.T) {
	for _, flag := range []string{"--badge", "-badge"} {
		for _, value := range [][]string{{flag, ""}, {flag + "="}} {
			t.Run(strings.Join(value, "_"), func(t *testing.T) {
				// A deliberately invalid username prevents network calls if badge validation is skipped.
				args := append([]string{"not/a/login"}, value...)
				err := Run(args, "test")
				if err == nil || err.Error() != "--badge requires a slug" {
					t.Fatalf("expected missing badge slug, got %v", err)
				}
			})
		}
	}
}

func TestOmittedBadgeDoesNotRequireSlug(t *testing.T) {
	err := Run([]string{"not/a/login"}, "test")
	if err == nil || !strings.Contains(err.Error(), "not a GitHub username") {
		t.Fatalf("expected normal username validation, got %v", err)
	}
}

func TestBadgeFollowedByAnotherFlagRequiresSlug(t *testing.T) {
	err := Run([]string{"octocat", "--badge", "--json"}, "test")
	if err == nil || err.Error() != "--badge requires a slug" {
		t.Fatalf("expected missing badge slug, got %v", err)
	}
	if got := Reorder([]string{"octocat", "--badge", "--json"}); !reflect.DeepEqual(got, []string{"--badge", "--json", "octocat"}) {
		t.Fatalf("unexpected reordered args: %v", got)
	}
	if err := Run([]string{"--help", "--badge"}, "test"); err != nil {
		t.Fatalf("expected --help --badge to print help without error, got %v", err)
	}
}

func TestRun_rejectsConflictingOutputFormats(t *testing.T) {
	err := Run([]string{"octocat", "--json", "--markdown"}, "test")

	if err == nil {
		t.Fatal("expected conflicting output formats to fail")
	}

	if err.Error() != "--json and --markdown cannot be used together" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRun_markdownFlagDoesNotConflictWithUsername(t *testing.T) {
	got := Reorder([]string{"octocat", "--markdown"})

	want := []string{"--markdown", "octocat"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Reorder() = %v, want %v", got, want)
	}
}

func TestUsage_includesMarkdownFlag(t *testing.T) {
	if !strings.Contains(usage, "--markdown") {
		t.Fatal("usage does not document --markdown")
	}
}
