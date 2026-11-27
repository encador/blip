---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

Review 0139 of task 3 found four real-input-reachable defects the
Fake-based suite could not see; they are now pinned red
(`TestUpCleanupBestEffort`, `TestUpCleanupSurvivesCancelledContext`,
`TestUpSettingsModeOnRewrite`, `TestUpStoppedVanishedPortRecreates`)
and this job makes them green. Only `internal/instance/instance.go`
changes.

## Do

Fix the four, minimally:

1. **Best-effort cleanup** (`TestUpCleanupBestEffort`): the
   readiness-failure path discards `stopAndRemove`'s failure, but
   `stopAndRemove` returns early on a Stop error and never reaches
   Remove — a failed stop leaves a labelled container the next `up`
   refuses as adopt_refused. Make cleanup best-effort: attempt the
   remove even when the stop fails. The *decided-mutation* path
   (recreate) keeps its current semantics — a real stop/remove
   failure there is `runtime_error`.

2. **Cleanup under a cancelled ctx**
   (`TestUpCleanupSurvivesCancelledContext`): the flow's cleanup runs
   on the caller's ctx, which is dead when the readiness poll ends by
   cancellation; a real backend honours ctx and both ops fail. Clean
   up on a cancellation-proof context (`context.WithoutCancel` of the
   flow's ctx) on every post-failure cleanup path (readiness
   failure, and the save-failure cleanup if it shares the problem).

3. **Settings mode on rewrite** (`TestUpSettingsModeOnRewrite`):
   `os.WriteFile`'s mode applies only at create. After writing (or
   instead of trusting it), enforce 0644 on the existing file — e.g.
   `os.Chmod` when the file pre-exists, or write via a renamed temp
   file created 0644. Keep the compare-before-write behaviour.

4. **Stopped container, vanished port**
   (`TestUpStoppedVanishedPortRecreates`): a real daemon reports no
   published port for a stopped container, and the decision table
   compares the state url port before the Running check → exit 5
   where §9 pins stop/rm/cold start. Compare the port only for a
   running container; a stopped one goes to the recreate path
   regardless of its HostPort.

Nothing else changes: the registry, the lock, the poll's shape and
every green case stay as they are. Run the whole-tree gate
(`go build ./... && go vet ./... && gofmt -l .` clean,
`go test ./... -count=1` fully green — the four pins turn green and
nothing regresses). Do not commit; report per its Done when.

## Read

- `work/0139-instance-up-review.reviewer/log.md` — the findings
- `work/0140-instance-up-review-pins.drafter/log.md` — the measured
  red reasons
- `internal/instance/instance_test.go` — the four failing pins
- `internal/instance/instance.go` — the code under fix

## Done when

- the four pins are green, the gate is fully green, nothing else
  changed behaviour
- your log records the fix per pin

## Stop if

- a green pin would have to change to make a fix pass — report the
  contradiction instead
