package web

import (
	"html"
	"strings"
	"testing"
)

func TestResultShare_markdownAndReadme(t *testing.T) {
	v := demoView(t, false)
	md := v.MarkdownSummary()
	for _, want := range []string{
		"## GitHub achievements for torvalds",
		"3 of 8 earnable badges · 12 tiers unlocked",
		"[Pull Shark](https://mygitverse.vercel.app/achievements/pull-shark/)",
		"[View on GitVerse](https://mygitverse.vercel.app/result?u=torvalds)",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q:\n%s", want, md)
		}
	}
	snippet := v.ReadmeSnippet()
	if !strings.HasSuffix(snippet, "](https://mygitverse.vercel.app/result?u=torvalds)") {
		t.Errorf("unexpected README snippet: %s", snippet)
	}
	page, err := RenderResultPage(v)
	if err != nil {
		t.Fatal(err)
	}
	p := html.UnescapeString(string(page))
	for _, want := range []string{"data-copy-markdown=\"" + md + "\"", "data-copy-readme=\"" + snippet + "\"", "<details class=\"result-readme\">"} {
		if !strings.Contains(p, want) {
			t.Errorf("page missing %q", want)
		}
	}

	priv := demoView(t, true)
	page, err = RenderResultFragment(priv)
	if err != nil {
		t.Fatal(err)
	}
	if priv.MarkdownSummary() != "" || priv.ReadmeSnippet() != "" ||
		strings.Contains(string(page), "data-copy-markdown") || strings.Contains(string(page), "result-readme") {
		t.Error("private report offers sharing controls")
	}
}

func TestResultShare_emptyAndEscaped(t *testing.T) {
	v := ResultView{User: "octo_cat&x"}
	md := v.MarkdownSummary()
	if !strings.Contains(md, "No earned badges yet.") || !strings.Contains(md, "result?u=octo_cat%26x") {
		t.Errorf("empty report: %s", md)
	}
	v.Display = []Card{{Name: "日本語 [x] <b> *", TierLabel: "✓"}, {Name: "back" + string(rune(92)) + "slash", TierLabel: "x2"}}
	md = v.MarkdownSummary()
	bs := string(rune(92))
	for _, want := range []string{
		"- 日本語 " + bs + "[x" + bs + "] " + bs + "<b" + bs + "> " + bs + "*" + "\n",
		"- back" + bs + bs + "slash (x2)\n",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("escaped report missing %q:\n%s", want, md)
		}
	}
	v.Display = nil
	v.Hidden = true
	md = v.MarkdownSummary()
	if !strings.Contains(md, "This profile hides its achievements.") || strings.Contains(md, "No earned badges yet.") {
		t.Errorf("hidden report: %s", md)
	}
}
