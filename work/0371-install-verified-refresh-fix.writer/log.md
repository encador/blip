---
status: done
---
## State
Base: 33585e2d3c290555f106c53cd76e8cc540779533
Done: The saved scoped patch `/tmp/0361/fix-0369.patch` is installed verbatim (all 21 hunks across the four allowed files) by the same mechanical unified-diff reader/writer used in 0369: refresh compares the one Inspect's `Container.ImageDigest`, pin/verify use `VerifyAlias` against exact full-Name `images --no-trunc` rows, the created default container's digest is checked before Start, caller cancellation during default readiness returns `pull_failed`, all local steps use the caller's context, the reflection unwrap `ImageBackendOf` and `ContainerDigest` are gone, and the Fake no longer recycles a removed container's port. The corrected 0370 settings fixture is already in the tree and the required focused case `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` passes. Build, vet, gofmt and the full test suite are green. No other path was written; no commit.
Blocked: -
## Work
- read: work/0371-install-verified-refresh-fix.writer/job.md - the frozen task and allowlist.
- read: work/0371-install-verified-refresh-fix.writer/log.md - the stamped base.
- read: /tmp/0361/fix-0369.patch - the saved scoped source patch, parsed hunk by hunk for the applier.
- read: work/0369-finish-refresh-review-fix.writer/log.md - the verified patch evidence and the measured fixture block.
- read: work/0370-expose-settings-fixture-image-surface.drafter/log.md - the corrected settings fixture and its measured green/control runs.
- read: internal/instance/instance_test.go (5720-5760) - beyond `## Read`: confirmed the 0370 anonymous-struct image delegation is already present at this base before installing the source half, so the focused case can exercise the direct assertion.
- changed: internal/instance/instance.go - patch installed: digest compare from the single Inspect, cancellation-aware default refresh, caller-context local steps, pre-Start created-digest check, direct `backend.(runtime.ImageBackend)` assertions, `mutationCtx`/`opCtx` removed.
- changed: internal/runtime/runtime.go - patch installed: `ImageBackend` now carries `VerifyAlias`, `ContainerDigest` and the reflective `ImageBackendOf` (with its `reflect` import) removed.
- changed: internal/runtime/nerdctl.go - patch installed: Inspect fills `ImageDigest` from docker-shape `.Image`, `ContainerDigest` removed, exact full-Name JSON-row `VerifyAlias` added.
- changed: internal/runtime/fake.go - patch installed: stored-identity `ResolveDigest`, source-checked `Tag`, `VerifyAlias` replacing `ContainerDigest`, `released` port bookkeeping removed.
- ran: `patch`/`git` unavailable or forbidden, so `python3 /tmp/0371/apply.py /tmp/0361/fix-0369.patch . -n` (strict unified-diff applier: hunk count and exact old-line match per hunk) -> "4 files, 21 hunks / DRY OK".
- ran: `python3 /tmp/0371/apply.py /tmp/0361/fix-0369.patch .` -> "APPLIED"; `grep -c 'ImageBackendOf\|ContainerDigest'` over the four files -> 0 in each.
- ran: `stat` over the tree - only the four allowed files carry the install timestamp (15:47:55); `instance_test.go` is the earlier 0370 edit, the other hits are pre-job.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no output.
- ran: `go test ./internal/instance/ -count=1 -run TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh -v` -> PASS (0.01s).
- ran: `go test ./... -count=1` (project gate, for evidence; the runner owns the official rerun) -> all packages ok: cli 0.222s, config, egress, instance 49.796s, read, runtime, search, state.
