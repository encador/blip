---
agent: architect
milestone: M9 — bounded output, truthful signals
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0221 — bounded output, truthful signals (M9)

## Why

A design-level stress test (`~/plans/blip/stress-test.md`, 2026-11-27,
reviewing HEAD `13b7dcd`) reported eleven findings against the pinned
contract. Every row was verified before this job: each code citation read
against the tree, the P0/P1 rows reproduced live through local fixtures,
and two independent verification runs (fresh model instances, fixtures
under /tmp) confirmed the search/doctor rows with measurements
(`b-findings.md`, `c-findings.md`, scratch) and found four issues the
report missed. Everything below is real and reproduced; nothing is
included on the report's word alone.

Contract defects, all measured:

- **R1 — the output budget is not a bound.** `--max-chars` bounds
  `content` alone: `--links --max-chars 1` on a 5000-heading fixture
  returns **398 035 bytes** with `chars: 0`, `truncated: false`, 5 000
  outline entries (~3–4 MB worst case within the start-tag guard).
  `--outline` is truncated by the *referenced body's* chars, not its own
  payload: the 60-section asyncio page keeps 5 of 60 entries at the
  default cap while the default view discloses all 15 of its outline for
  free; at cap 1000 the view returns nothing. An empty outline for a
  page that has content is indistinguishable from an empty document.
- **Envelope bounds (verification run, missed by the report).** The
  sanitising cap covers `content` only (a deliberate 2026-11-24 pin):
  an 8 MiB `title`, `url` or `published` echoes to stdout whole
  (8 388 820 bytes measured); `unresponsive_engines` amplifies 780 KB in
  → 1.9 MB out (stdout + per-entry stderr warnings); `doctor --probe`
  echoes an 8 MiB engine name to 16 MB stdout. Search/doctor response
  bodies and stdin are unbounded (`io.ReadAll`): a 32 MiB instance body
  → 167–179 MiB peak RSS; 128 MiB stdin → 421 MiB. A `no_match` error
  echoes the whole query into every batch entry (30 URLs × 7 910 bytes
  at `--max-chars 100`).
- **R2 — raw markdown served `text/plain` has no section model.** The
  branch keys on the declared media type; GitHub raw and many CDNs serve
  `.md` as `text/plain`, so `--outline`/`--section`/`--for` are silently
  absent — PLAN M8's acceptance line ("the markdown outline populated")
  and the code disagree.
- **R3 — `needs_js` discards complete short pages.** A 300-rune complete
  article with any `<script src>` — every analytics-bearing page — is
  discarded, exit 3, message "its content is built by scripts",
  demonstrably false for that page class.
- **F1 — the section splitter's fence tracking is not CommonMark**
  (verification run). A 4-backtick fence's contents become **fake
  outline entries**; a line-start ```` ```code``` ```` span **hides
  every subsequent real heading**; indented code becomes a heading with
  its indent stripped; a markdown preamble's first-line indent is lost.
  The 2026-11-25 "cosmetic boundary" pin is contradicted: these fire on
  ordinary pages, without a cap or an oversize block.
- **F2 — the passthrough branch is not verbatim.** Non-HTML bodies are
  charset-sniffed with HTML semantics: a `<meta charset>` inside a
  markdown code sample corrupts the whole body to mojibake; the 1024-byte
  fallback does the same for late non-ASCII with no declaration.
- **R4 — `instance up` destroys before the step that can fail.** A
  typo'd `--image` stops and removes the healthy container, then the
  pull fails (exit 4), leaving a dead state record (`search` reports the
  removed URL as `unreachable` instead of the honest exit-4 hint).
- **R5 — the recorded backend is never compared.** `decide()` checks
  only non-empty; a `podman` record is silently accepted or cold-started
  over. §9's state/container disagreement row is unimplemented.
- **R6 — the SSRF guard dials non-public ranges.** CGNAT
  (100.64.0.1, the Alibaba metadata endpoint 100.100.100.200),
  benchmarking (198.18.0.1), 192.0.0.1, 240/4 and multicast all pass the
  guard (exit 4 dial attempted). `--url` names an external destination,
  so this is the threat model, not a corner.
