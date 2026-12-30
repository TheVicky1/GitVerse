// web/render_test.go
package web

import (
	"flag"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheVicky1/GitVerse/internal/counters"
	"github.com/TheVicky1/GitVerse/internal/fixtures"
	"github.com/TheVicky1/GitVerse/internal/report"
)

var update = flag.Bool("update", false, "rewrite golden files")

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		_ = os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update)", err)
	}
	if string(want) != string(got) {
		t.Fatalf("%s differs (run with -update if intended)", name)
	}
}

func TestRenderResult_golden(t *testing.T) {
	pub, err := RenderResultPage(demoView(t, false))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "result-public.html", pub)
	priv, err := RenderResultFragment(demoView(t, true))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "result-private.html", priv)
}

func TestRenderResult_contract(t *testing.T) {
	pub, _ := RenderResultPage(demoView(t, false))
	priv, _ := RenderResultFragment(demoView(t, true))
	p, s := string(pub), string(priv)
	for _, want := range []string{`data-report data-scope="public" data-earned="3"`, `data-share`, `href="/auth/login"`,
		`<details class="badge-card" data-badge="pull-shark">`,
		`https://github.githubassets.com/assets/pull-shark-bronze-`, `<h1 class="result-user">@torvalds</h1>`,
		`3 of 8 earnable badges`, `12 tiers unlocked`, `Next unlock`, `On display`,
		`Still to collect`, `badges you can no longer earn`,
		`data-star="result"`, `>Copy share link</button>`, `First unlocked 2020-02-02.`} {
		if !strings.Contains(p, want) {
			t.Errorf("public page lacks %s", want)
		}
	}
	if n := strings.Count(p, "<h1"); n != 1 {
		t.Errorf("result page has %d <h1>, want 1", n)
	}
	if strings.Index(p, `data-star="result"`) > strings.Index(p, `data-share`) {
		t.Error("the star banner must come before the share and check-another actions")
	}
	if !strings.Contains(s, `data-scope="private"`) || strings.Contains(s, "data-share") || !strings.Contains(s, "not shareable") {
		t.Error("private fragment must say it is not shareable and offer no share button")
	}
	if strings.Contains(s, "<html") || strings.Contains(s, "<h1") || !strings.Contains(s, `<h2 class="result-user">@torvalds</h2>`) {
		t.Error("the private result is a fragment under the callback page's h1")
	}
}

func TestRenderResult_archiveSummaryAgreesInNumber(t *testing.T) {
	v := demoView(t, false)
	v.Archive = v.Archive[:1]
	out, err := RenderResultPage(v)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "1 badge") {
		t.Error("one archived badge must read \"1 badge\"")
	}
}

func TestRenderErrorPage_prefillsAndEscapes(t *testing.T) {
	out, err := RenderErrorPage(404, "not_found", `No user <b>"x"</b> & more`, "torvalds")
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	for _, want := range []string{`value="torvalds"`, `<p class="notice error" role="alert">No user &lt;b&gt;&#34;x&#34;&lt;/b&gt; &amp; more</p>`} {
		if !strings.Contains(page, want) {
			t.Errorf("error page lacks %s", want)
		}
	}
	if n := strings.Count(page, "<h1"); n != 1 {
		t.Errorf("error page has %d <h1>, want 1", n)
	}

	hostile, err := RenderErrorPage(400, "bad_user", "Bad username", `"><x`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(hostile), `"><x`) {
		t.Error("a hostile username reached the page unescaped")
	}
	if !strings.Contains(string(hostile), `value="&#34;&gt;&lt;x"`) {
		t.Error("the hostile username is not escaped inside the value attribute")
	}
}

