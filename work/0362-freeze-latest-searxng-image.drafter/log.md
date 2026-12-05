---
status: done
---
## State
Base: 7abe88cad491db6d4fb972e991d743f7e5c60bb1
Done: Frozen M16 task 1 through `instance.Up`/CLI and a nerdctl PATH fixture; 11 intended reds (9 instance, 1 runtime argv, 1 help), all other tests green, formatting clean. No production/plan edits, no commit.
Blocked: -

## Work
- read: `work/0362-freeze-latest-searxng-image.drafter/job.md`, `work/0360-latest-searxng-image.architect/job.md` (task 1 in full), `work/0361-latest-searxng-image.runner/{job,log}.md`, `PLAN.md` M16, `DESIGN.md` §3.1/§9 (lines 122-145, 630-730), `DECISIONS.md` 2026-12-05 M16 entry, `work/0355-managed-engine-set.runner/log.md`, `AGENTS.md`.
- read: `internal/instance/instance.go` (whole), `internal/instance/instance_test.go` (whole), `internal/runtime/{runtime,nerdctl,fake}.go`, `internal/runtime/{runtime,nerdctl}_test.go`, `internal/cli/help.go`, `internal/cli/instance_test.go`, `internal/cli/cli_test.go` (help/golden regions).
- changed: `internal/instance/instance_test.go` - renamed the legacy constant to `testDatedImage`, added `testLatestImage` + measured digest constants (latest target `0b104e…`, dated container `.Image` `a7fc60…`, dated config `.Id` `99f681…`, synthetic moved B/C, decoy pull-text digest); pinned `Image: testDatedImage` on the 41 pre-existing flow cases that are not about the default (keep their assertions); added `testWantNoRefresh` to the guard/reuse cases; appended the nerdctl PATH fixture and the 10 new default-behaviour tests.
- changed: `internal/runtime/nerdctl_test.go` - added `TestNerdctlCreateImmutableRefPinsNoPull` (immutable ref last, separate `--pull never` pair, labels keep `:latest`).
- changed: `internal/cli/instance_test.go` - renamed `cliDatedImage`; the healthy-reuse, pull_failed/start_failed registry, URL-flag and CLI-success cases now pass `--image cliDatedImage` so their original assertions stay green.
- changed: `internal/cli/cli_test.go` - added `TestHelpInstanceDescribesLatestDefaultAndRefresh` over `--help`, `instance [up|down] --help`; requires the new facts only in the flags block so `TestHelpUntouchedRegionsStayByteForByte` stays green byte-for-byte.
- ran: fixture lint through the real pipeline (`Up` -> `Detect` -> real nerdctl backend -> fake `nerdctl` on PATH). Current tree accepted the fixture's `ps`, docker-shape container inspect, create id, published port, settings and readiness: measured log `[list pull:<ref> create start:ctr-1 inspect]` and a written state/URL. Because the current flow never asks for a local target, the image-lookup arms were exercised directly against the same generated script: `image inspect --mode=native --format '{{.Image.Target.Digest}}' <ref>` -> first answer B and later C, `{{json .}}` -> `.Id` config-id decoy + target digest + RepoDigests, `{{.Id}}` -> config-id decoy, native per-id container inspect -> A for the recorded id and B for the created id. So every fact the cases assume (ids, pull/create counts, ports, digest/label separation) is produced by the fixture, never assumed.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build/vet clean, no formatter hits; 11 top-level reds, everything else green.

## Frozen names and baselines

Fixture contract the writer must satisfy (PATH fixture, real backend, public `Up`):
- default pull argv exactly `nerdctl pull docker.io/searxng/searxng:latest`, once per eligible run, progress and stderr forwarded verbatim.
- local target comes only from a native image lookup (the fixture answers `image inspect`, `--mode=native`, digest template, JSON and RepoDigests spellings); pull's `Digest:` text and the image config `.Id` are decoys.
- container identity is the actual image, independent of `com.blip.image`: docker-shape `.Image` or native `Image.Target.Digest`, per container id.
- create image is the last argv element, `docker.io/searxng/searxng@sha256:<resolved target>`, with the separate pair `--pull`, `never`; labels keep the selected ref `:latest`; the allocation retry must not pull again.
- state `version` and `com.blip.image` remain the selected ref, not the digest.

