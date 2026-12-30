// Checks the Markdown route in vercel.json with a lookahead-capable regex engine.
// Vercel matches route sources as PCRE; Go's regexp has no lookahead, so the Go tests
// cannot run this pattern. JavaScript's RegExp agrees with PCRE on everything it uses.
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";

const cfg = JSON.parse(fs.readFileSync(new URL("../../../vercel.json", import.meta.url), "utf8"));
const route = cfg.routes.find((r) => r.dest && r.dest.startsWith("/api/markdown"));

test("the Markdown route sends page paths to the function, keeping the path", () => {
  const src = new RegExp(route.src);
  for (const [path, captured] of [
    ["/", ""],
    ["/achievements/", "achievements/"],
    ["/achievements/pull-shark/", "achievements/pull-shark/"],
    ["/about", "about"],
    ["/__ora-404-probe-79rn61ru", "__ora-404-probe-79rn61ru"],
    ["/results", "results"],
  ]) {
    const m = src.exec(path);
    assert.ok(m, `${path} should match`);
    assert.equal(route.dest.replace("$1", m[1]), "/api/markdown?path=" + captured);
  }
});

test("the Markdown route leaves files and the functions alone", () => {
  const src = new RegExp(route.src);
  for (const path of ["/llms.txt", "/achievements.json", "/sitemap.xml", "/style.css", "/index.html",
    "/result", "/result/", "/api/markdown", "/api/result", "/auth/login", "/auth/callback/"]) {
    assert.equal(src.test(path), false, `${path} should not match`);
  }
});

test("the Markdown route only fires for Accept: text/markdown", () => {
  const [has] = route.has;
  assert.equal(has.type, "header");
  assert.equal(has.key.toLowerCase(), "accept");
  const re = new RegExp("^" + has.value + "$");
  assert.ok(re.test("text/markdown"));
  assert.ok(re.test("text/markdown, text/html;q=0.9"));
  assert.ok(re.test("text/html, text/markdown;q=0.5"));
  assert.equal(re.test("text/html,application/xhtml+xml,*/*;q=0.8"), false);
});

test("vercel.json sets immutable Cache-Control for fonts and edge caching for static images", () => {
  const fontRule = cfg.headers.find((h) => h.source === "/fonts/(.*)");
  assert.ok(fontRule, "missing /fonts/(.*) header rule");
  assert.equal(
    fontRule.headers.find((h) => h.key === "Cache-Control")?.value,
    "public, max-age=31536000, immutable",
  );

  const imgRule = cfg.headers.find((h) => h.source === "/(.*)\\.(png|svg|jpg|ico)");
  assert.ok(imgRule, "missing static image header rule");
  assert.equal(
    imgRule.headers.find((h) => h.key === "Cache-Control")?.value,
    "public, max-age=86400, stale-while-revalidate=604800",
  );

  const imgRe = new RegExp("^" + imgRule.source + "$");
  assert.equal(imgRe.test("/social.png"), true);
  assert.equal(imgRe.test("/gitverse-favicon.png"), true);
  assert.equal(imgRe.test("/notapng"), false);

  const cbIdx = cfg.headers.findIndex((h) => h.source === "/auth/callback");
  const cbSubIdx = cfg.headers.findIndex((h) => h.source === "/auth/callback/(.*)");
  const imgIdx = cfg.headers.indexOf(imgRule);
  assert.ok(cbIdx > imgIdx && cbSubIdx > imgIdx, "callback no-store rules must come after static asset rules");
  for (const idx of [cbIdx, cbSubIdx]) {
    assert.equal(
      cfg.headers[idx].headers.find((h) => h.key === "Cache-Control")?.value,
      "no-store",
    );
  }
});

test("vercel.json caches stylesheets, scripts and crawl files briefly, but not the sign-in callback", () => {
  const cacheControl = (path) =>
    cfg.headers
      .filter((h) => new RegExp("^" + h.source + "$").test(path))
      .flatMap((h) => h.headers)
      .filter((h) => h.key === "Cache-Control")
      .map((h) => h.value);

  for (const path of ["/style.css", "/theme.js", "/callback.js", "/sitemap.xml", "/robots.txt", "/llms.txt", "/gitverse-achievements.json"]) {
    assert.deepEqual(cacheControl(path), ["public, max-age=3600, stale-while-revalidate=86400"], path);
  }
  for (const path of ["/auth/callback", "/auth/callback/"]) {
    assert.deepEqual(cacheControl(path), ["no-store"], path);
  }
  assert.deepEqual(cacheControl("/about/"), []);
});

test("X-Robots-Tag noindex applies to /api/*, /result, and /auth/callback* but not SEO pages", () => {
  const noindexSources = cfg.headers
    .filter((rule) => rule.headers.some((h) => h.key === "X-Robots-Tag" && h.value === "noindex"))
    .map((rule) => rule.source);

  assert.ok(noindexSources.includes("/api/(.*)"), "missing /api/(.*) noindex rule");
  assert.ok(noindexSources.includes("/result"), "missing /result noindex rule");
  assert.ok(!noindexSources.includes("/(.*)"), "global rule must not emit noindex");

  const matchers = noindexSources.map((src) => new RegExp("^" + src + "$"));
  for (const path of ["/api/result", "/api/stars", "/api/private", "/api/login", "/result", "/auth/callback", "/auth/callback/"]) {
    assert.ok(matchers.some((re) => re.test(path)), `${path} should receive X-Robots-Tag: noindex`);
  }
  for (const path of ["/", "/achievements/", "/achievements/pull-shark/", "/methodology/", "/about/"]) {
    assert.equal(matchers.some((re) => re.test(path)), false, `${path} must remain indexable`);
  }
});
