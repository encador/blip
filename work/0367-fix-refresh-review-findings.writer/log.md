---
status: done
---
## State
Base: d0abde7a1681b567e0336883d4577790f04ed9e0
Done: All source changes in the job's allowlist are implemented and the named instance regressions pass: the refresh reads the actual digest from the one Inspect, verifies the registered alias by exact `images --no-trunc --format '{{json .}}'` Name rows, checks the created default container's digest before Start, keeps only failure cleanup cancellation-detached, and treats default caller cancellation during readiness as exit 4 pull_failed with no second pull. The project gate is red only in one frozen runtime test that still pins the old empty ImageDigest.
Blocked: `internal/runtime/nerdctl_test.go` `TestNerdctlInspect/docker_shape` (assertion at nerdctl_test.go:518) requires `runtime.Container.ImageDigest == ""` from Inspect, while `## Do` requires "Read actual digest from existing docker-shape `Inspect` into `Container.ImageDigest`". Both cannot hold, and the test is outside `files:` and must not be edited. The failure is exactly: got `ImageDigest:sha256:0b104e2e...` in the returned Container, want empty.
## Work
- read: work/0367-fix-refresh-review-findings.writer/job.md - the frozen task.
- read: work/0367-fix-refresh-review-findings.writer/log.md - the stamped base.
- read: internal/instance/instance.go - the flow and its recreate/pin/createStartWait/cleanup paths.
- read: internal/runtime/runtime.go - Backend/Container/ImageBackend and ImageBackendOf.
- read: internal/runtime/nerdctl.go - nerdctl inspect, resolve, tag, create argv and not-found mapping.
- read: internal/runtime/fake.go - Fake identities, tags, ports and call log.
- read: internal/instance/instance_test.go - the named frozen M16 cases, the fake-nerdctl fixture and the cancellation helpers (the job's Read).
- read: internal/runtime/nerdctl_test.go - TestNerdctlInspect, forced by the gate failure; this is the stale assertion the block names (beyond `## Read`).
- read: internal/cli/search_test.go - TestInstanceSubcommandWithGlobalsBeforeWord, to identify the existing test that needs the Fake's released-port reuse (beyond `## Read`).
- read: internal/cli/instance_test.go - testCLIHealthyBackend, to confirm that case seeds a dated container and expects a healthy default up (beyond `## Read`).
- read: work/0366-pin-refresh-review-findings.drafter/job.md - confirms the fixture expects the digest to come from the initial Inspect with no second inspect (beyond `## Read`).
- changed: internal/instance/instance.go - decide() compares `container.ImageDigest` from the existing Inspect with the pulled digest; pin() verifies the exact alias rows via `ImageBackend.VerifyAlias`; createStartWait inspects a created default container before Start and fails start_failed with detached cleanup on mismatch or inspect error; removed the detached mutation context and opCtx so recreate/pin/stop/remove/create use the caller's context; a default readiness failure caused by caller cancellation returns pull_failed without a second pull; failure cleanup remains the only detached context.
- changed: internal/runtime/runtime.go - documents Container.ImageDigest as Inspect's wire identity and replaces ImageBackend.ContainerDigest with VerifyAlias; the optional surface is now resolve, tag and exact-alias verification.
- changed: internal/runtime/nerdctl.go - Inspect fills Container.ImageDigest from the docker-shape `.Image`; removed the duplicate-inspect ContainerDigest; added VerifyAlias, which reads one `images --no-trunc --format '{{json .}}'` listing and rejects absent, mismatched, ambiguous and non-JSON rows.
- changed: internal/runtime/fake.go - ResolveDigest answers only a stored ref or its own digest ref (unknown refs are NotFound), Tag records the exact target alias from the stored source, VerifyAlias checks only that exact stored alias, and ContainerDigest is gone; kept the released-port reuse because an existing test needs it (see the third `ran:` entry).
- ran: go build ./... -> ok.
- ran: go vet ./... -> no output (clean).
- ran: gofmt -l . -> no output (no formatter hits).
- ran: go test ./internal/instance/ -count=1 -> ok (49.731s), including TestUpDefaultPinFailureKeepsInstance, TestUpDefaultColdCreatedDigestMismatchFailsStart, TestUpDefaultCallerCancellationDuringReadinessKeepsContainer, TestUpExplicitRecreateCancellationAfterPullKeepsContainer and TestUpDefaultReadinessFailureRecreatesAfterOneRefresh.
- ran: go test ./internal/cli/ -count=1 -run TestInstanceSubcommandWithGlobalsBeforeWord -> ok; this is the exact existing case that needs the Fake's released-port reuse after a recreate, so that workaround was preserved rather than removed.
- ran: go test ./internal/runtime/ -count=1 -run TestNerdctlInspect -> FAIL at nerdctl_test.go:518: got Container.ImageDigest `sha256:0b104e2e...`, want empty; this is the blocked conflict.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> every package ok except internal/runtime, whose only failure is the same TestNerdctlInspect/docker_shape assertion.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./internal/instance/ -count=1 (after the final comment cleanup) -> build, vet and formatter clean; instance ok in 49.858s.
