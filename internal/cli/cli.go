// Package cli contains the GitVerse terminal workflow.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/term"

	"github.com/TheVicky1/GitVerse/internal/catalog"
	"github.com/TheVicky1/GitVerse/internal/counters"
	"github.com/TheVicky1/GitVerse/internal/official"
	"github.com/TheVicky1/GitVerse/internal/render"
	"github.com/TheVicky1/GitVerse/internal/report"
)

const usage = `Know the work behind your GitHub profile.

Usage:
  gitverse [username] [flags]
  gitverse completion <bash|zsh|fish|powershell>

With no username, GitVerse checks the account signed in to GitHub CLI.

Flags:
  --badge slug show one catalog badge
  --all        also list the archive, every highlight and each badge's notes
  --json       print the report as JSON
  --markdown   print the report as a Markdown table
  --no-color   plain text output (also honours NO_COLOR)
  --quiet, -q  omit the star request footer in text output
  --version    print the version

Docs: https://mygitverse.vercel.app/
`

// Run executes the GitVerse terminal command.
func Run(args []string, version string) error {
	if len(args) > 0 && args[0] == "completion" {
		switch len(args) {
		case 1:
			return errors.New("completion needs a shell: gitverse completion <bash|zsh|fish|powershell>")
		case 2:
			if args[1] == "--help" || args[1] == "-h" {
				fmt.Fprint(os.Stderr, usage)
				return nil
			}
			return Completion(os.Stdout, args[1])
		default:
			return errors.New("completion takes one shell: gitverse completion <bash|zsh|fish|powershell>")
		}
	}
	fs := flag.NewFlagSet("gitverse", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	badge := fs.String("badge", "", "")
	all := fs.Bool("all", false, "")
	asJSON := fs.Bool("json", false, "")
	asMarkdown := fs.Bool("markdown", false, "")
	noColor := fs.Bool("no-color", false, "")
	quiet := fs.Bool("quiet", false, "")
	shortQuiet := fs.Bool("q", false, "")
	showVersion := fs.Bool("version", false, "")
	if n := len(args); n > 0 && (args[n-1] == "--badge" || args[n-1] == "-badge") && !hasHelpFlag(args) {
		return errors.New("--badge requires a slug")
	}
	if err := fs.Parse(Reorder(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *badge == "" {
		badgeSet := false
		fs.Visit(func(f *flag.Flag) {
			badgeSet = badgeSet || f.Name == "badge"
		})
		if badgeSet {
			return errors.New("--badge requires a slug")
		}
	}
	if strings.HasPrefix(*badge, "-") {
		return errors.New("--badge requires a slug")
	}
	if *asJSON && *asMarkdown {
		return errors.New("--json and --markdown cannot be used together")
	}
	if *showVersion {
		fmt.Println("gitverse", version)
		return nil
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return errors.New("give at most one username")
	}

	if err := validateBadge(*badge); err != nil {
		return err
	}
	counts := counters.New()
	user := fs.Arg(0)
	if user != "" && !official.IsLogin(user) {
		return fmt.Errorf("%q is not a GitHub username", user)
	}
	if user == "" {
		login, err := currentLogin()
		if err != nil {
			return errors.New("no username given and not signed in to GitHub CLI: run `gitverse <username>` or `gh auth login`")
		}
		user = login
	}

	r, err := report.Build(user, official.NewClient(), counts)
	if errors.Is(err, official.ErrUserNotFound) {
		return fmt.Errorf("user %q not found", user)
	}
	if err != nil {
		return err
	}
	if *badge != "" {
		selectBadge(r, *badge)
	}
	if *asJSON {
		return render.JSON(os.Stdout, r)
	}
	if *asMarkdown {
		return render.Markdown(os.Stdout, r, render.Options{All: *all || *badge != ""})
	}
	t := term.FromEnv()
	color := !*noColor && os.Getenv("NO_COLOR") == "" && t.IsTerminalOutput() && t.IsColorEnabled()
	quietOutput := *quiet || *shortQuiet
	render.Text(os.Stdout, r, render.Options{Color: color, All: *all || *badge != "", BadgeDetails: *badge != "", Quiet: quietOutput})
	if t.IsTerminalOutput() && !quietOutput {
		StarOnce(os.Stdout, color, StarMarker())
	}
	return nil
}

// StarOnce prints the GitHub star request at most once per local profile.
func StarOnce(w io.Writer, color bool, marker string) {
	if marker == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return
	}
	_ = f.Close()
	fmt.Fprintln(w, render.StarLine(color))
	fmt.Fprintln(w)
}

// StarMarker returns the location of the one-time GitVerse star marker.
func StarMarker() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "gitverse", "star-shown")
}

func currentLogin() (string, error) {
	rest, err := api.DefaultRESTClient()
	if err != nil {
		return "", err
	}
	var me struct{ Login string }
	if err := rest.Get("user", &me); err != nil {
		return "", err
	}
	return me.Login, nil
}

func validateBadge(slug string) error {
	if _, ok := catalog.BySlug(slug); slug == "" || ok {
		return nil
	}
	slugs := make([]string, 0, len(catalog.Achievements))
	for _, badge := range catalog.Achievements {
		slugs = append(slugs, badge.Slug)
	}
	return fmt.Errorf("unknown badge %q; valid badges: %s", slug, strings.Join(slugs, ", "))
}

func selectBadge(r *report.Report, slug string) {
	for _, row := range r.Achievements {
		if row.Slug == slug {
			r.Achievements = []report.Row{row}
			r.Highlights = nil
			return
		}
	}
}

func hasHelpFlag(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" || a == "-help" {
			return true
		}
	}
	return false
}

// Reorder puts flags before the username, so `gitverse torvalds --json` works.
func Reorder(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--badge" || a == "-badge" {
			flags = append(flags, a)
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
		} else {
			rest = append(rest, a)
		}
	}
	return append(flags, rest...)
}
