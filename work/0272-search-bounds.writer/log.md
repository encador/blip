---
status: done
---
## State
Base: 544b49583165f80ce71da4e4c3b59eafcb76cad1
Done: second dispatch complete. Commit 25f79d1 renamed the conflicting
  pin to `TestRedirectNoLocationIsUnexpectedRedirect` and now demands
  exit 4, `unexpected_redirect`, "302" and "not followed"; the first
  run's conflict is gone. All five files in `files:` are changed, the
  frozen suite is green, and the full gate (build, vet, gofmt, tests)
  passes. No git command was run; the commit and tree check are the
  runner's per the writer contract.
Blocked: -
## Work
- read: `work/0272-search-bounds.writer/job.md` (the dispatch);
  `work/0272-search-bounds.writer/log.md` (the stamped base);
  `work/0221-m9-bounded-truths.architect/job.md` (task 6 and the
  `## Why`/`## Done when`/`## Stop if` around it);
  `DESIGN.md` §5-§7 (exit table, search envelope and bounds, read's
  stdin-cap and failure-taxonomy rows);
  `internal/search/search.go`, `internal/search/sanitise.go`,
  `internal/cli/search.go`, `internal/cli/read.go`,
  `internal/read/views.go` (forPayload's no_match message),
  `internal/cli/cli.go` (fail/failAs), `internal/cli/doctor.go`
  (the KindFormatRefused consumer); the frozen failures in
  `internal/search/search_test.go`, `internal/cli/search_test.go`,
  `internal/cli/read_test.go` (task-6 sections, the seven reclassified
  2xx pins, the 403 pin, the stdin/echo pin, plus the pre-existing
  redirect pins).
- read: `work/0271-search-bounds-tests.drafter/job.md` and `log.md`,
  `work/0270-search-bounds.runner/log.md`, `DECISIONS.md`'s 2026-11-28
  rows, and greps over `work/` for prior no-Location decisions - to
  establish whether the missing-`Location` case was already decided or
  the pin was meant to move. It was not: the runner's log records a
  pin correction only for `TestResultsKeyIsCaseSensitive`, and both
  contract documents exclude `external_bang` for anything that is not an
  absolute foreign `Location`.
- changed: none. The run stopped at the conflict above; writing an
  implementation would have required choosing which instruction wins,
  and a blocked run leaves the tree untouched for the runner.
- ran: `go test ./internal/search ./internal/cli ./internal/read
  -count=1` -> red on exactly the frozen task-6 intended cases:
  search `TestHTMLOnly200IsInvalidResponse`,
  `TestNonSearchJSON200IsInvalidResponse`,
  `TestResultsNullIsInvalidResponse`,
  `TestResultsWrongShapeIsInvalidResponse`,
  `TestResultsKeyIsCaseSensitive` (the runner's corrected pin),
  `TestWhitespaceAroundNullResultsIsInvalidResponse`,
  `TestTrailingJunkAfterJSONIsInvalidResponse`,
  `TestShortBodyIsInvalidResponse` (all `unreachable` ->
  `invalid_response`), `TestSameOriginRedirectIsUnexpectedRedirect`
  (`external_bang`), `TestBodyOverCapIsTooLarge` (no error),
  `TestTitleCappedAtFiveHundredRunes` (8323072 runes), 
  `TestOversizedResultURLDroppedBeforeLimit` (kept),
  `TestPublishedPassesScalarsOnly` (`[1,2]`), 
  `TestOversizedPublishedStringIsNull`; cli
  `TestSearchFailureTaxonomy/{format_refused,unexpected_redirect,invalid_response}`,
  `TestSearchBodyOverCapIsTooLarge` (exit 0),
  `TestSearchQueryStdinOverCap` (names the 500-rune cap),
  `TestUnresponsiveWarningsCapped` (20000 lines),
  `TestReadStdinOverCap` (exit 0), `TestReadForNoMatchEchoBounded`
  (6027-rune messages). `internal/read` green.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./...
  -count=1` -> build, vet and gofmt clean; tests fail only on the
  task-6 red cases above, every other package (read, config, egress,
  instance, runtime, state) green.
- ran: `go test ./internal/cli -run '^TestExternalBangNoLocation$' -v
  -count=1` -> PASS at base: the fixture is a bare
  `WriteHeader(302)` (no `Location`), and the test demands exit 2, code
  `external_bang`, "302" in the message. This is the conflict's
  measurement.
- ran: `go run /tmp/0272/hdr.go` (scratch, outside the repo) -> mode=absent
  `Get="" Values=nil`; mode=empty `Get="" Values=[""]`. So the two wire
  forms are distinguishable if the runner chooses the absent-vs-empty
  reading.
- ran: `grep -n "unparseable|same-host" work/...` -> the
  "relative, same-host absolute, empty, unparseable" wording is only in
  `work/0272-search-bounds.writer/job.md:33-35`; `work/0221-.../job.md`
  task 6 says "`external_bang` only for an absolute foreign `Location`",
  so both documents exclude the frozen fixture from `external_bang`.
- note: no message wording was chosen in the first run - it ended before
  any message was authored; no open implementation point was decided.

- note: second dispatch follows.
- read: `work/0272-search-bounds.writer/job.md` and `log.md` again for
  this dispatch; `DESIGN.md` §5-§7 (the revised §6 bounds/taxonomy and
  §7's `read -` cap); `work/0221-m9-bounded-truths.architect/job.md`
  task 6 (the contract's case list).
- read: `internal/search/search_test.go`, `internal/cli/search_test.go`,
  `internal/cli/read_test.go` (the frozen task-6 sections and the renamed
  no-Location pin) to transcribe the assertions before changing code.
- read: `internal/search/search.go`, `internal/search/sanitise.go`,
  `internal/cli/search.go`, `internal/cli/read.go`,
  `internal/read/views.go` (the five writable files);
  `internal/cli/cli.go` (fail/failAs) and `internal/cli/doctor.go`
  (KindFormatRefused consumer) as the job directed.
- read: `internal/search/instance.go` (parts) beyond `## Read` - to
  confirm task 7's probe/preflight and its `resultsValue` consumer stay
  untouched and compile; `internal/egress/egress.go` beyond `## Read` -
  to confirm the instance rule compares hostnames, which fixes the
  redirect host comparison; `go.mod` beyond `## Read` to confirm the
  toolchain for the bounded-read code.
- changed: `internal/search/search.go` - reads the body through an
  8 MiB+1 limit and answers `too_large`, classifies 3xx by the Location
  truth table, decodes every unusable 2xx as `invalid_response` with a
  `Reason` noun, and keeps dial/transport/non-2xx/403 kinds unchanged.
- changed: `internal/search/sanitise.go` - caps title as well as content
  at 500 sanitised runes with one `truncated` flag, drops urls over 4096
  runes before limit slicing, and filters `published` to JSON scalars
  with over-long strings nulled.
- changed: `internal/cli/search.go` - maps the new kinds to their exit
  codes and messages, states the 403 with conditional advice, bounds
  `--query -` at 64 KiB, caps stderr warnings at 10 plus a summary, and
  adds the shared capped-stdin reader used by `read`.
- changed: `internal/cli/read.go` - bounds `read -` stdin at 1 MiB and
  refuses it with `invalid_flag` before parsing.
- changed: `internal/read/views.go` - truncates the `--for` no_match
  query echo at 200 runes and marks the truncation outside the echo.
- changed: `work/0272-search-bounds.writer/log.md` - recorded this run.
- note: the first dispatch was blocked on the then-green
  `TestExternalBangNoLocation`; the second dispatch's pin rename makes
  a missing or empty Location `unexpected_redirect` (4), which is what
  `Header.Get("Location") == ""` now feeds. No pin was relaxed or
  reworded.
- note: message wording chosen. `unexpected_redirect`:
  `unexpected redirect to <target> (status <code>) not followed`, or
  `unexpected redirect (status <code>) not followed` when there is no
  target. `invalid_response`: `instance <base> returned an unusable
  search response: <reason>` with reasons `no results key in body`,
  `results is null`, `results is not a list of result objects`,
  `body is not JSON`, `trailing data after JSON`,
  `body is not a JSON object`, `query or unresponsive_engines has the
  wrong shape`, and `body could not be read`. `too_large`: `instance
  <base> returned a response body over the 8 MiB cap (8388608 bytes)`.
  `format_refused`: `instance <base> returned HTTP 403; if format=json
  is disabled, enable search.formats: [html, json] in settings.yml`.
  Query stdin: `query from stdin exceeds the 64 KiB cap (65536 bytes)`;
  read stdin: `URL list from stdin exceeds the 1 MiB cap (1048576
  bytes)`; no_match echo: `no passage matched %q`, plus `(query
  truncated at 200 runes)` when cut; warning summary: `blip: <total>
  unresponsive engines: <shown> warnings shown, <suppressed>
  suppressed`.
- note: open points decided. The redirect host test compares
  `Location`'s hostname case-insensitively with the instance hostname;
  non-http(s), hostless, relative and same-host Locations are
  `unexpected_redirect`, and only an absolute foreign http(s) Location
  is `external_bang`. Body-cap comparison is strict `>` (exactly 8 MiB
  is admitted). A 2xx body read error is `invalid_response`, not
  `unreachable`. Empty `unresponsive_engines` entries are skipped and
  not counted toward the 10-warning cap. The echo truncation marker is
  outside the quoted echo so the echo carries exactly the first 200
  runes. `published` admits nil, bool and numeric JSON scalars; strings
  over 500 runes, arrays and objects become null.
- ran: `go test ./internal/search ./internal/cli ./internal/read
  -count=1` before source changes -> red on exactly the intended frozen
  cases: 14 in `internal/search` (the eight 2xx-unusable kinds, the
  same-origin redirect, the body cap, the title/url/published bounds)
  and 7 top-level cases in `internal/cli`: the taxonomy case with its
  three failing subtests, the renamed no-Location pin, the body cap,
  query stdin cap, warning cap, read stdin cap and no_match echo;
  `internal/read` green.
- ran: `go test ./internal/search ./internal/cli ./internal/read
  -count=1` after the changes -> all three packages ok.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./...
  -count=1` -> build, vet and gofmt clean; every package ok (cli,
  config, egress, instance, read, runtime, search, state), no failures.
