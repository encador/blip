---
status: done
---
## State
Base: 34cb7b8a824ed5a8a9b84b405a17bffc60fe118e
Done: both pins appended to internal/cli/doctor_test.go; pin 1 fails for its intended reason (observed exit 4, want 5), pin 2 is a green lock with the observed values; build/vet/gofmt clean, every pre-existing test green.
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0112-doctor-probe-pins.drafter/job.md
- read: /home/pi.guest/dev/blip/work/0112-doctor-probe-pins.drafter/log.md
- read: /home/pi.guest/dev/blip/work/0111-doctor-probe-review.reviewer/log.md
- read: /home/pi.guest/dev/blip/internal/cli/doctor_test.go (full, in two reads)
- read: /home/pi.guest/dev/blip/internal/cli/doctor.go (full)
- read: /home/pi.guest/dev/blip/DESIGN.md §8 (lines 323-470)
- read: /home/pi.guest/dev/blip/internal/config/config.go (full)
- read: /home/pi.guest/dev/blip/internal/state/state.go (Load, DefaultPath)
- read: /home/pi.guest/dev/blip/internal/cli/config_test.go (isolateConfigEnv)
- read: /home/pi.guest/dev/blip/internal/cli/cli_test.go (runCLI, decodeErr)
- read: /home/pi.guest/dev/blip/internal/testutil/testutil.go (Start, Respond*, Requests, ConfigBody, SearchBody)
- read: /home/pi.guest/dev/blip/internal/search/instance.go (head: budgets, InstanceConfig/Engine types)
- read: /tmp/0109/go.mod, /tmp/0109/measure_test.go (head) - the prior scratch-module idiom reused for /tmp/0112
- changed: internal/cli/doctor_test.go - appended the job 0112 section header and two pins (`TestDoctorProbeNothingConfiguredMalformedState`, `TestDoctorProbeEnginesPaddedNameTrimmed`); no existing case, helper or comment touched.
- changed: /tmp/0112/measure_test.go - scratch measurement only (module copy of internal/ under /tmp/0112, no repo test copies)
- ran: scratch module copy of internal/ under /tmp/0112 (same package versions, no test copies) with measure_test.go run through cli.Run -> measured facts below.
- ran: gofmt -l . -> no output (clean)
- ran: go build ./... -> clean
- ran: go vet ./... -> clean
- ran: go test ./internal/cli/ -count=1 -> only TestDoctorProbeNothingConfiguredMalformedState fails: "exit code 4, want 5 (a no-dial state finding is 5, not 4)"
- ran: go test ./internal/cli/ -count=1 -skip TestDoctorProbeNothingConfiguredMalformedState -> ok (every pre-existing cli test green, pin 2 included)
- ran: go test ./... -count=1 -> FAIL only internal/cli, only the intended pin 1; config, egress, read, search, state ok

## Measured facts (/tmp/0112, real pipeline)
- Fixture 0 (pin 1 state fixture): `state.Load` on `<XDG>/blip/instance.json` holding `garbage` -> error "state: parse ...: invalid character 'g' looking for beginning of value"; `config.Resolve("")` -> base "" source "" ok false. So the run has no base to dial.
- Fixture 0b (pflag): `StringSlice("engines")` parsed from `--engines " duckduckgo "` -> exactly one value, `" duckduckgo "`, padding intact for the doctor code to trim.
- Fixture 1 (pin 1, `doctor --probe`, healthy fake started): exit **4**; stdout `{"ok":false,"url":null,"source":null,"reachable":false,"instance":null,"problems":[{"code":"state.invalid","message":"state: parse ...: invalid character 'g' looking for beginning of value"}]}`; stderr empty; recorded requests **0**. url/source present as null; the four probe keys absent.
- Fixture 2 (pin 2, `doctor --probe --engines " duckduckgo "` against startDoctorProbeFake): exit **0**; engines exactly one entry `{"name":"duckduckgo","enabled":true,"ok":true,"results":2,"error":null,"latency_ms":0}`; version "2026.11.5", limiter true, public_instance false; recording is `/healthz`, `/config`, preflight `/search?q=blip-doctor&format=json` (no engines param), then one probe `/search` with `engines=duckduckgo` (trimmed).

## Case -> test-function map
- Case 1 (no-dial state finding under --probe exits 5, not 4) -> `TestDoctorProbeNothingConfiguredMalformedState`
- Case 2 (padded --engines name trimmed, matched and probed) -> `TestDoctorProbeEnginesPaddedNameTrimmed`

## Per-pin observed behaviour against today's tree
- Pin 1: **fails as intended** — observed exit 4, want 5. Cause is the `case *probe:` branch in doctor.go taking `!probing` to exitNoConfig before the `len(problems) > 0` rule; the payload otherwise already matches every asserted fact (one state.invalid, reachable false, ok false, url/source null not omitted, four probe keys absent, stderr empty, zero requests).
- Pin 2: **green lock** (expected) — the current `doctorProbeSet` already trims each named value, so the padded name matches `duckduckgo`, selects exactly that enabled engine and the recorded probe carries `engines=duckduckgo`. Exit 0, enabled:true, ok:true as pinned.

No assertion was adjusted to fit the pipeline; nothing outside `internal/cli/doctor_test.go` was written.
