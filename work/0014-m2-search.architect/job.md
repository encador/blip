# 0014 — M2: `search`

agent: architect
milestone: M2 — `search` (PLAN.md row 2, contract DESIGN.md §6)
files:
  - internal/testutil/
  - internal/search/ (compile stub in the test commit only)
  - internal/search/search_test.go
  - internal/cli/search_test.go
  - work/ (task jobs, review jobs, all logs)
  - PLAN.md
  - DECISIONS.md

## Why

Commissioned by the user in this session: open M2, the second milestone of
`PLAN.md`. M1 delivered the skeleton, configuration precedence and the egress
client; M2 makes `blip search` real — `internal/search` against a
`internal/testutil` fake SearXNG, plus the CLI wiring that turns the client's
typed results into exit codes and both output encodings. DESIGN §6 is the
contract; §3 (encoding, stderr), §5 (exit codes) and §11 (egress invariants)
compose with it.

## Do

Run M2 to delivered or blocked: two tasks in the order below, per the run
protocol — write the task's tests from its cases, commit them frozen (+ the
compile stub, no behaviour), verify each case fails for the intended reason
and none passes trivially, write the worker job, dispatch one writer,
tree/history check on return, run the acceptance myself, commit, review job
on the diff, triage, in-scope uncovered cases green. One writer at a time.
Scratch in `/tmp/0014/`.

Per-task acceptance: `go build ./...`, `go vet ./...`, `gofmt -l .` clean
and the task's frozen cases green in `go test ./... -count=1`.

I write `internal/testutil` (the fake SearXNG) with the frozen tests: the
fake is the acceptance instrument and stays outside every worker's write
scope. It records requests (path, query params, User-Agent, count) and
serves whatever body the test pins — canned results with unsanitised
content, 302 + `Location`, 403 HTML, 500, empty results. Only `/search`;
`/config` and `/healthz` are M5's.

Decisions this job makes (binding, recorded in DECISIONS.md at close):

- **Error codes for the JSON stderr object:** `external_bang` (exit 2, per
  DESIGN §6), `unreachable` (exit 4: dial/timeout failure), `http_error`
  (exit 4: any non-2xx except 3xx/403), `format_refused` (exit 5: 403 from
  an html-only instance; message hints `search.formats`), on top of M1's
  registry. Argument errors stay `invalid_flag`.
- **Argument validation order:** flags → query presence/length/stdin → URL
  resolution. A bad argument wins over exit 4: `blip search` with no query
  and nothing configured is exit 2.
- **`--query` is only valid as `--query -`** (stdin). `--query <text>` is
  exit 2, as is combining `--query -` with positional words. Stdin is read
  to EOF and `TrimSpace`d; all-whitespace stdin is the empty-query exit 2.
- **Length limit is 500 runes** (`utf8.RuneCountInString`); 500 passes,
  501 is exit 2. Applies to positional-joined and stdin queries alike.
- **`--limit` must be ≥ 1** (`-n` alias); 0, negative or non-numeric is
  exit 2 `invalid_flag`. Default 10.
- **`--time-range` accepts exactly `day|week|month|year`**, forwarded as
  `time_range`; the param is sent only when the flag is set.
- **Sanitising cap applies to `content` only, 500 runes, `truncated` is
  content's flag.** `title` is sanitised but not capped (one `truncated`
  field cannot represent both). HTML entities decoded, tags stripped,
  ANSI/control characters stripped, in title and content.
- **`unknown_bangs`:** tokens still carrying a `!` or `:` prefix in the
  echoed query, in order of appearance, deduplicated. They are reported in
  the envelope **and** on stderr as plain text in both modes — human and
  JSON: `blip: unknown bang "!gihub" searched as text`. stderr's JSON
  object shape is for errors only; a warning line is text.
- **Unresponsive engines:** human mode adds
  `blip: unresponsive engine <name>: <reason>` per entry on stderr; JSON
  mode carries them in the envelope only (passthrough field exists).
- **Human rendering, pinned exactly** (`—` is U+2014, four-space indent,
  one line each, no blank lines between results, `…` appended when
  `truncated`):
  ```
  nerdctl — 2 results
  1. nerdctl: Docker-compatible CLI for containerd
      https://github.com/containerd/nerdctl
      nerdctl is a Docker-compatible CLI for containerd…
  ```
  Zero results: `nerdctl — 0 results`, exit 3, nothing else. One result:
  `nerdctl — 1 result`. `published`, `score` and `engines` are not shown.
- **JSON mode emits the envelope as one line** (with trailing newline) on
  stdout. `--urls` overrides the mode: URLs only, one per line, nothing
  else on stdout, either encoding.
- **`blip search --help`** prints search-specific usage (always text, exit
  0): the four flags and the query-syntax section — engine/category bangs
  with examples (`!gh nerdctl`, `!images red panda`, `:fr !wp Wau
  Holland`), and the note that `!!` external bangs are refused. Asserted by
  substrings, not exact text.
- **`--url` is accepted before or after the command word** (global flag on
  every command, DESIGN §3); validated identically either position.

### Task 1 — SearXNG client (`internal/search`)

Writes: `internal/search` implementation. The client builds its own egress
client from the base URL's host (dial 1 s, whole request 30 s,
`Proxy: nil`, `User-Agent: blip/<version>` via `internal/egress`) so the
invariant cannot be skipped by a caller; it never follows redirects.
Cases (against the fake):

1. One `GET /search?q=<query>&format=json` per call; the query forwarded
   verbatim modulo percent-encoding (bangs, colons, unicode survive);
   `time_range` present only when set; `User-Agent: blip/<version>`.
