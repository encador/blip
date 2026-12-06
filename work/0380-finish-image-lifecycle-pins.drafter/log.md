---
status: done
---
## State
Base: b28f3b980d664ae3153999b651e93549bc7d3343
Done: Applied `/tmp/0378/draft-0379.patch` (restored pre-M16 tests + M17
pins), then made the four freeze corrections. M16 gate: build/vet/gofmt clean;
`go test ./... -count=1` = only intended reds. The corrected rows measure red
for the intended reasons: `TestUpUnhealthyRecreates` now waits the real 30 s
readiness ceiling with a live caller and fails at the M16 digest create (not at
a canceled caller); the new PATH reuse row fails on the denied pull; the new
post-pull cancellation row fails on the logged `stop:seeded-1` attempt; the
help case fails in all four spellings. `TestUpDefaultNerdctl...` keeps its
digest-create red and now also pins the create image label (passes under M16).
Linted all four in `/tmp/0380/m17` (M17 source + `:latest` default + the
suggested help prose, and a scratch-only post-pull context check): every
touched case green there, full `go test ./...` green. The cancellation row is
red under M17 without that check, which is the job's allowed
"missing-behavior red". No production/plan edit, no git, no commit.
Blocked: -

## Work
- read: `work/0380-finish-image-lifecycle-pins.drafter/{job,log}.md`,
  `work/0379-freeze-pull-on-create.drafter/{job,log}.md`,
  `work/0378-simplify-managed-image.runner/log.md`,
  `work/0377-simplify-managed-image.architect/job.md`, `PLAN.md` (M17 + open
  issue), `DESIGN.md` §9 and the help/exit-code region, `DECISIONS.md` M17.
- read: `/tmp/0378/draft-0379.patch` (whole, through the applier),
  `/tmp/0378/pins.diff`, `/tmp/0378/freeze.out`, `/tmp/0378/source.patch`.
- read: `internal/instance/instance.go` (M16 decision table, recreate, pull,
  waitReady, cleanup), `internal/runtime/{fake,nerdctl,runtime}.go` (Fake
  Seed/Pull/Create, nerdctl ps/inspect/createArgs/Stop/Remove, Detect),
  `internal/cli/help.go` (instance section, helpDocument),
  `internal/testutil/testutil.go` (request recording), and the four restored
  test files.
- read: scratch `/tmp/0380/m17/internal/{instance/instance.go,cli/help.go}`
  (lint tree), `/tmp/0380/apply_patch.py` (written), `apply_patch.py` output.
- changed: `internal/instance/instance_test.go` - applied the saved draft, then
  (1) `TestUpUnhealthyRecreates` rewritten: `/healthz` 500 until
  `stop:seeded-1` is logged, then 200; caller context is live for 2 min; asserts
  a full `healthzCeiling` wait, >=2 recorded probes, one pull before
  stop/remove/create, the actual created id in state, the old container gone,
  the running replacement labelled `:latest`, URL stdout, and the readiness
  reason (no "interrupted"); (2) removed the duplicate labelled-Fake M16 row
  from `TestUpHealthyDefaultReuseDeniesImageOperations`; added
  `testNerdctlReuseOnPath` (running `ctr-1`, `Config.Image` =
  `repo@sha256:<0b104e…>`, label `repo:latest`, would-be `:latest` target a
  different digest `<5e6f7a…>`, logs every argv and refuses+logs pull/tag/
  image/images/create/start/stop/rm) and
  `TestUpDigestCreatedReuseDeniesImageOperationsOnPath` (exact ps/inspect argv,
  no refusal, direct `/healthz`, same id/URL, byte-identical state/settings);
  pinned `-l com.blip.image=<selected ref>` on the existing PATH create case;
  (4) renamed the explicit post-pull cancellation case to
  `TestUpRecreateCancellationAfterPullSkipsDestructiveCalls` and extended
  `testPullContextBackend` to record every stop/remove/create/start invocation
  before deciding, asserting zero attempts plus exit 4 `pull_failed`, empty
  stdout, untouched container/files; dropped the old `runtime_error` message
  pin (a command error's own checks stay unchanged in
  `TestUpRecreateStopOrRemoveFailure`). No new harness: the existing PATH and
  wrapper idioms are reused.
