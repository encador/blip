---
status: done
---
## State
Done: `internal/cli/search.go` implements every rule in `## Do` (flagset,
validation order, query/stdin, 500 runes, resolution, error taxonomy, both
encodings, `--urls`, human layout per the job's "echoed query" rule, warning
lines) and `internal/cli/cli.go` dispatches `search` to it. 12 of the 15
frozen `search_test.go` cases pass, all 24 M1 cases pass, `go build ./...`,
`go vet ./...` and `gofmt -l .` are clean. Three frozen cases cannot pass
against the job as written (below); I did not invent a rule to satisfy them
and did not touch any test.
Blocked: Three assertions in `internal/cli/search_test.go` conflict with the
job (one of them also with another frozen case). Question for the architect:
re-freeze these three, or restate the job rules? Details with `file:line`:
1. `search_test.go:118` — `if code, message := decodeErr(t, strings.TrimSpace(errb.String())); errb.Len() > 0`
   calls `decodeErr` as the if-init, so it runs unconditionally. On the
   intended empty stderr, `json.Unmarshal("")` fails and `decodeErr`
   (`cli_test.go:29-31`) `t.Fatalf`s; if stderr is non-empty the body also
   `t.Fatalf`s. No implementation can pass. Confirmed that Go runs the
   if-init regardless of the condition with a /tmp program (see Work).
   Proposed fix: drop the `decodeErr` call from the if-init and assert the
   warning line that `canned` provokes (or use a warning-free fixture).
2. `search_test.go:171-172` (`TestSearchURLsMode/piped`) — requires
   `errb.Len() == 0`, but its fixture is `canned(s)` (`search_test.go:159`),
   whose echoed query `!gihub nerdctl` makes the unknown-bang warning
   mandatory in JSON mode. The job and `TestSearchUnknownBangsWarnOnStderr`
   (`search_test.go:289-301`, same fixture, same mode) demand exactly
   `blip: unknown bang "!gihub" searched as text\n` on stderr. The two frozen
   cases contradict each other; suppressing warnings under `--urls` would
   pass this case but is a rule the job does not state.
   Proposed fix: assert the one warning line here too, or give this subtest a
   warning-free fixture.
3. `search_test.go:207` (`TestSearchHumanRendering`) — wants the header
   `nerdctl — 3 results`, but the fake at `search_test.go:193` echoes
   `!gihub nerdctl`, so the envelope's `query` is `!gihub nerdctl`; the job
   pins human output as `<echoed query> — N result[s]`, which my run prints
   (`got: "!gihub nerdctl — 3 results…"`). `nerdctl` is only reachable by
   stripping unknown bangs from the header — nowhere in the job (and it
   would hide the text that was actually searched).
   Proposed fix: expect `!gihub nerdctl — 3 results`, or make the fixture
   echo `nerdctl` (which removes the warning this test also asserts).
## Work
- read: work/0023-cli-search.worker/job.md
- read: work/0014-m2-search.architect/job.md (binding decisions; its
  unresponsive-engines decision is human-mode-only, see changed #1)
- read: internal/cli/search_test.go (all 15 cases)
- read: internal/cli/cli.go (dispatch, failAs, usableHTTPURL, detectMode)
- read: internal/cli/cli_test.go, internal/cli/config_test.go (M1 pins)
- read: internal/search/search.go, internal/search/sanitise.go (client
  surface; sanitise.go read to confirm `Truncated` is set on the 500-rune
  content cap the human `…` depends on — beyond `## Read`, forced by the
  rendering rule)
- read: internal/config/config.go (Resolve), internal/testutil/testutil.go
  (the fake: `canned`'s echo and `Requests`)
- read: DESIGN.md §4, §5, §6 (grep + sed; §3 already in cli.go's comments)
- read: $(go env GOMODCACHE)/github.com/spf13/pflag@v1.0.9/flag.go — beyond
  `## Read`, read to verify `SetInterspersed(false)` leaves the command word
  and its arguments in `Args()` (it does: parseArgs stops at the first
  non-flag and appends the rest)
- changed: internal/cli/search.go — new: `runSearch` (own FlagSet,
  ContinueOnError/Discard/SortFlags=false, `-n/--limit` default 10,
  `--time-range`, `--urls`, `--query`, repeated `--url/--help/--version`),
  validation in the pinned order (flags incl. `usableHTTPURL`/limit/time-range
  → query shape/stdin/none → 500 runes via `utf8.RuneCountInString` → resolve),
  one `search.Do`, kind→code/exit mapping (2/4/4/5) with the four messages,
  JSON envelope on one line, `--urls` override, exact human layout (`—`,
  four spaces, singular/plural, `…`), warning lines, exit 3 on zero results
- changed: internal/cli/cli.go — dispatch edit only: `SetInterspersed(false)`
  on the global flagset so the command word's flags reach the command, the
  `search` branch calls `runSearch` with the pre-command `--url` and whether
  it was passed, `doctor` split out to keep its require-instance path, and
  the now-used `ctx` threaded to `search.Do` (the `_ = ctx` line removed)
- ran: `go build ./...` -> BUILD_OK
- ran: `go vet ./...` -> VET_OK (no output)
- ran: `gofmt -l .` -> no output
- ran: `go test ./internal/cli/ -count=1` -> FAIL, exactly
  `TestSearchPipedJSON` (`search_test.go:118: stderr is not a JSON error
  object: "blip: unknown bang \"!gihub\" searched as text"`),
  `TestSearchURLsMode/piped` (`search_test.go:172: --urls piped wrote to
  stderr: "blip: unknown bang \"!gihub\" searched as text\n"`) and
  `TestSearchHumanRendering` (`search_test.go:217`, got header
  `!gihub nerdctl — 3 results`, want `nerdctl — 3 results`); the other 12
  search cases and all 24 M1 cases pass (`go test -v` PASS list checked
  case by case)
- ran: `go test ./... -count=1` -> FAIL for the same three cases only;
  `internal/config`, `internal/egress`, `internal/search`, `internal/state`
  ok, `internal/cli` the only failing package
- ran: /tmp/0023-cli-search/ifinit (tiny `go run`) -> prints `if-init ran`
  for `if x := f(); x` with `f` returning false: confirms finding 1's
  unconditional `decodeErr` call
- note: no test, testutil, search, config or other package was modified; no
  git command was run. The only pre-existing rule I deviated from is the
  job's "warnings … in both modes" for unresponsive engines: the architect
  job's binding decision and the frozen `TestSearchUnknownBangsWarnOnStderr`
  (which fails if the unresponsive line is present in JSON mode) both say
  human-mode only, so `warnSearch` emits unknown bangs in both modes and
  unresponsive engines in human mode only.
