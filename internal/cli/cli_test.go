package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestReorderKeepsFlagValuesWithTheirFlags(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "flags interspersed with usernames",
			args: []string{"alice", "--all", "--badge", "pull-shark", "--json", "bob", "--no-color"},
			want: []string{"--all", "--badge", "pull-shark", "--json", "--no-color", "alice", "bob"},
		},
		{
			name: "markdown and equals-form badge",
			args: []string{"alice", "--markdown", "--badge=pull-shark"},
			want: []string{"--markdown", "--badge=pull-shark", "alice"},
		},
		{
			name: "missing badge value does not consume the next flag",
			args: []string{"alice", "-badge", "--no-color"},
			want: []string{"-badge", "--no-color", "alice"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.args)
			if got := Reorder(tc.args); !slices.Equal(got, tc.want) {
				t.Errorf("Reorder(%q) = %q, want %q", tc.args, got, tc.want)
			}
			if !slices.Equal(tc.args, before) {
				t.Errorf("Reorder mutated its arguments: %q", tc.args)
			}
		})
	}
}

func TestRunHandlesVersionWithoutAnAccount(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if err := Run([]string{"--no-color", "--version"}, "v1.3.2"); err != nil {
		t.Fatalf("Run(--version) returned %v", err)
	}
}

func TestRunRejectsInvalidArgumentsBeforeLookingUpReports(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"extra username", []string{"user1", "--no-color", "user2"}, "give at most one username"},
		{"not a login", []string{"not/a/login"}, "not a GitHub username"},
		{"conflicting formats", []string{"alice", "--json", "--markdown"}, "cannot be used together"},
		{"trailing badge flag", []string{"alice", "--badge"}, "--badge requires a slug"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Run(tc.args, "test")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run(%q) error = %v; want %q", tc.args, err, tc.want)
			}
		})
	}
}
