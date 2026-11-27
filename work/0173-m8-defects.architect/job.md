---
agent: architect
milestone: M8 — measured-defect fixes
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0173 — measured-defect fixes (M8)

## Why

An external measurement run (2026-11-27, `~/plans/blip/defects.md`) diffed
blip against the HTTP path of `web`, the tool blip replaces. Every row
was re-verified before this job: each code-level citation read against
the tree, the two library-rooted defects re-measured live against the
pinned libraries, and the one upstream mechanism probed to its cause.
blip is the replacement, standing alone: no fix may assume `web`
exists, and the milestone's acceptance runs blip only, against the
frozen numbers in the defects file.

Real defects, all reproduced:

- **D1/D2 — `--max-chars` is not a cap.** A headingless body is
  returned whole with `truncated:false` (RFC 9110: 454 346 chars at a
  2000-char cap, `slug.go` assemble), and an oversize first section is
  kept whole (60 211 chars at a 5000 cap) while the marker claims only
  the dropped sections. The same keep-it-whole lie sits in `capItems`
  and `capJoined`, so it is reachable from every view.
- **D3 — readability strips heading-wrapper divs.** Measured cause, not
  inference: `cleanConditionally` removes any div whose only text sits
  inside a heading ("no useful content" — heading text does not count
  toward text density), so GitHub's `div.markdown-heading` wrappers
  (heading + a fragment anchor) each die with their heading: source 27
  headings → article 0. Measured fix: unwrapping such wrappers before
  readability restores 15 real headings on the corpus URL.
- **D4/D5 — no Content-Type branch.** Plain text, markdown and JSON go
  through the HTML pipeline: every newline lost, markdown punctuation
  escaped (`\#`, `node\_id`); a 787 KB PDF arrives as markdown
  `content`, exit 0.
- **D6 — tables render as one line.** HN article: 15 097 chars, 0
  newlines; `--for` degenerates to a full read (one paragraph → one
  passage). Measured fix: the stock table plugin (same module) with
  minimal cell padding → 93 lines, +825 chars on HN; +187 lines on the
  Wikipedia comparison table.
- **D10/D11 — the search envelope passes junk through.** Hostless
  result URLs (`http:///go/v1/…`, the brave-shell class) reach the
  agent with exit 0; `score` is SearXNG's 1/n positional artefact
  wearing a confidence's name.
- **D12/D13 — the embedded engine set is the bottleneck.** 80 stock
  engines enabled, one answering (google cse) on every query, duckduckgo
  CAPTCHA'd — exactly the measurement §13 set as the condition to lift
  the pruning deferral. And `doctor --probe` runs the whole enabled set
  sequentially: 82.6 s measured against §8's promised 10–25 s.

Deliberate, kept (no change): D7 cross-domain redirects stay refused
(user decision 2026-11-27: strict — the refusal names the target, so
recovery is one explicit call and no destination ever changes
silently); D9 needs no text view for HTML pages (the D4 branch is
where "text mode" actually mattered); §7's browser-only list stays
out of scope.

Owner decisions, this session (2026-11-27): PDFs are refused
(`unsupported_type`) in v1 with extraction deferred (§13 row, the
pdftotext-shell-out vs pure-Go-library fork recorded); reads are
**browser-shaped for maximum acceptance** — a deliberate policy
reversal of §7's honest-UA line, since on the only measured page
(medium.com) the accept headers bought nothing and only a browser UA
unblocks it.

A follow-up probe (same session, 8 sites × three request shapes:
today's blip, task 5's header set over Go's TLS, and uTLS's Chrome
ClientHello) settled the rest of the fingerprint surface:

- **All measured access wins are header-level**: medium, npmjs (§7's
  browser-only list — recovered) and a Cloudflare-fronted site all go
  403→200 on the header set alone, over Go's own TLS.
- **No site in the corpus gates on the TLS fingerprint**: the Chrome
  ClientHello changed nothing anywhere. TLS mimicry (uTLS) is deferred
  to §13 until a measured site gates on it.
