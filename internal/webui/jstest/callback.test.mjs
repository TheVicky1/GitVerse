// Behaviour tests for internal/webui/static/callback.js OAuth callback error and success states.
// Runs the real script in a node:vm context against a minimal fake DOM and fetch stub.
// Run: node --test "internal/webui/jstest/*.test.mjs"
import { test } from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import fs from "node:fs";

const staticDir = new URL("../static/", import.meta.url);
const CALLBACK_JS = fs.readFileSync(new URL("callback.js", staticDir), "utf8");

const ERROR_IDS = [
  "error-denied",
  "error-state",
  "error-exchange",
  "error-timeout",
  "error-github",
  "error-internal",
  "error-network",
];

function flushMicrotasks() {
  return new Promise((resolve) => setImmediate(resolve));
}

function runCallback({
  search = "",
  pathname = "/auth/callback/",
  readyState = "complete",
  fetchImpl = () => {
    throw new Error("unexpected fetch call");
  },
} = {}) {
  const elements = new Map();
  elements.set("checking", { id: "checking", hidden: true });
  elements.set("result", {
    id: "result",
    hidden: false,
    innerHTML: "",
    attrs: new Map(),
    setAttribute(name, value) {
      this.attrs.set(name, String(value));
    },
    getAttribute(name) {
      return this.attrs.has(name) ? this.attrs.get(name) : null;
    },
    querySelector(sel) {
      return sel === "[data-report]" && this.innerHTML.includes("data-report")
        ? { selector: sel }
        : null;
    },
  });
  for (const id of ERROR_IDS) {
    elements.set(id, { id, hidden: true });
  }

  const listeners = new Map();
  const replacedStates = [];
  const tracked = [];
  const reportViews = [];
  let fillStarsCalls = 0;
  const fetchCalls = [];

  const document = {
    readyState,
    getElementById(id) {
      return elements.get(id) || null;
    },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, []);
      listeners.get(type).push(fn);
    },
  };

  const windowObj = {
    gha: {
      track(event, props) {
        tracked.push({ event, props: props ? { ...props } : undefined });
      },
      reportView(node) {
        reportViews.push(node);
      },
      fillStars() {
        fillStarsCalls += 1;
      },
    },
  };

  const context = vm.createContext({
    URLSearchParams,
    location: { search, pathname },
    history: {
      replaceState(state, title, url) {
        replacedStates.push({ state, title, url });
      },
    },
    document,
    window: windowObj,
    fetch(url, opts) {
      fetchCalls.push({ url, opts });
      return fetchImpl(url, opts);
    },
  });

  vm.runInContext(CALLBACK_JS, context, { filename: "callback.js" });

  return {
    elements,
    replacedStates,
    tracked,
    reportViews,
    fetchCalls,
    get fillStarsCalls() {
      return fillStarsCalls;
    },
    fireDOMContentLoaded() {
      document.readyState = "interactive";
      for (const fn of listeners.get("DOMContentLoaded") || []) fn();
    },
  };
}

function visibleErrors(elements) {
  return ERROR_IDS.filter((id) => !elements.get(id).hidden);
}

test("callback.js: error=access_denied shows #error-denied and strips query params", () => {
  const env = runCallback({ search: "?error=access_denied&state=abc" });
  assert.deepEqual(env.replacedStates, [{ state: null, title: "", url: "/auth/callback/" }]);
  assert.equal(env.elements.get("checking").hidden, true);
  assert.deepEqual(visibleErrors(env.elements), ["error-denied"]);
  assert.equal(env.fetchCalls.length, 0);
  assert.deepEqual(env.tracked, [{ event: "check_error", props: { reason: "denied" } }]);
});

test("callback.js: other OAuth errors show #error-internal", () => {
  const env = runCallback({ search: "?error=redirect_uri_mismatch" });
  assert.equal(env.elements.get("checking").hidden, true);
  assert.deepEqual(visibleErrors(env.elements), ["error-internal"]);
  assert.equal(env.fetchCalls.length, 0);
  assert.deepEqual(env.tracked, [{ event: "check_error", props: { reason: "internal" } }]);
});

