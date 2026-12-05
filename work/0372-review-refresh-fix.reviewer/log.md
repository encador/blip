---
status: done
---
## State
Range: 33585e2d3c290555f106c53cd76e8cc540779533..21b7006941da86d1a7cc25026e584f201b9907ed
Blocked: -
## Work
- read: /tmp/pi-reviewer-0372-4dmzmkhh/diff.patch
- read: work/0372-review-refresh-fix.reviewer/job.md
- read: work/0372-review-refresh-fix.reviewer/log.md
- read: internal/instance/instance.go (review head, full)
- read: internal/runtime/runtime.go (review head, full)
- read: internal/runtime/nerdctl.go (review head, full)
- read: internal/runtime/fake.go (review head, full)
- read: internal/instance/instance_test.go (review head: fixtures at ~4290-4710 and 4710-5140 incl. fake nerdctl script; M16 cases ~5140-6083; case index via grep)
- read: internal/runtime/nerdctl_test.go (case index via grep; ImageDigest case ~495-530)
- limitation: the patch carries no test-file hunks, so I cannot see from the patch which fixture lines changed; the "corrected inspect and settings wrapper fixtures" claim is checked only against the frozen tests at head (testObserveBackend explicit ImageBackend at ~5735-5747 is consistent with the removed ImageBackendOf).
- limitation: nerdctl output shapes (`.Image` as repository target digest, `images --format {{json .}}` Name/Digest rows, `image inspect --mode=native` answer) are taken from the job's measured facts and the test fixtures; no nerdctl source or live output was in scope.
- limitation: testutil server and egress client sources not read; waitReady behaviour judged from instance.go only.
- checked: exact alias validated before stopAndRemove (recreate: pull, pin, stop/remove); cold create path pins before Create; created `.Image` checked before Start for refresh only, mismatch cleans up detached; reuse path takes ImageDigest from the single Inspect; refresh pull once per run after guards; readiness-cancel branch only for refresh with ctx.Err set, live 30 s failure falls through to recreate; mutationCtx removed, stop/remove/create/start/inspect now on f.ctx, cleanup still on WithoutCancel; ImageBackendOf removal leaves Detect returning *nerdctlBackend, so no production wrapper loses the image surface.
## Findings
- none
## Uncovered
- Default-refresh recreate, settings label mismatch: fake Remove of the recorded container succeeds, then the caller cancels before Create. Expected: exit 4 start_failed, stdout empty, old container gone with no labelled replacement, state record deleted. Only cancel-before-stop (explicit, after pull) is exercised; the recreate doc comment ("leaves the old container un-replaced rather than half-replaced") does not describe this outcome.
- Default cold start, created container's pre-start Inspect returns an error (not a digest mismatch): expected exit 4 start_failed, the created container stopped and removed without Start, no state record. Only the digest-mismatch branch is exercised.
- Default refresh, `tag` succeeds but `images --no-trunc` lists no row whose Name equals the alias: expected exit 4 pull_failed before any stop/remove, state and settings bytes untouched. Tests cover only tag failure and a wrong-digest row.
- Default refresh, two `images` rows carry the same alias Name with the expected digest: expected pull_failed with no destruction (ambiguity branch of VerifyAlias). No test names it; nerdctl_test.go has no VerifyAlias case.
- VerifyAlias at the runtime boundary (nerdctl_test.go): a non-JSON line in `images` output, and a matching alias row with empty Digest, each expected to return an error rather than pass. Neither is pinned; instance tests only feed well-formed rows.
