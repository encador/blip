---
agent: architect
milestone: M4 — read views
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

# 0063 — read views (M4)

## Why

M4 is the next open milestone (PLAN row): `--outline`, `--section`,
`--for`, `--links` per DESIGN §7. The ground is already laid — M3's
document model carries `outline`, `sections` and `links` keys (empty by
default, pinned), section ids are slugs with duplicate suffixes, and the
CLI has no view flags today (unknown flag → `invalid_flag`, pinned in
task 3 of 0038). DESIGN §7 says the view flags are views onto the model
but never pins what each view populates, what a missing `--section`
value answers, or how `--max-chars` composes with the two views that
return no body text. Three user decisions of 2026-11-25 fix those before
any test freezes:

- **`no_section`** joins the failure taxonomy (exit 3): a `--section`
  value that matches nothing is a distinct, truthful signal — the page
  fetched fine, the id or title is gone — so `exit 0` keeps meaning
  "everything you asked for" and the agent re-runs `--outline` instead
  of reformatting a retry that cannot succeed. Per-URL in multi-URL
  runs; all-or-nothing per URL.
- **The cap composes with every view, rounding down to whole items**
  (user decision, overriding my no-op draft); a link-farm or
  section-farm page is a real possibility, so `--outline` and `--links`
  are bounded like any other view — whole trailing entries dropped once
  the cumulative size exceeds `--max-chars`, `truncated: true` and a
  marker so the response always says when the cap fired. One default
  (20000) serves every view; per-view defaults were floated and
  rejected — 20000 admits ~300 outline entries and ~150 links (no
  honest page exceeds either), a second default is flag surface, and
  the marker makes an over-cap response self-correcting: the agent
  re-runs with a bigger cap.
- **`no_match`** joins the taxonomy too (exit 3): a `--for` query that
  matches no passage of the page is "no results", per search's own
  precedent — never a document-order fallback that would look ranked
  under a ranking flag.

## Do

Phase 0 — contract edit, my own commit, before any task:

- DESIGN §7 taxonomy: add the `no_section` row — meaning "a `--section`
  value matched no section of the page", exit 3; a per-URL entry in a
  multi-URL run, never a whole-call failure — and the `no_match` row:
  a `--for` query whose every BM25 chunk scores zero, exit 3, per-URL
  likewise (the search zero-results precedent: no results is distinct
  from failure, and irrelevant passages under a ranking flag would
  look like an answer).
- DESIGN §7, after the views paragraph, pin the per-view payload rules
  (the four bullets below) and the cap-composition rule: the cap
  rounds down to whole items on every view; `truncated: true` plus an
  M3-style marker in `content` whenever items were dropped; one
  20000 default for every view.
- DECISIONS: three entries dated 2026-11-25 — `no_section` (user
  decision, why), `no_match` (user decision, why), list-cap composition
  (user decision, why; the one-default note).
- PLAN: M4 row — add the `no_section` case, reword the composition
  case to the rounding rule. Done rows stay untouched.

Per-view payload rules, frozen by phase 0:

- `--outline`: the per-URL object with `outline` populated and
  `content` empty (or the marker); `sections` and `links` stay empty.
  The cap bounds the **cumulative section `chars`** of outline entries;
  whole trailing entries are dropped.
- `--section <id|title>` repeatable: `sections` carries the matched
  entries in document order (argument order is irrelevant), `content`
  is their markdown joined in the same order. Id match is exact and
  wins over a title collision; a title match is the exact plain-text
  heading title, first match on duplicates. **All-or-nothing per
  URL**: one unmatched value fails the URL with `no_section` naming
  every missing value. The cap drops whole matched sections from the
  end.
- `--for <query>`: BM25 over chunks — each section split at paragraph
  boundaries into chunks of ≤900 chars (a single paragraph over 900 is
  one chunk, never split mid-paragraph; the pre-heading preamble is a
  heading-less chunk). Chunks are heading+paragraph, so a chunk's
  ranking text is its parent heading plus its paragraphs. Top 3
  passages in rank order; ties broken by document order. **Every score
  zero — no chunk carries any query term — is `no_match`, exit 3**,
  never a document-order fallback: a ranking flag must not return
  passages that only look ranked. `sections` carries one entry per passage — the parent
  section's `id`/`level`/`title` and the passage's own `chars`
  (duplicate parent ids allowed) — and `content` is the passages in
  rank order, each under its parent heading line. The cap drops whole
  passages from the rank tail. BM25 constants: k1=1.2, b=0.75,
  idf=ln(1+(N-df+0.5)/(df+0.5)); terms are runs of letters, digits and
  marks, lowercased.
- `--links`: `links` carries the main-content links in document order
  as `{text, url}` — anchor text whitespace-collapsed, hrefs resolved
  absolute (the readability base, userinfo-stripped `final_url`);
  fragment-only hrefs, non-http(s) schemes and empty-text anchors are
  skipped; no dedup. `content` empty (or the marker). The cap bounds
  the **cumulative text+url chars** of link entries; whole trailing
  links dropped.

Then three tasks, each with its test commit frozen by me before one
writer dispatch (worker job files are created during the run; ids
0064+). The library surface one worker job must decide (so none
invents it): `Extract(rawURL, fr, maxChars)` keeps its M3 signature
and behaviour — it becomes the default view of a richer artifact;
views go through a new exported entry point (shape: a `View` value —
kind, section arguments, `--for` query — and an
`ExtractView(rawURL, fr, view, maxChars) (*Document, error)` that
`Extract` delegates to). The artifact keeps what the views need and
`assemble` discards today: section chunks, and the article node's
links.