- **R7 — the failure taxonomy guesses.** A same-origin deployment 302 is
  `external_bang` (exit 2) telling the agent its query was a bang; a
  403 asserts `settings.yml` advice for an unknowable cause; a 2xx
  non-search body is `unreachable` though the instance answered; read's
  `unreachable` is not in §7's closed table at all; `usage` is emitted
  but in no registry; DEL/NUL in a redirect `Location` is
  `unreachable` (4) while a tab is `redirect_blocked` (5).
- **R8 — total work is unbounded.** Response bodies and stdin
  (`io.ReadAll`, no cap) — the memory rows above.
- **R9 — `instance up|down` ignore SIGINT/SIGTERM on the lock.** The
  blocking `flock` takes no context; read/search/doctor all exit within
  ~1.5 s of SIGTERM, the instance commands do not (SIGKILL required).
  The detached cleanup has no deadline either.
- **R10 — credentials leak.** A named URL with userinfo redirected
  same-origin sends `Referer: http://user:sekret@…` to the target
  (measured), and the payload's `url` echoes the userinfo; `final_url`
  strips it.
- **Hygiene.** `--outline=false --links` is exit 2 (explicit false
  counts as a selected view); `--max-chars 0` = default is pinned but
  undocumented; a comma-list Content-Type (`text/html, text/plain`)
  bypasses HTML extraction and dumps raw source; duplicate-heading id
  assignment is O(n²) (20 000 duplicates → 20.5 s measured, within the
  5 MiB/50k-tag bounds); a BOM eats the first markdown section; §11.7's
  files list omits the lock file; the 2026-11-24 "human-mode only"
  warnings entry is superseded and unsaid.

Owner decisions, this session (2026-11-28), settled before drafting:

- **The budget is shared, not per-field** (user decision, overriding my
  per-field recommendation): the cap bounds the **whole returned
  payload** — an agent setting `--max-chars` assumes exactly that.
  Allocation is navigation-first: the outline draws first, then the
  view's metadata array, then the main field (content, links, passages)
  from the remainder — so a large page still supplies the agent with
  its outline, and the heading-farm corner trades content (honestly
  marked) rather than navigation.
- **`needs_js` never discards content** (user decision): a
  below-threshold body that still has content returns normally (exit 0)
  with `needs_js: true` on the URL object; the hard error fires only
  when the extracted body is empty or a placeholder shell. The flag is
  the escalation hint for the planned (future, not this milestone)
  chromedp browser path.

Deliberate, kept (documented limitations, no code, phase 0 records
them): setext headings are not recognised (§7 promises ATX; the
markdown branch stays ATX-only); `<h1>` surfaces as level 2 (upstream
go-readability rewrites h1→h2 before html2md — the level field is
relative order, not absolute depth); `--links` resolves against
`final_url`, not `<base href>`; image-only links with alt text and
`<br>`-split anchor text are dropped/merged; no total deadline on
`doctor --probe` (per-engine budgets stand, §8 states the
`--all-engines` exception); no global deadline on multi-URL `read`
(per-URL budgets stand; the caller sizes its own batch).

## Do

Phase 0 — contract edits, my own commit, before task 1's dispatch:

- DESIGN §7 cap block: the cap bounds the whole returned payload
  (shared budget, user decision 2026-11-28, revising the 2026-11-25/27
  cap-composition pins). Allocation: the outline draws first (entries
  weighed by their own serialized chars — id, title, level, chars —
  whole trailing entries drop), then the view's `sections` metadata
  entries (own chars), then the main field — content, links or
  passages — from the remainder, the 2026-11-27 cascade unchanged
  within it. Every field reports its own omissions through the marker
  forms, gaining the nouns `outline entries` and `section entries`
  (`… M outline entries omitted (C chars)`); `truncated: true` iff
  anything was dropped or cut anywhere in the payload; the marker is
  never charged (the existing pin). `chars` measures `content` alone
  and the text says so; `--max-chars 0` is the 20000 default.
- DESIGN §7 view flags: an explicitly false view flag is not a
  selected view (`--outline=false --links` is the links view).
