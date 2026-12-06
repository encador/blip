---
status: done
---
## State
Base: 19d9290a581561d0e7b1cd7933011711dd75bacb
Done: Applied the saved scoped patch, removed the reflect-based `ImageBackendOf` unwrap so the flow uses direct `backend.(runtime.ImageBackend)` assertions, and removed the Fake's released-port storage/reuse. The exact alias verifier rejects absent, malformed, ambiguous and wrong exact-Name rows; a default created container's digest is checked before Start; ordinary/recreate operations use the caller context and only failure cleanup is detached. Build, vet and gofmt are clean. The full gate is red only in one frozen instance test whose test decorator stops satisfying the now-direct optional interface.
Blocked: `internal/instance/instance_test.go:5735` `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` wraps the real backend in `testObserveBackend`, which embeds only `runtime.Backend` (instance_test.go:3734), then runs a default refresh through `UpOptions{Backend: observed}`. With the required direct assertion, the wrapper does not satisfy `runtime.ImageBackend`, so the run exits 4 `pull_failed`: `resolve the local target of docker.io/searxng/searxng:latest: the runtime cannot report image digests`. Removing the reflection unwrap therefore needs a fixture change outside `files:` (the wrapper must expose the image operations or the case must use an explicit ref); the test must not be edited here.
## Work
- read: work/0369-finish-refresh-review-fix.writer/job.md - the frozen task and allowlist.
- read: work/0369-finish-refresh-review-fix.writer/log.md - the stamped base.
- read: work/0367-fix-refresh-review-findings.writer/job.md - settled rules and named frozen cases.
- read: work/0367-fix-refresh-review-findings.writer/log.md - previous verified work and the earlier stale-Inspect block.
- read: /tmp/0361/fix-0367.patch - the saved scoped source patch.
- read: internal/instance/instance.go - flow decision, refresh/pin, recreate/create paths and cleanup contexts.
- read: internal/runtime/runtime.go - Backend/Container/ImageBackend and the reflection unwrap.
- read: internal/runtime/nerdctl.go - Inspect, ResolveDigest, Tag and the new exact-row VerifyAlias.
- read: internal/runtime/fake.go - stored identities, aliases, create/remove port bookkeeping.
- read: internal/instance/instance_test.go (selected ranges) - named M16 cases, fake-nerdctl plan, alias-row fixture and the `testObserveBackend` wrapper that now defines the block.
- read: internal/runtime/nerdctl_test.go - the corrected `TestNerdctlInspect/docker_shape` assertion.
- read: internal/cli/instance_test.go (package header only) - confirmed the CLI helper is the external fixture changed by job 0368; no edit.
- read (grep): work/0364/0365/0368 logs - located the prior released-port justification and the corrected CLI fixture.
- changed: internal/instance/instance.go - applied the saved patch: refresh compares the existing Inspect's `Container.ImageDigest`, pin tags then verifies the exact alias, the created default container's digest is checked before Start, cancellation during default readiness returns `pull_failed` without a second pull, and recreate/stop/remove/pin/create use the caller context; also replaced the three `runtime.ImageBackendOf` calls with direct `backend.(runtime.ImageBackend)` assertions.
- changed: internal/runtime/runtime.go - applied the saved interface/doc changes (VerifyAlias replaces ContainerDigest); removed `ImageBackendOf` and the `reflect` import so no reflection unwrap remains.
- changed: internal/runtime/nerdctl.go - applied the saved patch: Inspect fills `Container.ImageDigest` from docker-shape `.Image`, removed duplicate-inspect ContainerDigest, added exact full-Name JSON-row VerifyAlias with absent/malformed/ambiguous/wrong rejection.
- changed: internal/runtime/fake.go - applied the saved identity/tag/VerifyAlias changes; removed the `released` map, its Remove recording and its Create reuse and init, so a removed container's port is not recycled.
- ran: /tmp/0369 unified-diff dry-run against /tmp/0361/fix-0367.patch -> all 16 hunks matched. `patch` is unavailable and writer rules forbid git, so the saved patch was applied by the same dry-run reader/writer rather than `git apply --check`/`git apply`.
- ran: go build ./... && go vet ./... && gofmt -l . -> clean, no output.
- ran: go test ./internal/runtime/ -count=1 -run TestNerdctlInspect -v -> PASS (corrected docker_shape and NotFound cases).
- ran: go test ./internal/instance/ -count=1 -run 'TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh|TestUpDefaultPinFailureKeepsInstance|TestUpDefaultColdCreatedDigestMismatchFailsStart|TestUpDefaultCallerCancellationDuringReadinessKeepsContainer|TestUpExplicitRecreateCancellationAfterPullKeepsContainer|TestUpDefaultReadinessFailureRecreatesAfterOneRefresh' -v -> all PASS except `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` at instance_test.go:5739 with the direct-interface `pull_failed` above; the other five named cases pass.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet/gofmt clean; every package ok except internal/instance, whose only failure is the same TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh.
