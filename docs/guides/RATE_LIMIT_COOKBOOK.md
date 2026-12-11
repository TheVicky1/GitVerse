# GitHub API Rate Limit & Header Cookbook

This cookbook explains the GitHub REST quotas GitVerse works within, how to read the
rate-limit headers, and the patterns GitVerse uses when a quota is exhausted. For the
short policy summary see [Rate Limits & Quotas](../RATE_LIMITS.md); for token setup see
[Environment Variables](../ENV_VARS.md) and the
[Troubleshooting Runbook](../TROUBLESHOOTING.md).

## 1. Published REST quotas

| Client | Ceiling | Scope |
| --- | --- | --- |
| Anonymous requests | 60 requests/hour | per IP address |
| Authenticated user | 5,000 requests/hour | per account |
| GitHub Apps / Enterprise | separate quotas | per app installation or enterprise |

GitVerse runs anonymously by default and accepts an optional `GH_TOKEN` for the higher
authenticated ceiling. Search endpoints have their own, tighter ceiling, so a small
number of searches can consume the budget quickly.

## 2. Response headers

Every REST response carries the current window state:

| Header | Meaning |
| --- | --- |
| `X-RateLimit-Limit` | Requests allowed in the current window |
| `X-RateLimit-Remaining` | Requests left in the current window |
| `X-RateLimit-Reset` | UTC epoch **seconds** when the window resets |
| `X-RateLimit-Used` | Requests already used in the current window |
| `X-RateLimit-Resource` | The quota bucket the response counted against |

A `403` or `429` response means a quota was hit. GitHub may also return a
`Retry-After` header or a `message` body for a secondary rate limit; when it does,
honour that delay rather than retrying immediately.

## 3. Inspecting the quota

Provide the token through the environment so it is never written to disk or the
command line history in plain text:

```bash
curl -sS \
  -H "Authorization: Bearer $GH_TOKEN" \
  -H "Accept: application/vnd.github+json" \
  https://api.github.com/rate_limit
```

The `resources.core` and `resources.search` objects report the remaining requests for
the two buckets GitVerse uses most.

## 4. How GitVerse stays within the quota

These are the patterns actually used in the codebase:

- **Public HTML rather than REST for achievement detail.** Badge detail is read from
  the public fragment at `/users/<user>/achievements/<slug>/detail`
  (`internal/official/official.go`), which does not spend a REST request.
- **Client-side caching.** The repository star count is fetched once per visit and
  kept in `sessionStorage` so navigation does not re-request it
  (`internal/webui/static/app.js`); a local `/api/stars` endpoint is the fallback.
- **Graceful degradation.** The anonymous counter treats `403` and `429` as
  `ErrRateLimited` and tells the user to run `gh auth login`
  (`internal/counters/counters.go`). On `ErrRateLimited`, the error is surfaced
  in the badge's notes with no computed progress floor (`Standing` remains
  empty), retaining only the official tier when GitHub's profile supplies one.

## 5. Backoff recipe for clients

GitVerse currently **stops** on a rate-limit response rather than retrying in a loop.
Clients that must keep working can use this bounded pattern, which honours the server
delay and never hammers the API:

```bash
api_get() { # $1 = API path
  local path="$1" attempt headers body code remaining reset now delay
  for attempt in 1 2 3; do
    headers=$(mktemp)
    body=$(mktemp)
    if ! code=$(curl -sS -o "$body" -D "$headers" -w '%{http_code}' \
      -H "Authorization: Bearer $GH_TOKEN" \
      -H "Accept: application/vnd.github+json" \
      "https://api.github.com/$path"); then
      rm -f "$headers" "$body"; return 1
    fi
    if [ "$code" = "200" ]; then
      cat "$body"; rm -f "$headers" "$body"; return 0
    fi
    remaining=$(awk 'tolower($1)=="x-ratelimit-remaining:" {print $2}' "$headers" | tr -d '\r')
    delay=$(awk 'tolower($1)=="retry-after:" {print $2}' "$headers" | tr -d '\r')
    if [ "$code" = "403" ] && [ "$remaining" != "0" ] && [ -z "$delay" ]; then
      cat "$body" >&2; rm -f "$headers" "$body"; return 1
    fi
    if [ "$code" != "403" ] && [ "$code" != "429" ]; then
      rm -f "$headers" "$body"; return 1
    fi
    if [ "$attempt" -eq 3 ]; then
      rm -f "$headers" "$body"; return 1
    fi
    if [ -z "$delay" ]; then
      reset=$(awk 'tolower($1)=="x-ratelimit-reset:" {print $2}' "$headers" | tr -d '\r')
      now=$(date +%s)
      if [ "$remaining" = "0" ] && [ -n "$reset" ] && [ "$reset" -gt "$now" ]; then
        delay=$((reset - now))
      else
        delay=$((10 * (1 << (attempt - 1))))
      fi
    fi
    rm -f "$headers" "$body"
    sleep "$delay"
  done
  return 1
}
```

After the final attempt the caller should surface the failure and use cached data;
it must not keep retrying.

## See also

- [Rate Limits & Quotas](../RATE_LIMITS.md)
- [Troubleshooting Runbook](../TROUBLESHOOTING.md)
- [Environment Variables](../ENV_VARS.md)
