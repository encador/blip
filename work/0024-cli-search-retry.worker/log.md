---
status: done
---
## State
Done: `internal/cli/search.go` implements the full `## Do` contract and
`internal/cli/cli.go` dispatches to it. All 15 frozen cases in
`internal/cli/search_test.go` pass (plus all M1 cases), and
`go test ./... -count=1`, `go build ./...`, `go vet ./...`, `gofmt -l .` are
clean.
Blocked: -
## Work
- read: work/0024-cli-search-retry.worker/job.md
- read: work/0014-m2-search.architect/job.md (binding decisions: validation
  order, 500 runes, `--limit ≥ 1`, time-range set, human layout, warnings)
- read: internal/cli/search_test.go (all 15 corrected cases)
- read: internal/cli/cli.go (dispatch, mode/failAs, usableHTTPURL,
  requireInstance, exit codes)
- read: internal/cli/cli_test.go and internal/cli/config_test.go (M1 pins
  that must stay green: help/version precedence, bad-global-`--url`,
  `search x` unconfigured → 4)
- read: internal/search/search.go (Do/Params/Envelope/Error kinds and which
  fields each kind carries), internal/search/bangs.go (unknown_bangs is
  already computed by the client, order+dedup)
- read: internal/config/config.go (Resolve precedence), internal/testutil/
  testutil.go (fake request recording and the canned echo)
- read: work/0023-cli-search.worker/log.md — beyond `## Read`, but the job
  says this run replaces 0023, and its log records that a reference
  implementation already passed 12/15; useful only as confirmation of the
  three case defects, no code was available to reuse
- read: DESIGN.md §3, §4, §5, §6 (command surface, config precedence, exit
  codes, search contract; stopped before §7 per the job)
- read: $(go env GOMODCACHE)/github.com/spf13/pflag@v1.0.9/flag.go
  `parseArgs` — beyond `## Read`, forced by the dispatch design: confirms
  `SetInterspersed(false)` appends the first non-flag and everything after it
  to `Args()`, so the command word and its flags survive the global parse
  (go.mod pins v1.1.0; the same loop is at v1.1.0:1253)
- changed: internal/cli/search.go — new file: own `pflag` FlagSet
  (ContinueOnError, Discard, SortFlags=false) with `-n/--limit` (default 10),
  `--time-range`, `--urls`, `--query`, and repeated `--url/--help/--version`;
  `--help` prints search usage containing `--limit`, `--time-range`,
  `--urls`, `--query`, `!gh`, `:fr`, `!!` (always text, exit 0, empty stderr);
  validation in the pinned order (parse + post-command `--url` via
  `usableHTTPURL` + limit ≥ 1 + exact time-range; query shape/stdin/no query;
  500-rune cap via `utf8.RuneCountInString`; then `requireInstance` so
  argument errors beat exit 4); one `search.Do`; kind→exit/code map
  external_bang→2, unreachable→4, http_error→4, format_refused→5 with the
  four pinned messages; success writes the one-line JSON envelope, `--urls`
  one URL per line (empty stdout when zero), or the exact human layout
  (`—` U+2014, four spaces, singular/plural, `…` only when truncated, no
  content line when empty, header uses the instance's echoed query verbatim);
  exit 3 when the envelope has zero results; warnings: unknown bangs in both
  modes, unresponsive engines in human mode only, parts 2.. joined with `: `
- changed: internal/cli/cli.go — dispatch edit only: `SetInterspersed(false)`
  on the global flagset so flags after the command word reach the command
  (`--url`, `--limit`, ... cannot be parsed as globals); `search` now calls
  `runSearch` with the pre-command `--url` and its Changed bit instead of the
  require-instance-then-notImplemented path; `doctor` keeps the old
  require-instance stub on its own branch; the `_ = ctx` line removed because
  `ctx` now reaches `search.Do`. No other M1 branch touched.
- note: the unresponsive-engine warning is human-mode only. The job text
  lists it parenthetically under "Warnings on stderr" while the corrected
  frozen cases (`TestSearchPipedJSON` exact-stderr, `TestSearchUnknownBangs-
  WarnOnStderr`) require JSON-mode stderr to carry the bang line only; the
  architect job's binding "Unresponsive engines" decision is human-only, so I
  followed the cases and that decision.
- note: `search.Error` for `KindExternalBang` carries only `Target`; the
  client does not set `Status` on a 3xx, so the job's empty-target form
  (`external bang redirect (status <code>) not followed`) renders status 0.
  No frozen case exercises it and `internal/search` is out of scope. Flagged
  as a latent message gap for the architect, not a test change.
- ran: `go build ./...` → exit 0 (clean)
- ran: `go vet ./...` → exit 0 (no output)
- ran: `gofmt -l .` → no output (exit 0)
- ran: `go test ./internal/cli/ -count=1` → `ok github.com/encador/blip/internal/cli`
- ran: `go test ./internal/cli/ -run TestSearch -count=1 -v` → PASS for
  `TestSearchWithoutURLExits4WithHint`, `TestSearchWithMalformedStateExits4-
  WithHint`, `TestSearchPipedJSON`, `TestSearchURLsMode` (piped + char
  device), `TestSearchHumanRendering`, `TestSearchHumanOneResultAndZeroResults`,
  `TestSearchURLAfterCommandWord`, `TestSearchUnknownBangsWarnOnStderr`,
  `TestSearchExternalBang`, `TestSearchLimit`, `TestSearchTimeRange`,
  `TestSearchQueryFromStdin` (empty + whitespace), `TestSearchNoQuery`,
  `TestSearchQueryLength`, `TestSearchZeroResults` (piped + urls),
  `TestSearchFailureTaxonomy` (unreachable/format_refused/http_error),
  `TestSearchHelp` — all PASS, 0 FAIL
- ran: `go test ./... -count=1` → all packages ok (`cli`, `config`, `egress`,
  `search`, `state`); no failures
- note: no test, testutil, search, config or other package was modified; no
  git command was run. Only `internal/cli/search.go` (new) and the dispatch
  edit in `internal/cli/cli.go` changed, plus this log.
