---
agent: reviewer
files: []
---

## Why

Search layer only; the patch includes the replacement tests and reduced fixtures. Search uses the existing Chrome headers and standard TLS/HTTP2, exactly one GET to `https://lite.duckduckgo.com/lite/?q=...`, fixed HTTPS origin on 443, local checked addresses, no ambient proxy, cookies, redirects, retries, paging, or runtime configuration. Connect/DNS budget 1 s, request 30 s, decoded cap 8 MiB. Verify the use of one native `ClientConn.RoundTrip` (not pooled retry or redirect processing), including cancellation and resource cleanup. Any 3xx is `unexpected_redirect` even if its Location URL cannot parse; all other non-200 is `http_error`. Report status only. Failures before headers or on cancellation/deadline are `unreachable`; other body errors, unknown 200 layout or only unusable results are `invalid_response`; overflow is `too_large`.

Observed organic structure: `a.result-link` in a result row, optional `td.result-snippet` in the following row, display URL/separator rows not results. Keep the first ten usable links, no snippet borrowing. Only /l/ with uddg on apex, www or Lite DDG (including scheme-relative and Lite-root-relative) gets locally unwrapped once. Final HTTP(S) URL has a host, no userinfo or literal whitespace/control, at most 4096 runes. Decode visible text once, remove controls and ANSI, cap title/snippet independently at 500 runes. For 200, structural challenge (`form#challenge-form` or `.anomaly-modal__modal`) wins with exact message `DuckDuckGo Lite returned a challenge page`. Otherwise empty success needs zero organic candidates and a visible `.no-results__message` with case-sensitive normalized prefix `No results found for` followed by nonblank text. Ignore outside text, comments, scripts/styles, hidden content and form values. Visible title/snippet mentioning the phrase is still a result. The saved fixture retains only reduced container, h1, and nested strong with placeholder; its HTTP 200 is local, not a claim about original capture.

Measured candidate: package cases for HTTP2 and verified TLS, wrappers/caps/emptiness/challenge partitions, malformed Location, HTTP/1 short body, closed response, decoded overflow, and cancellation both before headers and during monitored flow-controlled consumption passed. Local built artifact mapped the fixed origin through a private namespace (no external route): H2 wire and exact JSON, status diagnostics, and non-public name resolution/invalid TLS refusals passed, full stall ended at 30.01 s and zero trap connections across 26 requests. Review source behavior and sufficient pins; ordinary network timing in the tests is bounded. The patch has large obsolete legacy-test deletions; use the final named test to judge replacement coverage after reading the patch.

## Do

Review `24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6` against the settled rules in this job.

Acceptance (context only): `task check; local-only committed binary acceptance`


## Read

- `/tmp/pi-reviewer-0433-gjviy0cc/diff.patch` - patch
- `internal/search/search.go` - source at review head
- `internal/search/lite.go` - source at review head
- `internal/search/sanitise.go` - source at review head
- `internal/search/search_test.go` - source at review head
- `internal/search/testdata/lite-empty.html` - source at review head
- `internal/search/testdata/lite-organic.html` - source at review head
- `internal/search/testdata/lite-challenge.html` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
