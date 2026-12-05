---
agent: architect
milestone: M16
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

M16 only: managed `blip instance up` must follow the upstream SearXNG release without a blip release. The current binary hardcodes `docker.io/searxng/searxng:2026.11.23-a7163d091`; its healthy path compares only the image and settings labels and skips pulling. Changing the string to `:latest` alone would leave a healthy old container running after the tag moves.

## Do

On approval, add M16 as open in `PLAN.md`, update `DESIGN.md` §3.1 and §9, and append to `DECISIONS.md` before dispatch. Update the current contract only; do not rewrite historical decisions or milestones.

### Task 1 — Refresh the default image on every eligible `up`

Writer: `internal/instance/instance.go`, `internal/runtime/{runtime,nerdctl,fake}.go`, and `internal/cli/help.go`. Drafter: existing `internal/instance/instance_test.go`, `internal/runtime/{nerdctl,runtime}_test.go`, and `internal/cli/{instance,cli}_test.go` as needed.

- Select `docker.io/searxng/searxng:latest` when `--image` is omitted. Explicitly passing that same fully qualified ref has the same refresh behavior. Keep the behavior of all other `--image` refs unchanged: no refresh on healthy reuse, and pull the selected ref before create or before destructive recreation. No flag syntax changes, update daemon, engine/settings changes, or effects on `down` or self-managed instances.
- Within the existing lock, first enforce all ownership, state and running-URL guards. On an eligible default-image run, invoke one real `nerdctl pull` of `:latest`, even when a container is healthy or the image is cached. Forward progress on stderr. Resolve the locally pulled image to its immutable repository digest; compare this with the actual container image identity, not the configured tag or the image config ID. A healthy container with matching digest, image-ref label and settings digest is reused; a changed digest, changed ref/settings, stopped container or failed readiness takes the existing recreate path. Legacy dated-image containers migrate on default `up` without manual `down`. No second pull during create, including the port-allocation retry.
- Create the default-image container from the resolved immutable image, not by looking up the mutable tag again. Keep `com.blip.image` and state `version` as the selected ref (`:latest` for the default); the runtime supplies immutable identity separately. Do not add a state key or change doctor rendering. Use a digest source backed by nerdctl's real output and validate it before use. On this host with nerdctl 2.4.2, `image inspect --mode=native --format '{{.Image.Target.Digest}}'` reported local `:latest` as `sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a`, also resolved by `image inspect` on the matching `repo@sha256:…` ref. For the existing dated container, docker-compatible `container inspect` `.Image` was the repository target digest (`sha256:a7fc…`), not `image inspect` `.Id` (`sha256:99f6…`). Measure identity after retagging in isolation; do not assume inspect's value stays fixed for containers created via a mutable tag.
- A failed pull or inability to resolve a valid digest returns exit 4 `pull_failed`, with empty stdout. Do not stop/remove, rewrite settings, or rewrite state of an existing container on that failure. Existing stale-state cleanup and cold-start settings provisioning rules remain in force. No fallback to cached content on pull failure. Preserve the existing readiness, failure cleanup, one-URL-line stdout, and stderr mutation reporting rules.
- Instance help and its composed/golden spellings describe the `:latest` default, refresh on each eligible `up`, reuse when unchanged, and `--image` as the override. Do not change unrelated help.

| Fixture/action | Expected |
|---|---|
| Empty state and no labelled container; default `up` | Pull the fully qualified `:latest` exactly once; create from the resolved digest without another pull; direct readiness succeeds, stdout is only the URL line, state and image label name `:latest`. |
| Healthy container already created from digest A with matching default ref and settings; successful pull still resolves A | Exactly one refresh pull, no recreate, same container ID and URL, no settings or state rewrite. Cover implicit default and the explicit fully qualified default ref. |
| Healthy container from digest A, default tag and settings unchanged; pull changes the local target to B | Exactly one pull and resolution before stop/remove; a new container uses B even if the tag is retargeted again before create. Refreshing again when the target is B reuses that container. |
| Healthy container created by the old binary from the dated default | Default `up` migrates after successful refresh even if settings are unchanged; subsequent refresh against an unchanged digest reuses the replacement. |
| Healthy recorded container; default pull fails, or pull succeeds but image identity is missing, malformed, or cannot be resolved | Exit 4 `pull_failed`, no URL, no stop/remove/create, same running container and state/settings bytes. Cover matching default ref and preserve explicit-override pull-first failure coverage. |
| Missing state with a labelled orphan, corrupt/foreign state, mismatched running URL, or extra labelled container | Existing error and exit, no pull, probe, or mutation. A stale record with no labelled leftovers still follows cold-start rules. |
| Same default ref/digest but differing settings, stopped container, or failing health check | Existing recreate and readiness behavior, exactly one pull per run, settings still provisioned only after old-container removal on recreate. |
| Explicit dated tag or immutable digest; cold start followed by healthy repeat | Use the selected ref, never pull `:latest`, no additional pull or lifecycle mutation on healthy repeat. Existing explicit ref-change cases still pass. |
| nerdctl PATH fixture for default pull, image resolution, container inspect and create | Exact default pull argv, preserved progress and stderr errors, local lookup not based on pull progress or image config `.Id`, actual immutable identity available to the lifecycle, and create uses the resolved ref without an implicit pull. |

## Read

`DESIGN.md` §3.1, §8–10; `DECISIONS.md` entries for the 2026-11-26 image pin, pull-before-stop, and managed correctness; `internal/instance/instance.go` and existing `Up` cases; `internal/runtime/{runtime,nerdctl,fake}.go` and nerdctl PATH-fixture tests; `internal/cli/help.go` and help/instance cases. The prior isolated runtime method is recorded in `work/0355-managed-engine-set.runner/log.md`.

## Done when

Run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` with no formatter hits at task and milestone close. Use the package/CLI boundaries and existing test idioms; a deterministic test must exercise the same-tag A → B path independently of whether the public tag moves during live runs.

At task and milestone close, use working rootless nerdctl/containerd, an isolated containerd namespace, fresh scratch XDG state/config/runtime directories, loopback publishing and Docker Hub access. Unset `BLIP_SEARXNG_URL` and `SEARXNG_URL`; run with bounded commands and clean up on exit. With a binary built from the job base, start a disposable dated-image instance. Run candidate default `up` in the same isolation and check one live pull, new container ID, actual container digest matching the refreshed target, direct `/healthz` success, and `/config` advertising exactly the existing seven enabled engines. Repeat candidate default `up`: one pull on every run; if the registry digest is unchanged, assert same ID, URL and state/settings bytes; if it moved, verify digest and recreation then obtain an unchanged pair within bounded retries. Run `down` and verify no disposable containers/state remain. Do not touch existing user instances; no external engine queries are required. Record the actual refs/digests and outcomes, distinguishing the live registry smoke from the deterministic moved-tag test.

## Stop if

The real default image cannot be pulled or readied with the unchanged managed settings, image identity cannot be verified and used immutably with nerdctl, or any frozen case/gate fails. Record the exact blocker; do not repin, change the engine set, silently reuse a stale image, or relax the acceptance.
