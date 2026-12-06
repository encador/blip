---
status: done
---
## State
Base: 24acfcb319c7c20acabf2354f48ee96bd510c889
Done: Applied `/tmp/0378/tests.patch` (pre-M16 test files restored), moved the
default expectation to `docker.io/searxng/searxng:latest`, kept a dated ref for
the legacy/explicit rows, added the focused M17 pins and the new help case.
Baseline measured on this tree (M16 prod): 19 failing leaves - 14 instance cases
(including the healthy-reuse subtests), 1 runtime inspect row and the help case
in 4 spellings - every one red because M16 still pulls on a healthy reuse,
resolves a digest and creates by it (or, for help/inspect, still documents or
exposes that machinery); everything else green. The exact project gate passes
build/vet/gofmt; `go test` shows only those intended reds. No production or
plan edit, no commit.
Blocked: -

## Work
- read: `work/0379-freeze-pull-on-create.drafter/job.md`,
  `work/0377-simplify-managed-image.architect/job.md` (case list, task 1),
  `work/0362-freeze-latest-searxng-image.drafter/log.md` (drafter precedent),
  `PLAN.md` M16/M17, `DESIGN.md` §9 (M17 lifecycle text), `DECISIONS.md` M17
  entry, `/tmp/0378/tests.patch` (whole) and `/tmp/0378/source.patch` (whole).
- read: `internal/instance/instance.go` (M16 flow), `internal/instance/down.go`,
  `internal/runtime/{runtime,nerdctl,fake}.go`, `internal/cli/help.go`,
  `internal/cli/cli.go` help/golden region, and the five restored test files.
- changed: `internal/instance/instance_test.go` - `testDefaultImage` is now
  `docker.io/searxng/searxng:latest`, new `testDatedImage` keeps the M16-dated
  ref for the legacy and explicit rows; the lifecycle/cleanup/settings-mode
  cases that the revert put on the default now select `testDatedImage`
  explicitly so their unchanged assertions stay green (`UpCleanupSurvivesCancelledContext`,
  `UpPostStartInspectFailureCleansUp`, `UpInspectFailureNamesLeftover`,
  `UpCleanupLeftoverIsTruthful`, `UpCleanupWedgedStopEndsAtDeadline`,
  `UpSettingsEqualBytesMode`); new helpers `testWantCreatesBy`/
  `testWantCreatedBy` (create Spec.Image is the selected ref) and
  `testWantNoImageOperations` (no digest/tag/verify/image calls); added the
  create-ref pin to the case-list rows that replace a container
  (`UpColdStart`, `UpSettingsLabelMismatchRecreates`, `UpStoppedContainerRecreates`,
  `UpUnhealthyRecreates`, `UpImageMismatchRecreates`) plus one-pull-before-
  stop/remove order and pull-count pins on the settings/image/stopped/readiness
  recreate rows; `UpRecreatePullFailureKeepsContainer` now also pins the single
  failed pull and byte-identical state/settings; `testPullContextBackend` got
  back `cancelAfterPull` and a context-honouring `Stop`; five new cases and
  one nerdctl PATH fixture (below).
- changed: `internal/cli/instance_test.go` - `cliDefaultImage` is
  `docker.io/searxng/searxng:latest`; no other change (the restored CLI cases
  are green against both flows).
- changed: `internal/cli/cli_test.go` - new
  `TestHelpInstanceDescribesLatestDefaultAndPullOnCreate` over `--help`,
  `instance --help`, `instance up|down --help`; squashes whitespace so a fact
  may wrap, pins the M17 facts and rejects the M16 wording; the default ref is
  still confined to the dropped Flags block.
- changed: `internal/runtime/nerdctl_test.go` - restored by the patch only (the
  inspect case expects no `ImageDigest`); no manual additions.
- changed: `internal/runtime/runtime_test.go` - untouched (the patch does not
  touch it; it is green).
- ran: `git apply /tmp/0378/tests.patch` (no `patch` binary on this machine;
  worktree only, no index) -> 4 files restored, 2076 deletions; `git apply
  --check` first. Two read-only inspections (`git log`, `git status`) preceded
  that; no add/commit/checkout/stash and no index write.
- ran: `go build ./... && go vet ./... && gofmt -l .` in the repo -> clean, no
  formatter hits.
- ran: `go test ./... -count=1` -> config/egress/read/search/state green;
  instance 14 failing leaves, runtime 1, cli 4 help spellings (all listed
  below); no unrelated failure.
