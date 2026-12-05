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

Freeze M16 behavior through Up/CLI and nerdctl in PATH without production edits or compile-red assertions. The contract is the full Task 1 in the architect job, as restated below.

## Do

Default exactly `docker.io/searxng/searxng:latest`, implicit or explicit. Cover cold (one pull, digest-only create without implicit pull including a simulated port retry, stdout exactly URL, latest label/state); healthy A→A implicit and exact explicit default (one pull, same ID, URL, state/settings bytes and no rewrites); A→B moved tag and a second retarget before create (pull/resolve before stop/remove, create still B, then refresh B and reuse); legacy dated label migration and reuse; pull failure and missing/malformed/unresolvable local digest on recorded healthy exact default (4 pull_failed, empty stdout, no destructive action or settings/state changes), retaining the existing explicit override pull-first failure case. Guards (adopt orphan, corrupt/foreign state, running URL mismatch and extra label) are green already: no pull/probe/mutation. Preserve stale-state cold rules. Cover settings mismatch, stopped, and readiness failure with same ref/digest (one refresh; existing recreate semantics, provision only after removal). Other refs (dated and digest) cold/healthy repeat are green: selected ref only, never refresh on repeat; retain explicit ref-change coverage. Use a PATH fixture through the public boundary for exact argv, pull progress and failure detail, local target not pull text or config ID, actual container digest independent of label, and immutable create. Help for instance and all composed/golden spellings: default :latest, refresh on eligible up, reuse if unchanged, --image override; choose and report exact prose for writer. Help is red. Cases asserting new default behavior above (including stale/recreate with refresh details and exact-default failures) red for missing behavior, unchanged guards and explicit overrides green. If an assertion mixes old/new, arrange for its red to identify missing refresh/identity behavior, not a fixture accident. Existing unrelated fixture assumptions can be made exact explicit dated overrides to remain green; keep these tests' original behavioral assertions. Use loopback fixture URLs. Make no production or plan edits. Report frozen names and each baseline.

## Read

- `work/0360-latest-searxng-image.architect/job.md` task 1 in full
- Existing tests in the allowlist and the runtime/instance implementations as needed. Measured local lookup: `nerdctl image inspect --mode=native --format '{{.Image.Target.Digest}}' <ref>`; `repo@sha256:…` is inspectable. Use `--pull=never` or `--pull never` for digest create; settle the spelling with runner, favor separate argv `--pull`, `never`. Existing container inspect receives `.Image`; a later real retag measurement may require adapting the fixture to a native identity source without weakening assertions.

## Done when

Focused freeze (red for new behavior, unchanged checks green), formatting clean. Log intended red reasons and baseline. Do not commit.

## Stop if

The test cannot run through existing public entry points or the required fixture cannot be produced; record evidence rather than weakening the contract.
