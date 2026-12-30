package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"image/png"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/TheVicky1/GitVerse/internal/catalog"
	"github.com/TheVicky1/GitVerse/internal/webui"
)

// Every badge shows real art: the two GitHub deleted come from the pinned community copy,
// so no page renders an empty placeholder.
func TestSitePages_everyBadgeHasArt(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"heart-on-your-sleeve", "open-sourcerer"} {
		page := string(pages["site/achievements/"+slug+"/index.html"])
		if !strings.Contains(page, `<img class="badge-hero" src="https://raw.githubusercontent.com/Schweinepriester/`) {
			t.Errorf("%s page lacks its art", slug)
		}
	}
	for _, path := range []string{"site/achievements/index.html", "site/index.html"} {
		if strings.Contains(string(pages[path]), ` placeholder"`) {
			t.Errorf("%s still renders an empty placeholder", path)
		}
	}
}

func TestSitePages_checkAndCallback(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	check := string(pages["site/check/index.html"])
	for _, want := range []string{`href="/auth/login" data-signin`, `<form action="/result" method="get" id="check-form">`,
		`name="u"`, `pattern="[A-Za-z0-9][A-Za-z0-9\-]{0,38}"`,
		`<button type="button" class="btn small" data-copy="go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest">Copy</button>`} {
		if !strings.Contains(check, want) {
			t.Errorf("check page lacks %s", want)
		}
	}
	cb := string(pages["site/auth/callback/index.html"])
	for _, want := range []string{`<meta name="robots" content="noindex">`, `<meta name="referrer" content="no-referrer">`,
		`<script src="/callback.js" defer>`, `id="status"`, `id="result"`,
		`id="error-denied"`, `id="error-state"`, `id="error-exchange"`, `id="error-timeout"`, `id="error-github"`, `id="error-internal"`, `id="error-network"`, `<noscript>`} {
		if !strings.Contains(cb, want) {
			t.Errorf("callback page lacks %s", want)
		}
	}
	ref := strings.Index(cb, `<meta name="referrer"`)
	css := strings.Index(cb, `<link rel="stylesheet"`)
	if ref < 0 || css < 0 || ref > css {
		t.Errorf("referrer meta (at %d) must come before the stylesheet link (at %d)", ref, css)
	}
	if len(pages["site/app.js"]) < 500 || len(pages["site/callback.js"]) < 300 {
		t.Error("scripts not copied or still stubs")
	}
}

// Withdrawing consent must be possible from every page.
func TestSitePages_everyPageCanResetConsent(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for path, body := range pages {
		if !strings.HasSuffix(path, ".html") {
			continue
		}
		n++
		if !strings.Contains(string(body), "data-consent-reset") {
			t.Errorf("%s has no data-consent-reset control", path)
		}
	}
	if n == 0 {
		t.Fatal("no html pages generated")
	}
}

// GA reads document.title for every hit and /result's title names the user, so app.js must
// override page_title in both the config call and the global set call.
func TestAppJS_sanitisesPageTitleForEveryHit(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	js := string(pages["site/app.js"])
	def := regexp.MustCompile(`(?s)var sanitized = \{[^}]*page_title[^}]*page_location[^}]*\}|var sanitized = \{[^}]*page_location[^}]*page_title[^}]*\}`)
	if !def.MatchString(js) {
		t.Fatal("app.js lacks one sanitized object holding page_title and page_location")
	}
	for _, call := range []string{`gtag("config", GA, sanitized)`, `gtag("set", sanitized)`} {
		if !strings.Contains(js, call) {
			t.Errorf("app.js lacks %s", call)
		}
	}
	for _, prefix := range []string{`"/result"`, `"/auth/callback"`} {
		if !strings.Contains(js, prefix) {
			t.Errorf("app.js does not special-case %s", prefix)
		}
	}
}

