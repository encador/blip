---
status: done
---
## State
Range: 7da86fa0e19d6bc2533c49d3db7a395823eac788..2d82f4883ac2cf4584f6a1ea90327d05c454ddd5
Blocked: - (job's "Done when" and "Stop if" sections are empty; reviewed per ## Do and the addendum)
## Work
- read: /tmp/0139/diff.patch (full)
- read: work/0139-instance-up-review.reviewer/log.md
- read: internal/runtime/fake.go
- read: internal/state/state.go
- read: internal/instance/instance.go (lines 236-end; 1-235 as shown in the patch)
## Findings
- internal/instance/instance.go:316 - readiness-failure cleanup runs `stopAndRemove(id)` on `f.ctx`; if the caller's ctx was cancelled (the poll returned false because of it), Stop/Remove fail under the cancelled ctx for a ctx-honouring backend, so the started container is left labelled (assumes real backends honour ctx, as their signatures imply).
- internal/instance/instance.go:251-254 - `stopAndRemove` returns on a non-NotFound Stop error before Remove (258), and the callers at :316 and :328 discard that result; a failed up can leave a labelled container with no state record, and the next up refuses it as adopt_refused (:180). `removeQuietly` (:338) drops Remove errors the same way, contrary to the "A failed up leaves no container" comment at :315.
- internal/instance/instance.go:357 - `os.WriteFile(..., 0o644)` sets the mode only on create; a pre-existing settings.yml at 0600 with differing bytes is rewritten and stays 0600, so "the file 0644" (:346-347 comment) is not enforced.
- internal/instance/instance.go:211-212 - the state url port is compared with `container.HostPort` before the Running check (:230); a stopped container's HostPort may read 0 on a real daemon (not settled: runtime Inspect not in scope), which yields exit 5 state_mismatch instead of the stopped-container recreate that case 9 pins. The Fake keeps HostPort on stopped containers, so the suite cannot see it.
- internal/instance/instance.go:329 - a state.Save failure (writing instance.json) is reported with codeSettingsWrite, a code naming the settings file; the registry gives the consumer the wrong noun.
- internal/instance/instance.go:364-366 and :383 - the egress client's total timeout is fixed at healthzCeiling when built once, and the deadline is checked only between attempts; a request started just before the 30 s deadline can run another ~30 s (assumes NewWithTimeout's total is a per-request limit; its source is not in scope).
- internal/runtime/fake.go Create - the one-shot `published` is consumed only past the record() injection and nameConflict() returns; a failed zero-HostPort Create leaves Publish armed, so the next Create takes that port.
- internal/instance/settings.yml (whole file) - a hand count of the 20 lines gives 428 bytes, not the 426 the job states; not measured (no shell), so the embedded text may differ from DESIGN §10 (DESIGN not in scope).
## Uncovered
- Cold start where the readiness poll fails (healthz 500) and the Fake is armed with Fail("stop", err): expect no labelled container afterwards; actual: container left, and a second Up exits 5 adopt_refused. No named case injects a stop failure.
- Case 12 (TestUpReadinessTimeout) with a backend whose Stop/Remove honour a cancelled ctx: expect no labelled container; the test's testNoLabelled passes only because Fake ignores ctx, so it cannot see the cleanup-under-cancelled-ctx defect.
- Healthy container with matching labels, plus a hand-edited settings.yml on disk: expect the frozen header's "hand edits are overwritten" to be decided on this path; actual: the URL is printed and the edited file stays (decide never reads settingsPath). No case pins it.
- settings.yml exists as a directory, recorded container is stopped with a differing label: expect recreate to stop and remove the old container, then exit 5 settings_write with no pull or create; no case covers settings_write at all, and the outcome (old container already removed, state still naming it) is unpinned.
- Healthz always 500 with a background ctx (no 2 s cap): expect start_failed no earlier than the 30 s ceiling and no later than it plus one attempt; cases 12 and 17 both end by a 2 s ctx, so the ceiling itself is never exercised.