**Task 1 — view plumbing, `--outline`, `--links`, the list cap**
(files: `internal/read/extract.go`, `internal/read/model.go`,
`internal/read/views.go` (new)):

- The extraction artifact behind `Extract`/`ExtractView` (section
  chunks and main-content links collected from the readability
  article node, resolved against the userinfo-stripped final URL).
- `--outline` and `--links` views per the frozen rules; the
  whole-item cap with marker (`… N sections omitted (N chars)` /
  `… N links omitted (N chars)`) and `truncated: true`.
- The default view is byte-identical to M3: links and sections stay
  empty, every existing pin green.

Cases (`internal/read/extract_test.go`): `--outline` shape (content
empty, outline populated, sections/links empty, truncated false);
`--outline` under a small cap (whole trailing entries dropped, marker,
truncated true, entry `chars` counted); `--links` shape (document
order, resolved absolute URLs, collapsed text); `--links` filtering
(fragment-only, `mailto:`, empty-text anchors skipped); `--links` on a
page whose nav and footer links sit outside the extracted article
(absent from the list); `--links` under a small cap (whole trailing
links, marker, truncated true); taxonomy fires before the view (a
`needs_js` page with `--outline` answers `needs_js`); default view
unchanged (the M3 shape pins stay green).

**Task 2 — `--section` selection and `--for` ranking** (files:
`internal/read/views.go`, `internal/read/rank.go` (new)):

- `--section` per the frozen matching rules, including the
  `no_section` error (code, message naming every missing value).
- `--for` per the frozen chunking, BM25 and output rules.

Cases (`internal/read/extract_test.go`): `--section` by id (sections
entry + content with the heading line); by title; an id that is also
another section's title (id wins); duplicate titles (first match);
repeatable args returned in document order regardless of argument
order; one missing among several → `no_section` naming it
(all-or-nothing); `no_section` single missing (message shape);
`--for` ranking on a fixture where one section's paragraphs must
outrank the others; `sections` entries carry the parent id/level/title
and passage chars, content in rank order under parent heading lines;
determinism (two identical runs, identical output); ties break by
document order; chunking (≤900 split at paragraphs, one >900 paragraph
whole, preamble rankable); fewer than 3 chunks returns what exists;
an all-zero query → `no_match` naming the query; a small cap drops
whole passages from the rank tail with the marker.

**Task 3 — CLI dispatch, mutual exclusion, exit codes** (files:
`internal/cli/cli.go`, `internal/cli/read.go`):

- The four flags on `read`; **any two in one call → exit 2
  `invalid_flag` naming both**. `--section` is repeatable
  (`pflag.StringArray`); `--for ""` is `invalid_flag`.
- Views ride M3's shape unchanged: array always, single-URL failure
  the stderr object, multi-URL per-URL entries, exit 7 when none
  produced content. `no_section` and `no_match` map to exit 3
  (single) and to the per-URL entry (multi).
- `--max-chars` passes through to every view (composition pinned by
  the library cases; the CLI cases pin the flag plumbing).

Cases (`internal/cli/read_test.go`): each view flag on the
single-URL success shape; any two view flags → 2 (the pair naming
both flags, one pairwise case suffices plus a three-flag case);
`--section` repeatable end to end; single-URL `no_section` → 3 with
the stderr object; single-URL `no_match` → 3 likewise; multi-URL mixed
(one `no_section` entry, exit 0) and all-failed (exit 7); `--for ""` →
2; a small `--max-chars` with
each view truncates (one CLI-level case, the shapes already pinned
in the library); the M3 no-view pins stay green.

## Do not

- M5 (`doctor`) or M6 (`instance`); no new dependencies (BM25 is
  stdlib arithmetic); nothing beyond your role file.

## Read

- `DESIGN.md` §7 (as edited in phase 0), §5; `PLAN.md` M4 row (as
  edited); the two new `DECISIONS.md` entries.
- `internal/read/extract.go`, `internal/read/model.go`,
  `internal/read/slug.go` — the Extract pipeline, `splitSections`,
  `assemble`, `idSink`, the section/title rules already frozen.
- `internal/cli/read.go`, `internal/cli/cli.go` — `runRead`, `fail`,
  `failAs`, the flag idioms; `internal/cli/read_test.go` and
  `internal/read/extract_test.go` — the test idioms (`readPage`,
  `readBodyPage`, table-driven pins at the package boundary).

## Write

- Phase 0 contract edits (above), then per task: the task's test
  commit, the worker job file, my log — nothing else. Scratch in
  `/tmp/0063/`.

## Done when

- Every case above is green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` green, tree clean.
- The M3 pins are green untouched (default view byte-identical).
- One live smoke: `blip read --outline <one public page>` → exit 0,
  empty content, populated outline; `--for <query>` on the same page →
  3 passages; `--section <an id from that outline>` → the section.
- Closing commit: PLAN M4 row → done, log `status: done`.

## Stop if

- The readability article node cannot yield the main-content links as
  phase 0 assumes (resolution base, ordering, filtering) — stop and
  put the measured result in `Blocked:`; do not let a worker invent
  the contract.
- A verification probe proves a frozen case unsatisfiable — correct
  the pin in place before the writer runs (the 0038 lesson: probes
  before dispatch).
- A task fails a third time at the same point — `Blocked:`, no
  further replacement job.
- The live smoke cannot run (no egress from this machine) — record
  it, stop with `Blocked:` naming what is unverified.