- **Composite fake-browser walls exist and are the browser boundary**:
  discord.com passes today's honest blip UA (200) and blocks the
  Chrome-*claimed* request (403, deterministic over three runs) —
  and uTLS does not unblock it, because the tell is the h2 layer.
  Closing h2 means replacing net/http (§12's explicit rejection) and
  still leaves cookies, subresources and h3. The one measured cost of
  task 5: discord's needs_js app shell goes 200→403 — an empty shell
  traded for three readable page classes, accepted with the D8
  decision.
- Reddit, patreon and reuters block every shape (cookie/behavioral
  walls) — unchanged by anything a fetch client can send.

## Do

Phase 0 — contract edits, my own commit, before task 1's dispatch:

- DESIGN §7: the cap block is rewritten — the cap is absolute on
  every view: whole items drop first (the existing 2026-11-25 rule),
  and a single remaining item that alone exceeds the cap is cut at its
  finest internal boundary (paragraphs, then lines, then runes), the
  marker counting what was omitted; the marker itself stays uncharged
  (the existing pin, bounded overshoot); a headingless body truncates
  by the same cascade; a section is never reduced below its heading
  line. Marker forms: `… N <noun> omitted (C chars)` as today
  (sections/paragraphs/links/passages), the mixed form
  `… N sections, M paragraphs omitted (C chars)`, and
  `… C chars omitted` for a within-item tail cut.
- DESIGN §7: a content-types block — the branch keys on the declared
  media type; `text/html`, `application/xhtml+xml` and
  absent/unrecognized types keep today's pipeline; other `text/*` and
  `application/json` pass through verbatim (charset-decoded, no
  readability, no escaping, the task-1 cap cascade), `text/markdown`
  additionally feeding its own ATX headings into the section model so
  `--outline`/`--section`/`--for` work on raw markdown; every other
  type refuses `unsupported_type`. Taxonomy row `unsupported_type`
  (exit 5, message names the media type) added.
- DESIGN §7: the Wikimedia UA sentence is replaced — reads (and their
  hops) carry a pinned Chrome UA with `accept`, `accept-language`,
  `sec-fetch-*` and HTTP/2, for maximum acceptance (user decision,
  policy reversal); instance-facing requests (search, doctor,
  instance) keep `User-Agent: blip/<version>` and nothing else.
- DESIGN §7: extraction notes — heading-wrapper divs are unwrapped
  before readability; tables render as GFM markdown tables with
  minimal cell padding.
- DESIGN §13: deferred row `PDF text extraction` (v1 refuses
  `unsupported_type`; the fork to settle when taken: poppler
  `pdftotext` via os/exec — §9's nerdctl is the precedent — vs a
  pure-Go extractor, weaker on real papers). Deferred row `TLS
  ClientHello mimicry` (uTLS Chrome preset for reads; deferred until
  a measured corpus site gates on it — none does today, 2026-11-27;
  the h2 layer it does not close needs a net/http replacement, which
  §12 rejects).
- DESIGN §6: the envelope's result set drops `score` (six keys:
  title, url, content, truncated, engines, published — array position
  is the rank) and gains the url rule — a result whose `url` is not a
  parseable http(s) URL with a host is dropped, before limit slicing.
- DESIGN §11: a fingerprint note — read requests are Chrome-shaped at
  the header layer and nothing blip-specific remains on the wire;
  below it the TLS and h2 fingerprints are Go's, classifiable as a
  non-browser client, never as blip; composite fake-browser walls
  exist (discord, measured 2026-11-27) and sit at the browser
  boundary §7 already draws. Accept-Encoding stays Go's own `gzip`
  (advertise only what is decoded).