- DESIGN §7 content types: a `text/plain` body that passes a
  conservative markdown test — at least one ATX heading plus (a fenced
  block or a second ATX heading) — feeds the markdown branch (the
  GitHub-raw class); prose with a single leading `#` line stays
  verbatim. The passthrough decode keys on the declared charset
  parameter only (decodable label honoured, else UTF-8 strict) — no
  `<meta>` prescan, no windows-1252 fallback; a leading BOM is
  stripped. A declared type that is not one `type/subtype` token is
  unrecognized → the HTML pipeline.
- DESIGN §7 taxonomy and payload: the `needs_js` row is rewritten per
  the user decision — error only for an empty/shell body with scripts,
  otherwise content returns with `needs_js: true` (a fixed bool key on
  every URL object, false default; the chromedp future noted in
  DECISIONS). The row `unreachable` (exit 4, message names the
  transport failure class: dial, TLS, refused, stalled) joins the
  table. A 3xx whose `Location` cannot be used — any reason — is
  `redirect_blocked`.
- DESIGN §7 extraction notes: the splitter's fence tracking pinned to
  its CommonMark shape — a fence opens only on a line-start run of
  3+ backticks or tildes with ≤3 leading spaces and closes only on a
  run of the same character at least as long; a heading line carries
  ≤3 leading spaces; chunk trimming never strips a code line's
  indentation. The 2026-11-25 grammar-boundary entry is superseded
  (measured: fake entries and hidden sections on ordinary pages). The
  limitations block records: setext out of scope, h1→level 2 upstream,
  `<base href>` not honored (resolution stays the userinfo-stripped
  `final_url`), preamble passages carry the preamble's empty parent
  entry, a section ends at the next heading of any level.
- DESIGN §7/§11.3: the private-address guard's refused set stated
  exactly — loopback, RFC1918/ULA, link-local, and everything that is
  not global unicast or sits in the IANA special-purpose blocks: CGNAT
  100.64/10, benchmarking 198.18/15, 192.0.0.0/24, 192.88.99.0/24,
  240/4 (broadcast included), all multicast; IPv4-mapped addresses
  unmapped first; `--allow-private` permits exactly that set.
- DESIGN §7 credentials: `Referer` is built from the userinfo-stripped
  URL; the payload's `url` is the named URL with userinfo stripped
  (`final_url` already is; the stripped form is echoed, never the
  secret).
- DESIGN §6: the instance-facing response body cap (8 MiB,
  `too_large`, exit 5); the redirect truth table — an absolute foreign
  `Location` is `external_bang` (2) as ever, a same-origin/relative
  3xx is `unexpected_redirect` (4) naming the target and stating it
  was not followed, a 2xx whose body is not a usable search response
  is `invalid_response` (5) naming what failed; 403 keeps
  `format_refused` (5) with the message stating the fact and the
  advice conditional. The sanitising cap covers `title` (500 runes,
  the `truncated` flag set when either field fired); a result `url`
  over 4096 runes is dropped before limit slicing (the hostless
  precedent); `published` passes only JSON scalars, a string over 500
  runes → null; stderr unresponsive warnings cap at 10 entries plus one
  summary line; `--query -` stdin caps at 64 KiB, `read -` at 1 MiB
  (over → `invalid_flag`); any error message echoing caller input
  truncates the echo (200 runes).
- DESIGN §8: /config, the preflight and per-engine probes cap response
  bodies at 8 MiB → the existing unusable-body findings
  (`config.unreadable`, `search.unavailable`, engine error);
  `engines[].name` and `engines[].error` echo capped at 500 runes; §8
  states that `--all-engines` against a stock instance has no total
  deadline (per-engine budgets only).
- DESIGN §9: the recreate path pulls the image (verifying it exists)
  **before** stop/remove; a failed `up` that has already removed the
  recorded container deletes `instance.json` — no lying state (`search`
  then reports the exit-4 hint, not a dead URL); `decide()` compares the
  recorded backend with the runtime in effect → `state_mismatch` (5);
  lock acquisition honours the caller's context (interruptible — a
  parked `up`/`down` exits promptly on SIGINT/SIGTERM); the detached
  cleanup carries its own deadline.
- DESIGN §3/§11.7: `usage` documented as the CLI-level code it is;
  §11.7's files list gains the lock file and its runtime directory, and
  the mutation clause names `settings.yml`; the instance commands'
  `--url` help text states validated-and-not-used.