- ran: fixture lint through the real pipeline into a scratch copy,
  `/tmp/0378/m17check` = worktree + `source.patch` (reverted M16 prod) with
  `defaultImage` restored to `docker.io/searxng/searxng:latest`. Gate there:
  build/vet/gofmt clean; `go test ./...` -> every package green except the new
  help case (help.go is the writer's remaining change). This proves the frozen
  tests compile and pass against the M17 signatures and that each red row is
  red for M16 behavior, not a fixture accident (see the help bullet for the
  prose that closes the last one).
- ran: PATH-fixture lint: the generated `nerdctl` was driven through
  `Up` -> `Detect` -> real backend and completed a cold start on M16 (exit 0,
  URL line, state written); its recorded argv measured one `pull
  docker.io/searxng/searxng:latest`, two `create` attempts (`-p
  127.0.0.1:<allocated>:8080` each, fresh port on the retry), the three labels
  (`com.blip.image=…:latest`, `com.blip.searxng=501`,
  `com.blip.settings-sha256=728be8…`), the read-only settings bind, and M16's
  `--pull never docker.io/searxng/searxng@sha256:0b104e…` last pair. In the
  M17-sim tree the same fixture yields one pull, two creates ending in
  `docker.io/searxng/searxng:latest`, state version `:latest`, and the case
  passes.

## Red baseline (measured names and reasons, this tree = M16 prod)

Instance (`internal/instance`, `go test -v`):
- `TestUpColdStart` - RED: `create image "…@sha256:bd6a0d96…"`, want the
  selected ref `…:latest`; M16 creates by the resolved digest. Case: empty
  state default up -> create by the same selected ref.
- `TestUpIdempotent` - RED: `call log [list inspect:seeded-1 pull:<latest>
  image] carries a non-read operation`; M16 pulls and resolves on a healthy
  matching instance. Case: healthy reuse makes no registry call.
- `TestUpSettingsLabelMismatchRecreates` - RED: `create image "…@sha256:…"`;
  the settings-digest replacement must be created from the selected ref (its
  new one-pull-before-stop/remove order pins pass).
- `TestUpStoppedContainerRecreates` - RED: `create image "…@sha256:…"`; the
  stopped container's replacement must be created from the selected ref.
- `TestUpUnhealthyRecreates` - RED: `error code "pull_failed", want
  "start_failed"` with `refresh <latest> was interrupted: context deadline
  exceeded`; M16's refresh-cancellation branch returns before the
  readiness-failure recreate path M17 keeps.
- `TestUpIdempotentDirect204KeepsStateAndSettings` - RED: `call log [list
  inspect:seeded-1 pull:<latest> image] carries a pull call, want only list and
  inspect`; a direct-204 healthy instance must be reused with no pull.
- `TestUpTransientRedirectThenDirect204/running` - RED: same measured pull in
  the running row (the cold row is green, its pull is expected).
- `TestUpRunningPersistentRedirectPullFailsAtCallerDeadline` - RED: `healthz
  server recorded [], want repeated GET /healthz attempts`; M16 pulls and
  resolves before the healthy readiness check and returns pull_failed instead of
  retrying to the deadline and only then pulling before the recreate.
- `TestUpHealthyDefaultReuseDeniesImageOperations` (implicit default, explicit
  exact default, selected-latest label an M16 digest create recorded) - RED all
  three: `exit 4, want 0; attempted pulls [<latest>]`, the denial backend's
  `pull_failed`. M17 must reuse with zero attempted pulls.
- `TestUpDownUpPullsOnceAndCreatesBySelectedRef` - RED: `create image
  "…@sha256:…"` on the final create assertion; measured before it: two cold
  starts, two pulls of `:latest`, down touching no image, state deleted, new
  container id. M17: both creates name `:latest`.
- `TestUpDatedDefaultRecreatesBySelectedRef` - RED: `create image "…@sha256:…"`;
  measured before it: one pull of `:latest`, `pull` before `stop`/`remove`, new
  label and state version `:latest`. M17: the create names `:latest`. Case:
  dated legacy label migrates on a default up.
- `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef` - RED: measured create
  argv ends `"--pull" "never" "…@sha256:0b104e…"`; M17 wants the selected ref as
  the last argument and no `--pull` (and no `tag`/`image`/`images` command).
Runtime (`internal/runtime`):
- `TestNerdctlInspect/docker_shape` - RED: `Container {…ImageDigest:
  sha256:0b104e…}`, want no digest surfaced; M16's inspect fills the wire
  `.Image`. M17 keeps `Image` the `com.blip.image` label only.
CLI (`internal/cli`):
- `TestHelpInstanceDescribesLatestDefaultAndPullOnCreate` (composed document,
  instance, instance up, instance down) - RED all four: help does not carry
  `pulls the selected ref only before a create or replacement` (measured M16
  --image line: `image ref for up (down rejects); overrides the default …` plus
  `every eligible up`/`pulled digest` wording the case rejects).

## Restored vs new coverage

Restored by `/tmp/0378/tests.patch` and green (explicit-ref or unchanged
lifecycle/state, guards, stale state, settings order, cleanup, locks, down):
`TestUpFreshSecrets`, `TestUpIdempotentShortListedID`,
`TestUpIdempotentShortRecordedID`, `TestUpAdoptRefused`, `TestUpStateMismatch`,
`TestUpStaleStateColdStarts`, `TestUpImageMismatchRecreates` (now also pins
one pull of the selected ref before stop/remove and the create ref),
`TestUpStoppedShortListedIDRecreateUsesFullID`, `TestUpSettingsCompare`,
`TestEmbeddedSettingsKeepOnly`, `TestUpHealthzFlakyThenReady`,
`TestUpReadinessTimeout`, `TestUpPullFailure`, `TestUpCreateFailure`,
`TestUpNameConflict`, `TestUpLockSerialises`, `TestUpErrorsAreJSONObjects`,
`TestUpCleanupBestEffort`, `TestUpSettingsModeOnRewrite`,
`TestUpStoppedVanishedPortRecreates`, `TestUpSettingsWriteFails`,
`TestUpUnparseableStateURL`, `TestUpCleanupFailureNamesLeftover`,
`TestUpStartFailureNamesLeftover`, `TestUpHangingHealthzHonoursCallerDeadline`,
the whole `TestDown*` suite, `TestUpRecreateStopOrRemoveFailure`,
`TestUpBackendMismatchRefused`, `TestLockWaitHonoursCallerCancellation`,
`TestUpBackendMismatchBeforeStaleColdStart`, `TestUpMalformedOrIncompleteRecordKept`,
`TestUpRecordedURLDisagreement`, `TestUpStoppedNoncanonicalURLRecreates`,
`TestUpPersistentRedirectColdFailsAtCallerDeadline`,
`TestUpRunningInvalidPublishedPortDisagrees`,
`TestUpColdInvalidPublishedPortFailsStart`,
`TestUpSettingsUnreadableEqualBytesFails`, `TestUpCleanup*` rows recorded above,
the restored `internal/runtime/nerdctl_test.go` suite (only the inspect row
red) and the whole restored `internal/cli/instance_test.go` + help-golden suite.

New pins added (beyond the patch):
- `TestUpHealthyDefaultReuseDeniesImageOperations` - no-pull reuse, three rows,
  with a denial backend that logs every attempt (case row 2).
- `TestUpDownUpPullsOnceAndCreatesBySelectedRef` - deliberate cached restart:
  down touches no image, the next default up pulls once and creates by `:latest`
  (case row 3; also the create-by-tag pin).
- `TestUpDatedDefaultRecreatesBySelectedRef` - dated legacy label replaced by a
  create from `:latest`, one pull first (case row 4).
- `TestUpExplicitRefsPullOnlyTheSelectedRef` - dated tag and immutable digest
  cold/pass-through and healthy repeat with no pull (case row 7; green).
- `TestUpExplicitRecreateCancellationAfterPullKeepsContainer` - a canceled pull
  leaves the old container, state and settings untouched (case row 5;
  green).
- `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef` - one realistic
  `nerdctl` on PATH, real `Detect` + backend; one pull, the port-retry's two
  creates both ending in `:latest`, no `--pull`, no tag/image command (case
  row 1, strict create ref/argv, and "a create port retry still does not issue
  another explicit pull").
- `TestHelpInstanceDescribesLatestDefaultAndPullOnCreate` - the new help
  contract in all four composed spellings.

## Limits

- The "M16 digest-created container with a moved upstream tag" fixture cannot
  distinguish anything once `runtime.Container.ImageDigest` is removed: M17
  reads no image identity, so the row is the same selected-`:latest` label
  match as the implicit row. The denial log is the evidence that no image
  operation was attempted; the moved-tag comparison itself is unobservable by
  construction and is not faked with the removed field.
- The M16 PATH plan harness (mutable/retarget digests, alias decoys) was not
  ported per the job; one minimal scripted `nerdctl` is the representative
  composition and the `runtime.Fake` remains the idiom for the other cases.
- `TestUpUnhealthyRecreates` cannot reach its own recreate under M16 (the
  refresh-cancellation branch returns first), so its create-ref/order pins are
  measured only in the M17-sim tree; the M16 baseline is the measured
  pull_failed line above.

## Help prose for the writer

`internal/cli/help.go`'s instance flags block must contain these facts; the
case compares whitespace-squashed text, so the wrap is free. Suggested exact
block (the asserted facts are substrings):

```
      --image string    image ref for up (down rejects); overrides the default
                        docker.io/searxng/searxng:latest. up pulls the selected ref
                        only before a create or replacement, and reuses a healthy
                        instance whose ref and settings are unchanged. To upgrade
                        deliberately, run blip instance down then blip instance up.
```

The block must stay inside `Flags:` (the golden drops everything up to the next
blank line), keep the default ref out of the frozen remainder, and drop the
M16 wording `every eligible up` / `pulled digest`.

Linted: the block above was pasted into the scratch tree's `help.go`
(`/tmp/0378/m17check`, M17 source + `:latest` default) and
`go test ./internal/cli/ -count=1` went green, so the prose satisfies the case
and the byte-for-byte golden, which the writer can copy verbatim.
