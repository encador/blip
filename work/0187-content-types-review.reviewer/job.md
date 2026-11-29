---
agent: reviewer
files: []
---

## Why

Task 2 of the M8 defects milestone: blip now branches read extraction on
the response's declared media type before `html.Parse` — non-HTML
`text/*` and `application/json` pass through verbatim on the landed
absolute-cap cascade, `text/markdown` feeds its own ATX headings into
the section model, and every other media type refuses the new
`unsupported_type` taxonomy code (exit 5). The contract is frozen in
DESIGN §7's content-types block and taxonomy row, DECISIONS
2026-11-27, and pinned by the frozen case suite in
`internal/read/extract_test.go` (committed before the patch, in the
range but outside the patch's file scope).

## Do

Read the patch at `/tmp/0187/diff.patch` (range `cdcaf38d81b33c281049ed6bd32ec12683600e26..9e1f8c2fbbce1f5d1155240af6d1345e27527e5e`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The acceptance greps are part of the contract, and the patch satisfies
them positionally (`buildExtraction` branches before `html.Parse`;
`bodyCap` stays in `fetch.go`, upstream of the branch) — your job is
the corners the suite may not reach, judged against the contract's
own sentences:

- The branch keys on the declared media type — Content-Type up to
  `;`, trimmed, lowercased. Probing inputs: parameter variants
  (`TEXT/PLAIN; charset=utf-8`), surrounding whitespace, multiple
  `;` separators, an empty parameter section.
- `text/html`, `application/xhtml+xml`, absent and unrecognized values
  (no `/`) keep today's pipeline — is the "unrecognized" rule sound,
  and does nothing in the HTML branch change for them?
- The passthrough branch: charset decoding (the existing
  `decodeBody`), no start-tag guard, no body thresholds, empty body
  stays `empty`, `title`/`lang` empty, the cap cascade riding the
  landed `assemble`/`capBlocks` unchanged (no per-view or per-branch
  cap variant — that would violate the task-1 contract).
- `text/markdown` / `text/x-markdown` feed `splitSections` — headings
  outside fences only, ids unique in a run, and the views
  (`--outline`, `--section`, `--for`) behave as on HTML pages.
- Every other media type refuses `unsupported_type`, the message
  naming the media type, never body bytes; the CLI maps it to the
  exit-5 upstream class alongside http_error/too_large/redirect_blocked.
- Regressions: the HTML pipeline (guardStartTags, readability,
  html2md, body thresholds, links) must be reachable and unchanged for
  every HTML-classified type.

Measured facts you may rely on (already pinned in the suite's case
comments): html2md escapes `\_`, `\[`, `` \` `` and reflows text bodies
to one line; a 196-rune plain body yields a 197-rune escaped line
pre-fix; `assemble`'s cascade at cap 400 over five paragraphs
(159/160/202/160/139 runes) keeps two and drops three whole with
`… 3 paragraphs omitted (501 chars)`.

## Read

- `/tmp/0187/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/model.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- internal/read/extract_test.go - the contract
- DESIGN.md §7's content-types block (around line 264) and the
  taxonomy row (around line 381)
- internal/read/slug.go - the cascade the passthrough rides
  (assemble, capBlocks, splitSections)

## Done when

- every finding carries its evidence and the contract sentence it
  bears on; uncovered in-scope cases are composed, at most five
- your log at work/0187-content-types-review.reviewer/log.md records
  the findings and the cases

## Stop if

- the patch contradicts the contract (a per-branch cap variant, a
  classification that breaks the HTML regressions, a refusal that
  leaks body bytes) — report it with evidence, do not propose a
  redesign