- DECISIONS, dated 2026-11-28, one entry per bullet above, each with
  the measured evidence from `## Why`; the user decisions named as
  user decisions; the kept-limitations entry recording setext,
  h1-level, base-href, image-links, and the two no-deadline pins.
- PLAN: M9 row added (open).

Task 1 — the shared output budget (R1). One runner task. Drafter
files: `internal/read/extract_test.go`, `internal/cli/read_test.go`;
writer files: `internal/read/views.go`, `internal/read/slug.go`,
`internal/cli/read.go`.

The budget is one number for the whole payload, allocated
navigation-first as pinned in phase 0: outline entries weigh their own
serialized chars, sections-metadata entries likewise, whole trailing
entries drop, and the main field takes the remainder through the
existing cascade. The marker nouns join the existing forms. The
explicit-false fix is here (readView keys on the value, not
`fs.Changed`).

Cases (fixtures measured through the real pipeline before pinning):

1. The 5000-heading fixture: `--links --max-chars 1` → total stdout
   bounded (cap + markers, a few hundred bytes) with the outline
   dropped to a `… M outline entries omitted` marker,
   `truncated: true` — today 398 035 bytes, `truncated: false`.
2. Default view on the same fixture, cap 1 → outline-first allocation:
   the marker names both the outline entries and the content omitted.
3. `--outline --max-chars 20000` on the 60-section page → all 60
   entries, `truncated: false` (own-size ~2.4 KB; today 5 entries).
4. `--outline --max-chars 1000` on the same page → whole trailing
   entries dropped with the marker — never an empty outline for a
   document that has headings.
5. The asyncio-shaped page, default view, cap 20000 → the outline
   intact and content ≈ cap − outline, `chars` ≤ cap + marker.
6. Heading-farm pressure: outline over cap → entries dropped and
   marked; content says what remains.
7. `--links` view: links take the remainder; a single link alone over
   it is cut within (the existing cascade pin).
8. `--outline=false --links` → the links view, exit 0 (today exit 2);
   `--outline=false --section x` likewise.
9. `--max-chars 0` → the 20000 default (pinned behaviour, now
   documented).
10. Regression: the M8 D1/D2 fixtures unchanged; every existing
    view-cap fixture re-measured; `chars` counts `content` only.

Acceptance: the project gate; the 398 KB measurement cannot be
reproduced at any cap (`--links --max-chars 1` ≤ cap + markers).

Task 2 — passthrough branch truths (R2, F2, F3, F10). One runner task.
Drafter files: `internal/read/extract_test.go`; writer files:
`internal/read/extract.go`.

The markdown sniff runs only on `text/plain` (and `text/x-plain`)
bodies and is conservative as pinned: at least one ATX heading plus a
fenced block or a second ATX heading. The passthrough decode uses the
declared charset parameter only (a decodable label honoured, else UTF-8
strict) — the HTML branch keeps its `charset.NewReader` meta prescan;
passthrough never does. A leading BOM is stripped before the branch.
A Content-Type that does not declare exactly one `type/subtype` token
(comma lists, garbage) is unrecognized → the HTML pipeline.

Cases:

1. A rootless.md-shaped `text/plain` body → outline populated,
   `--section <heading>` works, content verbatim, `content_type`
   echoed.
2. `text/plain` prose with one leading `#` line, no fence, no second
   heading → verbatim passthrough, outline empty.
3. The mdsniff fixture (meta charset inside a code sample) → no
   mojibake; UTF-8 titles.
4. The jsonsniff fixture → verbatim JSON, no prescan.
5. The mlate/jsonlate fixtures (ASCII first 1024 bytes, non-ASCII
   later, no declaration) → UTF-8, no mojibake.
6. `text/plain; charset=windows-1252` with 0xE9 bytes → decoded `é`.
7. The mdbom fixture → BOM stripped, the first section present.
8. `Content-Type: text/html, text/plain` → the HTML pipeline, title
   extracted (today raw source dumped as content).
9. Regression: `text/html` fixtures byte-identical; the existing
   text/markdown and application/json pins unchanged.

Acceptance: the project gate; grep: `charset.NewReader` reaches no
passthrough media type.

Task 3 — section splitter truths (F1, F6). One runner task. Drafter
files: `internal/read/extract_test.go`; writer files:
`internal/read/slug.go`.

