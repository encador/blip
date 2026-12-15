---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
---

## Why

M26 Task 1 test freeze, CLI layer. Successful read entries keep common metadata
and only the selected data keys. Stop spending the budget on unselected data,
never clip a link, and remove ranking. Baseline `task check` was green at
f3e3928 before this freeze.

## Do

- Change only `internal/cli/read_test.go`. Remove ranking-only cases; preserve
  independent cases from mixed tests. Adapt obsolete payload/cap expectations
  rather than deleting independent coverage. Use existing helpers/table idioms.
- Freeze CLI cases from Task 1's table, using `internal/read/extract_test.go`
  (separate job) for the detailed fence/cap cascade matrix. Assert exact decoded
  success and failure key sets and common metadata/routing. Keep existing
  unaffected read coverage. Pin help in both surfaces and composition; reject
  both `--for` spellings before network using a counter, plus surviving true
  conflicts, explicit false and repeatable sections (IDs, exact titles, order,
  duplicates, missing and tiny cap). Pin success/failure batch exits/streams.
- Measure the heading-heavy HTML fixture against the old real pipeline before
  pinning caps: short leading section, short later target and retained link;
  caps below old outline weight but enough for selected data. Pin same-fixture
  new expected payload (default usable body, section usable target, links whole;
  no outline interference). Cover ATX and headingless outline controls, exact
  and no-fit links/outline, whole-link prefix including no skip-ahead, Unicode
  rune weights, and applicable empty arrays distinct from null or absent.
- Only disposable loopback for new fetching checks, explicit `--allow-private
  --no-proxy`; no user inputs. Runner's baseline artifact is
  `/tmp/0466/blip-baseline` (SHA256 a72c2005f6ea6011683a677c0cbc40e9cff9915e0e9c736eb42ebf6ee87ce484).
  If probing the binary, use fresh scratch under `/tmp/0466/`, at most five
  minutes overall and `timeout --foreground 5s` per CLI call. Log fixture
  facts, relevant command results, intended red names/reasons and green controls.

## Read

- `work/0465-read-views-and-redirects.architect/job.md` — Task 1 only.
- `internal/cli/{read_test,read,help}.go`, `internal/read/views.go`.

## Done when

Tests compile; `go test ./internal/cli -count=1` has only explained Task 1
reds, representative unchanged controls pass, and gofmt is clean. Leave the
patch uncommitted. Only the allowed file and your log may change.

## Stop if

A fixture or assertion cannot be justified through the real pipeline or work
would require changes outside the exact tests allowlist.
