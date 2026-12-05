---
agent: writer
files:
  - internal/instance/instance.go
  - internal/runtime/runtime.go
  - internal/runtime/nerdctl.go
  - internal/runtime/fake.go
---

## Why

The previous fix covered all named findings and was red solely on a stale Inspect assertion; the assertion is corrected, along with Fake.Publish in the CLI test helper so no port recycling is needed. The scoped source patch was saved for this dispatch after checking worker changes.

## Do

Reapply verified scoped `/tmp/0361/fix-0367.patch` (`git apply --check` then `git apply`, not commit); finish 0367 without rewriting its verified work. Remove unnecessary reflection unwrap completely (direct optional `backend.(runtime.ImageBackend)` is adequate, no production decorator or default-refresh wrapper calls that shim) and remove Fake released-port storage/reuse, supplied by the corrected test fixture. Check exact alias verification rejects missing/ambiguous/wrong rows, created digest checked before Start, cancellation paths honor caller context outside detached failure cleanup. Keep explicit overrides and prior rules. Source only, no commits.

## Read

- `work/0367-fix-refresh-review-findings.writer/job.md` (settled rules and frozen case references); scoped source and patch.
- `TestNerdctlInspect/docker_shape` corrected to expect ImageDigest independent of label; `testCLIHealthyBackend` now uses Fake.Publish for the dated migration composition.

## Done when

Exact `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` green with no formatter hits. No source outside allowlist.

## Stop if

A result survives the scoped fix; log exact finding and evidence.
