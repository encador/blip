---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
---

## Why

Refine the existing red test freeze before any source work. `task check` builds/vets/formats and fails only at compact root and skill dispatch; existing search/read checks pass. The freeze added ~970 lines for a small CLI, including duplicated helpers and fragile prose matching. Aim to remove several hundred lines while keeping the user contract; this is a behavior freeze, not a new test harness.

## Do

- Use the existing CLI/Go idioms (`slices.Equal` rather than a custom equality helper, compact fixture/action/status tables, output structs or succinct exact JSON comparisons). Consolidate repeated lifecycle assertions and status/preservation handling, use one helper for paths/fixture operations as useful. Keep compact-root tests, existing command-local pins, offline guide/help/errors, full wrapper readback, exact no-rewrite/skip/removal behavior and the representative conflict/IO cases from the existing freeze. Exercise search and read help under the same missing HOME/missing pool as root; use a safe controlled PATH for offline cases.
- Replace elaborate or duplicative regex prose parsers with focused facts and use executable acceptance to confirm contextual meanings. In particular, directly pin the instruction to inspect errors at exit 0 in one small local fragment or paragraph, not three independent whole-guide regexes. Description trigger should check description itself and search/read as words, not embedded substrings. Keep leaf help's partial-success and safe-retry facts without brittle modal proximity checks. Keep the read per-URL/not-JSON-size facts without requiring the single exact phrase; retain useful old read/search check coverage and remove stale composed-help naming/comments if in scope. Preserve existing global unknown-command hint checks; for skill unknown, only code and shape are required, not literal hint text. Keep malformed menu/leaf flag and malformed leaf arg checks.
- Tighten partial-failure path/status association: message reports the correct success status for its path (not loose substring such as `not removed`), or skip at that path including exact reason. Use a small check with flexible punctuation/order, no arbitrary full-message format. Check other path disk state as the direct cross-check. Add a Claude-side parent regular-file fixture for install (shared already changed to installed before IO) and a Claude-side symlink representative for remove (shared changed to removed before conflict). Reuse the existing matrix, not a second matrix; if convenient use actual owned wrapper bytes as symlink target for remove to make preservation sensitive. Keep shared-side wrapper/directory symlinks and nonregular entries, non-overwrite of different/edited/partial bytes, both operations, mixed IO/conflict precedence, and a shared conflict+skip; collapse redundant setup, not required semantics. No need to add unchanged/absent companion-error permutations.

## Read

- `internal/cli/cli_test.go` (M28 portion and existing helpers), `internal/cli/read_test.go` (command-help tests), `internal/cli/search_test.go` (existing command-help pins), `AGENTS.md` (boundary idioms).
- `work/0502-freeze-skill-and-help.writer/job.md` for precise freeze cases still required; this job's refinements govern.

## Done when

- Only the two allowlisted tests change. Tests are materially simpler, format/build/vet clean, and `task check` shows the same intended red behaviors and no new unrelated failure. Log exact command and results and what was strengthened.

## Stop if

- Scope or baseline prevents completion; do not edit source or adjust accepted outcomes.