Fence tracking takes its CommonMark shape: an opening fence is a
line-start run of 3+ backticks or tildes with ≤3 leading spaces (and
carries nothing but whitespace after the run); it closes only on a run
of the same character at least as long; a line-start ``` code span is
never a fence. A heading line carries ≤3 leading spaces — deeper
indentation is code. Chunk trimming stops stripping a code line's
indentation. The id sink is linear: a per-base counter replaces the
rescan loop; assigned ids are unchanged (`same`, `same-2`, … in
document order).

Cases:

1. The fence fixture (HTML) → no fake outline entry, the 4-backtick
   block intact in content.
2. The mdfence4 fixture (raw markdown) → the same on the passthrough
   path.
3. The mdspan fixture → the hidden section present and selectable.
4. The mdindent fixture → no indented-code section.
5. The mdlead fixture → the preamble's first-line indent preserved.
6. 20 000 duplicate headings → completes near-linear (≤1 s measured
   against today's 20.5 s), ids stable.
7. Regression: the M4 grammar pins (fences atomic, code spans,
   destination stripping) and every existing outline/section fixture
   re-measured and green.

Acceptance: the project gate; the F1a/F1b/F1c outlines cannot be
reproduced.

Task 4 — `needs_js` returns content (R3, user decision). One runner
task. Drafter files: `internal/read/extract_test.go`,
`internal/cli/read_test.go`; writer files: `internal/read/extract.go`,
`internal/cli/read.go`.

Below-threshold-and-scripted is no longer a discard: the content
returns with `needs_js: true` (fixed bool key on every URL object).
The error fires only when the extracted body is empty or a placeholder
shell while the page carries scripts; the empty-no-script path stays
`empty`. The message never claims script-built text for a body blip
actually extracted.

Cases:

1. The 300-rune article + `<script src>` → exit 0, content present,
   `needs_js: true` (today exit 3, content discarded).
2. The same article without the script → exit 0, `needs_js: false`.
3. A shell page (empty article, script src) → exit 3 `needs_js`.
4. An empty page, no script → exit 3 `empty` (unchanged).
5. Multi-URL: a flagged URL beside a clean one → array with both
   entries, exit 0.
6. The key is present and false on ordinary pages (shape assertion,
   single- and multi-URL).

Acceptance: the project gate; the A/B fixture returns the same content
with and without the script tag.

Task 5 — egress guard, credentials, Location bytes (R6, R10, F7).
One runner task. Drafter files: `internal/egress/egress_test.go`,
`internal/read/fetch_test.go`; writer files:
`internal/egress/site.go`, `internal/read/fetch.go`.

The guard refuses everything that is not global unicast or sits in the
pinned special-purpose set, IPv4-mapped addresses unmapped first;
`--allow-private` permits exactly the pinned set. `Referer` is built
from the URL with `User` nil; the payload's `url` strips userinfo. A
`Location` the transport rejects for control bytes is classified
`redirect_blocked` with the target as written, never `unreachable`.

Cases:

1. `100.64.0.1`, `100.100.100.200`, `198.18.0.1`, `192.0.0.1`,
   `240.0.0.1`, `255.255.255.255`, `224.0.1.1`, `239.1.2.3` → exit 2
   `blocked_target` (today exit 4, dial attempted).
2. `127.0.0.1`, `10.0.0.1`, `192.168.1.1`, `[::ffff:127.0.0.1]` →
   exit 2 (regression).
3. `--allow-private` + `100.64.0.1` → permitted; a public host →
   dialled; the no-request-dials-outside-its-rule assertion unchanged.
4. The credentials fixture: a same-origin redirect → the target sees a
   `Referer` without userinfo; the payload's `url` and `final_url`
   both stripped; no userinfo on stderr.
5. DEL and NUL in a redirect `Location` → `redirect_blocked` (5)
   naming the target (today `unreachable` 4); the tab case unchanged.

Acceptance: the project gate; grep: `isPrivateIP` names the full pinned
set in a comment block and no bare `IsPrivate()`-only check remains.

Task 6 — search bounds and an honest taxonomy (R7, R8, F9, the
envelope rows). One runner task. Drafter files:
`internal/search/search_test.go`, `internal/cli/search_test.go`,
`internal/cli/read_test.go`; writer files:
`internal/search/search.go`, `internal/search/sanitise.go`,
`internal/cli/search.go`, `internal/cli/read.go`.

Phase 0's §6 rules, exactly: the 8 MiB body cap (`too_large`, 5); the
redirect truth table (`external_bang` only for an absolute foreign
`Location`; same-origin/relative → `unexpected_redirect`, 4; 2xx
unusable body → `invalid_response`, 5); the 403 message states the
fact with conditional advice; `title` capped at 500 with `truncated`
covering either field; a result `url` over 4096 runes dropped before
limit slicing; `published` scalar-only, long strings → null; stderr
unresponsive warnings capped at 10 + a summary line; stdin caps (64 KiB
query, 1 MiB URL list → `invalid_flag`); error-message echoes
truncated at 200 runes.

Cases:

1. Same-origin 302 (`Location: /search2?q=x`) → exit 4
   `unexpected_redirect` naming the target (today exit 2
   `external_bang`).
2. An absolute foreign 302 → `external_bang` (2) unchanged.
3. 403 with an html body → exit 5 `format_refused`, message states the
   403 and gives conditional advice (no unconditional settings.yml
   instruction).
4. 200 `{}` → exit 5 `invalid_response` naming the body failure
   (today exit 4 `unreachable`).
5. A 32 MiB valid-body `/search` → exit 5 `too_large`, peak RSS ≈ the
   baseline (today 167 MiB measured).
6. An 8 MiB `title` → 500 runes, `truncated: true`; an 8 MiB `url` →
   dropped before slicing; an 8 MiB `published` → null.
7. 20 000 `unresponsive_engines` entries → the envelope bounded by
   the body cap; stderr: 10 warnings + one summary line.
8. 128 MiB stdin query → exit 2 `invalid_flag`, peak RSS ≈ baseline
   (today 421 MiB); `read -` over 1 MiB → exit 2 `invalid_flag`.
9. The 1000-term `no_match` query over a 30-URL batch → every
   `error.message` bounded (the echo truncated), stdout ≤ cap +
   markers.
10. Regression: sanitising, bangs, `--limit`, zero-results, the M2
    failure-taxonomy cases that still hold.

Acceptance: the project gate; the verification run's measured numbers
(RSS 167/421 MiB, 8 MiB echoes) cannot be reproduced.

Task 7 — doctor bounds (R8, the doctor rows). One runner task.
Drafter files: `internal/search/search_test.go`; writer files:
`internal/search/instance.go`.

The /config, preflight and per-engine response bodies cap at 8 MiB,
mapping to the existing unusable-body findings (`config.unreadable`
for /config; `search.unavailable` for the preflight; the engine's
`error` for a probe). `engines[].name` and `engines[].error` echo
capped at 500 runes. Order, precedence and the probe budgets are
unchanged; §8's `--all-engines` no-deadline sentence stands as
documentation.

Cases:

1. A 32 MiB `/config` → `config.unreadable`, the probe keys omitted,
   peak RSS ≈ baseline (today 355 MiB measured).
2. A per-engine probe body over the cap → the engine not ok, its
   `error` names the cap.
3. An 8 MiB engine name → the echoed name capped, no double echo
   (today 16 MB stdout measured); an 8 MiB probe reason → `error`
   capped.
4. Regression: the Fake doctor suite (offline findings, preflight
   abort, probe-set selection, exit precedence) green.

Acceptance: the project gate; grep: no bare `io.ReadAll` on an
instance response body remains under `internal/search`.

Task 8 — instance robustness and surface (R4, R5, R9, H3). One runner
task. Drafter files: `internal/instance/instance_test.go`,
`internal/cli/instance_test.go`; writer files:
`internal/instance/instance.go`, `internal/cli/instance.go`.

The recreate path pulls the image before stop/remove (pull failure
leaves the healthy container and its state intact); any `up` failure
that has already removed the recorded container deletes
`instance.json`. `decide()` compares the recorded backend with the
runtime in effect → `state_mismatch` (5) with the `down` hint. Lock
acquisition honours the caller's context (TryLock loop, short
interval); the detached cleanup carries a deadline. The `--url` help
text on both commands states validated-and-not-used.

Cases:

1. Recreate path with a failing pull (Fake) → the recorded container
   still running, state intact, exit 4 `pull_failed` (today: container
   removed, state lies).
2. A failed `up` after the recorded container is gone → state deleted;
   `search` reports the exit-4 `no_url` hint (today a dead URL,
   `unreachable`).
3. A state record with `backend: podman` → exit 5 `state_mismatch`
   with the `down` hint (today silently accepted).
4. The lock held by a helper → SIGTERM → the parked command exits
   promptly (<1 s) with the interrupted message (today
   uninterruptible).
5. A wedged stop in the detached cleanup → the cleanup ends at its
   deadline, the leftover named on stderr.
6. `instance up --help` / `down --help` → `--url` described as
   validated, not used.
7. Regression: the full decision-table Fake suite (idempotent up,
   adopt refusal, label mismatch, single-run semantics, down sweep)
   green; one live smoke allowed: `up` → `search` → `down`, idempotent
   `up` again.

Acceptance: the project gate; grep: `acquireLock` takes a context.

Task order: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8. One task in flight at a
time, each from a clean integration branch.

## Read

- The stress-test file: `~/plans/blip/stress-test.md` (every row's
  evidence, reproduction commands, the §5 boundary of what held).
- The verification scratch (session 2026-11-28): the two findings files
  and their fixtures are under `/tmp/blip-test/` — they are scratch,
  not project files; their measured numbers are quoted in `## Why` and
  the task cases.
