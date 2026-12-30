package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TheVicky1/GitVerse/internal/webui"
	"github.com/TheVicky1/GitVerse/web"
)

func vercelJSON() ([]byte, error) {
	headers := []map[string]string{}
	for _, h := range web.SecurityHeaders() {
		headers = append(headers, map[string]string{"key": h.Key, "value": h.Value})
	}
	// The sign-in callback carries a one-time code in the query string. GitHub redirects
	// without a trailing slash, so both spellings need the rule. They come after the
	// global rule so their Referrer-Policy wins.
	callback := []map[string]string{
		{"key": "Referrer-Policy", "value": "no-referrer"},
		{"key": "Cache-Control", "value": "no-store"},
		{"key": "X-Robots-Tag", "value": "noindex"},
	}
	noindex := []map[string]string{
		{"key": "X-Robots-Tag", "value": "noindex"},
	}
	// These files keep their name when their content changes, so they are cached briefly.
	textAsset := []map[string]string{
		{"key": "Cache-Control", "value": "public, max-age=3600, stale-while-revalidate=86400"},
	}
	cfg := map[string]any{
		"$schema":         "https://openapi.vercel.sh/vercel.json",
		"outputDirectory": "site",
		"functions":       map[string]any{"api/**/*.go": map[string]any{"maxDuration": 60}},
		"rewrites": []map[string]string{
			{"source": "/result", "destination": "/api/result"},
			{"source": "/auth/login", "destination": "/api/login"},
		},
		// Routes run before the filesystem, unlike rewrites, so a page request asking for
		// Markdown reaches the function even though an index.html sits at that path.
		"routes": []map[string]any{{
			"src":  web.MarkdownRoute,
			"has":  []map[string]string{{"type": "header", "key": "accept", "value": web.MarkdownAccept}},
			"dest": "/api/markdown?path=$1",
		}},
		"headers": []map[string]any{
			{"source": "/(.*)", "headers": headers},
			// Pages answer HTML or Markdown by Accept, so caches must key on it.
			{"source": "/(.*)", "headers": []map[string]string{{"key": "Vary", "value": "Accept"}}},
			{"source": "/fonts/(.*)", "headers": []map[string]string{{"key": "Cache-Control", "value": "public, max-age=31536000, immutable"}}},
			{"source": `/(.*)\.(png|svg|jpg|ico)`, "headers": []map[string]string{{"key": "Cache-Control", "value": "public, max-age=86400, stale-while-revalidate=604800"}}},
			{"source": `/(.*)\.(css|js)`, "headers": textAsset},
			{"source": `/(.*)\.(xml|txt|json)`, "headers": textAsset},
			{"source": "/auth/callback", "headers": callback},
			{"source": "/auth/callback/(.*)", "headers": callback},
			{"source": "/api/(.*)", "headers": noindex},
			{"source": "/result", "headers": noindex},
		},
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	return append(b, '\n'), err
}

// redirectPages replaces the GitHub Pages site with pages that send every old URL to
// the same path on Vercel, so links already out there keep working.
func redirectPages() map[string][]byte {
	paths := append([]string{"", "achievements/", "methodology/"}, sitemapPaths()...)
	out := map[string][]byte{}
	for _, p := range paths {
		to := webui.SiteURL + p
		file := "pages/" + p + "index.html"
		out[file] = []byte(fmt.Sprintf(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<title>Moved to GitVerse.vercel.app</title>
<link rel="canonical" href="%[1]s">
<meta http-equiv="refresh" content="0; url=%[1]s">
</head><body><p>GitVerse moved to <a href="%[1]s">%[1]s</a>.</p></body></html>
`, to))
	}
	out["pages/404.html"] = out["pages/index.html"]
	out["pages/.nojekyll"] = []byte{}
	return out
}

func sitemapPaths() []string {
	var ps []string
	for _, u := range sitemapURLs() {
		if p := strings.TrimPrefix(u, webui.SiteURL); p != "" && p != "achievements/" && p != "methodology/" {
			ps = append(ps, p)
		}
	}
	return ps
}