// theme.js must run before the stylesheet so the first paint is in the chosen theme,
// and the CSP forbids inline scripts on every page (JSON-LD data blocks excepted).
func TestSitePages_themeLoadsFirstAndNoInlineScript(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range pages {
		if !strings.HasSuffix(path, ".html") {
			continue
		}
		html := string(body)
		theme := strings.Index(html, `<script src="/theme.js"></script>`)
		css := strings.Index(html, `<link rel="stylesheet" href="/style.css">`)
		if theme < 0 || css < 0 || theme > css {
			t.Errorf("%s: theme.js (at %d) must load before the stylesheet (at %d)", path, theme, css)
		}
		for _, chunk := range strings.Split(html, "<script")[1:] {
			head := chunk[:strings.Index(chunk, ">")]
			if !strings.Contains(head, "src=") && !strings.Contains(head, `type="application/ld+json"`) {
				t.Errorf("%s: inline script <script%s>", path, head)
			}
		}
	}
	if len(pages["site/fonts/bricolage-grotesque.woff2"]) < 10000 || len(pages["site/theme.js"]) == 0 ||
		!strings.Contains(string(pages["site/fonts/OFL.txt"]), "SIL OPEN FONT LICENSE") {
		t.Error("theme.js, the font or its licence is not copied into site/")
	}
}

func TestSitePages_homeIsATrophyCase(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	home := string(pages["site/index.html"])
	for _, want := range []string{`<h1>GitHub Achievement Tracker</h1>`, `<p class="lede">Check a GitHub username to see achievement badges, current tiers, unlock history and progress toward supported milestones.</p>`, `<div class="hero-eyebrow">GitHub Achievement Intelligence</div>`, `<form action="/result" method="get" id="check-form">`,
		`<a href="/auth/login" data-signin>Sign in with GitHub</a> to include private repository progress.`,
		`<ul class="vitrine shelf home-shelf"`, `data-star="home"`, `data-copy="go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest"`,
		`"@type":"FAQPage"`, `"@type":"SoftwareApplication"`,
		fmt.Sprintf(`<p class="meta"><a href="achievements/">See all %d GitHub achievements</a>, including the retired ones and those GitHub switched off.</p>`, len(catalog.Achievements))} {
		if !strings.Contains(home, want) {
			t.Errorf("home lacks %s", want)
		}
	}
	for _, a := range catalog.Achievements {
		link := `<a class="medal" href="achievements/` + a.Slug + `/">`
		if got := strings.Contains(home, link); got != (a.Kind == catalog.Earnable) {
			t.Errorf("%s on the home shelf = %v, want %v", a.Slug, got, a.Kind == catalog.Earnable)
		}
	}
	if strings.Index(home, `data-star="home"`) < strings.Index(home, `<dl class="faq">`) {
		t.Error("the home star banner belongs under the FAQ")
	}
	if strings.Contains(home, "demo.svg") {
		t.Error("the home page no longer shows the terminal demo")
	}
}

func TestSitePages_everyPageHasOneH1(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range pages {
		if strings.HasSuffix(path, ".html") {
			if n := strings.Count(string(body), "<h1"); n != 1 {
				t.Errorf("%s has %d <h1>", path, n)
			}
		}
	}
}

func TestSitePages_listGroupsBadgesByKind(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	list := string(pages["site/achievements/index.html"])
	last := -1
	for _, h := range []string{"<h2>Earnable</h2>", "<h2>Switched off by GitHub</h2>", "<h2>Retired</h2>", "<h2>GitHub staff only</h2>"} {
		i := strings.Index(list, h)
		if i < 0 {
			t.Errorf("%s missing", h)
			continue
		}
		if i < last {
			t.Errorf("%s out of order", h)
		}
		last = i
	}
	for _, a := range catalog.Achievements {
		if !strings.Contains(list, `<h3><a href="`+a.Slug+`/">`+a.Name+`</a></h3>`) {
			t.Errorf("list lacks a medal for %s", a.Slug)
		}
	}
	if !strings.Contains(list, `<ul class="medal-grid">`) || strings.Contains(list, `<table class="badges">`) {
		t.Error("the list is a medal grid now, not a table")
	}
}

