---
status: done
---
## State
Range: f439691ca8e37a26fd934b0860413fb38c8baaab..654b3e244efdd9b142ca524ddc9dbefa5605a647
Blocked: -
## Work
- read: /tmp/pi-reviewer-0405-yn93i0pg/diff.patch (whole, in slices)
- read: internal/instance/instance_test.go (consolidated file, helpers, up/down/lock/PATH-fixture slices)
- read: internal/runtime/nerdctl_test.go (imports, harness, rm --volumes cases)
- read: internal/cli/instance_test.go (helpers, routing, error registry, success/refusal, help content)
- read: internal/state/state_test.go (whole)
- read: internal/cli/cli_test.go (help golden, streams header, untouched-regions, M21 instance help)
- read: internal/cli/config_test.go (whole)
- read: internal/cli/search_test.go (isolate helper and its callers)
- read: internal/cli/doctor_test.go (writeDoctorState and its callers)
- read: internal/config/config_test.go (whole)
- read: work/0405-managed-lifecycle-tests-review.reviewer/job.md
- read: work/0405-managed-lifecycle-tests-review.reviewer/log.md
- limitation: TestHelpInstanceDescribesExplicitLifecycle (internal/cli/cli_test.go) scans the assembled `--help` text for its facts and the stale word "replacement"; the instance flags block that carries `--image string` and the default ref lives in production help source outside the allowed read set and is deliberately dropped from helpGoldenInstance/helpWithoutFlagsBlock, so I could not confirm the flags block satisfies every fact at all four help positions or contains no "replacement".
## Findings
- none
## Uncovered
- material: cold `up` with `fake.Fail("pull", ...)` (and separately a start_failed whose stop+remove both succeed) — expect stdout = only the starting line and stderr = exactly one JSON error line with no plain-text leftover/warning line. testWantColdFailure only decodes the single object and tolerates arbitrary extra stderr lines, and the removed TestUpCleanupLeftoverIsTruthful pinned the absence; a regression emitting a false "container may have been left behind" line on every clean failure breaks "only attributable warning"/quiet stderr and escapes all named tests.
- material: cold `up` with a healthz answering 500, 500, then 204 under a live caller context — expect exit 0, starting+started lines, >=3 GET /healthz attempts, and state saved only after the 2xx. Retained cases exercise only 302-then-204 retries and persistent-500 failures (which never pin the attempt count), so a regression treating the first 5xx as terminal while still retrying 3xx breaks real slow-boot cold starts undetected (lost TestUpHealthzFlakyThenReady).
- material: fake nerdctl `rm --volumes` exiting 0 with a "failed to remove anonymous volumes" warning, composed through `Down` — expect a distinguishable volume-warning error and exactly one later plain-text warning naming the container after the JSON error. TestNerdctlRemoveAnonymousVolumeWarning asserts only that err.Error() contains "anonymous volume" (also true of a plain wrapped stderr error), and the Down warning cases inject a synthetic testVolumeWarningBackend; a regression returning an untyped/dropped warning escapes both layers.
- optional: `blip instance down` through runCLI with a backend whose list/remove fails — expect exit 4, empty stdout, one JSON error, no success summary. Down's failure streams are pinned only at the instance.Down package boundary, not through the CLI routing seam.
