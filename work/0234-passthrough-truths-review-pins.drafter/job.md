---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Reviewer job 0233 (range 739ffc2..e84e93b, the task-2 implementation
in `internal/read/extract.go`) returned two findings and five
uncovered cases. The runner's triage (recorded in
work/0230-passthrough-truths.runner/log.md):

- **Finding 1, accepted.** `text/plain; charset=utf-8, text/html`:
  `declaredMediaType` cuts at `;` so the token check never sees the
  comma, and the body rides the passthrough — raw HTML dumped as
  content. The contract's unrecognized rule exists so malformed
  Content-Types land in the HTML pipeline. The fixed rule: the header
  is unrecognized unless the pre-`;` media type is one `type/subtype`
  token AND the raw header carries no comma anywhere (a comma in a
  parameter value is malformed by the same measure).
- **Finding 2, accepted.** The sniff's fence test accepts a
  line-start ``` code span ("```npm install``` installs it."), which
  CommonMark does not open. The fixed sniff fence shape: a line with
  ≤3 leading spaces, then a run of 3+ backticks whose remainder
  carries no backtick, or a run of 3+ tildes — so ```` ```go ```` stays
  a fence (the GitHub-raw class depends on language-tagged fences)
  and a span is not. The sniff also becomes fence-aware: once a fence
  opens, its lines are skipped until the closing run, so a `#` line
  inside a fence is never counted as the sniff's heading.

## Do

Pin the reviewer's uncovered cases in `internal/read/extract_test.go`
(the task-2 content-type idiom), measuring each through the real
pipeline on the current tree (HEAD e84e93b) before freezing. A case
that already measures green is pinned green; a case that measures red
for the finding's reason is pinned red. The five:

1. **Comma in the parameter section.** `text/plain; charset=utf-8,
   text/html` over a real HTML document (title, `<h2>`, prose) → the
   HTML pipeline: title extracted, outline populated, content is
   rendered markdown, not raw source. Measure today: passthrough — red
   for the finding-1 reason. Also `image/png; x, text/html` → the
   HTML pipeline (same unrecognized rule; today refused
   `unsupported_type`).
2. **Span, not fence.** A `text/plain` body with an `# Setup` heading
   line and the prose line "```npm install``` installs it." (no other
   fence, no second heading) → verbatim passthrough, `outline: []`,
   content byte-identical including the span. Measure today: the
   sniff passes and the splitter treats the span as a fence — record
   what today produces.
3. **Fenced heading only.** A `text/plain` body of one fenced block
   whose content is a `#` line, plus tail prose, with no heading
   outside the fence → verbatim, `outline: []`. Measure today and pin
   the contract's shape (the sniff must not count the fenced `#`).
4. **Quoted charset label.** `text/plain; charset="windows-1252"`
   with raw 0xE9 bytes → decoded `é` (likely green today; pin it).
5. **Case and the x-plain twin.** `TEXT/PLAIN; charset=utf-8` and
   `text/x-plain; charset=utf-8` with a two-heading body → the
   markdown branch, outline populated (likely green today; pin it).
   Plus a BOM-only body (`\xEF\xBB\xBF` alone) served
   `text/plain; charset=utf-8` → `empty` (BOM stripped before the
   empty check).

Re-run the project gate: every pin red for its finding's reason or
green as measured, the rest of the suite green. Do not commit; the
runner commits. Fill your log.md with each measurement.

## Read

- work/0233-passthrough-truths-review.reviewer/log.md — the findings
  and uncovered cases
- work/0230-passthrough-truths.runner/log.md — the triage decisions
  above
- internal/read/extract.go (HEAD) — `declaredMediaType`,
  `markdownSniff`, `fenceLine`, `decodePassthrough`
- internal/read/extract_test.go — the task-2 content-type idiom

## Done when

- the five pins exist with their measurements recorded
- the gate runs with only the intended reds (findings 1 and 2's pins)
  and everything else green

## Stop if

- a case cannot be produced through the real pipeline (report the
  measurement)