// A hidden profile has no tiers, so its Collect shelf shows live counts and must not be
// called "Still to collect" (the cards show counts and "Top tier"), nor claim anything is on display.
func TestRenderResult_hiddenProfileShelfSaysLiveCounts(t *testing.T) {
	r, err := report.Build("sindresorhus", fixtures.Official{}, &fixtures.Counts{Authed: true,
		PRs: counters.MergedPRs{Total: 2241}, FactsValue: &counters.Facts{}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderResultPage(NewResultView(r, false))
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	for _, want := range []string{`Live counts`,
		`This profile hides its achievements`} {
		if !strings.Contains(page, want) {
			t.Errorf("hidden profile page lacks %s", want)
		}
	}
	for _, bad := range []string{"Still to collect", "On display"} {
		if strings.Contains(page, bad) {
			t.Errorf("hidden profile page contains %q", bad)
		}
	}
}

// A visible profile with nothing earned still gets an "On display" shelf, with a nudge.
func TestRenderResult_nothingEarnedShowsTheEmptyShelf(t *testing.T) {
	v := demoView(t, false)
	v.Display = nil
	if v.Hidden || len(v.Collect) == 0 {
		t.Fatalf("setup: hidden %v, collect %d", v.Hidden, len(v.Collect))
	}
	out, err := RenderResultPage(v)
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	for _, want := range []string{`On display`,
		`Nothing here yet`, `Still to collect`} {
		if !strings.Contains(page, want) {
			t.Errorf("empty-display page lacks %s", want)
		}
	}
}

func TestRenderResultPage_sharingMetadata(t *testing.T) {
	badge := func(names ...string) []Card {
		var cards []Card
		for _, n := range names {
			cards = append(cards, Card{Name: n})
		}
		return cards
	}
	cases := []struct {
		name        string
		view        ResultView
		title       string
		description string
	}{
		{
			name:        "one badge",
			view:        ResultView{User: "alice", Earned: 1, Display: badge("Pull Shark")},
			title:       "@alice earned 1 GitHub achievement badge · GitVerse",
			description: "@alice has earned Pull Shark.",
		},
		{
			name:        "many badges",
			view:        ResultView{User: "alice", Display: badge("Pull Shark", "Starstruck", "Galaxy Brain", "YOLO", "Quickdraw")},
			title:       "@alice earned 5 GitHub achievement badges · GitVerse",
			description: "@alice has earned Pull Shark, Starstruck, Galaxy Brain and 2 more.",
		},
		{
			name:        "no badges",
			view:        ResultView{User: "alice"},
			title:       "@alice's GitHub achievements · GitVerse",
			description: "@alice has not earned any GitHub achievement badges yet. See their progress on GitVerse.",
		},
		{
			name:        "hidden",
			view:        ResultView{User: "alice", Hidden: true, Display: badge("Secret Badge")},
			title:       "@alice's GitHub achievements · GitVerse",
			description: "@alice hides their GitHub achievements. See their live counts on GitVerse.",
		},
		{
			name:        "private",
			view:        ResultView{User: "alice", Private: true, Display: badge("Secret Badge")},
			title:       "@alice's GitHub achievements · GitVerse",
			description: "Every GitHub achievement, @alice's tier and how far to the next one.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := RenderResultPage(tc.view)
			if err != nil {
				t.Fatal(err)
			}
			s := string(b)
			for _, want := range []string{
				`<meta property="og:title" content="` + html.EscapeString(tc.title) + `">`,
				`<meta property="og:description" content="` + html.EscapeString(tc.description) + `">`,
				`<meta name="twitter:title" content="` + html.EscapeString(tc.title) + `">`,
				`<meta name="twitter:description" content="` + html.EscapeString(tc.description) + `">`,
				`<meta name="robots" content="noindex"`,
			} {
				if !strings.Contains(s, want) {
					t.Errorf("page lacks %s", want)
				}
			}
		})
	}

	v := ResultView{User: "alice", Display: badge(`<script>alert("x")<\/script> & 日本語`)}
	b, err := RenderResultPage(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "<script>alert") {
		t.Error("sharing metadata contains unescaped HTML")
	}
	if !strings.Contains(s, html.EscapeString("@alice has earned "+v.Display[0].Name+".")) {
		t.Error("escaped sharing description is missing")
	}
}
