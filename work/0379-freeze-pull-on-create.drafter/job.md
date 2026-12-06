---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/runtime/nerdctl_test.go
  - internal/runtime/runtime_test.go
  - internal/cli/instance_test.go
  - internal/cli/cli_test.go
---

## Why

M17 keeps `docker.io/searxng/searxng:latest` but pulls the selected ref only before create/replacement; matching healthy instances (including M16 digest-created ones and moved tags) need no registry. Runtime owns caching; no digest checks or alias commands by the CLI. Restore pre-M16 lifecycle cases rather than port the digest suite.

## Do

Apply `/tmp/0378/tests.patch` (runner-generated `git revert --no-commit 7a5c355` in a detached disposable checkout, scoped to tests). Fix default/help expectations and add only uncovered focused pins at existing Go/CLI boundaries; no prod changes. Baseline against current M16: red for absent M17 behavior (strict default create ref/argv, default no-pull reuse, deliberate cached restart create-by-tag, new help; other default rows red only if they assert newly required no-image-management behavior), green for unchanged lifecycle/state and explicit refs. Replace any source-private expectations absent in current M16 with behavioral observations, not a source shim.

Case list: absent/cached default up with one explicit latest pull, create same ref, loopback direct readiness, URL-only, selected ref in state/label, no digest/tag/alias operations; port retry doesn't repull. Healthy matching implicit/explicit latest and M16 digest-created selected-latest with upstream tag now different: deny all pull/image-management operations (log attempted denials), same ID/URL/state/settings and no mutation. Down/up cached latest: no image/cache mutation by down, one explicit pull and new create by latest. Changed settings/selected ref including dated legacy, stopped and actual readiness failure: pull once before stop/rm; create by selected ref. Failed pull replacement leaves old container and both files unchanged and emits exit 4 pull_failed with no stdout; cancellation cannot stop/rm/create after canceled pull. Reuse restored guards, stale state, settings order, cleanup, explicit dated/digest and flag/composed help cases; only add assertions where missing. Help: official/default latest; pulls only before create or replacement, healthy unchanged ref/settings reuse, deliberate `blip instance down` then default `blip instance up`. For representative composition use existing helper idioms and one realistic PATH fixture instead of a parallel harness.

## Read

Scoped existing tests and relevant case list/acceptance in `work/0377-simplify-managed-image.architect/job.md`; production signatures for freeze compilation; `/tmp/0378/tests.patch`.

## Done when

Classify observed baseline for every touched/new case and exact project gate (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`), no unrelated failures. Worker log lists exact names and measured baseline reasons, restored vs new coverage, any limits. No commit.

## Stop if

A needed fixture cannot reach the intended path or a test cannot match the specified baseline within the scope.
