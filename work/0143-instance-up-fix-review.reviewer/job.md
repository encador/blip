---
agent: reviewer
files: []
---

## Why

The fix round of task 3 (runner 0136): the triage pins from review
0139 (best-effort cleanup, cancellation-proof cleanup, settings 0644
enforced, stopped-container recreate) plus the healthz attempt
budget. The first full review (0139) already covered the base
implementation; this one judges the fixes only.

Context facts: the Fake ignores ctx (hence the test's ctx-guard
wrapper for stop/remove); a real daemon reports no HostPort for a
stopped container; the poll's rule is {127.0.0.1} with a 1 s dial,
2 s per-attempt total, 200 ms interval, 30 s loop ceiling, ctx first.

## Do

Read the patch at `/tmp/0143/diff.patch` (range `2d82f4883ac2cf4584f6a1ea90327d05c454ddd5..c5c6562bde9209c6ce9b57de99ea73a7525e3699`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Hunt in particular: the new `cleanup` path (best-effort means never
leaking a container, but also never masking the reported failure —
and the stderr notices still emitted); `context.WithoutCancel` used
only for cleanup, never for the decided mutations; whether the
port-comparison gating on Running leaves any running-container
mismatch unhandled; whether the 2 s attempt budget can starve a
slow-but-answering healthz under a deadline-less ctx within the 30 s
ceiling.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0143/diff.patch` - the patch under review
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/instance_test.go` - changed by the patch
- internal/instance/instance_test.go - the contract


## Done when
