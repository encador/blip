---
status: done
---
## State
Done: both review-0066 points fixed against `## Done when`: `TestExtractLinksMalformedHrefKept` is green, the five review pins around it stay green, the full suite is green, and `go build ./... && go vet ./... && gofmt -l .` is clean. `internal/read/views.go` needed no change (`linksPayload` consumes `extraction.links` unchanged; cap weights still text+url).
Blocked: -
## Work
- read: `work/0067-fix-review-0066.worker/job.md` (frozen instructions).
- read: `internal/read/extract_test.go` - the frozen case `TestExtractLinksMalformedHrefKept` (wants `{sale, http://example.org/50%-off}` and `{deal, /deal%2}` in document order) plus the green pins `linksFilterPage` (fragment/mailto/empty-text dropped), `linksNavPage` (nav/footer around the article excluded) and the cap/base cases.
- read: `internal/read/extract.go` - `articleLinks`, `articleLink`, `collapseSpace`; the comment at the collector (~line 145) was the second accepted finding.
- read: `internal/read/views.go` - `linksPayload`, to confirm the fix is upstream of it and nothing there changes.
- read: `DESIGN.md` §7 (links bullet, ~line 272) and `DECISIONS.md` 2026-11-25 - the verbatim-href rule: an href that cannot be parsed or resolved is emitted as written, cap weights text+url.
- changed: `internal/read/extract.go` - `articleLink` now emits a raw-parse-failure href as written (`URL: raw`, no `ResolveReference`), instead of returning `false`; the skip list is preserved by extracting the scheme prefix from the raw string with the new `rawScheme` helper, so an unparseable non-http(s) scheme is still dropped and only a scheme-less (relative) or http(s) href is kept verbatim. `httpScheme` factored out so the parsed and raw paths share one case-folded check.
- changed: `internal/read/extract.go` - the `articleLinks` comment corrected: the article node is the main-content region readability extracted (nav/footer *around* it never arrive, per the frozen `linksNavPage` case; readability drops footer/aside from the article but not nav, so in-article markup is content by definition). No behaviour change there.
- ran: `go test ./internal/read/ -run 'TestExtractLinks' -count=1 -v` -> before the fix: `--- FAIL: TestExtractLinksMalformedHrefKept ... links [], want both malformed-href anchors kept`; after: all 9 `TestExtractLinks*` cases PASS.
- ran: `go build ./... && go vet ./... && echo "gofmt:[$(gofmt -l .)]" && go test ./... -count=1` -> build and vet silent, `gofmt:[]`, all packages ok (cli, config, egress, read, search, state), no failures.
