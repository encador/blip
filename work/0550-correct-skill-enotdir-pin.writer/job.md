---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
---

## Why

`task check` reaches uncached tests and fails only `TestSkillFailureEscapesDynamicFilesystemDiagnostic` at the install `requireAbsent` postcondition. The `.agents` fixture is an intentionally regular file; Linux Lstat on its unreachable descendant correctly reports ENOTDIR, not `os.IsNotExist`. The remove-side shared path has the same mistake. The resolved diagnostic assertions already passed before this failure; changing operations to return ENOENT would break the contract.

## Do

Tests-only: correct the two shared-descendant postconditions in that one test while preserving all output, path and filesystem guarantees. Check that `.agents` itself still is a regular file (Lstat, not a followed symlink) with its original bytes after each operation; that proves no descendant wrapper exists. Keep the Claude installed/removed, sentinel, and exact escaped path and streamed diagnostic checks unchanged. Do not weaken global helper semantics; do not change source or add alternate behavior. Run offline.

## Read

- `internal/cli/cli_test.go` — `TestSkillFailureEscapesDynamicFilesystemDiagnostic` and existing file check helpers.

## Done when

Focused fixture and `task check` pass; formatter clean. Log results; leave patch uncommitted.

## Stop if

An approved assertion cannot be made true with the existing deterministic fixture and exact test scope.
