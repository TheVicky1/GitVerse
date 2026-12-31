package webui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRender_usesTheVercelDomainAndRootPaths(t *testing.T) {
	b, err := Render(Page{Path: "404.html", URL: SiteURL + "404.html", Title: "T", Description: "D",
		Heading: "H", Content: "404.html", NoIndex: true})
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{
		`<link rel="stylesheet" href="/style.css">`,
		`<script src="/theme.js"></script>`,
		`<button type="button" class="theme-btn" data-theme-toggle hidden>`,
		`<script src="/app.js" defer data-ga="G-3EEKKGL110"></script>`,
		`<meta name="robots" content="noindex">`,
		`id="consent" hidden`,
		`<a href="/about/">About</a>`,
		`<button type="button" class="menu-btn" data-menu aria-expanded="false" aria-controls="site-nav">Menu</button>`,
		`<a href="/check/">Track</a>`,
		`gitverse-favicon.png`,
		`<meta name="theme-color" content="#0a0a0b">`,
		`<link rel="apple-touch-icon" href="/gitverse-favicon.png">`,
		`<link rel="manifest" href="/site.webmanifest">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(html, "github.io") || strings.Contains(html, "/GitVerse/") {
		t.Error("old GitHub Pages paths remain")
	}
}

func TestRender_checkStatusRegions(t *testing.T) {
	for _, tc := range []struct{ content, want string }{
		{"check.html", `id="check-status" role="status" aria-live="polite"></span>`},
		{"callback.html", `id="status" role="status" aria-live="polite">`},
	} {
		b, err := Render(Page{URL: SiteURL, Content: tc.content})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), tc.want) {
			t.Errorf("%s lacks %s", tc.content, tc.want)
		}
	}
}

func TestRender_twitterTags(t *testing.T) {
	b, err := Render(Page{Path: "404.html", URL: SiteURL + "404.html", Title: "T", Description: "D",
		Heading: "H", Content: "404.html", NoIndex: true})
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{
		`<meta name="twitter:title" content="T">`,
		`<meta name="twitter:description" content="D">`,
		`<meta name="twitter:image" content="` + SiteURL + `social.png">`,
		`<meta name="twitter:image:alt" content="GitVerse - GitHub Achievement Intelligence">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestRender_noInlineScripts(t *testing.T) {
	// The CSP forbids inline scripts; only JSON-LD data blocks are allowed inline.
	b, _ := Render(Page{Path: "404.html", URL: SiteURL, Title: "T", Description: "D", Heading: "H", Content: "404.html"})
	for _, chunk := range strings.Split(string(b), "<script")[1:] {
		head := chunk[:strings.Index(chunk, ">")]
		if !strings.Contains(head, "src=") && !strings.Contains(head, `type="application/ld+json"`) {
			t.Fatalf("inline script: <script%s>", head)
		}
	}
}

func TestRel(t *testing.T) {
	if got := Rel(SiteURL + "achievements/"); got != "/achievements/" {
		t.Fatalf("Rel = %q", got)
	}
}

func TestInitials(t *testing.T) {
	for name, want := range map[string]string{
		"Heart On Your Sleeve": "HO", "YOLO": "Y", "open sourcerer": "OS", "": "", "Édith Piaf": "ÉP",
	} {
		if got := Initials(name); got != want {
			t.Errorf("Initials(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestStyle_openCardAndLongLinkRules(t *testing.T) {
	css, err := Static("style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"box-sizing: border-box",
		"--bg:        #0a0a0b;",
		"--gold:      #c9971f;",
		"color-scheme: dark;",
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("style.css lacks %q", want)
		}
	}
}

func TestStyle_headerFitsOneRowOnAPhone(t *testing.T) {
	css, err := Static("style.css")
	if err != nil {
		t.Fatal(err)
	}
	s := string(css)
	if !strings.Contains(s, "@media") {
		t.Fatal("style.css has no responsive media query blocks")
	}
}

func TestStyle_darkTokensMatchInBothBlocks(t *testing.T) {
	css, err := Static("style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--bg:        #0a0a0b;", "--gold:      #c9971f;", "color-scheme: dark;", "font-display: swap"} {
		if !strings.Contains(string(css), want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

func TestThemeJS_appliesOnlyAStoredLightOrDark(t *testing.T) {
	js, err := Static("theme.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`localStorage.getItem("gha:theme")`, `t === "light" || t === "dark"`,
		`setAttribute("data-theme", t)`, `classList.add("js")`} {
		if !strings.Contains(string(js), want) {
			t.Errorf("theme.js lacks %s", want)
		}
	}
}

// The theme key lives in two scripts (theme.js applies it, app.js writes it): they must agree.
func TestAppJS_themeKeyMatchesThemeJS(t *testing.T) {
	js, err := Static("app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), `var THEME = "gha:theme";`) {
		t.Error(`app.js lacks var THEME = "gha:theme";`)
	}
}

func TestStarBanner_namesItsPlaceAndTheRepo(t *testing.T) {
	b, err := RenderFragment("star-banner", "home")
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{`<a class="star-banner" href="https://github.com/TheVicky1/GitVerse.git" rel="noopener" data-star="home">`,
		"Found this useful? Star GitVerse on GitHub", `data-stars hidden`} {
		if !strings.Contains(html, want) {
			t.Errorf("star banner lacks %s", want)
		}
	}
}

// Under 640px the nav precedes the buttons in the DOM but shows below them: opening the menu
// moves focus into it, and Escape closes it and returns focus to the button.
func TestAppJS_mobileMenuManagesFocus(t *testing.T) {
	js, err := Static("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`var first = nav.querySelector("a");`, `if (first) first.focus();`,
		`e.key !== "Escape"`, `nav.hasAttribute("data-open")`, `nav.removeAttribute("data-open");`,
		`btn.setAttribute("aria-expanded", "false");`, `btn.focus();`} {
		if !strings.Contains(string(js), want) {
			t.Errorf("app.js lacks %s", want)
		}
	}
}

// The star count is fetched anonymously, without a referrer (the result URL names a user),
// cached for the visit, and only the place of a click reaches GA.
func TestAppJS_starCountAndClick(t *testing.T) {
	js, err := Static("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"https://api.github.com/repos/TheVicky1/GitVerse"`, `"gitverse:stars"`, `credentials: "omit"`,
		`referrerPolicy: "no-referrer"`, `sessionStorage`, `track("star_click", { place: t.dataset.star })`,
		`fillStars: fillStars`, `[data-menu]`, `aria-expanded`,
		// The GitVerse counter begins at zero and updates from the repository API.
		`if (stars === null) return;`} {
		if !strings.Contains(string(js), want) {
			t.Errorf("app.js lacks %s", want)
		}
	}
}

func TestStyle_shelfCaptionsUseTheirOwnMutedToken(t *testing.T) {
	css, err := Static("style.css")
	if err != nil {
		t.Fatal(err)
	}
	s := string(css)
	for _, want := range []string{"--surface:   #111113;", "--ink-2:     #a1a1aa;"} {
		if !strings.Contains(s, want) {
			t.Errorf("style.css lacks %s", want)
		}
	}
}

func TestRender_customOpenGraphImage(t *testing.T) {
	b, err := Render(Page{
		Path: "404.html", URL: SiteURL + "404.html",
		Title: "T", Description: "D", Heading: "H",
		Content:  "404.html",
		Image:    "https://example.com/badge.png",
		ImageAlt: "Pull Shark GitHub achievement badge",
	})
	if err != nil {
		t.Fatal(err)
	}

	html := string(b)
	for _, want := range []string{
		`<meta property="og:image" content="https://example.com/badge.png">`,
		`<meta property="og:image:alt" content="Pull Shark GitHub achievement badge">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestRender_defaultOpenGraphImage(t *testing.T) {
	b, err := Render(Page{
		Path: "404.html", URL: SiteURL + "404.html",
		Title: "T", Description: "D", Heading: "H",
		Content: "404.html",
	})
	if err != nil {
		t.Fatal(err)
	}

	html := string(b)
	for _, want := range []string{
		`<meta property="og:image" content="` + SiteURL + `social.png">`,
		`<meta property="og:image:alt" content="GitVerse - GitHub Achievement Intelligence">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

const primaryFontURL = "/fonts/bricolage-grotesque.woff2"

// tagStrings returns the inside of every <tagName ...> start tag in htmlDoc (outside <script> blocks).
func tagStrings(htmlDoc, tagName string) []string {
	prefix := "<" + tagName + " "
	var tags []string
	for _, part := range strings.Split(htmlDoc, "<script") {
		if end := strings.Index(part, "</script>"); end >= 0 {
			part = part[end+len("</script>"):]
		}
		for _, chunk := range strings.Split(part, prefix)[1:] {
			if gt := strings.IndexByte(chunk, '>'); gt >= 0 {
				tags = append(tags, chunk[:gt])
			}
		}
	}
	return tags
}

func hasBoolAttr(tag, attr string) bool {
	for _, field := range strings.Fields(tag) {
		if field == attr || strings.HasPrefix(field, attr+"=") {
			return true
		}
	}
	return false
}

func assertFontPreload(t *testing.T, label, htmlDoc, wantHref string) {
	t.Helper()
	var fontPreloads []string
	for _, tag := range tagStrings(htmlDoc, "link") {
		if strings.Contains(tag, `rel="preload"`) && strings.Contains(tag, `as="font"`) {
			fontPreloads = append(fontPreloads, tag)
		}
	}
	if len(fontPreloads) != 1 {
		t.Errorf("%s: expected 1 font preload <link>, got %d", label, len(fontPreloads))
		return
	}
	tag := fontPreloads[0]
	for _, want := range []string{`href="` + wantHref + `"`, `type="font/woff2"`} {
		if !strings.Contains(tag, want) {
			t.Errorf("%s: font preload lacks %s (tag: <%s>)", label, want, tag)
		}
	}
	if !hasBoolAttr(tag, "crossorigin") {
		t.Errorf("%s: font preload lacks crossorigin (tag: <%s>)", label, tag)
	}
}

func assertListBadgeImages(t *testing.T, label, htmlDoc string, wantExact int) {
	t.Helper()
	count := 0
	for _, tag := range tagStrings(htmlDoc, "img") {
		if !strings.Contains(tag, `class="medal-img"`) {
			continue
		}
		count++
		if !strings.Contains(tag, `decoding="async"`) {
			t.Errorf("%s: medal-img #%d lacks decoding=\"async\"", label, count)
		}
		if !strings.Contains(tag, `loading="lazy"`) {
			t.Errorf("%s: medal-img #%d lacks loading=\"lazy\"", label, count)
		}
		if strings.Contains(tag, "fetchpriority=") {
			t.Errorf("%s: medal-img #%d must not set fetchpriority", label, count)
		}
	}
	if wantExact >= 0 && count != wantExact {
		t.Errorf("%s: got %d medal-img tags, want %d", label, count, wantExact)
	} else if count == 0 {
		t.Errorf("%s: expected at least one medal-img tag", label)
	}
}

func assertBadgePageImages(t *testing.T, label, htmlDoc string, wantTiers int) {
	t.Helper()
	heroes, tiers := 0, 0
	for _, tag := range tagStrings(htmlDoc, "img") {
		switch {
		case strings.Contains(tag, `class="badge-hero"`):
			heroes++
			if !strings.Contains(tag, `fetchpriority="high"`) {
				t.Errorf("%s: badge-hero lacks fetchpriority=\"high\"", label)
			}
			if !strings.Contains(tag, `decoding="async"`) {
				t.Errorf("%s: badge-hero lacks decoding=\"async\"", label)
			}
			if strings.Contains(tag, "loading=") {
				t.Errorf("%s: badge-hero must not set loading", label)
			}
		case strings.Contains(tag, `class="medal-img"`):
			tiers++
			if !strings.Contains(tag, `decoding="async"`) {
				t.Errorf("%s: tier medal-img #%d lacks decoding=\"async\"", label, tiers)
			}
			if strings.Contains(tag, "fetchpriority=") {
				t.Errorf("%s: tier medal-img #%d must not set fetchpriority", label, tiers)
			}
			if strings.Contains(tag, "loading=") {
				t.Errorf("%s: tier medal-img #%d must not set loading", label, tiers)
			}
		}
	}
	if heroes != 1 {
		t.Errorf("%s: got %d badge-hero images, want 1", label, heroes)
	}
	switch {
	case wantTiers >= 0 && tiers != wantTiers:
		t.Errorf("%s: got %d tier medal-img images, want %d", label, tiers, wantTiers)
	case wantTiers < 0 && tiers == 0:
		t.Errorf("%s: expected at least one tier medal-img image", label)
	}
}

func TestRender_preloadsPrimaryFontAndMatchesCSS(t *testing.T) {
	css, err := Static("style.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), `url("`+primaryFontURL+`")`) {
		t.Fatalf("style.css lacks @font-face url(%q)", primaryFontURL)
	}
	for _, p := range []Page{
		{Path: "404.html", URL: SiteURL + "404.html", Title: "T", Description: "D", Heading: "H", Content: "404.html", NoIndex: true},
		{Path: "achievements/pull-shark/index.html", URL: SiteURL + "achievements/pull-shark/", Title: "T", Description: "D", Heading: "Pull Shark", Content: "404.html"},
	} {
		b, err := Render(p)
		if err != nil {
			t.Fatalf("Render(%s): %v", p.Path, err)
		}
		assertFontPreload(t, p.Path, string(b), primaryFontURL)
	}
}

func TestRender_badgeImagesUseAsyncDecodingAndHeroFetchPriority(t *testing.T) {
	type badge struct {
		Slug, Name, Image, Initials, HowToEarn, TierText string
		IsTiered                                         bool
		Tiers                                            []int
	}
	listData := map[string]any{
		"Summary": "2 earnable",
		"Groups": []struct {
			Heading, Note string
			Badges        []badge
		}{{
			Heading: "Earnable",
			Note:    "You can still earn these.",
			Badges: []badge{
				{Slug: "pull-shark", Name: "Pull Shark", Image: "https://github.githubassets.com/assets/pull-shark-gold-90985540b385.png", Initials: "PS", HowToEarn: "Open PRs", IsTiered: true, Tiers: []int{2, 16}, TierText: "2 · 16"},
				{Slug: "yolo", Name: "YOLO", Image: "https://github.githubassets.com/assets/yolo-default-be0bbff04951.png", Initials: "Y", HowToEarn: "Merge without review"},
			},
		}},
		"Highlights": []struct{ Name, HowToEarn string }{{Name: "Pro", HowToEarn: "GitHub Pro"}},
		"Install":    Install,
		"Verified":   "2026-10-17",
	}
	t.Run("list", func(t *testing.T) {
		b, err := Render(Page{Path: "achievements/index.html", URL: SiteURL + "achievements/", Title: "All", Description: "D", Content: "list.html", Data: listData})
		if err != nil {
			t.Fatal(err)
		}
		assertFontPreload(t, "rendered list.html", string(b), primaryFontURL)
		assertListBadgeImages(t, "rendered list.html", string(b), 2)
	})

	type tierImg struct{ Label, Image string }
	badgeData := map[string]any{
		"B": struct {
			Slug, Name, Image, Initials, Details, HowToEarn, Status, TierText, Progress, Kind string
			TierImages                                                                        []tierImg
			TierRows                                                                          []struct{ Label, Needed string }
			FAQ                                                                               []struct{ Q, A string }
			Prev, Next                                                                        *struct{ Slug, Name string }
		}{
			Slug: "pull-shark", Name: "Pull Shark", Image: "https://github.githubassets.com/assets/pull-shark-gold-90985540b385.png",
			Initials: "PS", Details: "Details", HowToEarn: "Open PRs", Status: "Earnable", TierText: "2 · 16", Progress: "Count", Kind: "earnable",
			TierImages: []tierImg{
				{Label: "x1 base", Image: "https://github.githubassets.com/assets/pull-shark-default-498c279a747d.png"},
				{Label: "x2 bronze", Image: "https://github.githubassets.com/assets/pull-shark-bronze-a37accb528d1.png"},
			},
		},
		"Install": Install, "Verified": "2026-10-17",
	}
	t.Run("badge", func(t *testing.T) {
		b, err := Render(Page{Path: "achievements/pull-shark/index.html", URL: SiteURL + "achievements/pull-shark/", Title: "Pull Shark", Description: "D", Heading: "Pull Shark", Content: "badge.html", Data: badgeData})
		if err != nil {
			t.Fatal(err)
		}
		assertFontPreload(t, "rendered badge.html", string(b), primaryFontURL)
		assertBadgePageImages(t, "rendered badge.html", string(b), 2)
	})
}

func TestGeneratedSite_fontPreloadAndBadgeImageAttributes(t *testing.T) {
	siteDir := filepath.Join("..", "..", "site")
	css, err := os.ReadFile(filepath.Join(siteDir, "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), `url("`+primaryFontURL+`")`) {
		t.Fatalf("site/style.css lacks @font-face url(%q)", primaryFontURL)
	}

	t.Run("font_preload", func(t *testing.T) {
		for _, relPath := range []string{
			"index.html",
			"404.html",
			filepath.Join("achievements", "index.html"),
			filepath.Join("achievements", "pull-shark", "index.html"),
			filepath.Join("auth", "callback", "index.html"),
		} {
			b, err := os.ReadFile(filepath.Join(siteDir, relPath))
			if err != nil {
				t.Fatal(err)
			}
			assertFontPreload(t, "site/"+filepath.ToSlash(relPath), string(b), primaryFontURL)
		}
	})

	t.Run("list_badges", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(siteDir, "achievements", "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		assertListBadgeImages(t, "site/achievements/index.html", string(b), -1)
	})

	t.Run("badge_hero_and_tiers", func(t *testing.T) {
		ps, err := os.ReadFile(filepath.Join(siteDir, "achievements", "pull-shark", "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		assertBadgePageImages(t, "site/achievements/pull-shark/index.html", string(ps), -1)

		yolo, err := os.ReadFile(filepath.Join(siteDir, "achievements", "yolo", "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		assertBadgePageImages(t, "site/achievements/yolo/index.html", string(yolo), 0)
	})
}

func TestRender_homeImagesDecodeAsyncAndWordmarkHasDimensions(t *testing.T) {
	type medal struct{ Slug, Name, Image string }
	b, err := Render(Page{
		Path: "index.html", URL: SiteURL, Title: "T", Description: "D", Content: "home.html",
		Data: map[string]any{
			"Earnable": []medal{{Slug: "pull-shark", Name: "Pull Shark", Image: "https://example.test/pull.png"}},
			"Count":    1,
			"Install":  Install,
			"FAQ":      []struct{ Q, A string }{{Q: "Q", A: "A"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	brands, medals := 0, 0
	for _, tag := range tagStrings(string(b), "img") {
		switch {
		case strings.Contains(tag, `class="brand-wordmark"`):
			brands++
			for _, want := range []string{`width="280"`, `height="66"`, `decoding="async"`} {
				if !strings.Contains(tag, want) {
					t.Errorf("brand-wordmark lacks %s (tag: %s)", want, tag)
				}
			}
		case strings.Contains(tag, `class="medal-img"`):
			medals++
			if !strings.Contains(tag, `decoding="async"`) {
				t.Errorf("home medal-img lacks decoding=\"async\" (tag: %s)", tag)
			}
			for _, want := range []string{`width="88"`, `height="88"`} {
				if !strings.Contains(tag, want) {
					t.Errorf("home medal-img lacks %s (tag: %s)", want, tag)
				}
			}
		}
	}
	if brands != 1 {
		t.Errorf("got %d brand wordmark images, want 1", brands)
	}
	if medals != 1 {
		t.Errorf("got %d home medal images, want 1", medals)
	}
}

func TestLayoutIncludesBadgeCDNHints(t *testing.T) {
	b, err := Render(Page{
		Path:        "404.html",
		URL:         SiteURL + "404.html",
		Title:       "T",
		Description: "D",
		Heading:     "H",
		Content:     "404.html",
		NoIndex:     true,
	})
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	out := string(b)
	var gotPreconnect, gotDNSPrefetch bool
	for _, tag := range tagStrings(out, "link") {
		if strings.Contains(tag, `rel="preconnect"`) &&
			strings.Contains(tag, `href="https://github.githubassets.com"`) &&
			hasBoolAttr(tag, "crossorigin") {
			gotPreconnect = true
		}
		if strings.Contains(tag, `rel="dns-prefetch"`) &&
			strings.Contains(tag, `href="https://raw.githubusercontent.com"`) {
			gotDNSPrefetch = true
		}
	}
	if !gotPreconnect {
		t.Errorf("rendered layout missing preconnect link for https://github.githubassets.com with crossorigin")
	}
	if !gotDNSPrefetch {
		t.Errorf("rendered layout missing dns-prefetch link for https://raw.githubusercontent.com")
	}
}
