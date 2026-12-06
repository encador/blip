---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Runner freeze review found omissions in the new M13 boundary assertions: a pull is not in testWantNoMutations, mtime alone cannot detect replacement, Request lacks a Method field, and state bytes alone do not prove no rewrite. Also streamline the new tests (596 added lines); use table-driven setup for the duplicated running/cold redirect and settings cases and existing helpers where possible.

## Do

Only revise the new M13 tests/helpers. Pin URL-specific stderr (mention URL and expected or offending endpoint, without full wording), forbid pull on refusal and running redirect paths, and observe exact GET traces (including no other requests; fixture handlers can capture method). Use file identity plus aged mtime where state is not to be rewritten, and file identity/bytes/mtime/mode for settings (also at create for equal-byte settings; observe the actual spec bind source). At the cold direct response assert os.ErrNotExist, not merely any stat error. Persistent redirects must retry and fail on caller deadline, not prematurely; use public context and observed requests, with tolerant time bounds. Avoid adding complexity unrelated to the contract. Keep all six test names and all baseline verdicts (3 green, 10 expected red).

## Read

`internal/instance/instance_test.go`, `internal/testutil/testutil.go`, `work/0334-managed-instance-correctness.architect/job.md` Task 1.

## Done when

Same tests and subcases have the same baseline reasons; gofmt clean. Log evidence; no commit.

## Stop if

A required public observation cannot be made from the scoped test file.
