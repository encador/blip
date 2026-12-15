---
agent: writer
mode: source
files:
  - internal/instance/instance.go
  - internal/instance/down.go
  - internal/runtime/nerdctl.go
  - internal/cli/help.go
  - internal/state/state.go
---

## Why

M21 Task 1 makes lifecycle refresh explicit and teardown attributable, without client behavior changes except the fixed account-home state path.

## Do

Implement Up, Down, directory locking, account path, nerdctl scoped removal, and composed help only in the five allowed files. Honor all Task 1 rules. Frozen tests at 30b984b are acceptance, do not edit them. State seam signature `state.LookupAccountHome func(uid string) (string, error)` with default OS account lookup, no production env. Prefer plain typed warning for zero-exit anonymous-volume failures so Down can distinguish later warnings and cold cleanup can identify the cause. Compare list and recorded ID with inspected canonical ID (short-ID support, not comparing unrelated prefixes to each other). Best effort never force or sweep unverified IDs; preserve the directory inode. Readiness remains bounded, and caller cancellation differs from readiness expiration. Read PR contract sections before writing; choose simplest implementations. Run focused tests and report fixture/assertion issues without modifying tests. No real managed-instance commands, no service except loopback fixtures. No commits or branch operations.

## Read

- `work/0399-managed-instance-output.architect/job.md` Task 1 in full
- All allowlisted sources and frozen supporting tests as needed

## Done when

- Task 1 source implemented, isolated checks verified, any remaining issues identified in the log.

## Stop if

- The approved rules cannot be met within the five source paths. Do not enlarge scope.
