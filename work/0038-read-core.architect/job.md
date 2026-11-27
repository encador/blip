---
agent: architect
milestone: M3 — read core
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
  - internal/egress/egress_test.go
  - internal/read/fetch_test.go
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

# 0038 — read core (M3)

## Why

M3 is the next open milestone (PLAN row). Job 0032 closed the JSON-always
contract change and promised that the M3 job carries the resolution of the
dead TTY language DESIGN §7 still holds. Two user decisions of 2026-11-24
extend the contract before this milestone builds on it: `read`'s stdout
payload is an **array always** (one object per URL, whatever the count — no
bare object for a single URL), and the human-mode `=== <url> ===` line is
deleted. No current code or frozen test touches `read`'s payload shape: the
command is still the `notImplemented` stub (cli.go), and every existing
`read` test pins help/flag-error behaviour only.

## Do

Phase 0 — contract edit, my own commit, before any task:

- DESIGN §7: delete "In human mode each page is preceded by
  `=== <url> ===`."; replace "one object per URL, a bare object for a
  single URL, an array for several" with "an array always, one object per
  URL, whatever the count"; single-URL failure semantics per D3 below.
- DESIGN §7 failure taxonomy: `paywall` is marked **reserved — never
  emitted in v1**. No heuristic blip could run is reliable at the
  information level of a plain fetch (user decision 2026-11-24: prose
  markers false-positive on CTA-only pages and miss teaser-bearing
  paywalls; the `isAccessibleForFree` declaration covers too few pages to
  be worth code). Paywalled pages surface as whatever a plain fetch
  actually yields: truncated/teaser content, or `needs_js`/`empty`.
