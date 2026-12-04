---
agent: architect
milestone: M11
files:
  - internal/read/slug.go
  - internal/read/rank.go
  - internal/read/extract.go
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

M11 only. Repository audit at `cfc68b8` (2026-12-04), using a normal
`go build` binary and disposable loopback HTTP fixtures on Linux/arm64.
The project gate and `go test -race ./... -count=1` both passed before
any changes; the defects are not covered by those suites.

- `--max-chars 16` on 32,000 short Markdown paragraphs (416,000 bytes)
  took 11.5 s to produce 55 content runes. The same fixture at 2,000,
  8,000 and 16,000 paragraphs took 0.08, 0.93 and 3.92 s. A separate
  12,000-heading fixture with an explicit 1,500,000-char cap took 7.65 s.
  `capCutOne` rebuilds successively shorter paragraph prefixes;
  `capCascade` rebuilds successively longer section prefixes. The cap bounds
  the payload but these two scans do quadratic work to select it.
- Sniffing, section splitting, passage packing/scoring and truncation
  disagree about fences. A valid tilde opener with a backtick in its info
  string invents a heading and hides the real next one. `--for` misses a
  query found only inside a backtick block after a delimiter followed by
  text. Under a small cap an indented run of backticks is treated as an
  unclosed fence, and the following prose is dropped with it. These are
  reasons to share fence recognition, not to replace the Markdown parser.

## Do

At approval, before dispatch, clarify DESIGN §7's extraction notes and
cap/ranking wording to match the fence rules in task 2; append the evidence
and decision to `DECISIONS.md`. No contract change for task 1. Preserve
M9's budget and M10's help; no new flag, dependency, media-type branch,
network behavior, or support for additional Markdown block types.

### Task 1 — Fit large read payloads without rebuilding prefixes

Writer: `internal/read/slug.go`. Drafter: `internal/read/extract_test.go`
(existing public `read.Extract` tests and benchmarks only).

Make the whole-section and whole-paragraph fit loops linear in the input
passed through them: measure parts without re-joining/re-counting growing
or shrinking prefixes; assemble the chosen result, not all candidates.
Keep the same rune-based fit, blank-line joins and final-LF convention,
prefix/heading priority, selected cut, markers and omission counts. The
within-one-paragraph line/rune fallback is not a separate optimization
project. All existing output pins stay green unchanged.

Cases: `text/markdown; charset=utf-8`, public `read.Extract` or CLI default
view, fresh URL with the fixture body; use numeric assertions on decoded
fields, not on URL-dependent serialized byte counts.

1. `"abc def ghi\n\n"` repeated 32,000 times, cap 16: then `content` is
   `"abc def ghi\n\n… 31999 paragraphs omitted (351989 chars)\n"`, `chars`
   is 55, outline empty, `truncated:true` (all measured). Neither the
   marker counts nor exact output change to make the runtime bar.
2. For `i=0..11999`, append `"## Topic <decimal i>\n\n"`, `"content "`
   repeated 12 times, and `"\n\n"`, cap 1,500,000. All 12,000 outline
   entries stay; keep sections `Topic 0` through `Topic 10712` in content
   (not `Topic 10713`); tail is `"… 1287 sections omitted (144144 chars)\n"`,
   `chars:1210211`, `truncated:true` (measured). This takes the capped
   whole-section path, not the fast path where the whole document fits.
3. Regression controls: keep the existing exact-fit, one-rune over,
   paragraph/line/rune fallback, mixed marker, UTF-8 and shared-array
   budget pins (including `TestExtractTwoSectionsExactlyAtCap` and
   `TestExtractHeadinglessMultiParagraphOverCap`). No fixture, cap or
   marker rewritten to fit the optimization.

Acceptance: project gate; benchmark both public extraction cases with
allocation reporting, before/after on the same machine. Also use a freshly
built non-race CLI, one fixture served at a time with the loopback server
ready before timing, no external services, `blip read --allow-private
--max-chars <cap> <fixture-url>`. Use the exact ASCII generators above, a
single local HTTP 200 response (no redirects/compression), capture stdout in
full and decode JSON. Each call must finish in under 3 s on an otherwise
idle development machine with the expected payload and empty stderr; do
not put a machine-speed threshold in a Go unit test. Record time, payload
facts and benchmark allocation results in the runner log.

### Task 2 — One raw-line fence rule across read views

Writer: `internal/read/{extract,slug,rank}.go`; drafter:
`internal/read/extract_test.go`, plus `internal/cli/read_test.go` for the
CLI `--for` regression. Use existing API/CLI fixture idioms.

