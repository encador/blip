---
status: done
---
## State
Base: e6c59dca9cdbda870054e819d0c17460b6da468e
Done: `search.Preflight` now unmarshals the raw `results` value into a list after the `resultsValue` probe and folds a failure into `KindUnreachable`; the doc comment no longer claims the probe alone is the usability check. One file changed (`internal/search/instance.go`), nothing else touched. The full project gate is green, the frozen pin `TestDoctorProbePreflightWrongShapeResults` included.
Blocked: -
## Work
- read: work/0116-preflight-shape-guard.writer/job.md - the task, its one-file scope and its acceptance.
- read: work/0116-preflight-shape-guard.writer/log.md - the scaffold, to fill its sections in place.
- read: work/0091-m5-doctor.architect/job.md - the contract behind the job: DESIGN §8's preflight line and the `search.unavailable` / `engines: []` abort ordering that the pin asserts.
- read: internal/search/instance.go - `Preflight` as shipped (probe only) and the file-local idioms the change had to sit in.
- read: internal/search/search.go - `resultsValue`, `usableResults` and `search.Do`'s results decode: the two M2 steps the preflight now matches (the suggested `[]json.RawMessage` target is also the shape `Probe` already decodes to in this file).
- read: internal/cli/doctor_test.go (lines around 1521-1541, via grep) - the frozen pin `TestDoctorProbePreflightWrongShapeResults`: exit 5, one `search.unavailable` problem, `engines: []`, zero probe requests recorded.
- read: internal/cli/doctor.go (grep for `Preflight`, beyond the job's Read list) - forced by wanting to confirm the call site really turns the pin's want into `search.unavailable` with no probes: any `Preflight` error other than `KindFormatRefused` becomes `codeSearchUnavailable` and the else-branch (the probe loop) is skipped. The change needs nothing there.
- changed: internal/search/instance.go - `Preflight` keeps the `resultsValue` probe, then `json.Unmarshal(resultsRaw, &results)` into `[]json.RawMessage` with a failure returning `&Error{Kind: KindUnreachable}`, matching `search.Do`'s results decode; the `Preflight` doc comment now says usability is the probe plus the unmarshal (and that the entries are neither capped nor inspected). `search.Do`, `Config`, `Probe`, `Healthz`, the constants and every other pin untouched.
- ran: `go build ./...` -> ok (no output)
- ran: `go vet ./...` -> ok (no output)
- ran: `gofmt -l .` -> ok (no output, no unformatted file)
- ran: `go test ./... -count=1` -> green: blip/build/testutil no test files; cli ok 0.049s, config ok, egress ok, read ok, search ok 1.548s, state ok
- ran: `go test ./internal/cli -run 'TestDoctorProbePreflight' -count=1 -v` -> PASS for all four preflight pins, `WrongShapeResults` included (`--- PASS: TestDoctorProbePreflightWrongShapeResults (0.00s)`), i.e. cases 11-13 stayed green.
