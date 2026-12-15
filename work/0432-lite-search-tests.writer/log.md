---
status: done
---
## State
Base: 24f69bb7172611c54e2e4d5eaddee2ec7b539e3b
Done: Replaced `internal/search/search_test.go` and added the three reduced Lite fixtures. The suite is local-only and table-driven: wire headers/HTTP2/SNI/q, organic parsing and wrappers, text/caps, emptiness, statuses/redirects, body read/cap/cancellation, TLS, and ambient-proxy traps. `gofmt` is clean. Baseline measured on a scratch copy of the pre-cutover source (legacy red, no compile error) and checked green against a scratch contract-shaped reference. No source edits, no commits.
Blocked: -
## Work
- read: `work/0432-lite-search-tests.writer/job.md`; `work/0430-ddg-lite.architect/job.md` (Task 1 case table and parser rules).
- read: `internal/search/search.go`, `internal/search/search_test.go` (old suite; first part plus function list), `internal/search/sanitise.go`, `internal/egress/site.go`, `internal/egress/egress.go`.
- read: `/home/pi.guest/plans/blip/fixtures/{README.md,lite-organic.html,lite-challenge.html}`. Listed the fixture directory only; did not open the raw `no-results.html` saved body.
- read: `internal/testutil/testutil.go` (beyond `## Read`: confirm the old fake SearXNG surface the replaced suite used); `internal/search/instance.go` (beyond `## Read`: map the old search package surface that the scratch baseline must still compile).
- read: `DESIGN.md` §§6 and 11, `PLAN.md` M23, relevant `DECISIONS.md` M23 entries, `Taskfile.yml` (beyond `## Read`: confirm the frozen challenge/empty/wire rules, milestone state, and gate stages).
- read: `work/0431-ddg-lite-cutover.runner/{job.md,log.md}` (beyond `## Read`: confirm the cutover had not landed at Base, so the real repo cannot compile the new seam yet).
- read: Go 1.27 `httptest/server.go` via `go doc`/grep (confirm `EnableHTTP2`, custom certificate and NextProtos behaviour for the local h2 server).
- scratch: `/tmp/0432/{urlcheck.go,esc.go,inspect.go}` probes for `net/url` whitespace handling, `html.EscapeString`, and `x/net/html` attribute text; `/tmp/0432/repo` legacy baseline copy; `/tmp/0432/ref` contract-shaped reference copy.
- changed: `internal/search/search_test.go` - replaced the SearXNG/instance suite with local Lite behavioral pins; test transport derives from `newDirectTransport` and only remaps `lite.duckduckgo.com:443` plus trusted roots.
- changed: `internal/search/testdata/lite-organic.html` - reduced measured organic shape, two wrapped results with own snippets and display-url/separator rows.
- changed: `internal/search/testdata/lite-challenge.html` - reduced measured challenge shape with `form#challenge-form` and `.anomaly-modal__modal`.
- changed: `internal/search/testdata/lite-empty.html` - reduced saved-shape empty page with `.no-results__message`, `h1` phrase and placeholder query in nested `strong`; no forms/tokens.
- ran: `gofmt -w internal/search/search_test.go` -> formatted; `gofmt -l internal/search/search_test.go` -> empty.
- ran: `go vet ./internal/search` and `task check` in the repo -> fail only at `search_test.go:144: undefined: newDirectTransport` (Base has no `do`/`newDirectTransport`/`Snippet`); build stage passed, vet stage stopped, no test binary and no network. Evidence: `/tmp/0432/taskcheck.log`.
- ran: scratch baseline `/tmp/0432/repo` - copied Base, added only a scratch unused `Snippet` field and a scratch `do(...transport)` split over the unchanged legacy request/policy/decode path. `go test ./internal/search -count=1 -v` -> compile OK, 31-32 subtest FAIL / 26-27 PASS across 9 top-level tests (run-to-run variation only in the during-read cancellation case). Red reasons are legacy behavior, not compile: old `/search?...format=json` + JSON decode vs Lite HTML (wire/organic/emptiness), `format_refused` on 403, `external_bang` on a foreign redirect, `unreachable` on malformed `%zz` Location, 202 challenge parsed as JSON failure, and no empty-success envelope. Relative/same-host redirects, 429/500, body read failure, TLS, and cancellation can stay green where the legacy kind already matches. The during-read cancellation case was not a stable legacy red: it passed in one run and returned `invalid_response` in another.
- ran: scratch reference `/tmp/0432/ref` - a contract-shaped `do`/parser used only to measure the fixtures. `go test ./internal/search -count=1` -> `ok`; `go test -race` -> `ok`; `go vet` -> `ok`. This exposed one fixture dependency: `net/url` accepts and escapes a literal space in a URL path, so the invalid-destination pin checks the raw href's whitespace/control explicitly.
- ran: no live DuckDuckGo request, pool access, old state, runtime/container, install, or nonlocal HTTP/TLS traffic.
