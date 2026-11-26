---
agent: drafter
files:
  - internal/runtime/nerdctl_test.go
---

## Why

The reviewer of the nerdctl backend patch (job 0132) found two defects
and three constructible uncovered corners. This job transcribes them
into pins in the existing `internal/runtime/nerdctl_test.go`, in the
file's established idioms (fake nerdctl script, plan steps). Two of
the pins must fail against the current code for their intended
reason (they name the defects); three pin already-correct behaviour
as regression protection and will be green on arrival.

## Do

Add to `internal/runtime/nerdctl_test.go` (existing harness, existing
case style; no new files):

1. **Stop/Start/Remove on a missing id → NotFound** (currently a
   defect: plain error, no `NotFound` wrap). Measured against real
   nerdctl 2.4.2: `stop`/`start`/`rm` of a missing id exit 1 with
   stderr `level=fatal msg="1 errors:\nno such container: <id>"`
   (note: "no such container", while inspect says "no such object" —
   the classifier must know both phrases). Pin: for each of start,
   stop, rm, a fake step with that stderr and exit 1 →
   `errors.Is(err, runtime.NotFound)`.
2. **Non-allocation-shaped create failure → exactly one invocation**
   (currently a defect: any stderr containing "bind:" triggers the
   retry, so e.g. a name clash runs twice). Pin: fake create exits 1
   with a name-clash-shaped stderr (`…name "blip-searxng-1000" is
   already in use`), no "address already in use"/"port allocation"
   phrase → error carrying that stderr and **exactly one** recorded
   create invocation. (A stderr containing the phrase "bind: address
   already in use" must still retry — already pinned by case 3.)
3. **Create with a nonzero pinned Spec.HostPort (e.g. 9001)**
   (regression pin, should pass): argv carries `-p
   127.0.0.1:9001:8080`, id from stdout; and with an
   allocation-shaped first failure, exactly two invocations both
   carrying `-p 127.0.0.1:9001:8080`, outcome = the second step's.
4. **Inspect of a stopped container** (regression pin, should pass):
   docker-shape JSON with `State.Running:false` and
   `NetworkSettings.Ports:{}` → Running false, HostPort 0, nil error.
5. **Pull with a nil progress writer** (regression pin, should pass):
   fake pull exits 1 with a manifest-unknown stderr → no panic, error
   carries the stderr; and a nil-writer success path → nil error.

Freeze: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`. Pins 1 and 2 must fail for their intended reason;
pins 3–5 green; everything else green (both defect pins fail only in
`internal/runtime`). No git commands; report and the runner commits.

## Read

- `internal/runtime/nerdctl_test.go` — the harness and idioms to
  extend; its case list is the surrounding contract.
- `internal/runtime/nerdctl.go` — the code under test (the
  classifier `allocationShaped`, the NotFound mapping in Inspect
  only).
- `internal/runtime/docker.go` — parity reference: Start/Stop/Remove
  wrap NotFound on 404.
- `work/0132-m6-nerdctl-review.reviewer/log.md` — the findings.

## Done when

- all five pins transcribed, the freeze holds with pins 1–2 red for
  their intended reason and 3–5 green, tree contains only the test
  file and your log.

## Stop if

- a pin cannot be written against the harness, or a "regression pin"
  proves already broken in a way that makes it an intended-failure
  instead — report it, do not improvise.