- DESIGN §3, §6–§9, §11 as edited in phase 0; the new DECISIONS
  entries; the PLAN M9 row.
- `internal/read/views.go` (the view payloads and their weights),
  `slug.go` (splitSections, capItems, the id sink), `extract.go`
  (buildPassthrough, decodeBody, the thresholds), `fetch.go` (hops,
  the Referer call site), `internal/egress/site.go` (isPrivateIP),
  `internal/search/search.go`/`instance.go`/`sanitise.go`,
  `internal/instance/instance.go` (decide, recreate, acquireLock).
- AGENTS.md's fixture traps — every fixture measured through the real
  pipeline before pinning; the splitter task touches the M4 grammar
  pins, so its regression sweep is the whole existing suite, not a
  chosen subset.

## Done when

- Every task's cases green; the project gate green at every task close
  and at the milestone close.
- My closing run, blip alone, over the stress corpus with the fixed
  behaviours as the bar: the 5000-heading fixture at `--links
  --max-chars 1` → bounded payload, outline-omitted marker,
  `truncated: true`; the 60-section page `--outline` at the default cap
  → all entries; the needs_js A/B → both articles returned, the
  scripted one flagged; the rootless.md-shaped `text/plain` URL →
  outline populated; the fence/span/indent fixtures → no fake entries,
  no hidden sections; the search mock rows → `unexpected_redirect`,
  honest 403, `invalid_response`, `too_large` with bounded RSS; the
  credentials fixture → a clean `Referer`, a stripped `url`; the guard
  rows → CGNAT and friends exit 2; the instance live smoke →
  `up` → `search` → `down` → idempotent `up`, a typo'd `--image` leaves
  the healthy instance standing; `doctor --probe` ≤ 25 s.
- Closing commit: PLAN M9 row done, the log `status: done`, the scratch
  removed.

## Stop if

- A frozen fixture proves unsatisfiable through the real pipeline —
  the runner reports the measurement; the pin is corrected in place
  before any writer cycle, never relaxed silently.
- The shared-budget allocation makes a frozen M8 acceptance number
  unreachable (the D1/D2 and corpus bars) — `Blocked:` with the two
  numbers; the budget model is a user decision and is not re-made by a
  runner or by me silently.
- A reviewer proposes per-field caps, an outline exemption, a
  `needs_js` discard path, or a reopened `--runtime` — refused: the
  shared budget, the return-with-flag model, and nerdctl-only are the
  owner's decisions this milestone executes.
- The splitter fix breaks a grammar pin that the 2026-11-25 boundary
  entry says is unreachable-but-frozen — `Blocked:` with the pin and
  the measurement; the boundary is superseded by measurement, not by
  assertion.
- A task fails a third time at the same point — `Blocked:`, no further
  replacement job.
