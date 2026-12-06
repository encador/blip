---
agent: architect
milestone: M17
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
  - internal/instance/instance.go
  - internal/instance/instance_test.go
  - internal/runtime/runtime.go
  - internal/runtime/nerdctl.go
  - internal/runtime/fake.go
  - internal/runtime/nerdctl_test.go
  - internal/runtime/runtime_test.go
  - internal/cli/help.go
  - internal/cli/instance_test.go
  - internal/cli/cli_test.go
---

## Why

M17 only, following completed job 0360 (M16). Keep the upstream `:latest` default without Blip managing image versions, digests, or local digest aliases. The user chose to pull only when creating or replacing a container, reuse a healthy instance without the registry, and make deliberate upgrades `blip instance down` then `blip instance up`.

## Do

On approval, mark M17 open in `PLAN.md`, freeze the current contract in `DESIGN.md` §9, and append to `DECISIONS.md`. Preserve the historical M16 record. Clarify the existing PLAN issue: automatic alias creation is removed by M17; old cache aliases are not deleted by Blip.

### Task 1 — Pull a selected ref only before create or replacement

Writer: `internal/instance/instance.go`, `internal/runtime/{runtime,nerdctl,fake}.go`, `internal/cli/help.go`. Drafter: existing `internal/instance/instance_test.go`, `internal/runtime/{nerdctl,runtime}_test.go`, `internal/cli/{instance,cli}_test.go` as needed.

Use `git revert --no-commit 7a5c355` (the M16 implementation squash) in a disposable detached worktree at `7a5c355` to prepare the reverse change. Apply only the scoped Go paths to the task branch, separating the test and production paths for the drafter and writer. Do not bring across the reverse changes to `PLAN.md` or `work/`, revert the M16 documentation commits, or reset a branch. Then replace the restored pinned default with `docker.io/searxng/searxng:latest` and update its help, comments and test expectations. Leave image identity and caching to nerdctl; do not replace M16's version logic with new machinery.

- Keep `docker.io/searxng/searxng:latest` as the default; `--image` still accepts a nonempty ref, including a user-supplied tag or digest, passed through as selected. All refs share the same lifecycle. A healthy recorded instance with matching ownership, URL, selected image-ref label and settings digest is reused without contacting the registry, changing containers or rewriting state/settings. This includes a running M16 container whose selected label is `:latest` even if it was created with a digest, and when the upstream tag has moved.
- Issue one explicit `nerdctl pull` of the selected ref before each create or replacement, even if it is cached. Create using that ref and ordinary nerdctl cache behavior; no M16-specific create flags, extra image lookup, tag mutation, digest comparison, or pre-start digest verification. Preserve existing port retry. A dated legacy label selected by the pre-M16 default differs from `:latest` and still triggers replacement under the existing label rules. A changed image-ref/settings label, stopped container, or actual readiness failure still triggers replacement. Preserve pull-before-stop/remove: `pull_failed` is exit 4 with no URL and no changes to an existing container, state or settings. Preserve current stale-state cleanup, readiness, cancellation (no destructive work after a canceled pull; cleanup still uses its existing bounded detached context), and settings provisioning order.
- Restore the pre-M16 tests for the reverted files instead of porting the digest and alias suite. Use existing cases for lifecycle, state guards, cancellation, failure cleanup, readiness and managed URL rules, settings, and explicit refs; update default-ref and help expectations, and add a focused assertion only where the acceptance below is not already covered. Do not change Docker Hub access, SearXNG settings/engines, the doctor/search contract, dependencies, state schema, or `instance down`. Do not list/remove/prune existing image aliases as part of Blip. State `version` and `com.blip.image` remain the selected ref.
- Update composed instance help to say what `:latest` is, when pulls occur, that a healthy instance with unchanged ref/settings is reused, and that `down` then default `up` is the deliberate upgrade. Preserve flag semantics and the URL-only stdout contract.

| Fixture/action | Expected |
|---|---|
| Empty state; default `up` with image absent or cached | One explicit pull of the fully qualified `:latest`, create by the same ref, direct readiness, URL-only stdout, selected ref in label and state, no image-digest lookup or tag registration. A create port retry still does not issue another explicit pull. |
| Healthy matching default; deny all nerdctl pull/image-management operations | Success with same URL, container ID, state and settings; no pull or mutation. Cover implicit default, explicitly selecting the same ref, and a container created by M16 with a digest ref but a matching selected label. A moved tag is not itself a reason to recreate. |
| Healthy default then `down`/`up`, cached `:latest` | `down` removes the old instance and state without touching the cache; the next `up` explicitly pulls `:latest` and starts a new container from that ref. |
| Image-ref label (including legacy dated default) or settings digest changes, container stopped, or readiness really fails | Exactly one explicit pull of the selected ref before stop/remove; create from the ref and retain existing state/settings rules and output. |
| The selected ref cannot be pulled on replacement | Exit 4 `pull_failed`, empty stdout, no stop/remove/create, same old container and state/settings bytes. Preserve explicit-override and cancellation cases. |
| State/ownership/URL rejection and stale-state cases | Keep existing errors and no-pull/no-mutation guarantees on rejection; stale unlabelled records that point to a gone container still take the cold path. |
| Explicit dated tag or immutable digest | Keep passing the chosen ref through unchanged; do not pull `:latest`; healthy repeat has no pull. |

## Read

`DESIGN.md` §3.1 and §9–10; M16 and M17 in `PLAN.md`; pull-first and managed-correctness decisions and the M16 decision in `DECISIONS.md`; `internal/instance/instance.go` and current lifecycle tests; `internal/runtime/{runtime,nerdctl,fake}.go` and nerdctl PATH fixtures; instance help and CLI cases. `work/0361-latest-searxng-image.runner/log.md` records the M16 runtime setup and digest-alias outcome.

## Done when

At task and milestone close run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` with no formatter hits. Freeze the changed behavior at the existing package/CLI boundaries. Deterministic cases must distinguish the absence of image-management calls from a successful call returning a cached image.

At task and milestone close, run a bounded live smoke with rootless nerdctl/containerd, isolated namespace, isolated nerdctl data root, fresh writable XDG state/config/runtime/temp directories, loopback publishing and Docker Hub access. Unset both URL env vars. From the job base, start a disposable M16 instance using the default. Run candidate default `up` with a PATH wrapper tracing commands and rejecting pull and image management: same ID, URL and state/settings bytes, direct readiness, no attempted image operation. Run candidate `down`, then candidate default `up` with real pull allowed and the cached tag still present: exactly one explicit `pull` of `:latest`, no digest/alias commands, actual create ref `:latest`, new ID, direct health and exactly the existing seven enabled engines in `/config`. Final `down` and remove isolated resources. Do not touch existing user containers, state, or caches; no external engine queries. Local digest observations by the smoke harness are allowed, not by the candidate.

## Stop if

The scoped simplification breaks existing lifecycle cases, cannot reuse the disposable M16 instance without registry calls, or the refreshed default cannot be pulled and readied with unchanged settings. Record the exact blocker; do not restore automatic image version tracking or silently relax acceptance.
