---
agent: writer
files:
  - internal/search/instance.go
---

# 0119 — the preflight entry-shape fix (job 0091, review 0117's accepted finding)

Architect job 0091 (`work/0091-m5-doctor.architect/`), the fix round
of the follow-on to task 3. Review 0117 of commit bd2e96c (the
results-shape guard) returned one accepted finding, runner-adjudicated:
the contract line (DESIGN §8, the ddd9c68 pin) puts the preflight's
body usability under **M2's `results`-key rules** and names
"`search.Do`'s step" for the unmarshal — in `search.Do` that step
decodes the raw results value into the **results list** (`[]rawResult`,
`internal/search/search.go`, whose entry-level type errors fail as
`KindUnreachable`). The shipped guard decodes into
`[]json.RawMessage` instead, so a 2xx body like
`{"results":[1,"x"]}` — results key present, non-null, a list, but
with entries no search result can be — passes the preflight while
`search.Do` rejects the same body as unreachable: the inconsistency
this follow-on exists to close, one level down. One frozen pin,
`TestDoctorProbePreflightWrongShapeEntries` in
`internal/cli/doctor_test.go`, fails against today's tree for exactly
this reason.

## Do

**One change, one file.** In `Preflight`
(`internal/search/instance.go`): change the new unmarshal's target
from `[]json.RawMessage` to `[]rawResult` — the same type
`search.Do`'s results decode uses (same package, no import needed) —
so a body the M2 decode rejects fails the preflight as
`KindUnreachable`, exactly as `search.Do` fails it. The failure kind
and the step's placement stay as they are. Update the step's comment
and the `Preflight` doc comment so the claims are true after the
change: the preflight reuses `search.Do`'s results steps verbatim —
the probe, then the same `[]rawResult` decode — and still never caps
or sanitises (the decoded list is discarded; only its decodability
matters). Everything else — `search.Do`, `Config`, `Probe`,
`Healthz`, every constant, every existing pin — stays untouched.
`internal/cli/doctor_test.go` is **not** yours: the two frozen pins
are red/green as the contract demands, and your change turns the
second green while keeping the first.

## Acceptance

The project gate, run as written (AGENTS.md), tree clean, every pin
green — the 49 doctor pins (both new preflight pins included) and
every earlier one:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it as your development loop, report the result in your log; the
runner re-runs it as the acceptance and commits on green.

## Read

- `work/0117-preflight-shape-review.reviewer/log.md` — the accepted
  finding this fix implements; the uncovered case the pin froze.
- `work/0118-preflight-entry-shape-pin.drafter/log.md` — the
  measured gap (today: `{"results":[1,"x"]}` passes the preflight,
  doctor exits 0 with engines probed) and the guarded behaviour the
  fix must produce.
- `internal/search/instance.go` — `Preflight`'s current
  `[]json.RawMessage` decode and the doc comment to make true.
- `internal/search/search.go` — `search.Do`'s `[]rawResult` results
  decode and `rawResult` itself, the step the preflight must mirror.
- `internal/cli/doctor_test.go` — the two frozen pins
  (`TestDoctorProbePreflightWrongShapeResults`,
  `TestDoctorProbePreflightWrongShapeEntries`) and the neighbours
  (cases 11–13) your change must keep green.

## Done when

- `Preflight`'s unmarshal targets `[]rawResult`; an entry-level
  decode failure is `KindUnreachable`.
- `search.Do`, `Config`, `Probe` and every existing pin untouched;
  both frozen pins green.
- The project gate green and the tree clean; your log reports it.

## Stop if

- The one-file scope cannot carry the change → report it in your
  log under Blocked; never widen the scope yourself.
- A frozen pin's want contradicts what the change produces → stop,
  name the contradiction, write nothing; never edit the pin.