- changed: `internal/cli/cli_test.go` - (3) help facts are now contiguous
  (`overrides the default docker.io/searxng/searxng:latest`, the pull-on-create
  sentence, the reuse sentence, `down rejects`, and one whole upgrade sentence
  `to upgrade deliberately, run blip instance down then blip instance up`),
  compared whitespace-squashed and lowercased; independent `blip instance
  down`/`up`/`deliberate` fragments (the defect) are gone. The stale M16
  wording and the flags-block-only guard remain.
- changed: `internal/cli/instance_test.go`, `internal/runtime/nerdctl_test.go`
  - restored by the draft patch only, no adjustment.
- ran: draft patch applied with `python3 /tmp/0380/apply_patch.py`
  (context-matched hunks; no git, no index, no `patch` binary on this machine)
  -> 4 files applied, byte-identical to the earlier known-good `git apply`
  scratch result.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no formatter
  hits (twice, before and after the final run).
- ran: `go test ./... -count=1` on M16 -> config/egress/read/search/state green;
  cli 4 help leaves, instance 14 leaves, runtime 1 row; no unrelated failure.
- ran: fixture lint in `/tmp/0380/m17` (M17 source, `:latest` default, the
  suggested help prose, scratch-only post-pull `ctx.Err()` -> `pull_failed`):
  `go build/vet/gofmt` clean and `go test ./... -count=1` all green
  (`instance 46.77s`). Without the scratch context check only the new
  cancellation row fails (measured `attempts [stop:seeded-1]`), as expected.
- ran: fixture fact probe in the lint tree -> reuse fixture inspect answer
  `{Id:ctr-1 Name:blip-searxng-501 Image:repo@sha256:0b104e… Running:true
  Labels{image=repo:latest, owner=501, settings-sha256=728be8…}
  HostPort:4444}`, `images` answer
  `{Name:repo:latest Digest:sha256:5e6f7a…}` then refusal; unhealthy fixture
  measured `elapsed=30.145s attempts=148 pulled=[repo:latest]
  log=[list inspect:seeded-1 pull:latest stop:seeded-1 remove:seeded-1
  create:blip-searxng-501 start:fake-1 inspect:fake-1] created="fake-1"`;
  reuse measured `calls=[[ps -a --filter label=com.blip.searxng=501 -q]
  [inspect --format {{json .}} ctr-1]] denied=[] healthz=1 id=ctr-1`.

## Red baseline (measured, this tree = M16 prod)
- `TestUpUnhealthyRecreates` - RED after 30.15 s:
  `create image "…@sha256:bd6a0d96…", want the selected ref "…:latest"`; the
  run survived the ceiling on a live caller and reached a healthy replacement
  (correct new id/URL/order), so only the M16 digest create is red. Case:
  actual readiness failure -> one pull before stop/remove, create by selected
  ref, new id and URL.
- `TestUpDigestCreatedReuseDeniesImageOperationsOnPath` - RED:
  `exit 4, want 0; denied ["pull docker.io/searxng/searxng:latest"]`, stderr
  `pull_failed`. M16 reaches Pull before the health/label reuse. Case: a
  running digest-created container with the selected `:latest` label and a
  moved tag is reused with no engine write.
- `TestUpRecreateCancellationAfterPullSkipsDestructiveCalls` - RED:
  `the canceled pull was followed by backend attempts [stop:seeded-1], want no
  stop, remove, create or start`; one successful pull then cancellation.
- `TestHelpInstanceDescribesLatestDefaultAndPullOnCreate` - RED in all four
  spellings on the first contiguous fact (pull-on-create); measured M16 block is
  still `pulled on every eligible up` / `pulled digest`.
- Unchanged intended reds: `TestUpColdStart`, `TestUpIdempotent`,
  `TestUpSettingsLabelMismatchRecreates`, `TestUpStoppedContainerRecreates`,
  `TestUpIdempotentDirect204KeepsStateAndSettings`,
  `TestUpTransientRedirectThenDirect204/running`,
  `TestUpRunningPersistentRedirectPullFailsAtCallerDeadline`,
  `TestUpHealthyDefaultReuseDeniesImageOperations` (2 rows),
  `TestUpDownUpPullsOnceAndCreatesBySelectedRef`,
  `TestUpDatedDefaultRecreatesBySelectedRef`,
  `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef` (digest create; the
  new label pin passes), `TestNerdctlInspect/docker_shape`. Everything else
  green. The M16 default-reuse reds are the pull/image calls; the PATH row is
  the denied pull; the create refs are `repo@sha256:…`.
