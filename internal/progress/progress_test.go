package progress

import (
	"testing"

	"github.com/TheVicky1/GitVerse/internal/official"
)

var pullShark = []int{2, 16, 128, 1024}

func TestStand_tierBoundaries(t *testing.T) {
	cases := []struct {
		official int
		count    int
		want     Standing
	}{
		{0, 0, Standing{Target: 2, Remaining: 2}},
		{0, 1, Standing{Count: 1, Target: 2, Remaining: 1}},
		{0, 2, Standing{Tier: 1, Count: 2, Floor: 2, Target: 16, Remaining: 14, IsAhead: true}},
		{1, 15, Standing{Tier: 1, Count: 15, Floor: 2, Target: 16, Remaining: 1}},
		{1, 16, Standing{Tier: 2, Count: 16, Floor: 16, Target: 128, Remaining: 112, IsAhead: true}},
		{2, 16, Standing{Tier: 2, Count: 16, Floor: 16, Target: 128, Remaining: 112}},
		{2, 127, Standing{Tier: 2, Count: 127, Floor: 16, Target: 128, Remaining: 1}},
		{2, 128, Standing{Tier: 3, Count: 128, Floor: 128, Target: 1024, Remaining: 896, IsAhead: true}},
		{3, 1023, Standing{Tier: 3, Count: 1023, Floor: 128, Target: 1024, Remaining: 1}},
		{3, 1024, Standing{Tier: 4, Count: 1024, Floor: 1024, IsMax: true, IsAhead: true}},
		{4, 1025, Standing{Tier: 4, Count: 1025, Floor: 1024, IsMax: true}},
	}
	for _, c := range cases {
		if got := Stand(pullShark, c.official, c.count); got != c.want {
			t.Errorf("Stand(pullShark, %d, %d) = %+v, want %+v", c.official, c.count, got, c.want)
		}
	}
}

func TestStand_edgeCases(t *testing.T) {
	cases := []struct {
		name     string
		tiers    []int
		official int
		count    int
		want     Standing
	}{
		{"negative count below first tier", pullShark, 0, -3, Standing{Target: 2, Remaining: 2}},
		{"negative count at granted tier", pullShark, 1, -3,
			Standing{Tier: 1, Count: 2, Floor: 2, Target: 16, Remaining: 14}},
		{"unknown first threshold", []int{0, 8, 16, 64}, 0, 5,
			Standing{Count: 5, Remaining: -5}},
		{"unknown next threshold", []int{0, 16, 128, 0}, 0, 128,
			Standing{Tier: 3, Count: 128, Floor: 128, Remaining: -128, IsAhead: true}},
		{"negative next threshold", []int{2, -1, 16}, 1, 5,
			Standing{Tier: 1, Count: 5, Floor: 2, Target: -1, Remaining: -6}},
		{"granted tier with negative threshold", []int{2, -1, 16}, 2, 5,
			Standing{Tier: 2, Count: 5, Floor: -1, Target: 16, Remaining: 11}},
		{"known tier after negative threshold", []int{2, -1, 16}, 1, 16,
			Standing{Tier: 3, Count: 16, Floor: 16, IsMax: true, IsAhead: true}},
		{"single tier below threshold", []int{2}, 0, 1, Standing{Count: 1, Target: 2, Remaining: 1}},
		{"single tier reached", []int{2}, 0, 2, Standing{Tier: 1, Count: 2, Floor: 2, IsMax: true, IsAhead: true}},
		{"empty tiers", []int{}, 1, 5, Standing{Count: 5, IsMax: true}},
	}
	for _, c := range cases {
		if got := Stand(c.tiers, c.official, c.count); got != c.want {
			t.Errorf("%s: Stand(%v, %d, %d) = %+v, want %+v", c.name, c.tiers, c.official, c.count, got, c.want)
		}
	}
}

func TestStand_betweenTiers(t *testing.T) {
	s := Stand(pullShark, 3, 155)
	if s.Tier != 3 || s.Count != 155 || s.Floor != 128 || s.Target != 1024 || s.Remaining != 869 || s.IsMax || s.IsAhead {
		t.Fatalf("got %+v", s)
	}
}

func TestStand_countBelowGrantedTierShowsTheFloor(t *testing.T) {
	// A tier GitHub granted is never lost: a lower count only means part is invisible.
	s := Stand(pullShark, 3, 100)
	if s.Count != 128 || s.Remaining != 896 {
		t.Fatalf("got %+v, want count raised to the x3 floor", s)
	}
}

func TestStand_hiddenProfileTakesTierFromCount(t *testing.T) {
	// Regression: with no official tier the MVP printed "2241/2 (-2239 to go)".
	s := Stand(pullShark, 0, 2241)
	if s.Tier != 4 || !s.IsMax || !s.IsAhead || s.Remaining != 0 {
		t.Fatalf("got %+v", s)
	}
}

func TestStand_neverNegative(t *testing.T) {
	for official := 0; official <= 4; official++ {
		for _, count := range []int{0, 1, 2, 15, 16, 17, 127, 128, 1023, 1024, 5000} {
			if s := Stand(pullShark, official, count); s.Remaining < 0 {
				t.Fatalf("Stand(%d, %d) = %+v", official, count, s)
			}
		}
	}
}

func TestTierFromCount_skipsUnknownThresholds(t *testing.T) {
	heart := []int{0, 16, 128, 0} // "?" thresholds are 0
	if got := TierFromCount(heart, 20); got != 2 {
		t.Fatalf("TierFromCount = %d, want 2 (past the known x2 threshold)", got)
	}
}

func TestCalibrate(t *testing.T) {
	refs := []string{"a/a#1", "b/b#2", "c/c#3", "d/d#4"} // oldest merge first
	cases := []struct {
		name       string
		milestones []official.Milestone
		want       *Calibration
	}{
		{"agrees", []official.Milestone{{N: 2, PR: "b/b#2"}}, &Calibration{At: 2, PR: "b/b#2", Offset: 0}},
		{"GitHub counts more", []official.Milestone{{N: 4, PR: "c/c#3"}}, &Calibration{At: 4, PR: "c/c#3", Offset: 1}},
		{"GitHub counts fewer", []official.Milestone{{N: 2, PR: "c/c#3"}}, &Calibration{At: 2, PR: "c/c#3", Offset: -1}},
		{"highest public milestone wins",
			[]official.Milestone{{N: 2, PR: "b/b#2"}, {N: 16}, {N: 4, PR: "d/d#4"}},
			&Calibration{At: 4, PR: "d/d#4", Offset: 0}},
		{"private milestones are ignored", []official.Milestone{{N: 16}}, nil},
		{"unknown PR is ignored", []official.Milestone{{N: 2, PR: "x/x#9"}}, nil},
	}
	for _, c := range cases {
		got := Calibrate(refs, c.milestones)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: Calibrate = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestOrdinal(t *testing.T) {
	cases := map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th",
		21: "21st", 22: "22nd", 23: "23rd", 101: "101st", 111: "111th", 112: "112th", 1024: "1024th",
	}
	for n, want := range cases {
		if got := Ordinal(n); got != want {
			t.Errorf("Ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestStand_tierAboveTheCatalogDoesNotPanic(t *testing.T) {
	// Regression: tier-count="5" from a future GitHub page indexed past the tiers.
	s := Stand([]int{2, 8, 16, 32}, 5, 40)
	if s.Tier != 4 || !s.IsMax {
		t.Fatalf("got %+v", s)
	}
}
