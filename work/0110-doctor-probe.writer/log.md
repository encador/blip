---
status: done
---
## State
Base: d2d0db389ad005bdc4d2991f8be8bcc268418cbe
Done: The `--probe` flow is implemented: `search.Preflight` added to
  `internal/search/instance.go`, and `internal/cli/doctor.go`'s stub
  replaced by the `/config` → name validation → preflight → per-engine probe
  path with the four pointer/omitempty probe-only payload keys in DESIGN §8's
  frozen order. All 18 `--probe` cases pass, every pre-existing pin stays
  green untouched, and the AGENTS.md gate is green on my own run.
Blocked: -
## Work
- read: work/0110-doctor-probe.writer/job.md
- read: work/0110-doctor-probe.writer/log.md (the Base-stamped stub)
- read: internal/search/instance.go - the client idiom, budgets, Healthz/
  Config/Probe, instanceURL/instanceGet
- read: internal/cli/doctor.go - the argument rules, the stub, the offline
  payload build and exit switch
- read: internal/cli/doctor_test.go - all 43 doctor cases (25 offline pins +
  18 `--probe` cases) and their helpers
- read: work/0091-m5-doctor.architect/job.md - task 3 and phase 0, the
  contract this job transcribes
- read: DESIGN.md §8 (sed) - probe order, selection, payload, exits, budgets
- read: work/0109-doctor-probe-tests.drafter/log.md - the measured fixture
  values (version 2026.11.5, google/duckduckgo enabled, wikipedia disabled,
  results 2, reason "too many requests") and the per-entry key-order prefix
- read: internal/search/search.go - Error/KindFormatRefused/KindHTTPError/
  KindUnreachable, resultsValue/usableResults; Do left untouched
- read: internal/cli/cli.go - fail/failAs/checkURLFlag/exit constants
- read: internal/cli/search.go (grep) - exitUpstream = 5
- read: internal/testutil/testutil.go (grep only, for the Respond*/
  ConfigBody/SearchBody/Fill/Start fixture names the cases use) - not edited
- changed: internal/search/instance.go - new exported Preflight(ctx, base)
  error: one GET <base>/search?q=blip-doctor&format=json with no engines
  param via instanceURL/instanceGet and the probe budgets (dial 1 s / total
  20 s, redirects never followed, caller's ctx honoured); 403 →
  KindFormatRefused, any other non-2xx (3xx included) → KindHTTPError with the
  status, transport/bad-base/unreadable-body/unusable-2xx → KindUnreachable.
  Body usability is exactly the job-named `resultsValue` raw-object probe (no
  result decoding, no cap, no unresponsive_engines check). Do/Healthz/Config/
  Probe and their helpers untouched.
- changed: internal/cli/doctor.go - (a) added `errors` import; (b) the three
  new problem codes join codeStateInvalid in one const block
  (config.unreadable, settings.formats, search.unavailable); (c) doctorPayload
  grew Version *string, Limiter *bool, PublicInstance *bool between Instance
  and Problems and Engines *[]doctorEngine after Problems, all omitempty, plus
  the doctorEngine entry type {name, enabled, ok, results, error(*string,
  always emitted), latency_ms}; (d) the notImplemented stub removed and the
  probe path inserted after the shared state read/resolution/`/healthz` dial:
  not reachable → offline-shaped payload, exit 4; `/config` failure →
  config.unreadable, four keys omitted; name validation over the full
  cfg.Engines list (trimmed names, unknown → exit 2 invalid_flag naming it,
  before any /search); preflight kind mapping → settings.formats or
  search.unavailable with engines []; else sequential search.Probe per
  selected engine; ok = reachable ∧ no problems ∧ every probed engine ok;
  probe exits 0/4/5. Offline payload build and exit switch kept identical;
  (e) added the doctorProbeSet helper (named set wins, then --all-engines,
  then enabled-only; selected in /config order from the full list).
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, exit 0
- ran: `go test ./internal/cli/ -count=1 -run TestDoctor -v` -> PASS: all 43
  doctor cases green (18 existing offline pins, 7 argument subcases,
  TestDoctorProbeEnginesEmpty and the 18 new --probe cases)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  -> green, exit 0 (internal/cli 0.064s, internal/search 1.541s, every other
  package ok; `gofmt -l` printed nothing)

## Notes (no decision taken)
- Top-level `engines` vs `problems` position: followed this job's restatement
  (problems, then engines), which also matches DESIGN §8's output line. No
  case pins their relative order; the offline byte-exact pin is unaffected
  because both are omitted there.
- Preflight body usability uses only `resultsValue` (the helper the job names
  verbatim). `search.Do` additionally unmarshals the results value; that
  stricter check is not reproduced, since a non-null wrongly-shaped
  `results` is not covered by DESIGN §8's "results-key rules" wording or by
  any case. Measured: no fixture reaches that path.
