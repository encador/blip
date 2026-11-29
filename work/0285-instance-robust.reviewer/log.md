---
status: done
---
## State
Range: 0152be4bdb109333640572264c28c6c666c03a12..75ea5d39ec24087aad07f6aefb1d8499189448a2
Blocked: -
## Work
- read: /tmp/0285/diff.patch
- read: work/0221-m9-bounded-truths.architect/job.md (task 8 section, the contract)
- read: internal/instance/instance.go (full)
- read: internal/instance/down.go (full)
- read: internal/cli/instance.go (full)
- read: internal/instance/instance_test.go (1-1459, 1460-2390, 2905-3271; grep of all Test names and Backend: fields; 2390-2905 Down cases not read: unchanged by the patch apart from the acquireLock signature)
- read: internal/cli/instance_test.go (640-805; grep of help/--url cases)
- read (third-party, cited for the lock hunk): gofrs/flock v0.13.2 flock.go (tryCtx, TryLockContext), flock_unix.go (try, ensureFhState)
- not opened: DESIGN.md / DESIGN §9. The addendum excludes DESIGN.md although the job lists §9; the hunks were judged against the settled decisions the job states. Signal-to-ctx wiring in the root command is outside the listed files and was not checked.
## Findings
- none
## Uncovered
- Recreate, stop fails after a successful pull: a healthy running container whose settings label differs (`--image` unchanged), Fake `Fail("stop")`. Expect exit 4 runtime_error "stop container <id>", container still running, no remove, no create, instance.json byte-identical. The frozen cases cover pull failure only, and the cleanup-stop pins are a different path.
- Recreate, remove fails after a successful stop: same seed, Fake `Fail("remove")`. Expect exit 4 runtime_error "remove container <id>", stderr line "blip: stopped container <id>", container stopped and still labelled, no create, instance.json kept. Next up must re-enter recreate (stopped → recreate), not report success.
- Podman record, recorded container gone, no labelled container: state `{backend:"podman", container_id:"gone-1"}`, Fake with nothing seeded, `up`. Patch: exit 5 state_mismatch with the down hint, zero mutation calls, record kept. The frozen backend case covers only a running recorded container, so the decide() ordering (backend check before the NotFound stale path) is pinned by no case.
- Malformed or incomplete record with a labelled running container: write `{` (or `{"url":...}` with no container_id) to instance.json, seed a healthy labelled container, `up`. Expect exit 5 state_mismatch and the record bytes unchanged. The frozen malformed/incomplete rows assert only zero mutations, not that the refusal leaves the record intact, which is the "refusals never delete" rule.
- Down with the caller context cancelled after the lock is taken: a ctx-honouring backend whose first call cancels the caller's context (testCtxGuardBackend-shaped), a seeded running container plus its record, `down`. Expect exit 4 runtime_error, instance.json removed by down's unconditional os.Remove while the container is still running and labelled, so the next `up` answers adopt_refused. No case covers Down's body under a dead context.
