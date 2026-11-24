# 0015 — M2 task 1: SearXNG client

agent: worker
files:
  - internal/search/ (implementation files only; never internal/search/search_test.go)
  - internal/egress/egress.go (additive only: a constructor with a dial timeout; do not change egress.New or any existing behaviour)

## Why

M2's first task, commissioned by architect job 0014 (`work/0014-m2-search.architect/`).
`internal/search` is the SearXNG client every later command leans on: one
GET `/search` per call, response verification, sanitising, and a typed
failure taxonomy the CLI maps to exit codes. The frozen tests in
`internal/search/search_test.go` are the whole acceptance; the fake they
run against (`internal/testutil`) is already written and outside your
write scope.

## Do

Implement `internal/search` (the current file is a compile stub: keep the
exported types and signatures exactly as declared, replace `Do`'s body and
add whatever unexported helpers you need). Against the base URL, `Do`
must:

1. Build its own HTTP client from the base URL's host via
   `internal/egress` (host allowlist = the instance host only,
   `Proxy: nil`, `User-Agent: blip/<version>` via `egress.NewRequest`),
   never follow redirects, dial with a 1 s timeout, and bound the whole
   request at 30 s. `egress.New(hosts ...string)` has no dial-timeout
   knob and is pinned by frozen M1 tests — add a sibling constructor in
   `internal/egress/egress.go` (e.g. `NewWithTimeout(dial, total
   time.Duration, hosts ...string) *http.Client`) that the search client
   uses; do not alter `New`, the dialer rule logic, or any existing
   behaviour.
2. Send one `GET <base>/search?q=<query>&format=json`, the query
   percent-encoded but otherwise verbatim (bangs, colons, unicode
   untouched); add `time_range=<value>` only when `Params.TimeRange` is
   set.
3. Map the response: 3xx → `*Error{Kind: KindExternalBang, Target:
   <Location header>}`; 403 → `KindFormatRefused`; any other non-2xx →
   `KindHTTPError` with `Status`; dial/connect failure or context
   deadline → `KindUnreachable`. A 200 whose body is not the expected
   JSON is also `KindUnreachable` (the instance did not answer a usable
   `format=json` response).
4. Parse the envelope: `query` from the **response body** (the echoed
   query, bangs consumed), `results` sanitised to exactly the seven
   envelope keys (drop every other upstream key such as `positions`,
   `category`, `template`, `parsed_url`, `engine`), `published` from the
   upstream `publishedDate` (pass through as found, `null`/nil when
   absent), `unresponsive_engines` passed through unmodified.
5. Sanitise `title` and `content`: strip HTML tags, decode HTML entities,
   strip ANSI escape sequences and other control characters. Cap
   `content` at 500 **runes** (not bytes) with `Truncated: true`;
   `content` at or below 500 runes reports `Truncated: false`; `title`
   is sanitised but not capped. Cap applies to the sanitised text.
6. Slice results client-side to `Params.Limit`, default 10 when 0.
7. Fill `UnknownBangs`: whitespace-split the echoed query; every token
   longer than one rune whose first rune is `!` or `:` is unknown, listed
   in order of first appearance, deduplicated.
8. Ensure `Envelope.Results`, `UnresponsiveEngines` and `UnknownBangs`
   marshal as `[]` (empty slices), never `null`, when empty — the CLI
   emits this envelope verbatim.

Run `go test ./internal/search/ -count=1` (11 cases) and
`go test ./... -count=1`; build, vet and gofmt must stay clean.

## Do not

- Do not touch `internal/search/search_test.go`, `internal/testutil/`,
  any other package's tests, or `egress.New` and the existing egress
  behaviour; do not add dependencies.

## Read

- `work/0014-m2-search.architect/job.md` — the milestone's decisions
  (§Do, the "Decisions this job makes" list binds this task)
- `internal/search/search.go` — the stub: the exact exported surface
- `internal/search/search_test.go` — the frozen acceptance, all 11 cases
- `internal/testutil/testutil.go` — the fake: request recording and the
  canned body shape
- `internal/egress/egress.go` — `New`, `NewRequest`, `Rule`
- `DESIGN.md` §6, §11 — not §7+ (later milestones)

## Write

- `internal/search/` implementation files (e.g. `search.go`,
  `sanitise.go`, `bangs.go` — your split)
- the additive timeout constructor in `internal/egress/egress.go`
- your log at `work/0015-search-client.worker/log.md`

## Done when

- all 11 frozen cases in `internal/search/search_test.go` pass in
  `go test ./... -count=1`
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean
- the full suite (M1 included) is green

## Stop if

- a frozen test seems wrong or unpassable for a reason this job does not
  cover → `Blocked:` with the case and the run output
- the egress timeout addition would require changing existing frozen
  behaviour → `Blocked:` rather than editing it
- the same failure survives two fixes → stop, report the commands you ran
