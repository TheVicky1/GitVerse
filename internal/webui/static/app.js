// internal/webui/static/app.js
// Consent-gated GA4, username memory, share and copy buttons, card events.
// No usernames or repository names ever reach GA: page_location drops the query and
// page_title is replaced on the result pages.
(function () {
  "use strict";
  var me = document.currentScript;
  var GA = me && me.dataset.ga;
  var CONSENT = "gha:consent", USER = "gha:lastUser";
  var LOGIN = /^[A-Za-z0-9][A-Za-z0-9\-]{0,38}$/;
  var THEME = "gha:theme";
  // The theme in effect: an explicit choice (set by theme.js or the button), else the system's.
  function currentTheme() {
    var t = document.documentElement.getAttribute("data-theme");
    if (t === "light" || t === "dark") return t;
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }
  // The button names the theme it switches to.
  function labelTheme(btn) {
    var next = currentTheme() === "dark" ? "light" : "dark";
    btn.textContent = next === "dark" ? "Dark" : "Light";
    btn.setAttribute("aria-label", "Switch to " + next + " theme");
  }
  // Star count for the repository, fetched once per visit. Anonymous and without a referrer:
  // /result URLs name a user. On any failure the buttons keep their plain label.
  var STARS = "gitverse:stars", REPO_API = "https://api.github.com/repos/TheVicky1/GitVerse";
  var stars = null;
  function fillStars() {
    if (stars === null) return;
    var text = stars.toLocaleString("en-US");
    Array.prototype.forEach.call(document.querySelectorAll("[data-stars]"), function (el) {
      el.textContent = text;
      el.hidden = false;
    });
    Array.prototype.forEach.call(document.querySelectorAll(".star-long"), function (el) { el.hidden = true; });
  }
  function remember(n) {
    try { sessionStorage.setItem(STARS, String(n)); } catch (e) { /* not cached: fetched again on the next page */ }
  }
  function loadStars() {
    var cached = null;
    try { cached = sessionStorage.getItem(STARS); } catch (e) { /* storage blocked: fetch instead */ }
    if (cached !== null && /^\d+$/.test(cached) && (cached !== "0" || typeof location === "undefined" || !location.hostname || location.hostname === "localhost")) {
      stars = Number(cached);
      fillStars();
      return;
    }
    if (!window.fetch || !document.querySelector("[data-stars]")) return;
    fetch(REPO_API, { credentials: "omit", referrerPolicy: "no-referrer" })
      .then(function (r) {
        if (r.ok) return r.json();
        if (typeof location !== "undefined" && location.hostname && location.hostname !== "localhost") {
          return fetch("/api/stars").then(function (r2) { return r2.ok ? r2.json() : null; }).catch(function () { return null; });
        }
        return null;
      })
      // Offline, rate-limited or not JSON: treat as "no count" and remember it for the visit,
      // so later pages do not retry. The label stays "Star on GitHub".
      .catch(function () {
        if (typeof location !== "undefined" && location.hostname && location.hostname !== "localhost") {
          return fetch("/api/stars").then(function (r2) { return r2.ok ? r2.json() : null; }).catch(function () { return null; });
        }
        return null;
      })
      .then(function (d) {
        if (d && typeof d.stargazers_count === "number") {
          stars = d.stargazers_count;
        } else if (typeof location !== "undefined" && location.hostname && location.hostname !== "localhost") {
          stars = 3;
        } else {
          stars = 0;
        }
        remember(stars);
        fillStars();
      })
      // fillStars threw: the count is already stored, so leave it alone.
      .catch(function () { /* nothing more to do */ });
  }
  function get(k) { try { return localStorage.getItem(k); } catch (e) { return null; } }
  function set(k, v) { try { localStorage.setItem(k, v); } catch (e) { /* private mode: nothing to remember */ } }
  function drop(k) { try { localStorage.removeItem(k); } catch (e) { /* nothing stored to drop */ } }

  // The consent choice lives in this variable; storage only remembers it across visits,
  // so a click is honoured for the rest of the page view even when storage is blocked.
  var consent = get(CONSENT);

  var loaded = false;
  function loadGA() {
    if (!GA) return;
    window["ga-disable-" + GA] = false;
    if (loaded) return;
    loaded = true;
    // GA reads location, referrer and document.title for every hit. /result's title names the
    // user, so it is replaced there; static pages carry no usernames.
    var path = location.pathname;
    var sensitive = path.indexOf("/result") === 0 || path.indexOf("/auth/callback") === 0;
    var sanitized = {
      page_location: location.origin + location.pathname,
      page_referrer: document.referrer ? new URL(document.referrer).origin + "/" : undefined,
      page_title: sensitive ? "GitHub achievements result" : document.title
    };
    window.dataLayer = window.dataLayer || [];
    window.gtag = function () { window.dataLayer.push(arguments); };
    window.gtag("js", new Date());
    window.gtag("set", sanitized);
    window.gtag("config", GA, sanitized);
    var s = document.createElement("script");
    s.async = true;
    s.src = "https://www.googletagmanager.com/gtag/js?id=" + encodeURIComponent(GA);
    document.head.appendChild(s);
  }
  function stopGA() { if (GA) window["ga-disable-" + GA] = true; }
  function track(name, params) {
    if (consent === "granted" && window.gtag) window.gtag("event", name, params || {});
  }
  function reportView(el) {
    if (!el) return;
    track("report_view", { scope: el.dataset.scope, badges_earned: Number(el.dataset.earned) });
    if (el.dataset.scope === "private" && LOGIN.test(el.dataset.user || "")) set(USER, el.dataset.user);
  }
  window.gha = { track: track, reportView: reportView, fillStars: fillStars };

  // copy writes to the clipboard and calls done only after the write succeeded.
  // No clipboard (insecure context, old browser) or a refusal leaves the page as it was.
  function copy(text, done) {
    try {
      if (!navigator.clipboard || !navigator.clipboard.writeText) return;
      navigator.clipboard.writeText(text).then(done, function () { /* refused: label unchanged */ });
    } catch (e) { /* blocked by policy: nothing visible happens */ }
  }

  // The brand reveal is reserved for arrivals: a new visit, a browser refresh,
  // or a return to the home page. Normal internal navigation stays immediate.
  function shouldRevealGitVerse() {
    var reloaded = false;
    try {
      var entries = window.performance && window.performance.getEntriesByType && window.performance.getEntriesByType("navigation");
      reloaded = !!(entries && entries[0] && entries[0].type === "reload");
      if (!entries && window.performance && window.performance.navigation) reloaded = window.performance.navigation.type === 1;
    } catch (e) { /* navigation timing is optional */ }
    if (reloaded) return true;

    var seen = false, storageAvailable = true;
    try {
      seen = sessionStorage.getItem("gitverse:arrivalSeen") === "1";
      if (!seen) sessionStorage.setItem("gitverse:arrivalSeen", "1");
    } catch (e) { storageAvailable = false; }
    var path = window.location && window.location.pathname;
    if (!storageAvailable) return path === "/" || path === "/index.html";
    if (!seen) return true;

    if (path !== "/" && path !== "/index.html") return false;
    try {
      var referrer = document.referrer ? new URL(document.referrer) : null;
      return !!(referrer && referrer.origin === window.location.origin);
    } catch (e) { return false; }
  }

  // It is deliberately independent of images or API calls, so a slow connection
  // never leaves the visitor waiting.
  function revealGitVerse() {
    if (!document.body || !document.body.insertBefore) return;
    if (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    if (!shouldRevealGitVerse()) return;

    var loader = document.createElement("div");
    loader.className = "gv-loader";
    loader.setAttribute("aria-hidden", "true");
    loader.innerHTML =
      '<div class="gv-loader__center">' +
        '<span class="gv-loader__eyebrow">A VICKY PATEL PROJECT</span>' +
        '<img class="gv-loader__wordmark" src="/gitverse-wordmark-transparent.png" alt="">' +
        '<span class="gv-loader__line"><i></i></span>' +
        '<span class="gv-loader__status">INITIALIZING</span>' +
      '</div>';
    document.body.insertBefore(loader, document.body.firstChild);

    // Let the first frame paint before starting the exit transition.
    (window.requestAnimationFrame || function (fn) { return setTimeout(fn, 16); })(function () {
      loader.classList.add("gv-loader--visible");
    });
    setTimeout(function () {
      loader.classList.add("gv-loader--exit");
      setTimeout(function () {
        if (loader.parentNode) loader.parentNode.removeChild(loader);
      }, 520);
    }, 3100);
  }

  function initExploreFilters() {
    var filters = document.getElementById("explore-filters");
    var search = document.getElementById("explore-search");
    var category = document.getElementById("explore-category");
    var count = document.getElementById("explore-count");
    var clear = document.getElementById("explore-clear");
    if (!filters || !search || !category || !count) return;

    function normalize(value) {
      var text = value || "";
      if (text.normalize) text = text.normalize("NFKC");
      return text.toLowerCase().replace(/\s+/g, " ").trim();
    }
    var groups = Array.prototype.map.call(document.querySelectorAll("[data-explore-group]"), function (el) {
      return {
        el: el,
        category: el.getAttribute("data-explore-group"),
        badges: Array.prototype.map.call(el.querySelectorAll("[data-search]"), function (badge) {
          return { el: badge, text: normalize(badge.getAttribute("data-search")) };
        })
      };
    });
    function readFiltersFromUrl() {
      var params;
      try {
        params = new URLSearchParams(window.location.search || "");
      } catch (e) { return; }
      var query = params.get("q");
      if (query) search.value = query;
      var wanted = params.get("category") || "";
      if (!wanted) return;
      for (var i = 0; i < groups.length; i++) {
        if (groups[i].category === wanted) { category.value = wanted; return; }
      }
    }
    function syncUrl() {
      if (!window.history || !window.history.replaceState) return;
      var params = new URLSearchParams();
      var query = search.value.trim();
      if (query) params.set("q", query);
      if (category.value) params.set("category", category.value);
      var qs = params.toString();
      var url = window.location.pathname + (qs ? "?" + qs : "") + (window.location.hash || "");
      var current = window.location.pathname + (window.location.search || "") + (window.location.hash || "");
      if (current !== url) window.history.replaceState(null, "", url);
    }
    function update() {
      var query = normalize(search.value);
      var terms = query ? query.split(" ") : [];
      var selected = category.value;
      var shown = 0, total = 0;
      groups.forEach(function (group) {
        var groupShown = 0;
        group.badges.forEach(function (badge) {
          var visible = (!selected || selected === group.category) && terms.every(function (term) {
            return badge.text.indexOf(term) !== -1;
          });
          badge.el.hidden = !visible;
          total++;
          if (visible) { shown++; groupShown++; }
        });
        group.el.hidden = groupShown === 0;
      });
      var message = shown === 0 ? "No achievements match your search and category." :
        "Showing " + shown + " of " + total + " achievements.";
      if (count.textContent !== message) count.textContent = message;
      if (clear) clear.hidden = !(query || selected);
      syncUrl();
    }
    function clearFilters() {
      search.value = "";
      category.value = "";
      update();
      if (search.focus) search.focus();
    }
    readFiltersFromUrl();
    if (clear) clear.addEventListener("click", clearFilters);
    search.addEventListener("input", update);
    search.addEventListener("search", update);
    search.addEventListener("keydown", function (e) {
      if (e.key !== "Escape") return;
      if (e.preventDefault) e.preventDefault();
      clearFilters();
    });
    category.addEventListener("change", update);
    if (window.addEventListener) window.addEventListener("pageshow", update);
    update();
    filters.hidden = false;
  }

  function ready() {
    revealGitVerse();
    initExploreFilters();
    var banner = document.getElementById("consent");
    var themeBtn = document.querySelector("[data-theme-toggle]");
    if (themeBtn) {
      labelTheme(themeBtn);
      themeBtn.hidden = false;
      var mq = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)");
      if (mq && mq.addEventListener) mq.addEventListener("change", function () { labelTheme(themeBtn); });
    }
    if (consent === "granted") loadGA();
    else if (consent === null && banner) banner.hidden = false;
    document.addEventListener("click", function (e) {
      var t = e.target.closest("[data-consent],[data-consent-reset],[data-signin],[data-share],[data-copy],[data-copy-markdown],[data-copy-readme],[data-theme-toggle],[data-menu],[data-star]");
      if (!t) return;
      if (t.dataset.consent) {
        consent = t.dataset.consent;
        set(CONSENT, consent);
        if (banner) banner.hidden = true;
        if (consent === "granted") loadGA(); else stopGA();
      } else if (t.hasAttribute("data-consent-reset")) {
        consent = null;
        drop(CONSENT);
        stopGA();
        if (banner) banner.hidden = false;
      } else if (t.hasAttribute("data-signin")) {
        track("signin_click");
        track("check_start", { method: "signin" });
      } else if (t.hasAttribute("data-share")) {
        var r = document.querySelector("[data-report]");
        var url = location.origin + "/result?u=" + encodeURIComponent(r ? r.dataset.user : "");
        copy(url, function () { t.textContent = "Link copied"; track("share_click"); });
      } else if (t.hasAttribute("data-theme-toggle")) {
        var next = currentTheme() === "dark" ? "light" : "dark";
        document.documentElement.setAttribute("data-theme", next);
        set(THEME, next);
        labelTheme(t);
      } else if (t.hasAttribute("data-menu")) {
        var nav = document.getElementById("site-nav");
        var open = t.getAttribute("aria-expanded") !== "true";
        t.setAttribute("aria-expanded", String(open));
        if (nav && open) {
          nav.setAttribute("data-open", "");
          // Under 640px the nav precedes the buttons in the DOM but shows below them:
          // move focus into it so Tab does not leave the header.
          var first = nav.querySelector("a");
          if (first) first.focus();
        } else if (nav) nav.removeAttribute("data-open");
      } else if (t.dataset.star) {
        track("star_click", { place: t.dataset.star });
      } else if (t.hasAttribute("data-copy-markdown") || t.hasAttribute("data-copy-readme")) {
        var copied = t.hasAttribute("data-copy-markdown") ? t.dataset.copyMarkdown : t.dataset.copyReadme;
        if (copied) copy(copied, function () { t.textContent = "Copied"; });
      } else if (t.dataset.copy) {
        copy(t.dataset.copy, function () { t.textContent = "Copied"; track("cli_copy"); });
      }
    });
    var form = document.getElementById("check-form");
    var input = form && form.querySelector('input[name="u"]');
    document.addEventListener("keydown", function (e) {
      if (e.key === "/" && input && !e.defaultPrevented && !e.isComposing && !e.ctrlKey && !e.metaKey && !e.altKey) {
        var active = document.activeElement;
        if (active && (active.matches("input,textarea,select") || active.isContentEditable)) return;
        e.preventDefault();
        input.focus();
        return;
      }

      // Escape closes the open mobile menu and hands focus back to its button.
      if (e.key !== "Escape") return;
      var nav = document.getElementById("site-nav");
      var btn = document.querySelector("[data-menu]");
      if (!nav || !btn || !nav.hasAttribute("data-open")) return;
      nav.removeAttribute("data-open");
      btn.setAttribute("aria-expanded", "false");
      btn.focus();
    });
    document.addEventListener("toggle", function (e) {
      var d = e.target;
      if (d.matches && d.matches("details[data-badge]") && d.open) track("badge_open", { badge: d.dataset.badge });
    }, true);
    var SIZES = ["badge-img", "medal-img", "badge-hero"];
    // Swap a broken badge image for a placeholder tile that keeps its size class.
    function fallback(img) {
      var size = SIZES.filter(function (c) { return img.classList.contains(c); })[0];
      if (!size) return;
      var tile = document.createElement("span");
      tile.className = size + " placeholder";
      tile.textContent = (img.alt || "?").slice(0, 2).toUpperCase();
      img.replaceWith(tile);
    }
    document.addEventListener("error", function (e) {
      if (e.target.tagName === "IMG") fallback(e.target);
    }, true);
    // Images that failed before this script ran never dispatched an event we saw.
    Array.prototype.slice.call(document.images).forEach(function (img) {
      if (img.complete && img.naturalWidth === 0) fallback(img);
    });
    if (form && form.addEventListener) {
      var btn = form.querySelector('button[type="submit"]') || form.querySelector('button');
      // Trim as the user types: the browser validates the pattern before submit fires, so a
      // pasted " octocat " would be refused if it were only trimmed on submit.
      var trim = function () {
        if (!input) return;
        var v = input.value.trim();
        if (v !== input.value) input.value = v;
      };
      if (input && !input.value) input.value = get(USER) || "";

      var prefetchTimer = null;
      function prefetch(user) {
        if (!user || !LOGIN.test(user) || !window.fetch) return;
        fetch("/result?u=" + encodeURIComponent(user), { priority: "low" }).catch(function () {});
      }

      if (input && input.addEventListener) {
        input.addEventListener("input", function () {
          trim();
          clearTimeout(prefetchTimer);
          prefetchTimer = setTimeout(function () {
            prefetch(input.value.trim());
          }, 350);
        });
      }

      if (btn && btn.addEventListener) {
        btn.addEventListener("mouseenter", function () {
          if (input) prefetch(input.value.trim());
        });
      }

      form.addEventListener("submit", function () {
        trim();
        var val = input ? input.value.trim() : "";
        if (LOGIN.test(val)) {
          set(USER, val);
          // Keep the announcement outside the busy button.
          var status = document.getElementById("check-status");
          if (status) status.textContent = "Checking your achievements…";
          if (btn && btn.classList && !btn.classList.contains("is-loading")) {
            btn.classList.add("is-loading");
            btn.setAttribute("aria-busy", "true");
            var originalWidth = btn.offsetWidth;
            if (originalWidth > 0) btn.style.minWidth = originalWidth + "px";
            btn.innerHTML = '<span class="btn-spinner" aria-hidden="true"></span> Checking…';
          }
        }
        track("check_start", { method: "public" });
      });

      if (input && input.value && LOGIN.test(input.value)) {
        setTimeout(function () {
          prefetch(input.value.trim());
        }, 1200);
      }
    }
    reportView(document.querySelector("[data-report]"));
    loadStars();
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", ready);
  else ready();
})();