Share opener/closer recognition across Markdown sniffing, section
splitting, passage packing, ranking and cap block splitting/atomicity.
Classify the original line, not a `TrimSpace`d copy; a line ending's `\r`
can be ignored for classification, not removed from content just to make
it parse. An opener has 0–3 ASCII spaces (no leading tab), then 3+ identical
backticks or tildes. Backtick info strings cannot contain a backtick;
tilde info strings can. Only a run of the same character at least as long,
with the same indentation rule and only spaces/tabs afterwards, closes it.
Keep a recognized fence atomic, keep fenced code tokenizable as code, and
do not strip a retained indented marker line's leading indentation and
turn it into a fence. This is not a new parser for indented code; ordinary
inline link destinations outside fences stay excluded from ranking. Keep
existing ATX, line-start inline-code, table-row, HTML fence and output
budget behavior. Do not alter the `needs_js` heuristic.

Cases (literal fixture forms, `\n` line endings unless stated otherwise):

1. `text/markdown`: lines `## Opening`, blank, `~~~ demo ` + one
   backtick-delimited `sample`, `## Not a section`, blank,
   `slot[key](fencedtoken)`, `~~~~`, blank, `## Closing`, blank,
   `Last thing.`, newline. Default/`--outline` show `opening`, `closing`
   only; the content carries the hidden heading inside the block. `--for
   fencedtoken` succeeds and retains the block in one passage. Run the
   same fixture with CRLF and a trailing tab on the closer (outline and
   ranking results identical; do not require the entire assembled body to
   normalize line endings). Baseline: false `not-a-section` outline entry,
   missing `closing`, `--for` exit 3 `no_match` in both.
2. `text/plain`: the LF fixture from case 1, ending immediately after
   `~~~~\n`. One outside heading plus one fence is sufficient for the
   Markdown sniff; only `opening` is in the outline; `--for fencedtoken`
   returns the code passage. Baseline: the sniff admits it but splitting
   invents a second heading and ranking fails.
3. `text/markdown`, headingless fence, first line four backticks followed
   by `go`, then `"prefix "` repeated 180 times on one line, then four
   backticks followed by ` not a closer`, blank line,
   `slot[key](fencedtoken)`, real closer of five backticks, newline.
   `--for fencedtoken` exits 0, one passage keeps the complete block
   including both delimiter lines and the internal blank line (despite the
   900-char pack target). The same text `slot[key](fencedtoken)` in an
   unfenced paragraph as a separate fixture remains `no_match` for this
   query. Baseline: fenced positive exits 3 `no_match`.
4. `text/markdown`: first line four spaces followed by three backticks,
   blank, `Keep this opening paragraph.`, blank, `"Tail text "` repeated
   30 times, final LF. Default view at cap 50 keeps the indented line and
   the opening paragraph, drops the tail with a one-paragraph omission
   marker, `outline:[]` and `truncated:true`. Baseline: only `… 1
   paragraphs omitted (334 chars)`, losing the prose. Repeat with a
   leading tab instead of four spaces; retained indentation must remain
   literal. Existing real-fence-under-small-cap cases must still omit
   the fence whole, never print part of it.

Acceptance: project gate, plus a fresh binary smoke on the loopback
fixtures (HTTP 200 and the named `Content-Type`, `--allow-private`):
compare outlines, positive/negative `--for`, and the capped indented
case. Check that sniff/sections/packing/scoring/cap no longer carry
competing fence recognizers; existing HTML/readability, GFM pipe-row,
indentation, CRLF and inline-code tests stay green. No live public site or
container runtime is needed for either task or for the closing run.

## Read

- `DESIGN.md` §7 (content types, extraction notes, shared budget, `--for`),
  the related 2026-11-27/28 rows of `DECISIONS.md`, and `AGENTS.md`.
- `internal/read/slug.go`: `assemble`, `capCascade`, `capCutOne`,
  `joinedWidth`, `joinParts`, `splitSections`, `capBlocks`, `hasFence`.
- `internal/read/extract.go`: Markdown sniff; `internal/read/rank.go`:
  paragraph packing and ranking text. Related public behavior cases in
  `internal/read/extract_test.go` and `internal/cli/read_test.go`.

## Done when

Both tasks delivered; project gate and fresh local CLI acceptance across
both tasks pass at close; M11 alone closes in `PLAN.md`. M12 and M13 are
follow-up milestones, not part of this job.

## Stop if

A case breaks an existing public behavior pin outside the named fence
corrections; the fit change needs to alter the shared budget or renderer;
or a result depends on replacing the Markdown parser or changing egress.
Record the contradiction instead of widening the scope or relaxing a case.