test("callback.js: missing code or state shows #error-state", () => {
  for (const search of ["", "?code=onlycode", "?state=onlystate"]) {
    const env = runCallback({ search });
    assert.equal(env.elements.get("checking").hidden, true);
    assert.deepEqual(visibleErrors(env.elements), ["error-state"]);
    assert.equal(env.fetchCalls.length, 0);
    assert.deepEqual(env.tracked, [{ event: "check_error", props: { reason: "state" } }]);
  }
});

test("callback.js: POST /api/private failure with X-Error-Reason=exchange shows #error-exchange", async () => {
  const env = runCallback({
    search: "?code=gh_code&state=csrf_state",
    fetchImpl: () =>
      Promise.resolve({
        ok: false,
        status: 502,
        headers: new Headers({ "X-Error-Reason": "exchange" }),
      }),
  });
  await flushMicrotasks();
  assert.equal(env.fetchCalls.length, 1);
  assert.equal(env.fetchCalls[0].url, "/api/private");
  assert.equal(env.fetchCalls[0].opts.method, "POST");
  assert.equal(env.fetchCalls[0].opts.credentials, "same-origin");
  assert.equal(env.fetchCalls[0].opts.body.get("code"), "gh_code");
  assert.equal(env.fetchCalls[0].opts.body.get("state"), "csrf_state");
  assert.equal(env.elements.get("checking").hidden, true);
  assert.deepEqual(visibleErrors(env.elements), ["error-exchange"]);
  assert.deepEqual(env.tracked, [{ event: "check_error", props: { reason: "exchange" } }]);
});

test("callback.js: POST /api/private 504 without header shows #error-timeout", async () => {
  const env = runCallback({
    search: "?code=c&state=s",
    fetchImpl: () =>
      Promise.resolve({
        ok: false,
        status: 504,
        headers: new Headers(),
      }),
  });
  await flushMicrotasks();
  assert.equal(env.elements.get("checking").hidden, true);
  assert.deepEqual(visibleErrors(env.elements), ["error-timeout"]);
  assert.deepEqual(env.tracked, [{ event: "check_error", props: { reason: "timeout" } }]);
});

test("callback.js: POST /api/private unknown X-Error-Reason falls back to #error-internal", async () => {
  const env = runCallback({
    search: "?code=c&state=s",
    fetchImpl: () =>
      Promise.resolve({
        ok: false,
        status: 500,
        headers: new Headers({ "X-Error-Reason": "unrecognized_reason" }),
      }),
  });
  await flushMicrotasks();
  assert.deepEqual(visibleErrors(env.elements), ["error-internal"]);
});

test("callback.js: network failure during fetch or body read shows #error-network", async () => {
  const env1 = runCallback({
    search: "?code=c&state=s",
    fetchImpl: () => Promise.reject(new TypeError("Failed to fetch")),
  });
  await flushMicrotasks();
  assert.equal(env1.elements.get("checking").hidden, true);
  assert.deepEqual(visibleErrors(env1.elements), ["error-network"]);

  const env2 = runCallback({
    search: "?code=c&state=s",
    fetchImpl: () =>
      Promise.resolve({
        ok: true,
        status: 200,
        headers: new Headers(),
        text: () => Promise.reject(new Error("stream aborted")),
      }),
  });
  await flushMicrotasks();
  assert.deepEqual(visibleErrors(env2.elements), ["error-network"]);
});

test("callback.js: waits for DOMContentLoaded when loading and renders HTML on 200", async () => {
  const env = runCallback({
    search: "?code=ok_code&state=ok_state",
    readyState: "loading",
    fetchImpl: () =>
      Promise.resolve({
        ok: true,
        status: 200,
        headers: new Headers(),
        text: () => Promise.resolve('<section data-report="1">Report</section>'),
      }),
  });
  assert.equal(env.fetchCalls.length, 0);
  env.fireDOMContentLoaded();
  await flushMicrotasks();
  assert.equal(env.fetchCalls.length, 1);
  assert.equal(env.elements.get("checking").hidden, true);
  assert.equal(env.elements.get("result").innerHTML, '<section data-report="1">Report</section>');
  assert.deepEqual(visibleErrors(env.elements), []);
  assert.deepEqual(env.tracked, [{ event: "signin_complete", props: undefined }]);
  assert.equal(env.reportViews.length, 1);
  assert.equal(env.fillStarsCalls, 1);
});