func TestSitePages_badgePageShowsEveryTierMedal(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	ps := string(pages["site/achievements/pull-shark/index.html"])
	for i := 1; i <= 4; i++ {
		if !strings.Contains(ps, `<img class="medal-img" src="`+catalog.Image("pull-shark", i)+`"`) {
			t.Errorf("pull shark page lacks the x%d medal", i)
		}
	}
	for _, want := range []string{`<div class="vitrine badge-top">`, `<ul class="tier-strip" aria-label="Tiers">`, "x4 gold"} {
		if !strings.Contains(ps, want) {
			t.Errorf("pull shark page lacks %s", want)
		}
	}
	// The strip is in the first screen: a lazy image there stayed unloaded in Chromium.
	strip := ps[strings.Index(ps, `<ul class="tier-strip"`):]
	strip = strip[:strings.Index(strip, "</ul>")]
	if strings.Contains(strip, `loading="lazy"`) {
		t.Error("tier strip medals must load eagerly")
	}
	if yolo := string(pages["site/achievements/yolo/index.html"]); strings.Contains(yolo, "tier-strip") {
		t.Error("a single-tier badge has no tier strip")
	}
	if m := string(pages["site/methodology/index.html"]); !strings.Contains(m, `<div class="prose">`) {
		t.Error("methodology is not in a readable column")
	}
	cb := string(pages["site/auth/callback/index.html"])
	if !strings.Contains(cb, `<div id="status" role="status" aria-live="polite">
<div id="checking" class="notice checking" hidden>`) {
		t.Error("callback status region must contain the initially hidden progress card")
	}
}

func TestSitePages_listLabelsTheTierColumns(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	list := string(pages["site/achievements/index.html"])
	for _, want := range []string{
		`<p class="meta">Tiers x1-x4: 2 · 16 · 128 · 1024</p>`, // Pull Shark
		`<p class="meta">Tiers x1-x4: ? · 16 · 128 · ?</p>`,    // Heart On Your Sleeve: unknown ends
		`<p class="meta">One tier</p>`,
	} {
		if !strings.Contains(list, want) {
			t.Errorf("list lacks %s", want)
		}
	}
	if strings.Contains(list, "Tiers: ") {
		t.Error("an unlabelled tier line is back")
	}
}

func TestSitePages_exploreAchievementItemList(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	page := string(pages["site/achievements/index.html"])
	type listItemSchema struct {
		Type     string `json:"@type"`
		Count    int    `json:"numberOfItems"`
		Elements []struct {
			Type     string `json:"@type"`
			Position int    `json:"position"`
			Item     struct {
				Name        string
				URL         string
				Description string
			}
		} `json:"itemListElement"`
	}
	script := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	var itemList listItemSchema
	found := false
	for _, match := range script.FindAllStringSubmatch(page, -1) {
		var schema struct {
			Type       string         `json:"@type"`
			MainEntity listItemSchema `json:"mainEntity"`
		}
		if err := json.Unmarshal([]byte(match[1]), &schema); err != nil {
			t.Fatal(err)
		}
		if schema.Type == "CollectionPage" && schema.MainEntity.Type == "ItemList" {
			itemList = schema.MainEntity
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Explore page has no ItemList JSON-LD")
	}
	if itemList.Count != len(catalog.Achievements) || len(itemList.Elements) != itemList.Count {
		t.Fatalf("catalog has %d badges; ItemList reports %d with %d elements", len(catalog.Achievements), itemList.Count, len(itemList.Elements))
	}
	byURL := make(map[string]catalog.Achievement)
	for _, badge := range catalog.Achievements {
		byURL[webui.SiteURL+"achievements/"+badge.Slug+"/"] = badge
	}
	previousLink := -1
	for i, element := range itemList.Elements {
		badge, ok := byURL[element.Item.URL]
		if !ok || element.Item.Name != badge.Name || element.Item.Description != badge.HowToEarn {
			t.Errorf("element %d has an unknown, duplicate or mismatched badge: %+v", i+1, element.Item)
		}
		delete(byURL, element.Item.URL)
		if element.Type != "ListItem" || element.Position != i+1 {
			t.Errorf("element %d has type %q and position %d", i+1, element.Type, element.Position)
		}
		link := strings.Index(page, `href="`+badge.Slug+`/"`)
		if link <= previousLink {
			t.Errorf("element %d (%q) doesn't follow the visible card order", i+1, badge.Slug)
		}
		previousLink = link
	}
}

// Every indexed page must have valid JSON-LD, a canonical URL in the
// sitemap, a useful title and a meta description.
func TestSitePages_jsonLDAndCanonicalIntegrity(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}

	// Build a lookup set of sitemap URLs.
	sitemap := make(map[string]bool)
	for _, u := range sitemapURLs() {
		sitemap[u] = true
	}

	jsonLDRe := regexp.MustCompile(
		`(?s)<script type="application/ld\+json">(.*?)</script>`,
	)
	canonicalRe := regexp.MustCompile(
		`<link rel="canonical" href="([^"]+)">`,
	)
	titleRe := regexp.MustCompile(
		`(?s)<title>(.*?)</title>`,
	)
	descriptionRe := regexp.MustCompile(
		`<meta name="description" content="([^"]*)">`,
	)

	for path, body := range pages {
		// Only validate HTML pages.
		if !strings.HasSuffix(path, ".html") {
			continue
		}

		pageHTML := string(body)

		// Skip pages explicitly marked as noindex.
		if strings.Contains(pageHTML, `<meta name="robots" content="noindex">`) {
			continue
		}

		// 1. Validate JSON-LD.
		blocks := jsonLDRe.FindAllStringSubmatch(pageHTML, -1)

		if len(blocks) == 0 {
			t.Errorf("%s: no JSON-LD blocks found", path)
		}

		for i, block := range blocks {
			var schema map[string]interface{}

			if err := json.Unmarshal([]byte(block[1]), &schema); err != nil {
				t.Errorf("%s: JSON-LD block %d contains invalid JSON: %v",
					path, i+1, err)
				continue
			}

			if context, ok := schema["@context"].(string); !ok ||
				context != "https://schema.org" {
				t.Errorf("%s: JSON-LD block %d has invalid @context",
					path, i+1)
			}

			if typ, ok := schema["@type"].(string); !ok ||
				strings.TrimSpace(typ) == "" {
				t.Errorf("%s: JSON-LD block %d has missing or empty @type",
					path, i+1)
			}
		}

		// 2. Validate canonical URL against the sitemap.
		canonicals := canonicalRe.FindAllStringSubmatch(pageHTML, -1)

		if len(canonicals) != 1 {
			t.Errorf("%s: expected exactly one canonical link, found %d",
				path, len(canonicals))
		} else if !sitemap[canonicals[0][1]] {
			t.Errorf("%s: canonical URL %q is not present in sitemap",
				path, canonicals[0][1])
		}

		// 3. Validate page title.
		title := titleRe.FindStringSubmatch(pageHTML)

		if len(title) < 2 || strings.TrimSpace(title[1]) == "" {
			t.Errorf("%s: page title is missing or empty", path)
		} else {
			decodedTitle := strings.TrimSpace(html.UnescapeString(title[1]))
			if utf8.RuneCountInString(decodedTitle) > 65 {
				t.Errorf("%s: page title exceeds 65 characters: %q",
					path, decodedTitle)
			}
		}

		// 4. Validate meta description.
		description := descriptionRe.FindStringSubmatch(pageHTML)

		if len(description) < 2 ||
			strings.TrimSpace(html.UnescapeString(description[1])) == "" {
			t.Errorf("%s: meta description is missing or empty", path)
		}
	}
}

