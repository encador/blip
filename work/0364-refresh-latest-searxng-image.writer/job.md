---
agent: writer
files:
  - internal/instance/instance.go
  - internal/runtime/runtime.go
  - internal/runtime/nerdctl.go
  - internal/runtime/fake.go
  - internal/cli/help.go
---

## Why

Eligible `instance up` must track upstream SearXNG without losing healthy reuse. On isolated real nerdctl 2.4.2, native image inspect `.Image.Target.Digest` was the repository target, and Docker-shape container `.Image` remained that repository target before/after retag, for mutable and immutable creates. Image config `.Id` is not identity. After tag pull, `image inspect repo@digest` succeeds but `create --pull never repo@digest` fails `image not available` until `nerdctl tag repo:latest repo@digest` registers the exact local alias; after registering it, create still works when latest points elsewhere. Wrong alias lookup may return empty, so validate. Real latest preflight with this recipe and unchanged managed settings returned direct healthz 200 and the seven engines.

## Do

Implement full architect Task 1 in allowed files. Wire `instance.Up`/`flow.decide`, `pull`, `recreate`, cold start and `createStartWait`, runtime `Backend`/`Container`/`Spec`, `nerdctlBackend`, `Fake`, `helpInstance` as needed. Only exact `docker.io/searxng/searxng:latest` (omitted or explicit) is a refresh. Under the lock, after all ownership/state/running URL guards, exactly one `nerdctl pull` with progress to stderr and local canonical `sha256:` + 64 lowercase hex digest validation, before using healthy readiness/reuse. Compare actual container `.Image` separately from selected label; keep label and state version as `:latest`. For create/recreate only, register exact alias with `tag <selected latest> <repository@digest>` and validate its expected target before destructive work. Use `image inspect --mode=native --format '{{.Image.Target.Digest}}' <ref>`; no decoding pull output, rereading latest to pick a create image, or implicit pull. Use `create … --pull never <repository@digest>` (separate pair after labels) on both attempts. Keeping old create argv for explicit dated and explicit digest refs is part of the contract; the runtime fixture marks resolved create with a selected-ref label different from the digest create ref. Forward error details without resetting state/settings or removing a recorded container on pull/resolve/pin failure (`pull_failed` 4, empty stdout); preserve stale-state/cold provisioning and cleanup rules. Only pin when creating/recreating; no tag on reuse. Keep `down`, settings and doctor unchanged. Help must include `overrides the default`, the full latest ref, `pulled on every eligible up`, `reused when the container already matches the pulled digest`, `down rejects` in instance flags block only; wrap readably, qualify reuse as healthy with unchanged settings.

## Read

- Architect task 1 in `work/0360-latest-searxng-image.architect/job.md` and scoped sources.
- Frozen tests: `TestUpDefaultColdStartPullsLatestOnceAndCreatesByDigest`, `TestUpDefaultColdStartPortRetryPullsOnce`, `TestUpDefaultHealthyReusesAfterOneRefresh`, `TestUpDefaultMovedTagRecreatesByResolvedDigest`, `TestUpDefaultLegacyDatedMigratesThenReuses`, `TestUpDefaultRefreshFailureKeepsInstance`, `TestUpDefaultPinFailureKeepsInstance`, `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh`, `TestUpDefaultStoppedRecreatesAfterOneRefresh`, `TestUpDefaultReadinessFailureRecreatesAfterOneRefresh`, `TestUpExplicitRefsPullOnlyTheSelectedRef`, `TestNerdctlCreateImmutableRefPinsNoPull`, `TestHelpInstanceDescribesLatestDefaultAndRefresh`; existing guards/failure checks.

## Done when

The exact project gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` is green with no formatter hits, no scope creep. The runner separately executes the real isolated candidate gate. Do not commit.

## Stop if

Any contract case needs a change outside this scope; report evidence.
