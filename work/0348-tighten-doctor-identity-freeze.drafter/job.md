---
agent: drafter
files:
  - internal/search/search_test.go
  - internal/cli/doctor_test.go
---

## Why

The seven pins are red for the intended baseline, but the CLI fake serves A's failure on the preflight too, contrary to the approved fixture. The tests should assert actual emitted false/zero fields, not conflate those with missing/null.

## Do

Correct the CLI fixture so preflight (no engines key) gets results [] and no failures and every per-engine reply still gets A's failure. Preserve all five rows and their scope. Simplify the new test following existing idioms: no redundant self-checks on constructed strings or repeated checks of identical values; compare actual decoded path/query trace concisely, and require actual emitted JSON false/zero/null when expected, e.g. full row comparison using decoded maps or presence-sensitive typed fields. Keep exact required values; concise diagnostics that avoid dumping 500-rune strings on baseline red. Fix the search case comment wrongly implying the long name and brave collide at 500 runes. No additions to the case list.

## Read

- `work/0345-doctor-probe-identity.architect/job.md` Task 1, and the seven draft cases in the two allowlisted files.

## Done when

All seven pins still fail only for identity loss on the base; all others pass. Only allowlisted files and your log may change. No commits.

## Stop if

A required assertion is impossible to express through the existing harness.
