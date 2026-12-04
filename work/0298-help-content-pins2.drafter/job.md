---
agent: drafter
files:
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
  - internal/cli/instance_test.go
  - internal/cli/search_test.go
---

# Pin the review's uncovered facts and tighten two weak rows

## Why

The reviewer of 0297 (log: `work/0297-help-content-review.reviewer/log.md`)
found the task-2 content green on the frozen suite but left uncovered
facts and two rows satisfied by the wrong bytes. This job pins them so a
single writer fix closes everything. Join the existing help-content
harness (`helpFactCase`/`runHelpFactCases` in `internal/cli/cli_test.go`)
— these are new rows in the existing tables, plus one routing case.

## Do

**read_test.go** — one new row in `TestReadHelpContent`: the views
paragraph carries the cap composition — a marker tying
`--max-chars` to the views (e.g. "composes" or "capping" within a
window of the view-flag names; word the regexp so only the composition
sentence satisfies it, not the flag listing).

**instance_test.go** — routing rows, joining the existing routing-case
idiom in `search_test.go` (`TestInstanceSubcommandWithGlobalsBeforeWord`):
- `blip instance --help down` → exit 0, output byte-identical to
  `blip instance down --help`
- `blip instance --help up --url garbage` → exit 0, byte-identical to
  `blip instance up --help` (help wins over a bad `--url` before the
  word too)
- strengthen the byte-identity: `blip instance --help up` output
  byte-identical to `blip instance up --help` (the existing row in
  search_test.go asserts only the usage block and no `Commands:`;
  make the byte comparison live here)
- tighten the "down is best-effort" row so the pinned fact is *down
  prints nothing on stdout*: the marker must sit within down's own
  sentence (e.g. a regexp tying "stdout" to "down" or "nothing" within
  a short window that up's URL-line sentence cannot satisfy) — today
  "best-effort" alone satisfies it.

**cli_test.go** — tighten the header "what blip is" row: the
`instance up` marker must come from the prose (tied to "configured"
within a window, or scoped to the header's opening block), not the
command index line. Keep it a header row.

**search_test.go** — one new row: the search exit-codes block's code-5
line names the §5 meaning ("upstream or policy", or 403/paywall
wording) — not doctor's "problems found". DESIGN §5 pins 5 as
"upstream or policy error".

Run the suite; every new/tightened row must fail for its intended
reason at HEAD (search's 5 says "problems found"; the
`--allow-private` ranges parenthetical is also being restored by the
writer — if your read row needs it, add it too, but keep rows
one-fact). Everything else stays green.

## Acceptance

- the new and tightened rows present, table-driven, in these files only
- each fails for its intended reason at HEAD, everything else green
- the existing suite otherwise untouched

## Report

- the rows added/tightened with intended failure reasons
- the measured suite output
