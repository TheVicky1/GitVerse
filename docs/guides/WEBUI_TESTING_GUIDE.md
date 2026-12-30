# WebUI JavaScript Testing Guide

GitVerse tests its frontend scripts with Node.js's built-in test runner (`node:test`) and `node:vm` fake DOM harnesses. No npm install, no Playwright, and no browser are needed: the real files from `internal/webui/static/` run inside an isolated VM context, and each test provides only the DOM and browser APIs that the script touches.

---

## Prerequisites

- **Node.js 20 or newer** (for `node:test`, `node:vm`, and the pattern support used by `node --test`).
- No `package.json` dependencies are required for these tests.

---

## 1. Running the Tests

From the repository root:

```bash
node --test internal/webui/jstest/*.test.mjs
```

On Windows PowerShell or `cmd.exe`, quote the glob so Node expands it:

```powershell
node --test "internal/webui/jstest/*.test.mjs"
```

The same suite runs from:

- `make test` — Go tests (`go test -v -race ./...`) followed by `node --test "internal/webui/jstest/*.test.mjs"`.
- `scripts/verify-all.sh` and `scripts/verify-all.ps1` — `go vet`, `go test`, `go run ./cmd/gendocs -check`, and the JS tests.

To run one file only:

```bash
node --test internal/webui/jstest/explore.test.mjs
```

---

## 2. Test Files and What They Cover

All test files live in `internal/webui/jstest/` and use `node:test` plus `node:assert/strict`.

| File | Scripts and inputs under test | What it verifies |
| :--- | :--- | :--- |
| `app.test.mjs` | `internal/webui/static/app.js` and `theme.js` | Theme storage and the theme button, the menu button and Escape handling, the `/` lookup shortcut, form submission state, star count fetching and caching (`[data-stars]`), `star_click` consent tracking, and copying the Markdown summary and README snippet. |
| `callback.test.mjs` | `internal/webui/static/callback.js` | OAuth callback states: `access_denied`, missing `code`/`state`, `POST /api/private` failures mapped from `X-Error-Reason` (exchange, timeout, unknown, network), `DOMContentLoaded` deferral, and rendering the returned HTML on success. |
| `explore.test.mjs` | `internal/webui/static/app.js` plus the generated `site/achievements/index.html` | Explore search and category filters: no-JS fallback, case-insensitive search over names, slugs and descriptions, combining category and search, empty/literal searches, clearing, and pages without filters. |
| `vercel-routes.test.mjs` | `vercel.json` | The `/api/markdown` route regex and `Accept: text/markdown` routing, cache headers, and `X-Robots-Tag: noindex` coverage. It uses JavaScript's `RegExp` because the route source uses PCRE lookahead that Go's `regexp` cannot evaluate. |

---

## 3. How the Fake DOM Harness Works

Each test file loads the real script text with `fs.readFileSync` and runs it with `vm.runInContext` (or `vm.runInNewContext`). The context receives a small set of globals: `document`, `window` (set to itself so `window.window === window`), `localStorage`, `sessionStorage`, `location`, `history`, `navigator`, `URL`, `URLSearchParams`, `fetch`, and the built-ins the script reads as bare globals (`Array`, `Number`, `String`).

The harness is intentionally minimal. It implements only the selectors and methods that `app.js`, `theme.js`, and `callback.js` actually call, for example `getElementById`, `querySelector`, `querySelectorAll`, `addEventListener`, `dispatchEvent`, `getAttribute`/`setAttribute`, `classList.contains`, `hidden`, `textContent`, `innerHTML`, and `appendChild`.

### Example: Running `app.js` in a VM Context