// Google Search Console checks this file byte for byte, so it must not gain a newline.
func TestVerificationFiles_matchWhatGoogleIssued(t *testing.T) {
	got := string(verificationFiles()["site/google398fb29c0f7ca94a.html"])
	if got != "google-site-verification: google398fb29c0f7ca94a.html" {
		t.Fatalf("verification file = %q", got)
	}
}

func TestGenerate_includes512pxManifestIcon(t *testing.T) {
	files, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}

	icon, ok := files["site/gitverse-favicon-512.png"]
	if !ok {
		t.Fatal("generated site is missing the 512px manifest icon")
	}

	img, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		t.Fatalf("invalid manifest icon PNG: %v", err)
	}

	if got := img.Bounds().Size(); got.X != 512 || got.Y != 512 {
		t.Fatalf("manifest icon dimensions = %dx%d, want 512x512", got.X, got.Y)
	}
}

func TestGenerate_webManifest(t *testing.T) {
	data, err := webManifest()
	if err != nil {
		t.Fatal(err)
	}

	var manifest struct {
		Name            string `json:"name"`
		ShortName       string `json:"short_name"`
		StartURL        string `json:"start_url"`
		Display         string `json:"display"`
		BackgroundColor string `json:"background_color"`
		ThemeColor      string `json:"theme_color"`
		Icons           []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
			Type  string `json:"type"`
		} `json:"icons"`
	}

	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("invalid web manifest JSON: %v", err)
	}

	if manifest.Name != "GitVerse" ||
		manifest.ShortName != "GitVerse" ||
		manifest.StartURL != "/" ||
		manifest.Display != "standalone" ||
		manifest.BackgroundColor != "#0a0a0b" ||
		manifest.ThemeColor != "#0a0a0b" {
		t.Errorf("unexpected manifest metadata: %+v", manifest)
	}

	if len(manifest.Icons) != 2 {
		t.Fatalf("got %d icons, want 2", len(manifest.Icons))
	}

	wantIcons := []struct {
		src   string
		sizes string
		typ   string
	}{
		{"/gitverse-favicon.png", "1254x1254", "image/png"},
		{"/gitverse-favicon-512.png", "512x512", "image/png"},
	}

	for i, want := range wantIcons {
		icon := manifest.Icons[i]
		if icon.Src != want.src ||
			icon.Sizes != want.sizes ||
			icon.Type != want.typ {
			t.Errorf("icon[%d] = %+v, want %+v", i, icon, want)
		}
	}
}

