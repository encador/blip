---
status: done
---
## State
Base: eba23949b61915845e8faa10061d5d0d6b4dc783
Done: 18 `--probe` cases appended to internal/cli/doctor_test.go, measured
  through the real pipeline first; file compiles, gofmt/vet/build clean, every
  pre-existing test green, all 18 new cases fail against today's
  `notImplemented` stub for their intended reason (per-case report below).
Blocked: -
## Work
- read: work/0109-doctor-probe-tests.drafter/job.md
- read: work/0109-doctor-probe-tests.drafter/log.md
- read: work/0091-m5-doctor.architect/job.md (task 3 + phase 0)
- read: internal/cli/doctor_test.go (703 lines of pins to append after)
- read: internal/cli/doctor.go (argument rules, the stub, the offline payload struct)
- read: internal/search/instance.go (Config/Probe/Healthz/budgets)
- read: internal/search/search.go (Do, Params, the 403/500/results rules)
- read: internal/testutil/testutil.go (Respond*, ConfigBody, SearchBody, Fill, Requests)
- read: internal/cli/cli_test.go (runCLI, decodeErr)
- read: internal/cli/config_test.go (isolateConfigEnv)
- read: internal/cli/search.go (flag idiom, usages)
- read: DESIGN.md §8 (probe order, selection, payload, exits)
- read: go.mod (scratch module)
- changed: internal/cli/doctor_test.go - imports `net/http` and `strconv`
  (needed by the full-override handler and the per-entry byte-order pin);
  everything below TestDoctorUnreachableWinsOverStateProblem is new. No
  existing case, helper or comment was touched.
- changed: internal/cli/doctor_test.go (300+ appended lines): local
  probe-shaped payload/engine structs, measured fixture constants and
  helpers (`doctorProbeConfigEngines`, `startDoctorProbeFake`,
  `respondDoctorPaths`, `respondDoctorSearch`), raw-key/entry-name/problem/
  recording helpers, then the 18 cases. The offline `doctorPayload` struct
  was not edited.
- ran: scratch module /tmp/0109 (repo go.mod/go.sum + copies of
  internal/{build,config,egress,search,state,testutil}) and
  `go test -run ... -v /tmp/0109` (see "Measured facts")
- ran: `gofmt -l .` -> empty
- ran: `go vet ./...` -> clean
- ran: `go build ./...` -> clean
- ran: `go test ./internal/cli/ -count=1 -run TestDoctorProbe -v` -> 18 FAIL,
  1 PASS (the pre-existing TestDoctorProbeEnginesEmpty), messages below
- ran: `go test ./... -count=1` -> internal/cli FAIL (the 18 new cases only;
  every other cli test and every other package ok). The suite is expected red:
  it pins behaviour the stub does not implement.
- ran: `go run . doctor --probe --url http://127.0.0.1:1` -> exit 2,
  stderr `{"error":{"code":"not_implemented","message":"doctor --probe is not implemented yet"}}`,
  stdout empty. That is the stub behaviour every behavioural case observes.
- ran (disclosure): `git log --oneline -5` once at the start, before remembering
  the role's no-git rule. Read-only, no state changed, no further git command
  was run; it is still a rule violation and is recorded rather than hidden.

## Measured facts (scratch /tmp/0109, real pipeline)

### 1. The `/config` fixture (search.Config against the testutil fake)
`RespondConfig("2026.11.5", true, false, [google:true, duckduckgo:true, wikipedia:false])`

- body: `{"version":"2026.11.5","limiter":{"enabled":true,"botdetection":true},"public_instance":false,...,"engines":[{google,enabled:true,...},{duckduckgo,enabled:true,...},{wikipedia,enabled:false,...}]}`
- decoded `Config.Version = "2026.11.5"`, `Limiter = true` (limiter.enabled),
  `PublicInstance = false`
- `Config.Engines` in /config order: `google/true`, `duckduckgo/true`,
  `wikipedia/false`; all extra upstream keys dropped.
- Chosen fixture values: version `2026.11.5`, limiter `true`, public `false`,
  engines `google` (enabled), `duckduckgo` (enabled), `wikipedia` (disabled).

### 2. The canned `/search` answer
`RespondSearch("blip-doctor", Fill(2), nil)`

- `search.Do(Params{Query:"blip-doctor"})` -> 2 results; recorded
  `/search` with `format=json&q=blip-doctor`, **no `engines` param**
  (`Params["engines"]` absent). This is the preflight shape the cases read.
- `search.Probe(google)` -> recorded `/search` with `q=blip-doctor`,
  `format=json`, `engines=google`; `ok=true results=2 latency_ms=0`.
  Same for `duckduckgo`.
- UA `blip/dev` (measured, not asserted; task 1 owns that pin).

### 3. The unresponsive fixture
Body `SearchBody("blip-doctor", Fill(2), [["duckduckgo","too many requests"]])`

- `Probe(duckduckgo)` -> `ok=false results=2 error="too many requests"`
  (the reason string is passed through verbatim; chosen reason:
  `too many requests`)
- `Probe(google)` -> `ok=true results=2 error=""` (unaffected).

### 4. Zero results
Body `SearchBody("blip-doctor", nil, nil)` -> `Probe(google)` and
`Probe(duckduckgo)` both `ok=true results=0 error=""` (data, not a failure).