- `TestUpDefaultColdStartPullsLatestOnceAndCreatesByDigest` — RED: measured `[list pull:…2026.11.23-a7163d091 create start:ctr-1 inspect]`; missing `:latest` refresh and local resolution (create would still be the tag).
- `TestUpDefaultColdStartPortRetryPullsOnce` — RED: same pull; measured two creates, no resolution. Asserts 1 pull, 1+ lookups, 2 creates both digest refs with `--pull never` and different ports.
- `TestUpDefaultHealthyReusesAfterOneRefresh` (implicit + explicit exact default) — RED: implicit measured `[list inspect pull:<dated> stop:ctr-1 remove:ctr-1 create …]` (old default label mismatch); explicit measured `[list inspect]`, no refresh at all.
- `TestUpDefaultMovedTagRecreatesByResolvedDigest` — RED: measured `[list inspect pull:<dated> stop:ctr-1 remove:ctr-1 create start:ctr-2 inspect]`, no resolution; asserts pull+resolve before stop/remove, create keeps B while a later lookup answers C, then a B refresh reuses.
- `TestUpDefaultLegacyDatedMigratesThenReuses` — RED: measured `[list inspect]` (old dated default equals the label, so the healthy path never refreshes); asserts migration after refresh then reuse on unchanged latest.
- `TestUpDefaultRefreshFailureKeepsInstance` (pull fails / missing / malformed / unresolvable target) — RED: pull row pulls the dated ref; the other three measured exit 0 and a recreate (label `:latest` vs old default), with no local lookup at all. Asserts 4 `pull_failed`, empty stdout, no create/start/stop/remove, state and settings bytes untouched; pull row also asserts the stderr detail is carried.
- `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` — RED: measured `[list inspect pull:<dated> stop:ctr-1 remove:ctr-1 create start:ctr-2 inspect]`; asserts one refresh, resolve before stop, settings still old at pull/stop/remove and embedded at create.
- `TestUpDefaultStoppedRecreatesAfterOneRefresh` — RED: same measured log; asserts one refresh then the existing recreate path.
- `TestUpDefaultReadinessFailureRecreatesAfterOneRefresh` — RED: measured `[list inspect pull:<dated> stop:ctr-1 remove:ctr-1 create start:ctr-2 inspect stop:ctr-2 remove:ctr-2]`; asserts one refresh for the whole run and the cleanup.
- `TestNerdctlCreateImmutableRefPinsNoPull` (runtime) — RED: measured create argv ends `… -v <src>:<dst>:ro docker.io/searxng/searxng@sha256:0b104e…` with no `--pull` at all.
- `TestHelpInstanceDescribesLatestDefaultAndRefresh` (cli) — RED: measured `--image string    image ref for up (default the pinned build); down rejects it` — no `:latest`, refresh, reuse or override wording.

GREEN pins retained/added:
- `TestUpExplicitRefsPullOnlyTheSelectedRef` (dated tag and immutable digest): cold pulls only the selected ref, creates/labels/state it, healthy repeat neither pulls nor mutates; never `:latest`.
- All pre-existing instance tests, after pinning the exact dated override where they are not about the default: cold start, fresh secrets, idempotent + short-id variants, stale-state cold start, settings/image label recreate, stopped, settings compare, readiness/redirect/deadline, cleanup/leftover, lock, backend mismatch, malformed record, down suite.
- Guards now also assert no refresh: adopt_refused, every state_mismatch row, backend mismatch (both), malformed/incomplete record, running URL disagreements, invalid published port, settings_write.
- `TestUpRecreatePullFailureKeepsContainer` (explicit override pull-first failure) unchanged.
- `TestHelpUntouchedRegionsStayByteForByte` instance goldens unchanged and green (new help facts constrained to the `Flags:` block).

## Prose and spelling decisions for the writer (report)
- Help `--image` line (exact; facts asserted are substrings): `      --image string    image ref for up; overrides the default docker.io/searxng/searxng:latest, which is pulled on every eligible up and reused when the container already matches the pulled digest; down rejects this flag`
- Create no-pull spelling: separate argv `--pull`, `never` (per job "favor separate argv"); pinned exactly, so `--pull=never` would red.
- Local-lookup argv spelling is deliberately not pinned; the fixture serves the native inspect route measured in the architect job, and the assertions are on the resolved create and the decoys, per the runner's "keep assertions on behavior".
