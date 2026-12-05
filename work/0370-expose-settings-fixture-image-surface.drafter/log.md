---
status: done
---
## State
Base: 425a547eb47cb9887d80b332c72a72d25562fb08
Done: The one default settings-order test now carries its image surface explicitly: `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` wraps its `*testObserveBackend` in an anonymous struct embedding that pointer and `runtime.ImageBackend`, populated from `f.backend.(runtime.ImageBackend)` (checked, `t.Fatalf` on a backend without it). No assertion, plan value or helper changed; no other test touched. Focused test green before and after; it also stays green with the production reflection unwrap removed (lint), and the old wrapper under that removal reproduces the 0369 block verbatim. Build/vet/gofmt clean; the package's remaining reds are pre-existing frozen cases unrelated to this edit.
Blocked: -
## Work
- read: work/0370-expose-settings-fixture-image-surface.drafter/job.md - the task, allowlist and done/stop clauses.
- read: work/0370-expose-settings-fixture-image-surface.drafter/log.md - the stamped base.
- read: work/0369-finish-refresh-review-fix.writer/log.md - the measured gap: `testObserveBackend` embeds only `runtime.Backend`, so the direct assertion exits 4 `pull_failed` "the runtime cannot report image digests" at instance_test.go:5735/5739.
- read: internal/instance/instance_test.go (3731-3788, 4600-4709, 5710-5785) - `testObserveBackend` and its `observe`/`settingsAt` helpers, `testNerdctlPath.backend` (a `runtime.Backend` from `Detect`), the target test's plan and assertions.
- read: internal/runtime/runtime.go (1-120) - `Backend`, `Container.ImageDigest`, `ImageBackend` (`ResolveDigest`/`Tag`/`ContainerDigest`) and the still-present reflected `ImageBackendOf`.
- read: internal/runtime/nerdctl.go (60-200) - `Inspect`, `ResolveDigest`, `ContainerDigest`, `Tag`: the nerdctl wire `.Image` is the digest, so the fixture's `containerJSON` already carries it.
- read: internal/instance/instance.go (285-320, 440-490) - the three `runtime.ImageBackendOf` call sites (digest compare, refresh resolve, pin/tag+verify) my change must keep satisfied without the reflection fallback.
- changed: internal/instance/instance_test.go - in `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` only, the observer is now a checked anonymous struct embedding `*testObserveBackend` plus `runtime.ImageBackend` taken from `f.backend.(runtime.ImageBackend)`; every assertion and the plan are byte-identical, so the settings-ordering pin is unchanged.
- ran: go test ./internal/instance/ -count=1 -run TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh -v (before the edit) -> PASS, ok 0.014s; green baseline on current HEAD.
- ran: gofmt -l internal/instance/instance_test.go; go vet ./internal/instance/ -> no output; go test ... -run TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh -v (after the edit) -> PASS, ok 0.013s.
- ran: fixture lint (/tmp/0370/blip, a copy of the tree with `runtime.ImageBackendOf` reduced to the direct assertion and the `reflect` import dropped) -> PASS: the edited test reaches the image surface through its own explicit delegation, not the reflection unwrap.
- ran: lint control (/tmp/0370/control, same direct-only `ImageBackendOf`, wrapper reverted to the plain `testObserveBackend`) -> FAIL "exit 4, want 0; stderr ... resolve the local target of docker.io/searxng/searxng:latest: the runtime cannot report image digests", exactly the 0369 measurement; the fixture change is what closes it.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet/gofmt clean; all packages ok except internal/instance and internal/runtime, whose only failures are TestUpDefaultPinFailureKeepsInstance/exact_alias_row_names_another_digest, TestUpDefaultColdCreatedDigestMismatchFailsStart, TestUpDefaultCallerCancellationDuringReadinessKeepsContainer, TestUpExplicitRecreateCancellationAfterPullKeepsContainer and TestNerdctlInspect/docker_shape; `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` passes.
- ran: same two packages in /tmp/0370/pristine (the tree with only my test block reverted) -> the identical five failures, proving them pre-existing HEAD reds (the 0366 frozen fixtures awaiting the writer's fix), not caused by this edit.
