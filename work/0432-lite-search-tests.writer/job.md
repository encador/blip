---
agent: writer
mode: tests
files:
  - internal/search/search_test.go
  - internal/search/testdata/lite-empty.html
  - internal/search/testdata/lite-organic.html
  - internal/search/testdata/lite-challenge.html
---

## Why

Freeze the search package's direct Lite wire, result, emptiness, and failure behavior. No live provider traffic, pool access, old state or runtime. Only local HTTPS.

## Do

Replace the old engine/instance tests with table-driven behavioral pins. The new source will expose `do(ctx context.Context, query string, transport http.RoundTripper) (*Envelope, error)` and `newDirectTransport() *http.Transport` within package search. `Do(ctx, query)` calls `do` with a fresh direct transport. Adjust only a test-created transport's DialContext to map the fixed dial authority to an httptest server (no fallback), and its TLS roots to trust a generated cert for lite.duckduckgo.com. Use HTTP/2 here, with normal name checks. Assert Chrome navigation headers, host and TLS SNI, Go gzip, no Referer/cookie, one GET /lite/ with only literal q, no follow-up. Include a real HTTP/1.1 truncated body where useful. Error type retains `Kind`, `Status` and `Reason`; exact challenge string in Reason (other Reasons need not be exact). `Envelope` has Query and Results; `Result` has Title, URL, Snippet, Truncated. No alternate production endpoint.

Freeze local cases in job 0430 Task 1's table for organic parsing, text/caps, emptiness, redirects (including parse-invalid Location `%zz`), statuses, body read failures, decoded cap, cancellation before headers and during read, untrusted cert and wrong TLS name, and ignored HTTP(S)_PROXY/ALL_PROXY traps. Keep fixture bodies reduced; use saved shape with placeholder in strong (do not open/copy the raw saved body); other fixtures can be short inline cases or reduced reconstructions. Mixed table cases must distinguish fewer-than-ten, ignored hidden/script/style/comments/forms, all bad candidates, challenge precedence with both organic and empty, foreign wrapper untouched, and allowed wrappers including relative, scheme-relative and all three names. Try to keep this compact. Runner covers CLI flags/stdin, real artifact origin guard/TLS, and install separately.

For baseline use a scratch Go overlay, if practical, with the old search entrypoint split to accept the test transport (unchanged legacy request/policy, decoding and status mapping) and `Snippet` as an unused field to compile. Red: actual legacy behavior diverges, not a compile error. Existing matching error kinds can be green. If unable to run all without source, leave tests and report exact limitation rather than letting any test dial externally. Runner will measure the full local fixture pipeline before final pinning.

## Read

- `work/0430-ddg-lite.architect/job.md`: Task 1 case table and parser rules.
- `internal/search/{search,search_test,sanitise}.go`, `internal/egress/{site,egress}.go`.
- `/home/pi.guest/plans/blip/fixtures/{README.md,lite-organic.html,lite-challenge.html}`: reduced structures only.

## Done when

Test files are formatted, behavior cases covered, and baseline facts/limits in the writer log. No source edits and no commits.

## Stop if

A fixture requires nonlocal egress, wider write scope or changed expectations.