func TestSitePages_homeWebSiteSearchActionJSONLD(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	home := string(pages["site/index.html"])
	scriptRe := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	var website struct {
		Context         string `json:"@context"`
		Type            string `json:"@type"`
		Name            string `json:"name"`
		URL             string `json:"url"`
		PotentialAction struct {
			Type       string `json:"@type"`
			QueryInput string `json:"query-input"`
			Target     struct {
				Type        string `json:"@type"`
				URLTemplate string `json:"urlTemplate"`
			} `json:"target"`
		} `json:"potentialAction"`
	}
	found := false
	for _, m := range scriptRe.FindAllStringSubmatch(home, -1) {
		var probe struct {
			Type string `json:"@type"`
		}
		if err := json.Unmarshal([]byte(m[1]), &probe); err != nil {
			t.Fatalf("invalid JSON-LD on homepage: %v", err)
		}
		if probe.Type == "WebSite" {
			if err := json.Unmarshal([]byte(m[1]), &website); err != nil {
				t.Fatalf("invalid WebSite JSON-LD: %v", err)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("homepage has no WebSite JSON-LD")
	}
	if website.Context != "https://schema.org" || website.Name != "GitVerse" || website.URL != webui.SiteURL {
		t.Errorf("unexpected WebSite metadata: %+v", website)
	}
	wantTemplate := webui.SiteURL + "result?u={search_term_string}"
	if website.PotentialAction.Type != "SearchAction" ||
		website.PotentialAction.QueryInput != "required name=search_term_string" ||
		website.PotentialAction.Target.Type != "EntryPoint" ||
		website.PotentialAction.Target.URLTemplate != wantTemplate {
		t.Errorf("unexpected SearchAction: %+v", website.PotentialAction)
	}
	if !strings.Contains(home, `<form action="/result" method="get" id="check-form">`) || !strings.Contains(home, `name="u"`) {
		t.Error("homepage lookup form does not match SearchAction target /result?u=...")
	}
}

func TestSitePages_aboutSoftwareSourceCodeJSONLD(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	about := string(pages["site/about/index.html"])
	scriptRe := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
	var code struct {
		Context             string `json:"@context"`
		Type                string `json:"@type"`
		Name                string `json:"name"`
		CodeRepository      string `json:"codeRepository"`
		ProgrammingLanguage string `json:"programmingLanguage"`
		License             string `json:"license"`
		Author              struct {
			Type string `json:"@type"`
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"author"`
	}
	found := false
	for _, m := range scriptRe.FindAllStringSubmatch(about, -1) {
		var probe struct {
			Type string `json:"@type"`
		}
		if err := json.Unmarshal([]byte(m[1]), &probe); err != nil {
			t.Fatalf("invalid JSON-LD on about page: %v", err)
		}
		if probe.Type == "SoftwareSourceCode" {
			if err := json.Unmarshal([]byte(m[1]), &code); err != nil {
				t.Fatalf("invalid SoftwareSourceCode JSON-LD: %v", err)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("about page has no SoftwareSourceCode JSON-LD")
	}
	if code.Context != "https://schema.org" || code.Name != "GitVerse" || code.CodeRepository != webui.RepoURL ||
		code.ProgrammingLanguage != "Go" || code.License != "https://opensource.org/licenses/MIT" {
		t.Errorf("unexpected SoftwareSourceCode metadata: %+v", code)
	}
	if code.Author.Type != "Person" || code.Author.Name == "" || code.Author.URL == "" {
		t.Errorf("unexpected SoftwareSourceCode author: %+v", code.Author)
	}
}

func TestOpenSearchXMLAndLink(t *testing.T) {
	raw := []byte(openSearchXML())
	var doc struct {
		XMLName     xml.Name `xml:"OpenSearchDescription"`
		ShortName   string   `xml:"ShortName"`
		Description string   `xml:"Description"`
		Image       struct {
			Type string `xml:"type,attr"`
			Href string `xml:",chardata"`
		} `xml:"Image"`
		URL struct {
			Type     string `xml:"type,attr"`
			Template string `xml:"template,attr"`
		} `xml:"Url"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid OpenSearch XML: %v", err)
	}
	if doc.XMLName.Space != "http://a9.com/-/spec/opensearch/1.1/" {
		t.Errorf("unexpected XML namespace: %q", doc.XMLName.Space)
	}
	if doc.ShortName != "GitVerse" {
		t.Errorf("ShortName = %q, want GitVerse", doc.ShortName)
	}
	wantTemplate := webui.SiteURL + "result?u={searchTerms}"
	if doc.URL.Template != wantTemplate {
		t.Errorf("Url template = %q, want %q", doc.URL.Template, wantTemplate)
	}
	wantIcon := webui.SiteURL + "gitverse-favicon.png"
	if strings.TrimSpace(doc.Image.Href) != wantIcon {
		t.Errorf("Image = %q, want %q", doc.Image.Href, wantIcon)
	}
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	wantLink := `<link rel="search" type="application/opensearchdescription+xml" title="GitVerse" href="/opensearch.xml">`
	if !strings.Contains(string(pages["site/index.html"]), wantLink) {
		t.Errorf("site/index.html missing %s", wantLink)
	}
}

func TestAtomFeedAndLink(t *testing.T) {
	raw, err := os.ReadFile("../../site/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	var doc atomDocument
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid Atom XML: %v", err)
	}
	if doc.XMLName.Space != "http://www.w3.org/2005/Atom" || doc.XMLName.Local != "feed" {
		t.Errorf("unexpected root element: %+v", doc.XMLName)
	}
	if doc.Title == "" || doc.ID != webui.SiteURL+"feed.xml" || doc.Author.Name == "" {
		t.Errorf("missing feed metadata: %+v", doc)
	}
	if _, err := time.Parse(time.RFC3339, doc.Updated); err != nil {
		t.Errorf("invalid feed updated time %q: %v", doc.Updated, err)
	}
	if doc.Updated != catalog.LastVerified+"T00:00:00Z" {
		t.Errorf("feed updated = %q, want catalog verification date", doc.Updated)
	}
	if len(doc.Entries) != len(catalog.Achievements) {
		t.Fatalf("feed has %d entries, want %d", len(doc.Entries), len(catalog.Achievements))
	}
	seen := map[string]bool{}
	for i, e := range doc.Entries {
		a := catalog.Achievements[i]
		want := webui.SiteURL + "achievements/" + a.Slug + "/"
		if e.Title != a.Name || e.ID != want || e.Link.Href != want || e.Updated != doc.Updated {
			t.Errorf("entry %d = %+v, want %s (%s)", i, e, a.Name, want)
		}
		if seen[e.ID] {
			t.Errorf("duplicate entry id %q", e.ID)
		}
		seen[e.ID] = true
		if a.HowToEarn != "" && (e.Summary == nil || e.Summary.Body != a.HowToEarn) {
			t.Errorf("entry %q has incorrect summary: %+v", e.ID, e.Summary)
		}
	}
	generated, err := atomFeed()
	if err != nil {
		t.Fatal(err)
	}
	if string(generated) != string(raw) {
		t.Error("site/feed.xml differs from generated feed")
	}

	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	wantLink := `<link rel="alternate" type="application/atom+xml" title="GitVerse Achievements" href="/feed.xml">`
	for _, p := range []string{"site/index.html", "site/achievements/index.html"} {
		if !strings.Contains(string(pages[p]), wantLink) {
			t.Errorf("%s missing %s", p, wantLink)
		}
	}
}

func TestAtomFeedEscapingAndEmptyCatalog(t *testing.T) {
	original := catalog.Achievements
	t.Cleanup(func() { catalog.Achievements = original })

	name := "A & B <C> \"D\" 日本語"
	catalog.Achievements = []catalog.Achievement{
		{Slug: "special", Name: name, HowToEarn: "<script> & more"},
		{Slug: "no-summary", Name: "No summary"},
	}
	raw, err := atomFeed()
	if err != nil {
		t.Fatal(err)
	}
	var doc atomDocument
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(doc.Entries))
	}
	if doc.Entries[0].Title != name {
		t.Errorf("title = %q, want %q", doc.Entries[0].Title, name)
	}
	if s := doc.Entries[0].Summary; s == nil || s.Body != "<script> & more" {
		t.Errorf("incorrect escaped summary: %+v", s)
	}
	if strings.Contains(string(raw), "<script>") {
		t.Error("feed contains unescaped markup")
	}
	if doc.Entries[1].Summary != nil {
		t.Errorf("expected no summary, got %+v", doc.Entries[1].Summary)
	}

	catalog.Achievements = nil
	raw, err = atomFeed()
	if err != nil {
		t.Fatal(err)
	}
	doc = atomDocument{}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 0 || doc.ID == "" {
		t.Errorf("unexpected empty feed: %+v", doc)
	}
}

func TestSitePages_openGraphTypeAndLocale(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	articles := 0
	for path, b := range pages {
		if !strings.HasSuffix(path, ".html") || !strings.Contains(string(b), `property="og:title"`) {
			continue
		}
		slug, badge := strings.CutPrefix(path, "site/achievements/")
		want := "website"
		if path == "site/methodology/index.html" || badge && slug != "index.html" {
			want = "article"
			articles++
		}
		for _, tag := range []string{
			`<meta property="og:type" content="` + want + `">`,
			`<meta property="og:locale" content="en_US">`,
		} {
			if strings.Count(string(b), tag) != 1 {
				t.Errorf("%s: want one %s", path, tag)
			}
		}
	}
	if want := len(catalog.Achievements) + 1; articles != want {
		t.Errorf("%d article pages, want %d", articles, want)
	}
}

func TestSitePages_hreflangAlternates(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	indexed := 0
	canonical := regexp.MustCompile(`<link rel="canonical" href="([^"]+)">`)
	for path, b := range pages {
		if !strings.HasSuffix(path, ".html") || !strings.Contains(string(b), `property="og:title"`) {
			continue
		}
		s := string(b)
		m := canonical.FindStringSubmatch(s)
		if len(m) != 2 {
			if strings.Contains(s, "hreflang=") {
				t.Errorf("%s: noindex page has hreflang links", path)
			}
			continue
		}
		indexed++
		for _, lang := range []string{"en", "x-default"} {
			want := `<link rel="alternate" hreflang="` + lang + `" href="` + m[1] + `">`
			if strings.Count(s, want) != 1 {
				t.Errorf("%s: want one %s", path, want)
			}
		}
	}
	if indexed == 0 {
		t.Error("no indexable pages found")
	}
}

func TestSitePages_imageTypeAndTwitterCard(t *testing.T) {
	pages, err := sitePages()
	if err != nil {
		t.Fatal(err)
	}
	badges, standard := 0, 0
	for path, b := range pages {
		if !strings.HasSuffix(path, ".html") || !strings.Contains(string(b), `property="og:title"`) {
			continue
		}
		s := string(b)
		if !strings.Contains(s, `<meta property="og:image:type" content="image/png">`) {
			t.Errorf("%s: missing og:image:type", path)
		}
		slug, badge := strings.CutPrefix(path, "site/achievements/")
		want := "summary_large_image"
		if badge && slug != "index.html" {
			want = "summary"
			badges++
		} else {
			standard++
		}
		tag := `<meta name="twitter:card" content="` + want + `">`
		if strings.Count(s, tag) != 1 {
			t.Errorf("%s: want one %s", path, tag)
		}
	}
	if want := len(catalog.Achievements); badges != want {
		t.Errorf("%d badge pages, want %d", badges, want)
	}
	if standard == 0 {
		t.Error("no standard pages found")
	}
}

func TestRobotsTxt_rulesAndSitemap(t *testing.T) {
	robots := robotsTxt()
	for _, want := range []string{
		"Disallow: /auth/",
		"Disallow: /api/",
		"Disallow: /result",
		"User-agent: GPTBot\nAllow: /",
		"User-agent: ClaudeBot\nAllow: /",
		"Sitemap: " + webui.SiteURL + "sitemap.xml",
	} {
		if !strings.Contains(robots, want) {
			t.Errorf("robots.txt missing %q; got:\n%s", want, robots)
		}
	}
}