### 5. The full-override handler idiom (reused verbatim)
Measured shape:

    s.Respond(func(w http.ResponseWriter, r *http.Request) {
        switch {
        case strings.HasSuffix(r.URL.Path, "/healthz"):
            w.WriteHeader(healthzStatus)
        case strings.HasSuffix(r.URL.Path, "/config"):
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(configStatus)
            w.Write([]byte(configBody))
        default:
            searchAnswer(w, r)
        }
    })

- served all three paths: `Healthz` -> true, `Config` on body
  `{"engines": []}` -> usable, `Version="" Limiter=false PublicInstance=false
  Engines=[]` (len 0, non-nil), `Do` -> 2 results.
- recording still captures every request in order (`/healthz`, `/config`,
  `/search` with `format=json&q=blip-doctor`), so "zero /search requests"
  and "no /config request" are readable off `Requests()`.

### 6. The failure bodies those cases serve
- `/config` 404 -> `search: /config answered http 404`
- `/config` body `garbage` -> `search: /config is not usable JSON: invalid
  character 'g' looking for beginning of value`
- `/search` 403 -> `Do` error `format_refused`
- `/search` 500 -> `Do` error `http_error`
- `/search` 200 body `{"query":"blip-doctor"}` (no results key) -> `Do` error
  `unreachable` (M2's results-key rule; the preflight maps it to
  `search.unavailable`)
- `/healthz` 404 -> `Healthz=false`; `/healthz` 200 -> true.

## Case -> test function map, with observed stub behaviour

Every observed stub result is the same: exit **2**, stderr
`{"error":{"code":"not_implemented","message":"doctor --probe is not implemented yet"}}`,
stdout empty. The "first failure" column is the assertion that fires first
today (doctor_test.go line numbers).

| # | Case | Test | First failure today |
|---|------|------|---------------------|
| 1 | probe healthy | TestDoctorProbeHealthy | :930 exit code 2, want 0 |
| 2 | request order | TestDoctorProbeRequestOrder | :995 exit code 2, want 0 |
| 3 | engine in unresponsive_engines | TestDoctorProbeEngineUnresponsive | :1038 exit code 2, want 5 |
| 4 | engine with 0 results | TestDoctorProbeEngineZeroResults | :1072 exit code 2, want 0 |
| 5 | disabled engine not probed by default | TestDoctorProbeDisabledEngineNotProbed | :1091 doctor wrote no payload to stdout |
| 6 | --all-engines | TestDoctorProbeAllEngines | :1110 doctor wrote no payload to stdout |
| 7 | --engines <disabled one> | TestDoctorProbeEnginesNamesDisabledEngine | :1130 doctor wrote no payload to stdout |
| 8 | --engines subset | TestDoctorProbeEnginesSubset | :1150 doctor wrote no payload to stdout |
| 9 | both flags, named set wins | TestDoctorProbeBothFlagsNamedSetWins | :1166 doctor wrote no payload to stdout |
| 10 | --engines unknown | TestDoctorProbeUnknownEngineName | :1196 error code "not_implemented", want "invalid_flag" |
| 11 | preflight 403 | TestDoctorProbePreflightForbidden | :1227 exit code 2, want 5 |
| 12 | preflight 500 | TestDoctorProbePreflightServerError | :1247 exit code 2, want 5 |
| 13 | preflight 200, no results key | TestDoctorProbePreflightUnusableBody | :1268 exit code 2, want 5 |
| 14 | /config 404 | TestDoctorProbeConfigNotFound | :1290 exit code 2, want 5 |
| 15 | /config malformed JSON | TestDoctorProbeConfigMalformed | :1312 exit code 2, want 5 |
| 16 | /config 200 {"engines": []} | TestDoctorProbeConfigEmptyEngineList | :1337 exit code 2, want 0 |
| 17 | unreachable + --probe | TestDoctorProbeUnreachable | :1368 exit code 2, want 4 |
| 18 | malformed state + healthy probe | TestDoctorProbeMalformedStateWithHealthyProbe | :1400 exit code 2, want 5 |

Cases 5-9 fail at the payload decode rather than an exit assertion: their
case lines do not state an exit code, so none is pinned (the stub's exit 2
is still the observed behaviour). Case 10's line states exit 2, but the stub's
exit 2 comes from a different rule, so the observed failure is the error code
(and no request is recorded at all, where the case expects /healthz and
/config).

Pre-existing pins: all 18 existing doctor test functions stay green, including
TestDoctorArgumentErrors (7 offline subcases) and TestDoctorProbeEnginesEmpty;
no test outside the new 18 fails anywhere in the repo.

## Notes (no decision taken)

- Top-level order of `engines` versus `problems`: the job prose says the four
  probe-only keys sit "after `instance`, before `problems`", while DESIGN §8's
  output line lists `problems` before `engines`. No case in the list pins their
  relative order, and the existing offline byte-exact pin is unaffected (the
  four keys are absent offline), so neither position is asserted here. The
  per-entry byte order `{name, enabled, ok, results, error, latency_ms}` is
  pinned (case 1), as the list requires.
- Cases 5-9 and 11-13 do not assert `ok`/exit values the case lines do not
  state; case 4's `exit 0` and case 3's `exit 5` are from their lines.