2. Envelope: `schema` 1, echoed `query`, `results` with exactly the seven
   keys — `title`, `url`, `content`, `truncated`, `engines`, `published`,
   `score` — SearXNG's UI-only keys dropped; `published` null when absent,
   passed through as found otherwise; `unresponsive_engines` passthrough.
3. Sanitising per the decisions above: entities decoded, tags stripped,
   ANSI/control stripped; content capped at 500 runes with
   `truncated: true`, uncapped content reports `false`.
4. Limit: default 10, client-side slice (12 canned results → 10).
5. 302 with `Location` → typed external-bang error naming the target; the
   fake saw exactly one request (redirect never followed).
6. 403 with HTML body → typed format-refused error.
7. Any other non-2xx → typed error carrying the status.
8. Dial refused → typed unreachable error.
9. Echoed query retaining `!gihub` or `:fr` tokens → `unknown_bangs`
   populated (order, dedup).
10. Zero results → envelope with empty `results`, no error.
11. Base hosts are IDNA-normalised into the egress rule (unicode-spelled
    `--url` reaches the same fake as its punycode spelling).

### Task 2 — CLI wiring (`blip search`)

Writes: `internal/cli` (a `search.go` plus the dispatch edit in `cli.go`).
The `notImplemented` stub for `search` is replaced; M1's frozen tests stay
green untouched. Cases (end-to-end through `Run`, fake via `testutil`):

1. Piped: `blip search nerdctl --url <fake>` → exit 0, single-line JSON
   envelope on stdout with exactly the five envelope keys.
2. `--urls`: URLs only, one per line, exit 0 — piped and char-device.
3. Human mode: the pinned rendering above, including the one-result and
   zero-result headers; stderr carries the unknown-bang and
   unresponsive-engine warning lines.
4. `--url` after the command word is honoured (`blip search x --url
   <fake>` reaches the fake); `--url` after the command word with a bad
   value is exit 2, same as before it.
5. Unknown bangs: exit 0, envelope's `unknown_bangs` populated, stderr
   warning line (both modes).
6. `!!` external bang (fake answers 302): exit 2; JSON mode stderr is
   `{"error":{"code":"external_bang",…}}` naming the target; stdout empty.
7. `--limit`/`-n`: 12 canned results → `--limit 5` yields 5; 0, negative,
   non-numeric → exit 2 `invalid_flag`.
8. `--time-range day` reaches the fake as `time_range=day`; `hour` →
   exit 2.
9. `--query -`: query from stdin; empty/whitespace stdin → exit 2;
   positional words plus `--query -` → exit 2; `--query text` → exit 2.
10. No query at all (no positionals, no `--query`) → exit 2, also when
    nothing is configured (argument errors win over exit 4).
11. Query of 500 runes passes; 501 → exit 2.
12. Zero results piped → exit 3 with the envelope still emitted;
    `--urls` with zero results → no output, exit 3.
13. Unreachable (closed port) → exit 4 `unreachable`; 403 → exit 5
    `format_refused` with the `search.formats` hint; a 500 → exit 4
    `http_error` — all as single-line JSON error objects on stderr.
14. `blip search --help` piped → exit 0, text, containing `--limit`,
    `--time-range`, `--urls`, `--query`, `!gh`, `:fr`, the `!!` refusal.

## Do not

- Do not touch frozen tests (`internal/cli/cli_test.go`,
  `internal/cli/config_test.go`, and each task's frozen test after its
  commit), and do not add `/config` or `/healthz` to the fake — M5's.
- Do not wire `read`, `doctor` or `instance`, and do not follow redirects
  in the search client — a 3xx is `external_bang`, never a fetch.

## Read

- `DESIGN.md` §6 (search), §3 (encoding, stderr, help), §5 (exit codes),
  §11 (egress invariants), §12 (dependencies — none new)
- `PLAN.md` — the M2 row
- `internal/cli/cli.go` (dispatch, `requireInstance`, mode/error helpers),
  `internal/cli/config_test.go`, `internal/config/config.go`,
  `internal/egress/egress.go`, `internal/build/build.go`

## Write

- frozen test commits: `internal/testutil/` (fake), a compile-time
  `internal/search` stub (types and `Do` returning zero values, no
  behaviour) in the same commit, `internal/search/search_test.go`, then
  `internal/cli/search_test.go`
- task and review jobs under `work/` (ids 0015 up), and every log
- `PLAN.md` M2 row at close; a `DECISIONS.md` entry for the error-code
  registry extension and the cap/validation decisions above (no
  `DESIGN.md` edit planned — §6 already carries these behaviours or
  leaves them to this job)

## Done when

- every case above is green in `go test ./... -count=1`
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean
- live smoke against a real instance, ad-hoc podman (user decision,
  2026-11-24): start `docker.io/searxng/searxng` with a settings file
  enabling `search.formats: [html, json]` (DESIGN §10 bytes, file mount),
  `blip --url http://127.0.0.1:<port> search <q>` returns the envelope,
  `--urls` prints one URL per line; tear the container down. A pull or run
  failure falls back to deferring the smoke to M6 and is recorded, not
  blocked on. The image tag and port used go in the log.
- M2 row in `PLAN.md` is `done`, the closing commit is made, tree clean

## Stop if

- a task fails acceptance twice from clean dispatches → re-split the
  remaining tail once, same cases; a third attempt at the same task →
  `Blocked:`
- the closing run or the smoke fails for a reason the job does not cover →
  `Blocked:` with the failing case classified `defect` or `gap`
- a decision this job does not cover arises → `Blocked:` with one question
  and a proposed default
