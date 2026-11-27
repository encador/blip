---
status: done
---
## State
Base: f7d9bbea4f7bf5fd5032662381bc31e0df0976b9
Done: `Preflight`'s results decode now targets `[]rawResult` (search.Do's own results decode, same package, no import change), so an entry-level type error such as `{"results":[1,"x"]}` fails the preflight as `KindUnreachable` exactly as `search.Do` fails it; the step comment and the `Preflight` doc comment now state the reuse, the discard of the decoded list and that nothing is capped or sanitised. `search.Do`, `Config`, `Probe`, `Healthz`, every constant and every existing pin untouched, no test file touched. Project gate green and tree clean: both frozen pins PASS (`TestDoctorProbePreflightWrongShapeResults`, `TestDoctorProbePreflightWrongShapeEntries`), 41 top-level `TestDoctor*` runs all green.
Blocked: -
## Work
- read: work/0119-preflight-entry-shape-fix.writer/job.md (full)
- read: work/0119-preflight-entry-shape-fix.writer/log.md (the scaffold)
- read: work/0117-preflight-shape-review.reviewer/log.md (the accepted finding: the `[]json.RawMessage` target does not match `search.Do`'s `[]rawResult` decode; entry-level type errors pass the preflight)
- read: work/0118-preflight-entry-shape-pin.drafter/log.md (the measured gap and the measured satisfied behaviour with the target changed to `[]rawResult`: exit 5, problems [{search.unavailable}], engines [], zero probe requests)
- read: internal/search/instance.go (full: `Preflight`, its doc comment and the `[]json.RawMessage` step, plus `Probe`, `Config`, `Healthz`, `instanceGet` to confirm nothing else needed to move)
- read: internal/search/search.go (full: `Do`'s results probe + `var results []rawResult` decode as `KindUnreachable`, and `rawResult` itself — the type the preflight must mirror)
- read: internal/cli/doctor_test.go (the two frozen pins and their case comments, lines 1521-1587, via grep -n -A; no other part of the file needed)
- changed: internal/search/instance.go - `Preflight`'s unmarshal target changed from `[]json.RawMessage` to `[]rawResult` so the preflight rejects the bodies `search.Do` rejects (entry-level type errors -> `KindUnreachable`, kind and placement unchanged); the step's comment and the `Preflight` doc comment rewritten so their claims are true: `search.Do`'s results steps reused verbatim, the decoded list discarded, no cap and no sanitising.
- ran: `go build ./...` -> clean (no output)
- ran: `go vet ./...` -> clean (no output)
- ran: `gofmt -l .` -> no output (clean)
- ran: `go test ./... -count=1` -> ok cli, config, egress, read, search, state; `[no test files]` for ., internal/build, internal/testutil; exit 0
- ran: `go test ./internal/cli/ -count=1 -run 'TestDoctorProbePreflightWrongShape' -v` -> PASS `TestDoctorProbePreflightWrongShapeResults`, PASS `TestDoctorProbePreflightWrongShapeEntries` (the second was red against the previous tree; it is green now, the first stayed green)
- ran: `go test ./internal/cli/ -count=1 -run 'TestDoctor' -v` -> 41 top-level `TestDoctor*` runs, `ok` (no FAIL)

## Notes
- `encoding/json` stays imported for `map[string]json.RawMessage` (Config), `usableEngines` and `Probe`'s raw struct, so no import line changed.
- No contradiction with either frozen pin's `want`: the entry-wrong pin wants exit 5 / `search.unavailable` / empty engines / no probe requests, which is exactly what the unchanged `KindUnreachable` branch produces; the wrong-shape-results pin (`{"results":5}`) is unaffected because `[]rawResult` rejects a number too.
- No git command was run; no path outside `internal/search/instance.go` and this log was written.
