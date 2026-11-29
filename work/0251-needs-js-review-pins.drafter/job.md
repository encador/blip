---
agent: drafter
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

Review 0250 of task 4 (runner 0247) found one real defect and three
uncovered in-scope cases. The defect: the shell branch of
`buildExtraction` (extract.go) returns "the page has almost no text;
its content is built by scripts" for a body blip did extract (a
placeholder shell, e.g. the pinned 20-rune "Waiting for the app."
body) — the contract (DECISIONS 2026-11-28) says the message never
claims script-built text for a body blip actually extracted. The fix
will hedge the shell branch's message to "the page has almost no text;
its content is likely built by scripts"; the empty branch (no body at
all) keeps the current unhedged message.

The review's second finding is discarded by the runner, measured: an
`<hr>` body renders `* * *` (plainBody already strips `*`, plain 0),
an empty-cell table is dropped by readability (md ""), a literal
`---` lands in a code fence (skipped) — no real input reaches the
claimed syntax-as-prose path. No pin for it.

## Do

Pin these into the two test files, measuring each through the real
pipeline first and recording today's status:

1. RED (the defect): the shell page — a scripted page whose extracted
   body is 1..20 plain runes, use the existing "Waiting for the app."
   shape — exits 3 `needs_js` with the hedged message "the page has
   almost no text; its content is likely built by scripts". Pin the
   message string itself (extract-level, where the Error is reachable).
2. GREEN guard: the empty-body-plus-script page (empty `<article>`)
   keeps today's unhedged message "the page has almost no text; its
   content is built by scripts" — no body was extracted, the honesty
   clause does not apply. Pin the message string.
3. GREEN guard: the flagged article under the other views —
   `--outline`, `--links`, `--section` — every view's payload carries
   `needs_js: true` (extract-level via ExtractView, or CLI-level;
   follow the file that fits).
4. GREEN guard: a passthrough body (`text/plain`, e.g. "Release notes
   are plain text.") returns exit 0 with the `needs_js` key present
   and false.
5. GREEN guard: a scripted-look page with an inline (src-less) script
   and a short body → exit 0, `needs_js: false` — the flag and the
   shell error key on `script src` alone.

Tests only; no source changes. Join the existing idioms and the
0248 cases' fixture style.

## Read

- work/0250-needs-js-review.reviewer/log.md - the findings and cases
- work/0248-needs-js-cases.drafter/log.md - the fixture idioms
- internal/read/extract.go - the two message sites (empty branch,
  shell branch)
- work/0221-m9-bounded-truths.architect/job.md - task 4, the contract

## Done when

- case 1 is red today for its intended reason (message mismatch), the
  guards green today
- `go build ./...` clean, `gofmt -l .` empty; the only failing cases in
  `go test ./... -count=1` are the intended red ones
- your log records each case's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or a
  measurement contradicts a case's assumption (report it)
