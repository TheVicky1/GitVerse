package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/TheVicky1/GitVerse/web"
)

func TestVercelJSON_matchesTheFunctionsHeadersAndRoutes(t *testing.T) {
	b, err := vercelJSON()
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		OutputDirectory string
		Functions       map[string]struct{ MaxDuration int }
		Rewrites        []struct{ Source, Destination string }
		Headers         []struct {
			Source  string
			Headers []struct{ Key, Value string }
		}
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.OutputDirectory != "site" || cfg.Functions["api/**/*.go"].MaxDuration != 60 {
		t.Fatalf("config = %+v", cfg)
	}
	routes := map[string]string{}
	for _, r := range cfg.Rewrites {
		routes[r.Source] = r.Destination
	}
	if routes["/result"] != "/api/result" || routes["/auth/login"] != "/api/login" {
		t.Fatalf("rewrites = %v", routes)
	}
	got := map[string]string{}
	for _, h := range cfg.Headers[0].Headers {
		got[h.Key] = h.Value
	}
	for _, h := range web.SecurityHeaders() {
		if got[h.Key] != h.Value {
			t.Errorf("vercel.json %s differs from web.SecurityHeaders", h.Key)
		}
	}
}

// GitHub redirects to /auth/callback without a trailing slash, so both spellings need
// the no-referrer rule, and both must come after the global rule so their value wins.
func TestVercelJSON_callbackRulesCoverBothSpellingsAndComeAfterTheGlobalRule(t *testing.T) {
	b, err := vercelJSON()
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Headers []struct {
			Source  string
			Headers []struct{ Key, Value string }
		}
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	index := map[string]int{}
	for i, h := range cfg.Headers {
		index[h.Source] = i
	}
	global, ok := index["/(.*)"]
	if !ok {
		t.Fatal("no global header rule")
	}
	want := map[string]string{"Referrer-Policy": "no-referrer", "Cache-Control": "no-store", "X-Robots-Tag": "noindex"}
	for _, src := range []string{"/auth/callback", "/auth/callback/(.*)"} {
		i, ok := index[src]
		if !ok {
			t.Fatalf("no header rule for %s", src)
		}
		if i <= global {
			t.Errorf("%s (rule %d) must come after the global rule (%d)", src, i, global)
		}
		got := map[string]string{}
		for _, h := range cfg.Headers[i].Headers {
			got[h.Key] = h.Value
		}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: %s = %q, want %q", src, k, got[k], v)
			}
		}
	}
}

func TestRedirectPages_pointEveryOldURLAtVercel(t *testing.T) {
	pages := redirectPages()
	page := string(pages["pages/achievements/pull-shark/index.html"])
	want := "https://mygitverse.vercel.app/achievements/pull-shark/"
	if !strings.Contains(page, `<link rel="canonical" href="`+want+`">`) || !strings.Contains(page, `content="0; url=`+want+`"`) {
		t.Fatalf("redirect page = %s", page)
	}
	if strings.Contains(page, "noindex") {
		t.Fatal("a canonical redirect page must not also say noindex")
	}
	if _, ok := pages["pages/index.html"]; !ok {
		t.Fatal("no root redirect")
	}
}

// Routes run before the filesystem, so a Markdown request for / reaches the function even
// though index.html exists there. A rewrite would never fire for it.
func TestVercelJSON_routesMarkdownRequestsBeforeTheFilesystemAndVariesOnAccept(t *testing.T) {
	b, err := vercelJSON()
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Routes []struct {
			Src, Dest string
			Has       []struct{ Type, Key, Value string }
		}
		Headers []struct {
			Source  string
			Headers []struct{ Key, Value string }
		}
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Routes) != 1 {
		t.Fatalf("routes = %+v", cfg.Routes)
	}
	r := cfg.Routes[0]
	if r.Src != web.MarkdownRoute || r.Dest != "/api/markdown?path=$1" || len(r.Has) != 1 ||
		r.Has[0].Type != "header" || r.Has[0].Key != "accept" || r.Has[0].Value != web.MarkdownAccept {
		t.Fatalf("markdown route = %+v", r)
	}
	vary := false
	for _, h := range cfg.Headers {
		for _, kv := range h.Headers {
			if h.Source == "/(.*)" && kv.Key == "Vary" && kv.Value == "Accept" {
				vary = true
			}
		}
	}
	if !vary {
		t.Fatal("no Vary: Accept on every path")
	}
}

func TestVercelJSON_setsCacheControlForFontsAndStaticImagesBeforeCallback(t *testing.T) {
	b, err := vercelJSON()
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Headers []struct {
			Source  string
			Headers []struct{ Key, Value string }
		}
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	findRule := func(src string) (int, map[string]string) {
		for i, h := range cfg.Headers {
			if h.Source == src {
				m := map[string]string{}
				for _, kv := range h.Headers {
					m[kv.Key] = kv.Value
				}
				return i, m
			}
		}
		return -1, nil
	}
	fontIdx, fontH := findRule("/fonts/(.*)")
	if fontIdx < 0 || fontH["Cache-Control"] != "public, max-age=31536000, immutable" {
		t.Fatalf("fonts rule = (%d, %v)", fontIdx, fontH)
	}
	imgIdx, imgH := findRule(`/(.*)\.(png|svg|jpg|ico)`)
	if imgIdx < 0 || imgH["Cache-Control"] != "public, max-age=86400, stale-while-revalidate=604800" {
		t.Fatalf("images rule = (%d, %v)", imgIdx, imgH)
	}
	cbIdx, _ := findRule("/auth/callback")
	apiIdx, _ := findRule("/api/(.*)")
	if fontIdx >= cbIdx || imgIdx >= cbIdx {
		t.Fatalf("asset cache rules (%d, %d) must precede /auth/callback (%d)", fontIdx, imgIdx, cbIdx)
	}
	for _, source := range []string{`/(.*)\.(css|js)`, `/(.*)\.(xml|txt|json)`} {
		i, h := findRule(source)
		if i < 0 || h["Cache-Control"] != "public, max-age=3600, stale-while-revalidate=86400" {
			t.Fatalf("%s rule = (%d, %v)", source, i, h)
		}
		if i >= cbIdx || i >= apiIdx {
			t.Fatalf("%s rule (%d) must precede /auth/callback (%d) and /api/ (%d)", source, i, cbIdx, apiIdx)
		}
	}
}

func TestVercelJSON_noindexRulesCoverAPIAndResultWithoutAffectingPages(t *testing.T) {
	b, err := vercelJSON()
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Headers []struct {
			Source  string
			Headers []struct{ Key, Value string }
		}
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	bySource := map[string]map[string]string{}
	for _, rule := range cfg.Headers {
		m := bySource[rule.Source]
		if m == nil {
			m = map[string]string{}
			bySource[rule.Source] = m
		}
		for _, h := range rule.Headers {
			m[h.Key] = h.Value
		}
	}
	if got := bySource["/(.*)"]["X-Robots-Tag"]; got != "" {
		t.Errorf("global rule must not set X-Robots-Tag, got %q", got)
	}
	for _, src := range []string{"/api/(.*)", "/result", "/auth/callback", "/auth/callback/(.*)"} {
		if got := bySource[src]["X-Robots-Tag"]; got != "noindex" {
			t.Errorf("%s: X-Robots-Tag = %q, want noindex", src, got)
		}
	}
}
