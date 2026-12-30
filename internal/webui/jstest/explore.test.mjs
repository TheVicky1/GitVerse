// Tests for the progressive Explore page filters, using the generated catalog page.
import { test } from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import fs from "node:fs";

const app = fs.readFileSync(new URL("../static/app.js", import.meta.url), "utf8");
const html = fs.readFileSync(new URL("../../../site/achievements/index.html", import.meta.url), "utf8");

function decode(s) {
  return s.replace(/&(amp|lt|gt|quot|#39|#34|#x27);/g, (_, name) => ({
    amp: "&", lt: "<", gt: ">", quot: '"', "#39": "'", "#34": '"', "#x27": "'",
  })[name]);
}

class Element {
  constructor(attrs = {}) {
    this.attrs = attrs;
    this.hidden = "hidden" in attrs;
    this.children = [];
    this.listeners = {};
    this.value = "";
    this.textContent = "";
    this.focused = false;
  }
  getAttribute(name) { return name in this.attrs ? this.attrs[name] : null; }
  addEventListener(type, fn) { (this.listeners[type] ||= []).push(fn); }
  dispatch(type, event = {}) { (this.listeners[type] || []).forEach((fn) => fn({ type, ...event })); }
  focus() { this.focused = true; }
  click() { this.dispatch("click"); }
  querySelectorAll(selector) {
    const attr = /^\[([^\]]+)\]$/.exec(selector)[1];
    return this.children.filter((child) => attr in child.attrs);
  }
}

function attributes(tag) {
  const attrs = {};
  for (const m of tag.matchAll(/\s+([\w-]+)(?:="([^"]*)")?/g)) {
    attrs[m[1]] = decode(m[2] ?? "");
  }
  return attrs;
}

function load(page = html) {
  const ids = new Map();
  for (const m of page.matchAll(/<(?:div|input|select|button|p)\b[^>]*\bid="(explore-[^"]+)"[^>]*>/g)) {
    ids.set(m[1], new Element(attributes(m[0].replace(/^<\w+/, "").replace(/>$/, ""))));
  }
  const groups = [];
  for (const m of page.matchAll(/<section\b([^>]*\bdata-explore-group="[^"]*"[^>]*)>([\s\S]*?)<\/section>/g)) {
    const group = new Element(attributes(m[1]));
    for (const badge of m[2].matchAll(/<li\b([^>]*)>/g)) {
      group.children.push(new Element(attributes(badge[1])));
    }
    groups.push(group);
  }
  const storage = { getItem: () => null, setItem() {}, removeItem() {} };
  const document = {
    readyState: "complete",
    currentScript: null,
    images: [],
    title: "",
    documentElement: new Element(),
    addEventListener() {},
    getElementById: (id) => ids.get(id) || null,
    querySelector: () => null,
    querySelectorAll: (selector) => selector === "[data-explore-group]" ? groups : [],
  };
  const windowListeners = {};
  const win = {
    document, localStorage: storage, sessionStorage: storage,
    location: { origin: "https://example.test", pathname: "/achievements/", search: "" },
    navigator: {}, URL, Array, Number, String,
    addEventListener(type, fn) { (windowListeners[type] ||= []).push(fn); },
  };
  win.window = win;
  vm.runInNewContext(app, win);
  const search = ids.get("explore-search");
  const category = ids.get("explore-category");
  const clear = ids.get("explore-clear");
  const visible = () => groups.flatMap((g) => g.children.filter((b) => !b.hidden));
  return {
    filters: ids.get("explore-filters"), search, category, clear, groups, visible,
    count: () => ids.get("explore-count").textContent,
    type(value) { search.value = value; search.dispatch("input"); },
    select(value) { category.value = value; category.dispatch("change"); },
    restore() { (windowListeners.pageshow || []).forEach((fn) => fn()); },
  };
}

