---
status: done
---
## State
Base: bd2e96c90681849d7429c2cd4c255bb919b2a628
Done: one pin appended to internal/cli/doctor_test.go; scratch measured the gap (preflight returns nil on 200 `{"results":[1,"x"]}`, search.Do returns unreachable on the same body, and today's full `doctor --probe` exits 0 with both enabled engines ok:true results:2 and 2 per-engine probe requests recorded) and the guarded behaviour (guard target `[]rawResult`: exit 5, problems [{search.unavailable}], engines [], zero probe requests), so every assertion is satisfiable; the pin fails for its intended reason (exit 0, want 5); build/vet/gofmt clean, every pre-existing doctor test green.
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0118-preflight-entry-shape-pin.drafter/job.md (full)
- read: /home/pi.guest/dev/blip/work/0118-preflight-entry-shape-pin.drafter/log.md (the scaffold)
- read: /home/pi.guest/dev/blip/work/0117-preflight-shape-review.reviewer/log.md (finding 1 and uncovered case 1 this pin transcribes)
- read: /home/pi.guest/dev/blip/work/0115-preflight-shape-pin.drafter/job.md and log.md (the job this pin's idiom and scratch report follow)
- read: /home/pi.guest/dev/blip/internal/search/instance.go (full: today's `Preflight` with the `[]json.RawMessage` decode, `Probe`, `Config`, `transportMessage`)
- read: /home/pi.guest/dev/blip/internal/search/search.go (full: `resultsValue`, `usableResults`, `rawResult`, `Do`'s probe-then-`[]rawResult` decode)
- read: /home/pi.guest/dev/blip/internal/cli/doctor_test.go (head/helpers 1-140, probe fixtures+helpers 700-940, the preflight cases 11-13 1210-1330, the job 0115 pin + tail 1482-1542)
- read: /home/pi.guest/dev/blip/internal/testutil/testutil.go (function index: `Start`, `Respond`, `SearchBody`, `Fill`, `ConfigBody`, `RespondHealthz`, `RespondConfig`, `Requests`)
- read: /home/pi.guest/dev/blip/go.mod (module path, Go and dependency versions)
- read: /tmp/0115/measure/measure_test.go (the prior scratch measurement idiom reused here)
- changed: internal/cli/doctor_test.go - appended the job 0118 section header, the case comment and one pin (`TestDoctorProbePreflightWrongShapeEntries`) after job 0115's pin; no existing case, helper or comment touched.
- changed: /tmp/0118/measure/measure_test.go - scratch measurement only (module copy of the repo's `internal/` with no repo test copies).
- changed: /tmp/0118/internal/search/instance.go - scratch-only guard (the preflight's decode target changed from `[]json.RawMessage` to `[]rawResult`) for the satisfiability measurement; the repo's `Preflight` is untouched.
- ran: `cd /tmp/0118 && go test ./measure/ -run TestGap -count=1 -v` -> the gap, see below.
- ran: `cd /tmp/0118 && go test ./measure/ -run TestSatisfiable -count=1 -v` (after the scratch guard) -> the guarded behaviour, see below.
- ran: `gofmt -l .` -> no output (clean)
- ran: `go vet ./...` -> clean
- ran: `go build ./...` -> clean
- ran: `go test ./internal/cli/ -count=1 -run TestDoctorProbePreflight -v` -> Forbidden, ServerError, UnusableBody, WrongShapeResults pass; `TestDoctorProbePreflightWrongShapeEntries` fails: "doctor --probe with wrongly-shaped preflight results entries: exit code 0, want 5" (the intended reason)
- ran: `go test ./internal/cli/ -count=1` -> FAIL only `TestDoctorProbePreflightWrongShapeEntries`
- ran: `go test ./internal/cli/ -count=1 -skip TestDoctorProbePreflightWrongShapeEntries` -> ok (every pre-existing cli test green)
- ran: `go test ./internal/cli/ -count=1 -run TestDoctor -skip TestDoctorProbePreflightWrongShapeEntries -v` -> 40 top-level doctor runs, all PASS (the 39 pre-existing doctor_test.go functions plus `TestDoctorWithoutURLExits4WithHint` from cli_test.go)
- ran: `go test ./... -count=1` -> FAIL only internal/cli, only the new pin; build/testutil no test files; config, egress, read, search, state ok

## Measured facts (/tmp/0118, real pipeline)
Fixture: module copy of the repo's `internal/` under /tmp/0118 (repo `go.mod`/`go.sum`, every `*_test.go` removed), a `/tmp/0118/measure/measure_test.go` driving `search.Preflight`, `search.Do` and the real `cli.Run`, and the job's `respondDoctorPaths` shape written out locally: `/healthz` 200, the measured three-engine `/config` (`testutil.ConfigBody("2026.11.5", true, false, [google enabled, duckduckgo enabled, wikipedia disabled])`), and every other path answering 200 `{"results":[1,"x"]}`.

- The gap, preflight and Do: `search.Preflight` against 200 `{"results":[1,"x"]}` returns **nil** — the `[]json.RawMessage` decode accepts any JSON entries, so the body passes; its single request is `/search?format=json&q=blip-doctor` (no engines param). `search.Do` on the same body returns **`unreachable`** (`*search.Error` Kind `"unreachable"`, envelope nil) — the `[]rawResult` decode rejects the entries. The inconsistency the finding names is reproduced one level down.
- The gap, today's full run (`doctor --probe --url <fake>`): exit **0** and stdout `{"ok":true,...,"version":"2026.11.5","limiter":true,"public_instance":false,"problems":[],"engines":[{"name":"google","enabled":true,"ok":true,"results":2,"error":null,"latency_ms":0},{"name":"duckduckgo","enabled":true,"ok":true,"results":2,"error":null,"latency_ms":0}]}` — the preflight passes, the engine probes run and succeed on that same body (`Probe` counts the two raw entries), so `engines` is populated and `problems` is `[]`. stderr empty. The recording is **5 requests**: `/healthz`, `/config`, the preflight `/search?format=json&q=blip-doctor`, then `/search?engines=google&...` and `/search?engines=duckduckgo&...` — **2 per-engine probe requests**, i.e. the current guard does not abort before probes. This is the pin's intended failure.
- Satisfiability, the same scratch run with the guard's target changed to `[]rawResult` in the scratch copy of `Preflight` (scratch only, the repo fix is the next job's): `search.Preflight` returns `unreachable`; `doctor --probe` now exits **5** with stdout `{"ok":false,"url":"<fake>","source":"flag","reachable":true,"instance":null,"version":"2026.11.5","limiter":true,"public_instance":false,"problems":[{"code":"search.unavailable","message":"unreachable"}],"engines":[]}` — problems exactly `[{code:"search.unavailable"}]`, `engines` present as `[]`, the three scalar keys present, stderr empty, and the recording is **3 requests** (`/healthz`, `/config`, the preflight) with **0 per-engine probe requests** (measured with `doctorProbeRecorded`'s own filter: `/search` requests carrying an `engines` param). Every assertion the pin makes is satisfied by the guarded behaviour; no fixture fact contradicts the case line, so no block.

## Case -> test-function map
- Case 1 (preflight 200 with wrongly-shaped results entries) -> `TestDoctorProbePreflightWrongShapeEntries` (internal/cli/doctor_test.go, appended after job 0115's pin)

## Per-pin observed behaviour against today's tree
- Case 1: **fails as intended** — `doctor --probe with wrongly-shaped preflight results entries: exit code 0, want 5`. The current `search.Preflight` decodes the raw results value into `[]json.RawMessage`, so `{"results":[1,"x"]}` passes, the per-engine probes run and succeed (results:2 each), and the payload is exit 0 / problems [] / engines populated. Guarded behaviour measured in scratch satisfies the whole pin.
- Pin sits in the existing idiom: `respondDoctorPaths` + `respondDoctorSearch(200, `{"results":[1,"x"]}`)` + `doctorProbeConfigBody()`, reusing `decodeDoctorProbePayload`, `wantOneDoctorProbeProblem`, `wantDoctorProbeEnginesEmpty`, `wantDoctorProbeScalarKeys`, `doctorProbeRecorded`; no new helper, no existing line touched.

No assertion was adjusted to fit the pipeline; nothing outside `internal/cli/doctor_test.go` (plus `/tmp/0118/` scratch) was written. The scratch `/tmp/0118/` module is left in place as the measurement record; no git command was run.
