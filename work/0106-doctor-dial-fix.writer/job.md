---
agent: writer
files:
  - internal/cli/doctor.go
---

# 0106 — doctor dials the resolved base even when the state url is unusable

## Why

Architect job 0091, task 2 fix round. Review 0104's finding 2, pinned
by job 0105 as `TestDoctorStateNotAURLWithHealthyFlagURL` in
`internal/cli/doctor_test.go`, is the one failing case:

    doctor_test.go: reachable = false, want true (the usable flag base
    is dialled; the state problem rides the payload)

Today `runDoctor` refuses to dial whenever the state file's own url is
unusable (`stateURLUnusable`), even when a `--url` flag or env
resolved a perfectly usable base — so a healthy flag-named instance is
reported `reachable:false` for a fault in an unrelated file.

## Do

One change in `internal/cli/doctor.go`: the dial is keyed on the
**resolved base's** usability, not on the state file's. The dial
condition becomes `resolved && usableHTTPURL(base)` — the
`stateURLUnusable` term comes out of it. Everything the flag carries
today stays: `readDoctorState` still returns it, the unusable state url
still raises the `state.invalid` problem and still yields
`instance:nil` (the file is unusable, DESIGN §8), and the frozen case
8 (`state url "not a url"`, nothing else configured) still records
zero requests — there the resolved base *is* the unusable state url,
so `usableHTTPURL(base)` is false and no dial happens. The exit switch
needs no change: `dialled && !reachable` keeps exit 4 unreachable
winning over problems, and a dialled-and-reachable run with a state
problem exits 5.

With the fix, `TestDoctorStateNotAURLWithHealthyFlagURL` passes: the
flag base is dialled (exactly one `/healthz` request),
`reachable:true`, one `state.invalid` problem, `instance:null`,
exit 5.

## Read

- `internal/cli/doctor.go` — the dial condition in `runDoctor` and
  `readDoctorState`'s return.
- `internal/cli/doctor_test.go` — the failing pin
  (`TestDoctorStateNotAURLWithHealthyFlagURL`) and, around it,
  `TestDoctorStateURLNotAURL` (case 8: zero requests, must stay green)
  and `TestDoctorMalformedStateWithHealthyFlagURL` (already green,
  must stay green).
- `DESIGN.md` §8 — "the resolved URL … and /healthz reachability";
  the findings are the payload.

## Done when

- `TestDoctorStateNotAURLWithHealthyFlagURL` passes and every other
  test in the tree stays green:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.
- Only `internal/cli/doctor.go` and your log change; no test is
  edited.
- Your log records the change, the gate output, and anything
  unexpected.

## Stop if

- The failing pin cannot be satisfied without breaking case 8's
  zero-request pin or any other green test → stop, name the conflict
  in your log, change nothing else.
