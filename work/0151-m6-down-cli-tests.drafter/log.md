---
status: done
---
## State
Base: 561477ab0166c3637c2723fcc21f53ee6a58d32d
Done: task-4 case list frozen in the named files; fixtures measured through the real Fake/testutil/existing Up pipeline (plus scratch contract references for the not-yet-written Down and CLI branch); freeze run red only on the absent surface, every other package green
Blocked: -
## Work
- read: work/0151-m6-down-cli-tests.drafter/job.md
- read: work/0123-m6-instance.architect/job.md (task 4 contract)
- read: work/0150-m6-down-cli.runner/job.md, work/0150-m6-down-cli.runner/log.md
- read: DESIGN.md (§3–§5, §9–§10), DECISIONS.md, go.mod
- read: internal/instance/instance.go, internal/instance/instance_test.go
- read: internal/runtime/runtime.go, internal/runtime/fake.go
- read: internal/testutil/testutil.go, internal/state/state.go
- read: internal/cli/cli.go, internal/cli/search.go, internal/cli/search_test.go, internal/cli/cli_test.go
- read: /tmp/0128-fake/overlay.json, /tmp/0128-fake/zz_probe_test.go (prior scratch, for the overlay-probe technique)
- changed: internal/instance/instance_test.go — down helpers (testRunDown, testWantDownFailure, testWantPlainMutationLine, testStopSeconds, testDownSeeded, testFirstCallGateBackend) and the seven down cases
- changed: internal/cli/instance_test.go — new CLI surface cases, InstanceBackend injection helper, isolated instance env, healthy-seed fixtures, registry-table cases
- changed: internal/cli/search_test.go — re-froze TestInstanceSubcommandWithGlobalsBeforeWord/"valid url before up" from the M1 stub (2 not_implemented) to the real up flow (0 + URL line)
- audited: internal/cli/cli_test.go — TestGlobalFlagBeforeCommandAndBareInstance and the usage-text assert pin unchanged unknown_command/help/Commands behaviour, not the stub; no edit
- audited: internal/cli/search_test.go TestInstanceBranchLocks — every case is invalid_flag/help/version/unknown-command; all still green against the reference CLI, no edit beyond the one re-freeze
- audited: TestStubCommandURLPrecedence — read/doctor/search only, no instance up/down stub expectation; no edit
- ran: gofmt -w on the three edited test files -> gofmt -l reports none
- ran: go build ./... -> pass (non-test tree)
- ran: overlay probe internal/instance (scratch zz_down_ref.go + zz_probe_test.go) -> labelled ids [seeded-1 leftover-2]; stop seconds 5 for both; down exit 0 stdout ""; calls [list stop:seeded-1 remove:seeded-1 stop:leftover-2 remove:leftover-2]; state gone; malformed-state fixture calls [list stop:leftover-1 remove:leftover-1]; remove-failure fixture exit 4 with one JSON runtime_error object
- ran: overlay probe internal/cli (scratch InstanceBackend seam + probe) -> settings digest 0af3d58394e3…c83e; healthy seed through the real existing instance.Up: exit 0, stdout the URL line, stderr "", calls [list inspect] only; podman detection -> runtime ErrNoRuntime naming podman (deterministic no_runtime fixture)
- ran: go test -overlay=<scratch down ref> ./internal/instance -run TestDown -count=1 -> PASS (all seven cases)
- ran: go test -overlay=<scratch CLI ref> ./internal/cli -run TestInstance -count=1 -> PASS (all new CLI cases)
- ran: go test -overlay=<scratch CLI ref> ./internal/cli -count=1 -> PASS (full cli package, including the re-frozen case and all untouched cases)
- ran: go test -overlay=<scratch CLI ref> ./... -count=1 -> all packages green (cli 0.088s, instance 14.103s, others green)
- ran: go vet -overlay=<scratch CLI ref> ./... -> exit 0
- ran: freeze: go test ./... -count=1 -> internal/cli and internal/instance build-fail on the intended missing surface (undefined cli.InstanceBackend; undefined Down/DownOptions); config, egress, read, runtime, search, state all green
- note: internal/cli will not compile until the writer lands the InstanceBackend seam and real branch; internal/instance will not compile until Down lands — expected at this freeze, not a violation
## Cases
- internal/instance/instance_test.go:
  - TestDownStopsRemovesAndDeletesState — seeded-1 + state -> stop before remove, Call.Seconds 5, state file gone, exit 0, empty stdout, plain-text stop/remove lines
  - TestDownSweepsLeftoverContainers — seeded-1 + leftover-2 -> both stopped and removed with -t 5, state gone, exit 0
  - TestDownToleratesNotFound — recorded id unknown, inspect NotFound, stop/remove NotFound -> exit 0, state deleted, no JSON error
  - TestDownNothingToDo — no state, no containers -> exit 0, empty stdout, no mutation calls
  - TestDownMalformedStateStillSweeps — garbage state -> file deleted, leftover-1 swept, exit 0
  - TestDownBackendFailureIsRuntimeError — Fail("remove") -> exit 4 runtime_error, one single-line JSON object
  - TestDownLockSerialises — first down gated inside its first backend call, second blocked 300 ms, both exit 0, one clean state
- internal/cli/instance_test.go:
  - TestInstanceUpRuntimeFlagSurface — auto/docker/podman/nerdctl accepted (0 + URL); bogus -> 2 invalid_flag
  - TestInstanceUpImageFlagSurface — --image "" -> 2 invalid_flag
  - TestInstanceUpRejectsPositional — positional after up flags -> 2 invalid_flag
  - TestInstanceUpDoubleDashEndsFlags — `instance up -- --help` -> 2 invalid_flag, no usage on stdout
  - TestInstanceUpHelp / TestInstanceDownHelp — exit 0 text; up lists --runtime/--image, down lists --runtime and not --image
  - TestInstanceDownFlagSurface — --runtime accepted (0), --image x -> 2 invalid_flag
  - TestInstanceURLFlag — bad --url pre/post on up and down -> 2 invalid_flag; good --url pre/post unused (up 0 + URL, down 0)
  - TestInstanceUnknownCommands — bare instance / instance foo -> unknown_command 2
  - TestInstanceErrorRegistry — no_runtime 4 (un-injected, --runtime podman, message names --url), pull_failed 4, start_failed 4, runtime_error 4, adopt_refused 5, state_mismatch 5, settings_write 5; each one JSON object
  - TestInstanceUpCLISuccess — fake + healthz -> exit 0, URL line alone on stdout, pull/create/start plain text on stderr
  - TestInstanceDownCLISuccess — exit 0, empty stdout, state and label gone
- internal/cli/search_test.go:
  - TestInstanceSubcommandWithGlobalsBeforeWord/"valid url before up" — re-frozen: healthy fake + state, `instance --url ok up` -> exit 0 + URL line
- internal/cli/cli_test.go: no change; audited cases remain green against the reference CLI.
