# Read GitVerse pages as Markdown

Request a static GitVerse page with `Accept: text/markdown` to get the Markdown
version of the same page. The homepage, achievement catalog, individual
achievement pages, methodology, and about page all have Markdown versions.
Without that header the page opens normally in a browser.

## Fetch a page

```bash
curl -fsSL -H 'Accept: text/markdown' \
  https://mygitverse.vercel.app/achievements/pull-shark/
```

Use `-I` to inspect headers without downloading the body:

```bash
curl -fsSI -H 'Accept: text/markdown' https://mygitverse.vercel.app/methodology/
```

For a Markdown response, expect `Content-Type: text/markdown; charset=utf-8`.
`Vary: Accept` tells caches to distinguish Markdown and HTML requests. Both
formats are generated from the same catalog, so the Markdown source includes
the same achievement facts as the HTML page.

## Discover more pages

Start at [llms.txt](https://mygitverse.vercel.app/llms.txt) for stable links to
the catalog, methodology, and individual achievements. Fetch that text file
directly, then request each linked page with the Markdown header. An unknown
page returns a Markdown 404 with links back to `llms.txt` and the sitemap. Use
`curl -i` when you want to inspect that response.

## Routes that keep their original format

The Markdown route skips file paths and the `/api/*`, `/auth/*`, and
`/result` routes. Keep requesting API data as JSON and use the browser for
sign-in and personalized result pages. The Markdown versions describe the
public catalog and require no account or token.

The route is defined in [`vercel.json`](../../vercel.json). The
[`api/markdown` handler](../../api/markdown/index.go) delegates to the
[`web.Markdown` implementation](../../web/markdown.go).
