package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	tests := []struct {
		shell    string
		marker   string
		first    string // required first line, if any
		flagForm func(flag string) string
	}{
		{"bash", "complete -F _gitverse gitverse", "", func(f string) string { return f }},
		{"zsh", "compdef _gitverse gitverse", "#compdef gitverse", func(f string) string { return f }},
		{"fish", "complete -c gitverse", "", func(f string) string { return "-l " + strings.TrimPrefix(f, "--") }},
		{"powershell", "Register-ArgumentCompleter", "", func(f string) string { return f }},
	}
	if len(tests) != len(completionShells) {
		t.Fatalf("test table covers %d shells, completionShells has %d", len(tests), len(completionShells))
	}
	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			var buf bytes.Buffer
			if err := Completion(&buf, tt.shell); err != nil {
				t.Fatalf("Completion(%q) error: %v", tt.shell, err)
			}
			out := buf.String()
			if out == "" {
				t.Fatal("empty script")
			}
			if !strings.Contains(out, tt.marker) {
				t.Errorf("missing marker %q", tt.marker)
			}
			if tt.first != "" && strings.SplitN(out, "\n", 2)[0] != tt.first {
				t.Errorf("first line = %q, want %q", strings.SplitN(out, "\n", 2)[0], tt.first)
			}
			if !strings.Contains(out, "completion") {
				t.Error("missing completion subcommand")
			}
			for _, f := range completionFlags {
				if !strings.Contains(out, tt.flagForm(f)) {
					t.Errorf("missing flag %q", f)
				}
			}
			for _, s := range completionShells {
				if !strings.Contains(out, s) {
					t.Errorf("missing shell %q", s)
				}
			}
		})
	}
}

func TestCompletionFlagsCoverUsage(t *testing.T) {
	known := map[string]bool{}
	for _, f := range completionFlags {
		known[f] = true
	}
	for _, f := range regexp.MustCompile(`--[a-z-]+`).FindAllString(usage, -1) {
		if !known[f] {
			t.Errorf("usage mentions %s but completionFlags does not", f)
		}
	}
}

func TestCompletionSyntax(t *testing.T) {
	tests := []struct {
		shell string
		bin   string
		args  func(path string) []string
	}{
		{"bash", "bash", func(p string) []string { return []string{"-n", p} }},
		{"zsh", "zsh", func(p string) []string { return []string{"-n", p} }},
		{"fish", "fish", func(p string) []string { return []string{"--no-execute", p} }},
	}
	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			bin, err := exec.LookPath(tt.bin)
			if err != nil {
				t.Skipf("%s not on PATH", tt.bin)
			}
			var buf bytes.Buffer
			if err := Completion(&buf, tt.shell); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "gitverse."+tt.shell)
			if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(bin, tt.args(filepath.ToSlash(path))...).CombinedOutput()
			if err != nil {
				if tt.bin == "bash" && strings.Contains(string(out), "execvpe(/bin/bash) failed") {
					t.Skipf("WSL bash shim has no installed distro: %s", strings.TrimSpace(string(out)))
				}
				t.Errorf("%s syntax check failed: %v\n%s", tt.bin, err, out)
			}
		})
	}
}

func TestCompletionPowerShellSyntax(t *testing.T) {
	bin, err := exec.LookPath("pwsh")
	if err != nil {
		if bin, err = exec.LookPath("powershell"); err != nil {
			t.Skip("pwsh/powershell not on PATH")
		}
	}
	var buf bytes.Buffer
	if err := Completion(&buf, "powershell"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "gitverse.ps1")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	const check = `$e = $null; $t = $null; [System.Management.Automation.Language.Parser]::ParseFile($env:GITVERSE_PS1, [ref]$t, [ref]$e) | Out-Null; if ($e.Count -gt 0) { $e | ForEach-Object { $_.ToString() }; exit 1 }`
	cmd := exec.Command(bin, "-NoProfile", "-NonInteractive", "-Command", check)
	cmd.Env = append(os.Environ(), "GITVERSE_PS1="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("PowerShell parse failed: %v\n%s", err, out)
	}
}

func TestCompletionErrors(t *testing.T) {
	var buf bytes.Buffer
	err := Completion(&buf, "tcsh")
	if err == nil {
		t.Fatal("expected error for unsupported shell")
	}
	for _, want := range []string{`"tcsh"`, "bash, zsh, fish, powershell"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
	if buf.Len() != 0 {
		t.Error("wrote output for unsupported shell")
	}
	if err := Completion(&buf, ""); err == nil {
		t.Error("expected error for empty shell")
	}
}

func TestRunCompletion(t *testing.T) {
	for _, args := range [][]string{
		{"completion"},
		{"completion", "nope"},
		{"completion", "bash", "extra"},
	} {
		if err := Run(args, "test"); err == nil {
			t.Errorf("Run(%v) expected error", args)
		}
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	stdout := os.Stdout
	os.Stdout = devNull
	defer func() { os.Stdout = stdout }()
	if err := Run([]string{"completion", "bash"}, "test"); err != nil {
		t.Errorf("Run(completion bash) error: %v", err)
	}
	for _, helpFlag := range []string{"--help", "-h"} {
		if err := Run([]string{"completion", helpFlag}, "test"); err != nil {
			t.Errorf("Run(completion %s) error: %v", helpFlag, err)
		}
	}
}
