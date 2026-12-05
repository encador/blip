---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Measured real nerdctl 2.4.2: with A still present under a dated tag, `image inspect repo@A` can report A even though exact `repo@A` maps to B and create runs B. `images --no-trunc --format '{{json .}}'` gave exact Name/Digest rows, including alias Name `repo@A` with Digest B. Candidate also changed caller-cancellation semantics to make the mistaken two-second 'failed readiness' stand-in green; prior flow honored caller cancellation on ordinary recreate operations. Cleanup alone is detached.

## Do

Correct fixture and readiness assertion separately from implementation. (1) Model exact rows with `images --no-trunc --format '{{json .}}'`, one JSON Name/Digest element per line, mark that as `verify`; keep native `image inspect repo@A` replying A in wrong-alias row to pin the measured decoy. Use representative other rows, expect pull_failed with no stop before exact row validation. (2) Correct readiness case, no two-second cancelled ctx proxy for failure: actual 30s ceiling with live caller budget 45s and a distinct healthy replacement server/port; assert one pull and correct replacement URL/state, normal recreation. (3) Add default cancellation during readiness (hit healthz before caller cancellation) and explicit recreate cancellation after a successful pull (existing context-aware helper can be extended): previous running container and state/settings remain, no destructive ops accepted. (4) Add default cold where exact alias verifies but actual created digest differs; exit 4 start_failed, no start of wrong container, cleanup, no URL/state. Make fixture supply stopped pre-start inspect where needed; retain prior assertions except corrected contract here. Mark each result on 20e11e7 (new regressions should red). Keep edits in scope, no source or commits. No need to pin a second container inspect failure: using digest from initial Inspect removes the additional call.

## Read

- `internal/instance/instance_test.go` scoped M16 fixture, readiness, cancellation helpers. `work/0365-review-default-refresh.reviewer/log.md` for findings; task contract as needed.

## Done when

Fixture measured through real pipeline wherever candidate reaches it; record focused red/green results and exact new pins.

## Stop if

A required pin cannot be produced with a real public path.