```javascript
import { test } from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import fs from "node:fs";

const staticDir = new URL("../static/", import.meta.url);
const APP_JS = fs.readFileSync(new URL("app.js", staticDir), "utf8");

function fakeStorage(initial = {}) {
  const data = { ...initial };
  return {
    getItem: (key) => (key in data ? data[key] : null),
    setItem: (key, value) => { data[key] = String(value); },
    removeItem: (key) => { delete data[key]; },
  };
}

test("runs app.js against a fake document", () => {
  const doc = {
    readyState: "complete",
    documentElement: { classList: { add() {}, contains: () => false } },
    addEventListener() {},
    getElementById: () => null,
    querySelector: () => null,
    querySelectorAll: () => [],
  };
  const win = {
    document: doc,
    localStorage: fakeStorage(),
    sessionStorage: fakeStorage(),
    location: { origin: "https://example.test", pathname: "/", search: "" },
    navigator: {},
    matchMedia: () => ({ matches: false, addEventListener() {} }),
    URL,
    Array,
    Number,
    String,
  };
  win.window = win;

  const ctx = vm.createContext(win);
  vm.runInContext(APP_JS, ctx, { filename: "app.js" });

  assert.equal(win.document, doc);
});
```

Start from the existing helpers in `app.test.mjs` (`buildPage`, `sandbox`, `fakeFetch`, `loadApp`), `callback.test.mjs` (`runCallback`), and `explore.test.mjs` (`load`) instead of writing a new harness from scratch.

### Mocking `localStorage` and `sessionStorage`

Use a plain object with `getItem`, `setItem`, and `removeItem`. To test defensive code, pass a storage object that throws from `getItem` or `setItem`; `app.test.mjs` does this to confirm a blocked or full storage backend does not break the page.

### Mocking `fetch`

Provide a stub on the VM context. Return only the fields the script reads, typically `{ ok, status, json: async () => body, text: async () => body }`, or reject the promise for network failures. Record calls in an array so tests can assert the URL, `credentials`, `referrerPolicy`, or request body. `callback.test.mjs` uses the same pattern with a `fetchImpl` parameter passed to `runCallback`.

### Mocking analytics

`app.js` calls `gtag` and `window.gha.track` / `reportView` / `fillStars` when present. Pass recording stubs such as `gha: { track(event, props) { tracked.push({ event, props }); }, ... }` and assert that events fire only with consent.

---

## 4. Async Tests and Microtasks

Scripts attach `fetch(...).then(...)` handlers, so assertions on DOM updates must wait for pending microtasks. Existing tests use:

```javascript
const settle = () => new Promise((resolve) => setImmediate(resolve));
await settle();
```

Use `async` test functions when the script performs asynchronous work, and flush once after triggering the action before asserting.

---

## 5. Keeping `internal/webui/static/` and `site/` in Sync

`site/` is generated output. `cmd/gendocs` embeds `internal/webui/static/` through `//go:embed templates/*.html static/*` and copies the listed assets (`style.css`, `theme.js`, `app.js`, `callback.js`, images, and fonts) to `site/` alongside the generated HTML pages.

1. Edit the source file under `internal/webui/static/` (or `internal/webui/templates/`), not the copy under `site/`.
2. Regenerate the site and derived files:

   ```bash
   go run ./cmd/gendocs
   ```

3. Confirm the generated tree is current:

   ```bash
   go run ./cmd/gendocs -check
   ```

4. Re-run the JS tests. Tests such as `explore.test.mjs` read `site/achievements/index.html`, so stale generated output can make them fail or test the wrong markup.

`make gendocs` is a shortcut for `go run ./cmd/gendocs`.

---

## 6. Adding a New Test

1. Open the matching file in `internal/webui/jstest/` (or create `<feature>.test.mjs` there).
2. Import `test` from `node:test`, `assert` from `node:assert/strict`, and `vm` and `fs` as needed.
3. Read the script from `../static/` with `new URL(..., import.meta.url)` so paths work from any working directory.
4. Run the new test file, then the full JS suite, and run `go run ./cmd/gendocs -check` if you changed templates or static assets.

---

## 7. Troubleshooting

| Symptom | Cause and fix |
| :--- | :--- |
| `document.getElementById is not a function` | The fake document lacks a method the script calls. Add only the method the script uses and keep its return type consistent with the real DOM. |
| Test asserts before the DOM changes | The script updates the DOM in a promise callback. `await settle()` before asserting. |
| `localStorage is not defined` | Add the storage mock to the VM context; scripts read bare globals as well as `window.*`. |
| `explore.test.mjs` fails after a template change | `site/achievements/index.html` is stale. Run `go run ./cmd/gendocs`. |
| Pattern does not expand in PowerShell | Quote it: `node --test "internal/webui/jstest/*.test.mjs"`. |
