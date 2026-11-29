---
agent: runner
architect: 0221
task: 2
files:
  - work/
---

## Why

The "verbatim passthrough" branch is not verbatim, and raw markdown
served as `text/plain` — the GitHub-raw class, a first-class corpus row
in the project's own measurement set — never reaches the section model
(`~/plans/blip/stress-test.md` R2, reproduced; verification runs
2026-11-28, scratch under `/tmp/blip-test/`). Measured:

- a `text/markdown` body containing `<meta charset=…>` inside a code
  sample decodes to mojibake — the branch runs HTML charset semantics
  (meta prescan + windows-1252 fallback) on every media type;
- a leading BOM eats the first markdown section and leaks into
  `content`;
- a comma-list `Content-Type: text/html, text/plain` slips past the
  branch and dumps raw HTML source as `content`;
- `--outline` on the rootless.md-shaped `text/plain` URL returns
  `outline: []`, contradicting PLAN M8's acceptance line.

Phase 0 pinned the contract (DESIGN §7 content-types block, revised
2026-11-28): the passthrough decode keys on the declared charset
parameter only (a decodable label honoured, else UTF-8 strict), a BOM
is stripped, the markdown sniff is conservative (≥1 ATX heading plus a
fence or a second heading), and a Content-Type that is not one
`type/subtype` token is unrecognized → the HTML pipeline. This task
makes the code match it. Note: task 4 owns the body thresholds in
extract.go next — keep the edit to the decode/branch half of the file.

## Do

Run task 2 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
