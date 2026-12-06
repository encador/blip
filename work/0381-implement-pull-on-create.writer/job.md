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

M17 removes automatic image identity/cache management. Keep official `docker.io/searxng/searxng:latest`; default and explicit refs use the same lifecycle, happy reuse needs no registry and does not rewrite files; `down` then `up` is the deliberate refresh. Runner verified 19 expected red leaves, including actual 30s readiness expiration then digest create and the attempted stop after a pull returns with canceled caller context.

## Do

Apply `/tmp/0378/source.patch` (approved scratch `git revert --no-commit 7a5c355`, source Go paths only). Keep the restored simple `Up`/`flow` and nerdctl ordinary create argv, but set `defaultImage` and update `UpOptions`/nearby comments. No image compare, lookup, verify, tags, aliases, special flags, schema, cleanup policy or down change. Restore plain runtime Backend/Container/Spec/Fake. Keep one selected-ref pull before create or replacement (even when cached), preserve order: cold settings then pull, replacement pull then stop/remove then settings, no extra pull on port retry. At the `flow.pull` boundary, do not proceed after an unsuccessful or canceled pull (including nil from `Backend.Pull` with `ctx.Err()!=nil`), exit 4 `pull_failed` no stdout. Keep caller context for all normal calls; cleanup remains bounded detached. Maintain guards, stale state deletion, direct readiness and chosen labels/state/output.

`instanceHelp` flags block: identify `docker.io/searxng/searxng:latest` as the official default, ref overrides only on up, pulls the selected ref only before a create or replacement, reuses a healthy instance whose ref and settings are unchanged, and 'To upgrade deliberately, run blip instance down then blip instance up.' Preserve composed/golden behavior; see contiguous facts in the frozen CLI case. An 'official SearXNG image' sentence can follow the default-ref phrase.

## Read

Scope above; `/tmp/0378/source.patch`; frozen pins `TestUpColdStart`, `TestUpIdempotent`, `TestUpHealthyDefaultReuseDeniesImageOperations`, `TestUpDigestCreatedReuseDeniesImageOperationsOnPath`, `TestUpDownUpPullsOnceAndCreatesBySelectedRef`, `TestUpDatedDefaultRecreatesBySelectedRef`, `TestUpExplicitRefsPullOnlyTheSelectedRef`, `TestUpUnhealthyRecreates`, `TestUpRecreatePullFailureKeepsContainer`, `TestUpRecreateCancellationAfterPullSkipsDestructiveCalls`, `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef`, `TestHelpInstanceDescribesLatestDefaultAndPullOnCreate`, restored guard/cleanup tests and `TestNerdctlInspect`.

## Done when

Exact project gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` green with no formatter output, no out-of-scope changes; log verification. Runner owns live acceptance. Do not commit.

## Stop if

A frozen case or behavior cannot be implemented within these five files.