- DESIGN §8: the engine-set sentence states the embedded settings
  prune to a measured working set (the exact count re-pinned at task
  7's fold-in); §13's pruning deferral row is removed as met.
- DECISIONS, dated 2026-11-27, one entry per bullet above, each with
  the measured evidence from `## Why` and the user decisions named as
  user decisions.
- PLAN: M8 row added (open).

Task 1 — the absolute cap (D1, D2). One runner task
(drafter → writer → reviewer). Drafter files:
`internal/read/extract_test.go`, `internal/read/views_test.go` (if
that is where the view-cap cases live, else the existing view-case
file); writer files: `internal/read/slug.go`,
`internal/read/views.go`, `internal/read/extract.go`.

The cascade, stated once so no writer invents a per-view variant:
whole items drop from the tail first (unchanged); when the remaining
single item alone exceeds the cap, it is cut at its finest internal
boundary — paragraphs (blank lines, fences atomic as today), then
lines, then runes — with the marker counting the omitted chars; a
section's heading line never drops; the headingless default view is
preamble-only and rides the same cascade; outline entries are never
cut (the cap selects entries, content stays the marker as today); a
cut item's marker noun is per the phase-0 forms. `truncated:true`
iff anything was dropped or cut. `chars` never exceeds the cap plus
the marker's own length.

Cases (every fixture measured through the real pipeline before
pinning — the M6 lesson stands):

1. Headingless multi-paragraph body over cap → whole trailing
   paragraphs dropped, `… N paragraphs omitted (C chars)`,
   `truncated:true`, chars ≤ cap + marker.
2. Headingless single-paragraph body over cap → cut at its last line
   boundary ≤ cap, `… C chars omitted`.
3. Single-line body longer than the cap → rune cut at the cap,
   `… C chars omitted`.
4. Preamble + first section over cap (the D2 shape, frozen from the
   measured Wikipedia comparison page) → first section's trailing
   paragraphs cut, remaining sections dropped, mixed marker
   `… N sections, M paragraphs omitted (C chars)`, chars ≤ cap +
   marker.
5. A section whose heading line alone exceeds the cap → the section
   drops entirely, the marker counts it.
6. `--section` with one matched section alone over cap → the same
   within-section paragraph cut, not a whole-section keep.
7. `--links` with one link alone over cap → rune cut with
   `… C chars omitted` (the uniform rule's honest corner).
8. Exactly-at-cap bodies → `truncated:false`, no marker (regression).
9. Every existing truncation fixture re-measured: fixtures that pinned
   the keep-it-whole behaviours are re-frozen to the cascade; all
   others unchanged.

Acceptance: the project gate; grep: no `return full, false` unmarked
path in `assemble` and no "kept it whole rather than cut" comment
survives in `slug.go`/`views.go`.

Task 2 — the content-type branch (D4, D5). One runner task. Drafter
files: `internal/read/extract_test.go`; writer files:
`internal/read/extract.go`, `internal/read/model.go` (the
`unsupported_type` code constant), `internal/cli/read.go` (the exit
map, if the taxonomy table's exit 5 needs the wiring).

The branch keys on the response's declared media type (Content-Type
up to `;`, trimmed, lowercased): HTML branch (`text/html`,
`application/xhtml+xml`, absent or unrecognized) is today's pipeline
unchanged; passthrough branch (every other `text/*` plus
`application/json`) decodes the charset, skips the start-tag guard,
the HTML parse and readability entirely, and emits the body verbatim
— no escaping, `title`/`lang` empty as measured, the task-1 cascade
on the cap — with `text/markdown` (and `text/x-markdown`) feeding
the raw body to `splitSections` so the outline and `--section`
work on its own headings; every other media type (led by
`application/pdf`, covering images, video, octet-stream) refuses
`unsupported_type`, exit 5, the message naming the media type. The
body thresholds do not fire in the passthrough branch (no script can
exist there); an empty passthrough body stays `empty`.

Cases:

1. `text/plain` fixture with hard line breaks → body verbatim,
   newlines preserved, no `\#`-style escapes, `content_type` echoed.
2. `text/plain` over cap → the task-1 paragraph cascade with the
   marker.
3. `text/markdown` fixture with ATX headings → outline populated
   from the raw headings, `--section <id>` returns that heading's
   text, fences stay atomic.
4. `application/json` fixture → underscores and brackets verbatim.
5. `application/pdf` → `unsupported_type`, exit 5, message names
   `application/pdf`, no body bytes in the payload.
6. `image/png` → `unsupported_type`.
7. `text/html` regression fixtures → byte-identical output to today.
8. No Content-Type header → the HTML pipeline as today.

Acceptance: the project gate; grep: `buildExtraction` branches on the
media type before `html.Parse`; the five-MiB body cap still applies
upstream of the branch.

Task 3 — heading-wrapper unwrap (D3). One runner task. Drafter
files: `internal/read/extract_test.go`; writer files:
`internal/read/extract.go`.

Before `ParseDocument`, one DOM pass: every `div` or `section` whose
element children are exactly one `h1`–`h6` plus zero or more `a`
elements, and whose direct text children are all whitespace, is
replaced by its children (the GitHub shape: the heading plus its
fragment anchor; the fragment anchor then dies in `--links` under
the existing fragment-only skip). The transform is generic — no class
names, no site list.

Cases:

1. The measured GitHub shape (div > h2 + a>svg anchor) → the heading
   survives readability, the outline carries it.
2. A page with unwrapped headings → byte-identical output to today
   (regression; the transform is a no-op).
3. A div wrapping a heading *and* prose → untouched (the prose-child
   guard).
4. `--links` on the unwrapped page → fragment-only anchors skipped,
   real content links kept.

Acceptance: the project gate; live spot-check allowed at my close,
not the runner's.

Task 4 — tables and row chunking (D6). One runner task. Drafter
files: `internal/read/extract_test.go`; writer files:
`internal/read/extract.go` (the converter gains the stock
`plugin/table` with `CellPaddingBehaviorMinimal`),
`internal/read/rank.go`.

The article converter adds the table plugin from the same module
(§12 needs no new row — `plugins` is already the listed package);
tables render as GFM markdown tables with minimal cell padding,
which the HN measurement pins at +825 chars for 93 lines (vs a
15 097-char single line today). `--for` chunking: inside a table
block (consecutive lines whose first non-space char is `|`), each
row is its own split unit, packed greedily under `passageRunes` like
paragraphs; a fence stays atomic; a row is never split mid-line.

Cases:

1. HN-style layout-table fixture → the body is multi-line (a row per
   line, cells separated), not one line.
2. `--for` on the same fixture → row-group passages ≤ 900 chars,
   never the whole page as one passage.
3. Wikipedia-style data-table fixture → a GFM table (delimiter row
   present), one row per line.
4. Prose and code fixtures → byte-identical to today (the plugin
   must not touch non-table output).
5. A table cell carrying a literal `|` (the plugin escapes it) → the
   row-line detection does not split mid-row.

Acceptance: the project gate; the §6 corpus pages re-measured at my
close.

Task 5 — browser-shaped reads (D8, user decision). One runner task.
Drafter files: `internal/egress/egress_test.go`,
`internal/read/fetch_test.go`; writer files:
`internal/egress/egress.go`, `internal/read/fetch.go`.

Depth pinned (user decision, this session): **headers only** — the
measured access wins are all header-level (medium, npmjs, a
Cloudflare-fronted site 403→200 over Go's own TLS); no corpus site
gates on the TLS fingerprint, so uTLS is deferred (§13); the
composite discord-class wall is the browser boundary, not chased.

Read requests (first hop and every redirect hop) carry the pinned
set: the DESIGN-pinned Chrome UA string,
`Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`,
`Accept-Language: en-US,en;q=0.9`, `Sec-Fetch-Dest: document`,
`Sec-Fetch-Mode: navigate`, `Sec-Fetch-Site: none`,
`Sec-Fetch-User: ?1`, `Upgrade-Insecure-Requests: 1`, on a transport
with `ForceAttemptHTTP2` (HTTP/2 was part of the measured 200).
Instance-facing requests — search, doctor, the instance readiness
poll — keep `User-Agent: blip/<version>` and nothing else; blip
still identifies itself to blip's own destination. `Referer`
same-origin stays as today.

Cases:

1. A read fetch observed by httptest → the full pinned header set,
   the Chrome UA, `Accept-Language` present.
2. A redirect hop → the same set on the hop, `Referer` same-origin
   only, as today.
3. Search and doctor requests → `blip/<version>` UA, no accept
   headers (the M1 pin, narrowed to instance-facing).
4. The egress dial rule unchanged (no request dials outside its
   rule — regression).
5. The readiness poll → blip UA (instance-facing).

Acceptance: the project gate; grep: the Chrome UA string appears
exactly once in the tree (egress), pinned in DESIGN.

Task 6 — search envelope hygiene (D10, D11). One runner task.
Drafter files: `internal/search/search_test.go`; writer files:
`internal/search/sanitise.go`, `internal/search/search.go`.

A result whose `url` does not parse as http(s) with a non-empty host
is dropped, before limit slicing, so drops never consume the limit;
the brave-shell class (`http:///go/v1/…`) disappears. `score` is
deleted from `Result` — six keys, array position is the rank. When
every result is dropped, the envelope is `results: []` and the exit
is 3, the zero-results signal, not a failure.

Cases:

1. Ten hostless-shell results → `results: []`, exit 3.
2. A hostless result among good ones → dropped, the good ones pass
   in order.
3. `--limit 3` with one dropped among four good → three good results
   (the drop does not consume the limit).
4. The envelope key set is exactly six per result (a decode-shape
   assertion, not a substring grep).
5. Regressions: sanitising, bangs, `unresponsive_engines`
   passthrough unchanged.

Acceptance: the project gate; grep: no `Score` field in
`internal/search`.

Task 7 — engine pruning and the doctor budget (D12, D13). One runner
task, measurement-first: the runner brings the instance up, probes
the candidate engines live, and prunes to the measured green set
before freezing anything. Drafter files:
`internal/search/search_test.go` (Fake cases),
`internal/instance/instance_test.go` if the settings-bytes pins live
there; writer files: `internal/instance/settings.yml` (the embedded
bytes) plus whatever test pins them.

The embedded `settings.yml` gains `use_default_settings: {engines:
{keep_only: […]}}` with the measured working set: every kept engine
probed green live on this machine; the general-web category keeps at
least one answering engine (google cse is the only measured-green
general engine today); common bang engines survive (`!gh`, `!wp`,
image and code categories) only when they probe green — an engine
that answers nothing is dead weight, whatever its name. The default
probe set shrinks with the enabled set; `--all-engines` still probes
the full `/config` list. The runner records the green list, the
probe wall time over it, and the search smoke against it; I fold the
list and the restated §8 budget into DESIGN/DECISIONS at the
fold-in.

Cases:

1. Live: `doctor --probe` over the pruned set → wall time ≤ 25 s,
   every probed engine ok.
2. Live: a general query and a `!`-bang query return results from
   the pruned set.
3. Fake: the embedded settings bytes carry the keep_only list;
   the settings-sha256 label pin still matches the new bytes
   (the `up` decision table's recreate path is exercised).
4. Fake: `--all-engines` unchanged (probes the full list).

Acceptance: the project gate; the live numbers recorded in the
runner log for my fold-in.

Task order: 1 → 2 (the passthrough branch rides the cascade) →
3 → 4 → 5 → 6 → 7. One task in flight at a time, each from a clean
integration branch.

## Read

- The measurement file: `~/plans/blip/defects.md` (every row's
  evidence and the reproduction commands).
- DESIGN §6–§8, §12–§13 as edited in phase 0; the new DECISIONS
  entries; the PLAN M8 row.
- `internal/read/slug.go` (assemble, the D1/D2 code), `views.go`
  (capItems/capJoined, the same lie on every view), `extract.go`
  (buildExtraction, the missing branch), `rank.go` (passage
  chunking), `fetch.go` (hops, the UA call site).
- `internal/search/sanitise.go` (the url passthrough),
  `search.go` (the score passthrough), `internal/egress/egress.go`
  (NewRequest, the M1 UA pin).
- `internal/instance/settings.yml` (the embedded bytes to prune),
  DESIGN §8's own pruning recommendation, §13's deferral condition.
- AGENTS.md's fixture traps (headings vs title similarity, html2md's
  backtick/paren escaping, fence-answer runs) — every fixture is
  measured through the real pipeline before it is pinned.

## Done when

- Every task's cases green; the project gate green at every task
  close and at the milestone close.
- My closing run, blip alone (no `web`), over the §6 corpus classes
  with the frozen numbers as the bar: RFC/plain and raw-markdown URLs
  → newlines preserved, no escapes, the markdown outline populated;
  the headingless awesome list at `--max-chars 5000` → chars ≤ cap +
  marker, `truncated:true`; the comparison table at `--max-chars
  5000` → chars ≤ cap + marker (not 60 211); HN → multi-line body,
  `--for` returning passages, not the page; the GitHub blob URL →
  `--outline` non-empty (15 entries measured); the arXiv PDF → exit
  5 `unsupported_type`; `golang.org/doc/effective_go` → exit 5
  `redirect_blocked` naming go.dev (strictness preserved); the
  npmjs and medium URLs → 200 with content (task 5's measured
  recovery, §7's npmjs row comes off the browser-only list at the
  fold-in); discord → 403 accepted (the measured fake-browser wall,
  a needs_js shell); a search
  envelope → six-key results, no hostless urls; `doctor --probe`
  live ≤ 25 s.
- Closing commit: PLAN M8 row done, the log `status: done`, the
  scratch removed, the fold-in edits (engine list, §8 budget)
  committed.

## Stop if

- A frozen fixture proves unsatisfiable through the real pipeline —
  the runner reports the measurement; the pin is corrected in place
  before any writer cycle, never relaxed silently.
- The live engine probe finds no green general-web engine at all —
  `Blocked:` with the probe output; pruning cannot manufacture an
  engine, and the milestone does not fake availability.
- A reviewer proposes a per-view cap variant, a site list in the
  unwrap, or a `score`-preserving rename — refused: one cascade, a
  class-free transform, and the closed envelope are the contract.
- A task fails a third time at the same point — `Blocked:`, no
  further replacement job.
