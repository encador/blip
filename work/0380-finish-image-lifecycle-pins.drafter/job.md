---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/runtime/nerdctl_test.go
  - internal/cli/instance_test.go
  - internal/cli/cli_test.go
---

## Why

The initial freeze had intended M16 reds, but cut short the actual readiness replacement with caller cancellation, duplicated the default reuse row instead of exercising M16 digest-created wire shape, and matched independent help fragments instead of the upgrade sequence. Complete those pins before writer dispatch.

## Do

Apply `/tmp/0378/draft-0379.patch` (saved verified test draft). Limit adjustments to: (1) make `TestUpUnhealthyRecreates` or an existing equivalent wait through the actual 30s readiness ceiling with a live caller context, and give replacement a healthy endpoint; assert exact one pull/order, actual new ID and output. Reuse fixture options, no source. (2) Replace the duplicate labelled-Fake M16 row with a representative use of your existing nerdctl PATH fixture: running container with Config.Image digest ref plus mutable selected label and repository target different from the simulated moved tag; log and deny pull and all image-management operations, log/deny mutations, assert direct readiness, exact URL/ID and byte-identical files; no need to model a tag move if the operation is denied, but represent differing identities as fixture inputs. Use explicit allowlists on real CLI command logs. Pin create label on existing PATH create case if not already done. (3) Match contiguous deliberate down-then-up help and the default semantics, not independently present commands. (4) For cancellation after a successful pull reports cancellation before returning, the essential guarantee is no stop/remove/create attempt; pin that using default and/or explicit representative and actual logged ops, plus exit 4 and no stdout. Using exit 4 pull_failed for cancellation at that boundary is acceptable and a missing-behavior red; keep actual command error failure checks unchanged. Keep untouched cases green and no new parallel harness. Avoid extensive history in test comments.

## Read

`work/0379-freeze-pull-on-create.drafter/{job,log}.md`; task case matrix; `/tmp/0378/draft-0379.patch`.

## Done when

Run exact gate on M16; expected existing intended reds, actual readiness red by M16 refresh digest create (not canceled caller), new PATH reuse red by denied pull, new cancellation row red by M16 attempting work after pull completed with canceled context, help red. Record and explain other results. No commit.

## Stop if

A bounded fixture cannot reach its intended pipeline or a requirement conflicts with the frozen scope.
