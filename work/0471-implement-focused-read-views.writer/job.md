---
agent: writer
mode: source
files:
  - internal/cli/help.go
  - internal/cli/read.go
  - internal/read/extract.go
  - internal/read/model.go
  - internal/read/rank.go
  - internal/read/slug.go
  - internal/read/views.go
---

## Why

Implement M26 Task 1 after two completed test-freeze reviews. On unchanged
source, independent freeze runs measured only intended reds: 22 CLI
functions and 35 extract functions. The heading-heavy fixture at cap 120
became clipped opening, lost target and clipped link with old outline
competition; old cap 925 isolates the intended selected payload. No fetch,
redirect, proxy-routing, search, or stdin change.

## Do

- In the allowlisted sources, remove CLI `--for`, ViewFor/ForQuery,
  CodeNoMatch, and ranking-only code including `rank.go`. Move `firstLine`
  intact to its remaining Markdown caller. Remove stale ranking text. Keep
  existing default/section `assemble`/`capCascade` behavior, Markdown
  extraction and taxonomy; no unrelated refactors.
- Ensure exact JSON data keys and common metadata on `Document`/`readSuccess`.
  Prefer native struct composition (nil unselected slices with `omitzero`,
  nonnil selected slices even when empty; optional embedded content/char
  fields so zero-valued selected data isn't omitted). No need for a custom
  marshaler or CLI-level duplication of metadata. Preserve failure/routing
  envelope and the public extraction entry points. Existing tests access
  content/char fields on body views; absence on array-only views is tested on
  decoded JSON.
- Default gives full cap to current cascade. Outline draws its whole-entry
  prefix by existing weights. Links draw longest whole-entry prefix by text
  plus URL runes, no clipping or skip-ahead. Array views use `truncated`
  alone, false when no entries existed, true when nonempty but none fits.
  Section: match/dedupe/order unchanged, selected metadata only draws first,
  body cascade uses remaining cap, emit metadata paired with retained
  chunks (including an internally cut first chunk). Preserve existing
  entry/body markers, their order (body omissions then metadata omissions)
  and rune accounting. Keep 20000 default, 0 alias, budget local to each URL.
- Update shared read help for the three mutually exclusive truthy view
  selections, default and their exact data keys, empty arrays and absent
  unselected data, rune budget and prefix rules, omission behavior and
  chars. Don't change the redirect text or implement Task 2. Help composition
  stays verbatim, and the usual unknown flag parser rejects both old flag
  spellings. Do not change tests to make implementation pass.

## Read

- `work/0465-read-views-and-redirects.architect/job.md` — Task 1 only.
- Allowlisted source above and frozen `internal/{cli/read_test,read/extract_test}.go`.

## Done when

`task check` is green and only allowlisted source paths and your log changed.
Record work and checks. Leave the patch uncommitted.

## Stop if

A frozen test contradicts the contract, a required fix exceeds the source
allowlist, or preserving existing behavior would require a contract change.
