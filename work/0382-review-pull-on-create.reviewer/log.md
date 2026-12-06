---
status: done
---
## State
Range: 333d8eb0a2627af30d5694161e9e1ed381f40539..29166db380d4fce1dba99fbeb3035ec501167719
Blocked: -
## Work
- read: work/0382-review-pull-on-create.reviewer/job.md
- read: /tmp/pi-reviewer-0382-68iku2ie/diff.patch
- read: internal/instance/instance.go
- read: internal/runtime/runtime.go
- read: internal/runtime/nerdctl.go
- read: internal/runtime/fake.go
- read: internal/cli/help.go
- read: internal/instance/instance_test.go
- read: internal/runtime/nerdctl_test.go
- read: internal/cli/cli_test.go
- limitation: -
## Findings
- none
## Uncovered
- No state/container; Up with a backend that cancels the caller ctx inside Pull and returns nil (testPullContextBackend's cancelAfterPull) -> exit 4 pull_failed, empty stdout, zero create/start, no instance.json. The post-pull guard is pinned only on the recreate path; cold-start cancellation is tested only after the pull, during readiness.
- State naming a gone id with no labelled containers, same cancel-in-Pull nil backend -> exit 4 pull_failed, no create, the stale instance.json still deleted via recordedGone, empty stdout. Composes the guard with stale-state cleanup; only a real pull error is pinned for stale records.
- Up --image <dated tag or repo@sha256:...> with Backend nil (Detect + the PATH nerdctl fixture) -> exactly one pull of that ref, the create argv ends in it, no --pull/tag/image/images call, com.blip.image label and state Version are that ref. Explicit refs are exercised only through the Fake; the real createArgs is observed only with the default ref.
- A settings-label-mismatch replacement (one pull, create by the selected ref), then a second Up under the same ref -> the second run does only list/inspect, no pull, no settings/state rewrite, prints the same URL. Recreate tests stop at the replacement; healthy-repeat tests start from a cold start, so recreation-then-reuse is uncomposed.
- A labelled orphan with no state (adopt_refused) or a running container whose state URL disagrees (state_mismatch), wired to a pull-denying backend -> exit 5, empty stdout, no pull attempted, no mutation. The rejection cases assert only no create/start/stop/remove; egress-free refusal is unpinned.
