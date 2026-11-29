---
status: done
---
## State
Base: c5dcbc2168b89d82dfa9d17d0bc7ceba5dc132a8
Done: All five frozen cases pass (`TestHostlessResultsEmptyEnvelope`, `TestHostlessResultDroppedAmongGood`, `TestDropDoesNotConsumeLimit`, `TestResultKeySetExactlySix`, `TestEnvelopeShapeAndKeys`); full project gate green; acceptance grep clean in production files.
Blocked: -
## Work
- read: work/0213-search-envelope-sixkeys.writer/job.md - the job
- read: work/0213-search-envelope-sixkeys.writer/log.md - the stamped log
- read: internal/search/sanitise.go - today's code, the drop and the seven→six key mapping
- read: internal/search/search.go - today's code, `Result`/`rawResult` and the limit loop
- read: internal/search/search_test.go:1-190 and :1330-1477 - frozen cases and the key-set assertion (sections of a job-named file, not extra scope)
- read: DESIGN.md:175-210 - frozen §6 envelope, the six keys and the pre-limit drop rule
- read: work/0173-m8-defects.architect/job.md - task 6's contract (grep for "Task 6")
- changed: internal/search/search.go - deleted `Result.Score` and `rawResult.Score` (upstream `score` is now dropped by not decoding it), comment seven→six keys with array position as rank; filter loop skips results failing the url predicate before the limit slice, leaving the pre-built non-nil empty slice when all are dropped
- changed: internal/search/sanitise.go - added `usableResultURL` (net/url.Parse: scheme http/https and non-empty `Hostname()`), dropped the `Score` mapping, comment seven→six keys and the drop rule
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, every package ok, gofmt printed nothing
- ran: `go test ./internal/search/ -count=1 -run 'TestHostlessResultsEmptyEnvelope|TestHostlessResultDroppedAmongGood|TestDropDoesNotConsumeLimit|TestResultKeySetExactlySix|TestEnvelopeShapeAndKeys' -v` -> all five PASS, package ok (baseline before the change: all five FAIL)
- ran: `grep -rn 'Score' internal/search/` -> three hits, all in the frozen `search_test.go` fixtures (`testutil.Result.Score`, a fixture helper's field, not the search struct); no hit in any production file
