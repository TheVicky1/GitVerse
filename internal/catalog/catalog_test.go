package catalog

import (
	"strings"
	"testing"
	"time"
)

func TestCatalog_NonEmpty(t *testing.T) {
	if len(Achievements) < 10 {
		t.Fatalf("expected at least 10 achievements, got %d", len(Achievements))
	}
}

func TestBySlug(t *testing.T) {
	cases := []struct {
		name string
		slug string
		kind Kind
	}{
		{name: "earnable", slug: "pull-shark", kind: Earnable},
		{name: "retired", slug: "arctic-code-vault-contributor", kind: Retired},
		{name: "staff only", slug: "proxima-staffuser", kind: Internal},
		{name: "unknown", slug: "no-such-badge"},
		{name: "empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := BySlug(tc.slug)
			if wantFound := tc.kind != ""; found != wantFound {
				t.Fatalf("BySlug(%q) found = %t, want %t", tc.slug, found, wantFound)
			}
			if found && (got.Slug != tc.slug || got.Kind != tc.kind) {
				t.Errorf("BySlug(%q) returned slug %q and kind %q, want %q and %q", tc.slug, got.Slug, got.Kind, tc.slug, tc.kind)
			}
		})
	}
}

func TestKindTitle(t *testing.T) {
	cases := []struct {
		kind Kind
		want string
	}{
		{Earnable, "EARNABLE"},
		{Disabled, "DISABLED · tested by GitHub, not earnable now"},
		{Retired, "RETIRED · can no longer be earned"},
		{Internal, "INTERNAL · GitHub staff only"},
		{"unrecognized", "unrecognized"},
	}
	for _, tc := range cases {
		if got := KindTitle(tc.kind); got != tc.want {
			t.Errorf("KindTitle(%q) = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

func TestAchievementIsTiered(t *testing.T) {
	cases := []struct {
		name  string
		tiers []int
		want  bool
	}{
		{name: "no tiers"},
		{name: "single tier", tiers: []int{1}},
		{name: "multiple tiers", tiers: []int{1, 4}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := Achievement{Tiers: tc.tiers}
			if got := a.IsTiered(); got != tc.want {
				t.Errorf("IsTiered() with tiers %v = %t, want %t", tc.tiers, got, tc.want)
			}
		})
	}
}

func TestCatalogInvariants(t *testing.T) {
	if _, err := time.Parse(time.DateOnly, LastVerified); err != nil {
		t.Errorf("LastVerified %q must be a valid YYYY-MM-DD date: %v", LastVerified, err)
	}

	seen := make(map[string]bool, len(Achievements))
	for _, a := range Achievements {
		if strings.TrimSpace(a.Slug) == "" {
			t.Errorf("achievement %q has an empty slug", a.Name)
		}
		if seen[a.Slug] {
			t.Errorf("duplicate achievement slug %q", a.Slug)
		}
		seen[a.Slug] = true
		if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Details) == "" {
			t.Errorf("achievement %q must have a name and description", a.Slug)
		}

		previous := 0
		for i, threshold := range a.Tiers {
			// The catalog uses 0 for unknowns. Issue #222 also allows -1.
			if threshold == 0 || threshold == -1 {
				continue
			}
			if threshold <= previous {
				t.Errorf("achievement %q tier %d threshold %d must exceed %d", a.Slug, i+1, threshold, previous)
			}
			previous = threshold
		}
	}
}