- DECISIONS: two entries — one for the array-always shape (user decision,
  citing §3's JSON-always precedent), one for the `paywall` reservation
  (user decision, this date).
- PLAN: M3 row — drop "human mode `=== <url> ===` separators", restate the
  multi-URL case as array-always. Done rows (M1, M2) stay untouched as
  history.

Then three tasks, each with its test commit frozen by me before one writer
dispatch (worker job files are created during the run; ids 0039+):

**Task 1 — fetch, redirect policy, egress extension** (files:
`internal/egress/egress.go`, `internal/read/fetch.go` (+package files),
`go.mod`/`go.sum` if needed):

- Extend `egress.Rule` with a read rule: the allowed set is the **exact
  host** for IP-literal named URLs and the **registrable domain (eTLD+1,
  `golang.org/x/net/publicsuffix`)** for named name-hosts; any hop whose
  host normalises into that set is dialable, everything else refused.
- Private-address guard inside the dialer, **post-resolution** (the
  hostname may resolve privately): loopback/private/link-local refused
  unless `AllowPrivate` is set; refusal is `blocked_target` (exit 2). Runs
  on every hop.
- Redirects are followed manually (`CheckRedirect` returns
  `http.ErrUseLastResponse`, as search already does); `internal/read`
  applies the policy per hop: same eTLD+1 (or exact IP literal) followed;
  cross-site hop → exit 5 `redirect_blocked` naming the target;
  `http`→`https` allowed, `https`→`http` refused (same `redirect_blocked`);
  at most 5 hops — a 6th is `redirect_blocked` with the hop count in the
  message; `Referer` sent on same-origin hops only; followed hops reported
  in `final_url`.
- Timeouts (DESIGN gives `read` none; these are this job's decision):
  dial 5 s, whole chain per URL 30 s. `User-Agent: blip/<version>` on every
  request via `egress.NewRequest`.
- Body cap 5 MiB → `too_large` (5). Connection/timeout failure → exit 4
  `unreachable` (code registry reused from search). Non-2xx final status →
  `http_error` (5).

Cases (tests: `internal/egress/egress_test.go`,
`internal/read/fetch_test.go`, `httptest` servers): in-domain hop followed
+ `final_url`; cross-domain hop refused (code + named target); IP-literal
naming compares exactly; https→http refused; 6th hop refused; Referer only
on same-origin hops; private target refused via hostname resolution and
per hop, `--allow-private` permits; 5 MiB+1 body → `too_large`; non-2xx →
`http_error`; unreachable → 4; UA present on every request (including
hops); **egress assertion: no dial outside the call's rule**.

**Task 2 — extraction, document model, truncation** (files:
`internal/read/extract.go` + model files, `go.mod`/`go.sum` — add
`codeberg.org/readeck/go-readability/v2`,
`github.com/JohannesKaufmann/html-to-markdown/v2`):

- Charset pre-decoding (`charset.NewReader`), hostile-page pre-scan with
  `html.NewTokenizer`: bail at 50,000 start tags → `too_large` (5).
- Extraction to the document model (readability `Article.Node`): ordered
  sections (id, level, heading title, char count), slug ids with numeric
  suffix on duplicates (`service`, `service-2`), front matter, links,
  metadata (`title`, `published`, `modified`, `lang`, `content_type`).
  `extraction` is the constant `"http"`.
- Markdown body via `ConvertNode`; **the payload always carries
  `outline`; `sections` and `links` keys are always emitted, empty by
  default** — M4's view flags populate them.
- `--max-chars` (default 20000) truncation is structural: whole sections
  dropped, marker `… N sections omitted (N chars)`, never a mid-sentence
  cut; an oversize default returns leading sections plus the outline.
- Failure taxonomy, thresholds this job fixes: extracted body < 500 chars
  with a `<script src>` present → `needs_js` (3); no scripts → `empty`
  (3). `paywall` is **not implemented** — reserved per phase 0; nothing
  emits it, no case pins it.

Cases (tests: `internal/read/extract_test.go`): model shape (section ids,
duplicate suffix, char counts); markdown body; outline always present,
sections/links empty by default; oversize → leading sections + outline +
marker with correct counts; marker never splits a word; `needs_js` and
`empty` each fire on the fixture that should produce them and only there;
charset (a non-UTF-8 page decodes); tokenizer bail on the hostile fixture.

**Task 3 — CLI dispatch, multi-URL, exit codes** (files:
`internal/cli/cli.go`, `internal/cli/read.go`):

- The `read` stub branch is replaced by the real command. Existing pins
  stay green: `read --help` (text usage), `--bogus` → 2 `invalid_flag`,
  `--url=garbage` → 2; `read` does **not** resolve an instance URL (direct
  egress — cli.go's comment stands).
- stdout is **an array always**: one object per URL, single URL included.
- Single-URL failure: stderr JSON error object, stdout empty, exit 3/4/5
  (or 2 `blocked_target`); success: one-element array, exit 0.
- Multi-URL: every URL processed even if some fail; a failed entry is
  `{url, error:{code,message}}`; exit 0 if ≥1 produced content, 7 if none.
- `-` reads one URL per line from stdin; combined with positional URLs →
  2 `invalid_flag`; empty stdin → 2 `invalid_flag`.
- View flags are M4: they are simply not implemented here (unknown flag →
  `invalid_flag`, the default pflag behaviour).

Cases (tests: `internal/cli/read_test.go`): single success one-element
array; single failure stderr object + code per taxonomy; multi mixed
success/failure array with per-URL entries and exit 0; multi all-failed →
7; `-` from stdin; `-` plus positional → 2; empty stdin → 2; the M1 pins
above stay green.

## Do not

- M4 view flags (`--outline`, `--section`, `--for`, `--links`) — not in
  this job; nothing beyond your role file.

## Read

- `DESIGN.md` §7 (as edited in phase 0), §5 exit codes, §11.3 egress
  invariants, §12 dependencies; `PLAN.md` M3 row (as edited).
- `internal/cli/cli.go` — dispatch, `fail`/`failAs`, `runStubCommand`;
  `internal/cli/search.go` + `internal/search/search.go` — client shape
  and manual-redirect precedent;
- `internal/egress/egress.go` — `Rule`, `normaliseHost`, dialer;
  `internal/cli/search_test.go` — CLI test idioms (`runCLI`, error-object
  pins); `internal/testutil/testutil.go`.

## Write

- Phase 0 contract edits (above), then per task: the task's test commit,
  the worker job file, my log — nothing else. Scratch in `/tmp/0038/`.

## Done when

- Every case above is green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` green, tree clean.
- Egress assertion green: no request dials outside its rule.
- One live smoke: `blip read <one public page>` on this machine → exit 0,
  single-element array, markdown content, `final_url` correct.
- Closing commit: PLAN M3 row → done, log `status: done`.

## Stop if

- Any decision above proves wrong against the libraries (e.g. readability
  cannot yield per-section nodes for `ConvertNode`) — stop and put the
  open point in `Blocked:`; do not let a worker invent the resolution.
- A task fails a third time at the same point — `Blocked:`, no further
  replacement job.
- The live smoke cannot run (no egress from this machine) — record it,
  stop with `Blocked:` naming what is unverified.
