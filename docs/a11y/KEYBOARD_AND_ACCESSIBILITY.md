# Keyboard Navigation & Accessibility

GitVerse is a static, semantic-HTML-first site: navigation and badge pages work without
a client-side framework, and the small amount of JavaScript only adds progressive
enhancements. This document describes the accessibility behaviour contributors should
preserve. The short policy summary is in
[Accessibility & WCAG Compliance](../ACCESSIBILITY.md).

## 1. Accessibility philosophy

- Semantic HTML carries the structure; JavaScript never replaces the primary content.
- Interactive controls are real buttons and links, so `Tab`, `Shift+Tab`, `Enter` and
  `Space` work without custom key handlers.
- The shipped theme uses the Dark Aurora palette with at least a 4.5:1 contrast ratio
  for text, matching WCAG 2.1 AA.

## 2. Keyboard navigation patterns

### Sequential navigation

`Tab` / `Shift+Tab` move through the header, the username form, and then the
achievement cards in DOM order. Each card is an ordinary link, so `Enter` opens it.

### Mobile menu

- The menu button toggles `aria-expanded` between `true` and `false`.
- Opening the menu focuses the first link inside `#site-nav`, so `Tab` continues inside
  the menu instead of leaving the header.
- Pressing `Escape` while the menu is open closes it, restores `aria-expanded="false"`
  and returns focus to the menu button.

These behaviours are implemented in `internal/webui/static/app.js`.

### Theme toggle

The theme button updates both its visible text and its `aria-label` ("Switch to dark
theme" / "Switch to light theme") so assistive technology always announces the action
the button will perform, not the current state.

### Forms and status messages

- The lookup form uses `id="check-form"` and a GET submission, so the result is a
  normal, linkable page.
- The lookup form announces a valid submission in a polite status region outside
  the busy button. Server-rendered validation errors keep `role="alert"`.
- The sign-in callback shares one `role="status" aria-live="polite"` region for
  progress and errors. Only the report is marked busy while the check runs.

## 3. Colour contrast and dark theme

Text contrast is held at or above 4.5:1 in both themes. Because themes are applied via
the `data-theme` attribute on the root element, any new colour token should be checked
against both the light and dark palettes before merging.

## 4. Screen reader experience

- Each rendered page contains exactly one `<h1>`; supporting headings descend in order.
- Breadcrumbs are wrapped in `<nav class="crumbs" aria-label="Breadcrumb">`.
- Badge images carry descriptive `alt` text (for example, "Pull Shark gold badge"), and
  generated SVGs use `role="img"` with `aria-labelledby` pointing at their title.
- If a badge image fails to load, it is replaced by a same-size text tile built from
  the image's `alt` text, so the information is not lost.

## Verification checklist for documentation changes

1. Every referenced selector or attribute (`#check-form`, `#site-nav`, `[data-menu]`,
   `aria-expanded`, `aria-label`, `role="alert"`, `aria-live`, `Breadcrumb`) exists in
   the templates or `internal/webui/static/app.js`.
2. Markdown links resolve relative to this file.
3. `git diff --check` reports no whitespace errors.

## See also

- [Accessibility & WCAG Compliance](../ACCESSIBILITY.md)
- [Design System](../DESIGN_SYSTEM.md)
- [Community & Contribution Guide](../COMMUNITY.md)