test("Explore filters are hidden without JavaScript and leave every achievement in the HTML", () => {
  assert.match(html, /<div class="explore-filters"[^>]*\shidden>/);
  assert.match(html, /<label for="explore-search">/);
  assert.match(html, /<label for="explore-category">/);
  assert.match(html, /id="explore-count" role="status" aria-live="polite"/);
  const badges = [...html.matchAll(/<li\b[^>]*data-search="[^"]*"[^>]*>/g)];
  assert.equal(badges.length, 15);
  for (const b of badges) assert.doesNotMatch(b[0], /\shidden/);
  assert.doesNotMatch(html, /<section class="explore-group"[^>]*\shidden/);

  const p = load();
  assert.equal(p.filters.hidden, false);
  assert.equal(p.visible().length, 15);
  assert.equal(p.count(), "Showing 15 of 15 achievements.");
});

test("Explore search matches names, slugs and descriptions without regard to case", () => {
  const p = load();
  p.type("  PULL   shark ");
  assert.equal(p.visible().length, 1);
  assert.match(p.visible()[0].getAttribute("data-search"), /^Pull Shark /);
  assert.equal(p.count(), "Showing 1 of 15 achievements.");

  p.type("pull-shark");
  assert.equal(p.visible().length, 1);
  const descriptions = load();
  const all = descriptions.visible().map((b) => b.getAttribute("data-search"));
  const phrase = all.map((s) => s.toLowerCase()).some((s) => s.includes("pull requests"));
  assert.ok(phrase);
  p.type("pull requests");
  assert.ok(p.visible().some((b) => b.getAttribute("data-search").startsWith("Pull Shark ")));

  p.type("ＰＵＬＬ ＳＨＡＲＫ");
  assert.equal(p.visible().length, 1);
  assert.match(p.visible()[0].getAttribute("data-search"), /^Pull Shark /);

  p.search.value = "";
  p.search.dispatch("search");
  assert.equal(p.visible().length, 15);
});

test("Explore categories combine with search and hide empty groups", () => {
  const p = load();
  const categories = ["Earnable", "Switched off by GitHub", "Retired", "GitHub staff only"];
  assert.deepEqual(p.groups.map((g) => g.getAttribute("data-explore-group")), categories);
  for (const category of categories) {
    p.select(category);
    const group = p.groups.find((g) => g.getAttribute("data-explore-group") === category);
    assert.ok(group.children.length > 0);
    assert.deepEqual(p.visible(), group.children);
    for (const g of p.groups) assert.equal(g.hidden, g !== group);
    assert.ok(html.includes('<option value="' + category + '">'));
  }
  p.select("Retired");
  p.type("Arctic");
  assert.equal(p.visible().length, 1);
  assert.match(p.visible()[0].getAttribute("data-search"), /^Arctic Code Vault/);
  p.select("Earnable");
  assert.equal(p.visible().length, 0);
});

test("Empty, literal and unmatched searches are handled and clearing restores the list", () => {
  const p = load();
  for (const query of ["no such achievement", ".*", '<img src=x onerror="alert(1)">', "😀"]) {
    p.type(query);
    assert.equal(p.visible().length, 0);
    assert.ok(p.groups.every((g) => g.hidden));
    assert.equal(p.count(), "No achievements match your search and category.");
  }
  p.type("   ");
  assert.equal(p.visible().length, 15);
  p.search.value = "YOLO";
  p.restore();
  assert.equal(p.visible().length, 1);
  p.type("");
  p.select("");
  assert.equal(p.visible().length, 15);
});

test("Pages without Explore filters load normally", () => {
  const p = load("<html><body></body></html>");
  assert.equal(p.filters, undefined);
});

test("Explore Clear filters button appears only with an active filter and resets everything", () => {
  assert.match(html, /<button type="button" id="explore-clear"[^>]*\shidden>Clear filters<\/button>/);
  const p = load();
  assert.equal(p.clear.hidden, true);
  p.type("pull");
  assert.equal(p.clear.hidden, false);
  p.select("Earnable");
  assert.equal(p.clear.hidden, false);
  p.search.value = "";
  p.category.value = "";
  p.type("Arctic");
  p.select("Retired");
  assert.equal(p.visible().length, 1);
  p.clear.click();
  assert.equal(p.search.value, "");
  assert.equal(p.category.value, "");
  assert.equal(p.visible().length, 15);
  assert.equal(p.count(), "Showing 15 of 15 achievements.");
  assert.equal(p.clear.hidden, true);
  assert.equal(p.search.focused, true);
});

test("Escape in the Explore search box clears filters and keeps focus", () => {
  const p = load();
  p.select("Earnable");
  p.type("pull");
  assert.ok(p.visible().length > 0);
  assert.equal(p.clear.hidden, false);
  let prevented = false;
  p.search.dispatch("keydown", { key: "Enter" });
  assert.notEqual(p.search.value, "");
  p.search.dispatch("keydown", { key: "Escape", preventDefault() { prevented = true; } });
  assert.equal(prevented, true);
  assert.equal(p.search.value, "");
  assert.equal(p.category.value, "");
  assert.equal(p.visible().length, 15);
  assert.equal(p.clear.hidden, true);
  assert.equal(p.search.focused, true);
});

