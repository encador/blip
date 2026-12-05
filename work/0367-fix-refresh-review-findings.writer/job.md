---
agent: writer
files:
  - internal/instance/instance.go
  - internal/runtime/runtime.go
  - internal/runtime/nerdctl.go
  - internal/runtime/fake.go
---

## Why

Candidate mutates after caller cancellation and verifies the wrong nerdctl lookup. Measured 2.4.2 with A still present elsewhere: alias `repo@A` set to B, `image inspect repo@A` returned A from dated tag, create matched the exact alias and ran B. `nerdctl images --no-trunc --format '{{json .}}'` showed exact `.Name=repo@A`, `.Digest=B`; preserve distinction. Mutable/immutable container `.Image` remained the actual repository digest across real retag. There is no production backend decorator; existing test wrappers for pre-M16 operations use explicit refs.

## Do

Implement fix in scoped `flow`, `nerdctlBackend`, `Backend`/`Container` and `Fake`. Keep native inspect for mutable target; verify registered digest alias by exact full Name in newline-delimited JSON `images --no-trunc --format '{{json .}}'` (reject absent, wrong, malformed, or ambiguous exact alias); fail `pull_failed` before destruction. Read actual digest from existing docker-shape `Inspect` into `Container.ImageDigest`; no duplicate inspect or optional reflection unwrap. Verify actual digest of the created default container via pre-start inspect; on mismatch or failed inspection, do not start, cleanup best-effort, `start_failed`, no URL/state. Keep existing explicit ref post-start inspection and readiness. Undo cancellation-detached ordinary operations; only failure cleanup detached, pass caller context to recreate/pin. Default cancellation during readiness must preserve old instance, exit 4 `pull_failed` like previous canceled refresh/pull; do not run second pull. Explicit successful pull then cancelled stop keeps old context and `runtime_error`. Ordinary readiness still reaches 30 s ceiling then normal replacement. Simplify Fake to report actual stored identities and exact aliases; remove unnecessary released-port migration workaround if not reached (if an existing test needs it, report exact case before preserving otherwise unchanged Fake behavior). Keep existing no-pull pair only for resolved create, no tests edits or commits.

## Read

- Frozen `TestUpDefaultPinFailureKeepsInstance` exact alias disagreement, `TestUpDefaultColdCreatedDigestMismatchFailsStart`, `TestUpDefaultCallerCancellationDuringReadinessKeepsContainer`, `TestUpExplicitRecreateCancellationAfterPullKeepsContainer`, corrected `TestUpDefaultReadinessFailureRecreatesAfterOneRefresh`, and prior named cases from implementation job.
- Scoped sources; runner's measured observations are given above, not inferred from the fixture.

## Done when

Exact project gate green with no formatter hits and all named regressions fixed. Runner independently reruns gate and real isolation acceptance.

## Stop if

Findings cannot be fixed within allowlist. No silent fallback.
