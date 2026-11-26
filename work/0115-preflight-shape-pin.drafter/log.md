---
status: done
---
## State
Base: 75b0bffd891009c7c5b2d2b3e7ae3ff15b514bda
Done: one pin appended to internal/cli/doctor_test.go; scratch measured the gap (preflight returns nil on 200 `{"results":5}`, the run probes and each probe fails its own unmarshal, problems []) and the guarded behaviour (exit 5, problems [{search.unavailable}], engines [], zero probe requests), so every assertion is satisfiable; the pin fails for its intended reason (problems = [], want exactly one entry); build/vet/gofmt clean, all 38 pre-existing doctor test functions and every other package green.
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0115-preflight-shape-pin.drafter/job.md
- read: /home/pi.guest/dev/blip/work/0115-preflight-shape-pin.drafter/log.md
- read: /home/pi.guest/dev/blip/work/0091-m5-doctor.architect/job.md (full: task 3, phase 0, stop rules)
- read: /home/pi.guest/dev/blip/internal/search/instance.go (full: `Preflight`, `Probe`, `Config`, `transportMessage`)
- read: /home/pi.guest/dev/blip/internal/cli/doctor_test.go (full, in two reads: cases 1-19 + job 0105/0109/0112 sections and the probe helpers)
- read: /home/pi.guest/dev/blip/internal/search/search.go (`resultsValue`, `usableResults` and `Do`'s probe-then-unmarshal steps, lines 125-240)
- read: /home/pi.guest/dev/blip/work/0109-doctor-probe-tests.drafter/job.md (the `--probe` case list this pin sits beside; the scratch-module idiom)
- read: /home/pi.guest/dev/blip/work/0112-doctor-probe-pins.drafter/log.md (the prior scratch report/format reused here)
- read: /home/pi.guest/dev/blip/internal/cli/doctor.go (full: `runDoctor`'s probe path, `doctorProbeSet`, exit switch)
- read: /home/pi.guest/dev/blip/internal/testutil/testutil.go (head + function index: `Start`, `Respond`, `RespondSearch`, `RespondConfig`, `RespondHealthz`, `Requests`, `ConfigBody`, `SearchBody`, `Fill`, `Engine`)
- read: /home/pi.guest/dev/blip/internal/cli/cli.go (`Run` signature, lines 90-120)
- read: /home/pi.guest/dev/blip/internal/cli/cli_test.go (`runCLI`, `decodeErr`)
- read: /home/pi.guest/dev/blip/internal/cli/config_test.go (`isolateConfigEnv`)
- read: /home/pi.guest/dev/blip/DESIGN.md §8 (lines 320-400: the problem-code registry, the preflight "body unusable as a search response under M2's results-key rules" line, the abort-before-probes rule, exits)
- read: /home/pi.guest/dev/blip/go.mod, /tmp/0115/go.mod, /tmp/0115/measure/measure_test.go (own scratch)
- changed: internal/cli/doctor_test.go - appended the job 0115 section header and one pin (`TestDoctorProbePreflightWrongShapeResults`); no existing case, helper or comment touched, nothing above the append edited.
- changed: /tmp/0115/measure/measure_test.go - scratch measurement only (module copy of the repo's `internal/` with no repo test copies).
- changed: /tmp/0115/internal/search/instance.go - scratch-only guard (unmarshal the raw results value into a list, failure -> `KindUnreachable`) for the satisfiability measurement; the repo's `Preflight` is untouched.
- ran: `cd /tmp/0115 && go test ./measure/ -run TestGap -count=1 -v` -> the gap, see below.
- ran: `cd /tmp/0115 && go test ./measure/ -run TestSatisfiable -count=1 -v` (after the scratch guard) -> the guarded behaviour, see below.
- ran: `gofmt -l .` -> no output (clean)
- ran: `go build ./...` -> clean
- ran: `go vet ./...` -> clean
- ran: `go test ./internal/cli/ -count=1` -> only `TestDoctorProbePreflightWrongShapeResults` fails: "problems = [], want exactly one entry" (the intended reason)
- ran: `go test ./internal/cli/ -count=1 -skip TestDoctorProbePreflightWrongShapeResults` -> ok (every pre-existing cli test green, including the 38 pre-existing doctor test functions / 47 pins)
- ran: `go test ./internal/cli/ -count=1 -run TestDoctor -skip TestDoctorProbePreflightWrongShapeResults` -> ok
- ran: `go test ./... -count=1` -> FAIL only internal/cli, only the new pin; config, egress, read, search, state ok; build/testutil no test files

## Measured facts (/tmp/0115, real pipeline)
Fixture: module copy of the repo's `internal/` under /tmp/0115 (repo `go.mod`/`go.sum`, every `*_test.go` removed), a `/tmp/0115/measure/measure_test.go` driving `search.Preflight` and the real `cli.Run`, and the job's `respondDoctorPaths` shape written out locally: `/healthz` 200, the measured three-engine `/config` (`testutil.ConfigBody("2026.11.5", true, false, [google enabled, duckduckgo enabled, wikipedia disabled])`), and every other path answering 200 `{"results":5}`.

- The gap, preflight alone: `search.Preflight` against 200 `{"results":5}` returns **nil** — the body passes on the `resultsValue` probe alone. The recording is one request, `/search?format=json&q=blip-doctor` (no engines param) — the right preflight shape.
- The gap, today's full run (`doctor --probe --url <fake>`): exit **5** for the wrong reason — `problems` is **[]**, `engines` carries the two enabled engines `google` and `duckduckgo`, each `ok:false, results:0` with error `search: unusable /search response: json: cannot unmarshal number into Go struct field .results of type []jsontext.Value`, so the exit comes from `!enginesOK`, not from a preflight finding. `version`/`limiter`/`public_instance` present ("2026.11.5", true, false), stderr empty. The recording is **5 requests**: `/healthz`, `/config`, the preflight `/search?format=json&q=blip-doctor`, then `/search?engines=google&format=json&q=blip-doctor` and `/search?engines=duckduckgo&format=json&q=blip-doctor` — i.e. the unguarded preflight does **not** abort before probes, exactly the pin's intended failure.
- Satisfiability, the same scratch run with the guard appended to the scratch copy of `Preflight` (unmarshal the raw results value into `[]json.RawMessage`; failure -> `KindUnreachable`): `search.Preflight` returns `unreachable`; `doctor --probe` now exits **5** with stdout `{"ok":false,"url":"<fake>","source":"flag","reachable":true,"instance":null,"version":"2026.11.5","limiter":true,"public_instance":false,"problems":[{"code":"search.unavailable","message":"unreachable"}],"engines":[]}` — problems exactly `[{code:"search.unavailable"}]`, `engines` present as `[]`, the three scalar keys present, stderr empty, and the recording is **3 requests** (`/healthz`, `/config`, the preflight) with **0 per-engine probe requests** (measured with `doctorProbeRecorded`'s own filter: `/search` requests carrying an `engines` param). Every assertion the pin makes is therefore satisfied by the guarded behaviour; no fixture fact contradicts the case line.

## Case -> test-function map
- Case 1 (preflight 200 with a wrongly-shaped results value) -> `TestDoctorProbePreflightWrongShapeResults` (internal/cli/doctor_test.go, appended after job 0112's pin 2)

## Per-pin observed behaviour against today's tree
- Case 1: **fails as intended** — `problems = [], want exactly one entry`. The current `search.Preflight` stops at `resultsValue`, a 200 `{"results":5}` passes, the per-engine probes then run and each carries its own unmarshal error in `engines[].ok/error`, so the payload's `problems` is empty and `engines` is not `[]` (measured exactly as above: exit 5, problems [], two ok:false entries). Guarded behaviour measured in scratch satisfies the whole pin.
- Pin sits in the existing idiom: `respondDoctorPaths` + `respondDoctorSearch(200, `{"results":5}`)` + `doctorProbeConfigBody()`, reusing `decodeDoctorProbePayload`, `wantOneDoctorProbeProblem`, `wantDoctorProbeEnginesEmpty`, `wantDoctorProbeScalarKeys`, `doctorProbeRecorded`; no new helper, no existing line touched.

No assertion was adjusted to fit the pipeline; nothing outside `internal/cli/doctor_test.go` (plus `/tmp/0115/` scratch) was written. The scratch `/tmp/0115/` module is left in place as the measurement record; no git command was run.
