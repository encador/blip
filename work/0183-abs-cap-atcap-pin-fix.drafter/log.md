---
status: done
---
## State
Base: b858e4a0a90a9017a2f146295f9ffd624017f52d
Done: `TestExtractTwoSectionsExactlyAtCap` rewritten at its old name and position to pin the terminator-charged item fit (cap 213 keeps both; cap 212 drops the second with the marker); fixture and measured chunk sizes kept in the comment. The whole gate is green.
Blocked: -
## Work
- read: work/0183-abs-cap-atcap-pin-fix.drafter/job.md - the job
- read: work/0183-abs-cap-atcap-pin-fix.drafter/log.md - the opened log (Base stamped)
- read: work/0182-abs-cap-fix2.writer/log.md - the blocked fix's measured contradiction: 139/138 vs 212, and its two cap measurements
- read: internal/read/extract_test.go:1930-2000 - `TestExtractForJoinChargeBoundary`, the frozen charged-boundary pair (139 keeps both, 138 drops the second)
- read: internal/read/extract_test.go:3230-3310 - the pin to correct and its context
- read: internal/read/extract_test.go:3186-3196 - `twoSectionsAtCapPage`, the fixture kept
- read: internal/read/extract_test.go:2456-2465 - `checkCapBound` (not used: the exact measured chars is pinned instead)
- read: internal/read/extract_test.go:1362-1369 - `forView`, for the mirror test's idiom
- read: internal/read/slug.go:458-475, 529-570 - `assemble` and `capCascade`'s `whole` measure (`joinParts`, terminator charged)
- read: internal/read/slug.go:771-815 - `joinedWidth` (terminator free) and `joinParts` (appends the terminator newline)
- read: go.mod - module path, for the /tmp copy's probe
- changed: internal/read/extract_test.go - rewrote `TestExtractTwoSectionsExactlyAtCap` in place: cap 213 (whole content charged) keeps both unmarked with `chars` 213; cap 212 drops the second whole with `… 1 sections omitted (109 chars)`, `truncated:true`, `chars` 136; fixture, name and position unchanged.
- ran: fixture lint (probe test in a /tmp copy, `read.Extract` on `twoSectionsAtCapPage`) -> outline chunks 101 and 109 at every cap; cap 213: `chars=213`, `truncated=false`, no `…`, both sections present; cap 212: `chars=136`, `truncated=true`, content `"## Alpha Section\n\nAlpha body carries … and closes here.\n\n… 1 sections omitted (109 chars)\n"` (101 + 2 join + 32 marker + 1 terminator = 136, cap 212 + marker). Matches the job's two expectations.
- ran: `go test ./internal/read -run 'TestExtractTwoSectionsExactlyAtCap|TestExtractForJoinChargeBoundary' -count=1 -v` -> both PASS
- ran: mutation check in the /tmp copy, `capCascade`'s `whole` switched to `joinedWidth` (terminator free) -> `TestExtractTwoSectionsExactlyAtCap` fails at `extract_test.go:3309: the charged content exceeds the 212-rune cap: truncated must be true`, and `TestExtractForJoinChargeBoundary` fails as before: the cap-212 assertion pins the charged convention, the cap-213 one does not over-pin it.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, gofmt printed nothing, build and vet clean, every package ok (read, cli, config, egress, instance, runtime, search, state).
