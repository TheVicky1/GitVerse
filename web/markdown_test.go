package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serveMarkdown(method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, "/api/markdown?path="+path, nil)
	r.Header.Set("Accept", "text/markdown")
	Markdown(w, r)
	return w
}

func TestMarkdown_servesEveryPageTwin(t *testing.T) {
	for path, heading := range map[string]string{
		"":                          "# GitVerse",
		"achievements":              "# All GitHub achievements",
		"achievements/":             "# All GitHub achievements",
		"achievements/pull-shark/":  "# Pull Shark (GitHub achievement)",
		"/achievements/pull-shark/": "# Pull Shark (GitHub achievement)",
		"methodology/":              "# How accurate is GitVerse?",
		"about/":                    "# About GitVerse",
		"privacy/":                  "# Privacy",
	} {
		w := serveMarkdown("GET", path)
		if w.Code != 200 || !strings.HasPrefix(w.Body.String(), heading) {
			t.Errorf("%q: status %d, body starts %.40q, want %q", path, w.Code, w.Body.String(), heading)
		}
		if ct := w.Header().Get("Content-Type"); ct != "text/markdown; charset=utf-8" {
			t.Errorf("%q: Content-Type = %q", path, ct)
		}
		if v := w.Header().Get("Vary"); v != "Accept" {
			t.Errorf("%q: Vary = %q", path, v)
		}
		if cc := w.Header().Get("Cache-Control"); cc != "public, s-maxage=3600, stale-while-revalidate=86400" {
			t.Errorf("%q: Cache-Control = %q", path, cc)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%q: no security headers", path)
		}
	}
}

func TestMarkdown_canonicalLinkHeader(t *testing.T) {
	for path, canonical := range map[string]string{
		"":                          "https://mygitverse.vercel.app/",
		"/":                         "https://mygitverse.vercel.app/",
		"achievements":              "https://mygitverse.vercel.app/achievements/",
		"achievements/":             "https://mygitverse.vercel.app/achievements/",
		"achievements/pull-shark/":  "https://mygitverse.vercel.app/achievements/pull-shark/",
		"/achievements/pull-shark/": "https://mygitverse.vercel.app/achievements/pull-shark/",
		"about/":                    "https://mygitverse.vercel.app/about/",
	} {
		w := serveMarkdown("GET", path)
		if w.Code != 200 {
			t.Errorf("%q: status %d, want 200", path, w.Code)
		}
		want := "<" + canonical + `>; rel="canonical"`
		if got := w.Header().Get("Link"); got != want {
			t.Errorf("%q: Link = %q, want %q", path, got, want)
		}
	}
	for _, path := range []string{"__ora-404-probe-79rn61ru", "achievements/nope/", "../web/markdown.go"} {
		w := serveMarkdown("GET", path)
		if w.Code != 404 {
			t.Errorf("%q: status %d, want 404", path, w.Code)
		}
		if got := w.Header().Get("Link"); got != "" {
			t.Errorf("%q: 404 response has Link %q, want none", path, got)
		}
	}
	if w := serveMarkdown("HEAD", ""); w.Code != 200 || w.Header().Get("Link") != `<https://mygitverse.vercel.app/>; rel="canonical"` {
		t.Errorf("HEAD: status %d, Link %q", w.Code, w.Header().Get("Link"))
	}
}

// An agent that asks for Markdown and hits a dead link gets a 404 it can read: a Markdown
// body that says what happened and where to look instead.
func TestMarkdown_unknownPathIsA404WithAMarkdownBody(t *testing.T) {
	for _, path := range []string{"__ora-404-probe-79rn61ru", "achievements/nope/", "../web/markdown.go", "achievements/../about"} {
		w := serveMarkdown("GET", path)
		body := w.Body.String()
		if w.Code != 404 || w.Header().Get("Content-Type") != "text/markdown; charset=utf-8" || w.Header().Get("Vary") != "Accept" {
			t.Errorf("%q: status %d, headers %v", path, w.Code, w.Header())
		}
		if cc := w.Header().Get("Cache-Control"); cc != "public, s-maxage=60" {
			t.Errorf("%q: Cache-Control = %q, want public, s-maxage=60", path, cc)
		}
		if !strings.HasPrefix(body, "# Page not found") || !strings.Contains(body, "https://mygitverse.vercel.app/llms.txt") ||
			!strings.Contains(body, "https://mygitverse.vercel.app/sitemap.xml") {
			t.Errorf("%q: body %q", path, body)
		}
	}
}

func TestMarkdown_headHasNoBodyAndPostIsRefused(t *testing.T) {
	if w := serveMarkdown("HEAD", ""); w.Code != 200 || w.Body.Len() != 0 || w.Header().Get("Content-Type") != "text/markdown; charset=utf-8" {
		t.Errorf("HEAD: status %d, %d bytes", w.Code, w.Body.Len())
	}
	if w := serveMarkdown("POST", ""); w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST: status %d", w.Code)
	}
}

// WantsMarkdown is MarkdownRoute in Go: pages yes, files and functions no, and only when asked.
func TestWantsMarkdown(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		accept []string
		want   bool
	}{
		{"markdown", "/", []string{"text/markdown"}, true},
		{"markdown with lower-priority html", "/achievements/pull-shark/", []string{"text/html, text/markdown;q=0.8"}, true},
		{"multiple Accept field lines", "/", []string{"text/html", "text/markdown;q=0.8"}, true},
		{"zero quality is not accepted", "/", []string{"text/markdown;q=0"}, false},
		{"zero quality among other types", "/", []string{"text/html, text/markdown;q=0"}, false},
		{"quality parameter is case insensitive", "/", []string{"TEXT/MARKDOWN;Q=0.8"}, true},
		{"media type is case insensitive", "/", []string{"Text/Markdown"}, true},
		{"malformed quality is ignored", "/", []string{"text/markdown;q=not-a-number"}, false},
		{"quality above one is ignored", "/", []string{"text/markdown;q=1.1"}, false},
		{"wildcard does not opt in", "/", []string{"*/*"}, false},
		{"no Accept header", "/", nil, false},
		{"unknown page", "/__ora-404-probe-79rn61ru", []string{"text/markdown"}, true},
		{"result path", "/results", []string{"text/markdown"}, true},
		{"html only", "/", []string{"text/html,application/xhtml+xml,*/*;q=0.8"}, false},
		{"no file", "/llms.txt", []string{"text/markdown"}, false},
		{"dot in path", "/achievements.json", []string{"text/markdown"}, false},
		{"result endpoint", "/result", []string{"text/markdown"}, false},
		{"nested result endpoint", "/result/", []string{"text/markdown"}, false},
		{"markdown api", "/api/markdown", []string{"text/markdown"}, false},
		{"auth callback", "/auth/callback/", []string{"text/markdown"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", tc.path, nil)
			for _, value := range tc.accept {
				r.Header.Add("Accept", value)
			}
			if got := WantsMarkdown(r); got != tc.want {
				t.Errorf("WantsMarkdown(%s, %v) = %v, want %v", tc.path, tc.accept, got, tc.want)
			}
		})
	}
}
