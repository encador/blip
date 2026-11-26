---
agent: writer
files:
  - internal/search/instance.go
---

# 0116 — the preflight results-shape guard (job 0091, follow-on of task 3)

Architect job 0091 (`work/0091-m5-doctor.architect/`), a small
follow-on of the accepted task 3. The contract line (DESIGN §8, the
ddd9c68 pin): the preflight owns body usability under **M2's
`results`-key rules** — M2's rules are two steps: the key probe
(`resultsValue`: present, non-null, exact lowercase spelling) **and**
the unmarshal of the raw value into the results list (`search.Do`'s
step). The shipped `search.Preflight` in `internal/search/instance.go`
does only the probe: a 2xx body like `{"results":5}` — results key
present, non-null, wrongly shaped — passes the preflight. One frozen
pin, `TestDoctorProbePreflightWrongShapeResults` in
`internal/cli/doctor_test.go`, fails against today's tree for exactly
this reason: the unguarded preflight runs the engine probes instead of
reporting `search.unavailable` with `engines: []`. No real SearXNG
emits such a body; the contract line is the contract.

## Do

**One change, one file.** In `Preflight`
(`internal/search/instance.go`): after the `resultsValue` probe,
unmarshal the raw results value into a list before passing — the M2
step the probe skipped — and treat an unmarshal failure as
`KindUnreachable`, exactly like `search.Do`'s results decode. The
M2 idiom (`internal/search/search.go`):

```go
resultsRaw, ok := resultsValue(body)
// … probe as today …
var results []rawResult
if err := json.Unmarshal(resultsRaw, &results); err != nil {
    return &Error{Kind: KindUnreachable}
}
```

The preflight never caps or inspects the decoded entries — the
unmarshal is the whole point (a non-list value cannot unmarshal into
a list), so a minimal `[]json.RawMessage` target in the M2 spirit is
fine; use whatever shape you judge clearest. Update the `Preflight`
doc comment so it no longer claims the probe alone is the usability
check. Everything else in the file — `search.Do`, `Config`, `Probe`,
`Healthz`, every constant, every existing pin — stays untouched.
`internal/cli/doctor_test.go` is **not** yours: the frozen pin is
already red for its intended reason, and your change turns it green.

Suggested shape (yours to refine, the contract is the pin):

```go
resultsRaw, ok := resultsValue(body)
if !ok {
    return &Error{Kind: KindUnreachable}
}
var results []json.RawMessage
if err := json.Unmarshal(resultsRaw, &results); err != nil {
    return &Error{Kind: KindUnreachable}
}
return nil
```

## Acceptance

The project gate, run as written (AGENTS.md), tree clean, every pin
green — the 48 doctor pins (the new
`TestDoctorProbePreflightWrongShapeResults` included) and every
earlier one:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it as your development loop, report the result in your log; the
runner re-runs it as the acceptance and commits on green.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task contract; DESIGN
  §8's preflight line and the ddd9c68 DECISIONS entry behind it.
- `internal/search/instance.go` — `Preflight` as shipped (the probe
  that stops one step short) and the file-local idioms.
- `internal/search/search.go` — `resultsValue` and `search.Do`'s
  results decode, the two M2 steps the preflight must now match.
- `internal/cli/doctor_test.go` — the frozen pin
  `TestDoctorProbePreflightWrongShapeResults` (red today) and its
  neighbours (cases 11–13) your change must keep green.

## Done when

- `Preflight` unmarshals the raw results value after the
  `resultsValue` probe; a failure is `KindUnreachable`.
- `search.Do`, `Config`, `Probe` and every existing pin untouched;
  the frozen pin green.
- The project gate green and the tree clean; your log reports it.

## Stop if

- The one-file scope cannot carry the change → report it in your
  log under Blocked; never widen the scope yourself.
- The frozen pin's want contradicts what the change produces → stop,
  name the contradiction, write nothing; never edit the pin.
