---
status: done
---
## State
Base: 55a1d8fa894634d3c0728a245cddd1fa7d9e518f
Done: all ten cases of task 6 written across the three files (two pins
  updated in place, six existing 2xx-body pins reclassified, one existing
  403 pin tightened, one 8 MiB-class field fixture per envelope row); the
  gate builds, vets, gofmts clean and fails on exactly the new/changed
  cases, each for its intended reason (list below).
Blocked: -
## Work
- read: `work/0271-search-bounds-tests.drafter/job.md` (the dispatch);
  `work/0221-m9-bounded-truths.architect/job.md` (task 6, the contract,
  plus `## Why` and `## Stop if`); `work/0271-search-bounds-tests.drafter/log.md`;
  `DESIGN.md` §5, §6, §7 head; `DECISIONS.md` 2026-11-28 rows (grep);
  `internal/search/search.go`, `internal/search/sanitise.go`,
  `internal/search/search_test.go`; `internal/cli/search.go`,
  `internal/cli/read.go`, `internal/cli/cli.go` (fail/failAs),
  `internal/cli/search_test.go`, `internal/cli/read_test.go`,
  `internal/cli/cli_test.go` (runCLI/decodeErr);
  `internal/testutil/testutil.go`; `internal/read/views.go` (no_match
  message), `internal/read/fetch.go` (NewFetcher URL validation);
  `AGENTS.md` (traps).
- changed: `internal/search/search_test.go` — added `failedKind` (kind
  compared as a string so a contract kind that does not exist yet
  compiles today); renamed+reclassified the seven 2xx-unusable-body pins
  (html-only, non-search JSON, results null, wrong shape,
  whitespace-padded null, trailing junk, short body) from `unreachable`
  to `invalid_response`; kept `TestResultsKeyIsCaseSensitive` at
  `unreachable` and `TestUnreachable`/`TestHTTPErrorCarriesStatus` as
  they stand; added the task-6 section: same-origin 302 →
  `unexpected_redirect`, body over the cap → `too_large`, 8 MiB-class
  title → 500 runes + `truncated`, 8 MiB-class url dropped before the
  limit, `published` scalars only, oversized `published` string → null,
  20 000 `unresponsive_engines` emitted whole.
- changed: `internal/cli/search_test.go` — `format_refused` subtest now
  pins the structure (names the 403, advice conditional; the old
  `search.formats` token pin kept, see Notes); taxonomy subtests
  `unexpected_redirect` (exit 4, code, target named, "not followed") and
  `invalid_response` (exit 5, code, message names the missing results
  key); new section: body over cap → exit 5 `too_large`, `--query -`
  over 64 KiB → exit 2 `invalid_flag` (no echo, cap named), 20 000
  `unresponsive_engines` → exactly 10 warnings + one summary naming the
  count while the envelope keeps all 20 000; `fmt` import added.
- changed: `internal/cli/read_test.go` — new section: `read -` stdin over
  1 MiB → exit 2 `invalid_flag` naming the 1 MiB cap (today exit 0), and
  the `--for` no_match echo over a 5-URL batch (1000-term query): every
  `error.message` ≤ 500 runes carrying the query's first 200 runes and
  nothing past them, stdout < 20 000 bytes.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./...
  -count=1` before starting → green (verified the tree is a green base).
- ran: the new/changed cases with `-v` through the real pipeline (the
  testutil fake / `Respond` for every fixture). Measured fixture facts
  and today's output, per case (all `t.Logf`-ed in the test where a size
  matters):

  | case | fixture, measured through the pipeline | today |
  |---|---|---|
  | 1 same-origin 302 | `Location: /search2?q=x`, 1 request | kind `external_bang`, exit 2 |
  | 3 403 html | 403 + html body | message `instance <base> refused format=json: enable search.formats: [html, json] in settings.yml` (no 403, unconditional) |
  | 4 2xx unusable | `{}`, `null`, `{"query":"x"}`, `results:null`, `results:5`, `…null }`, `…}junk`, lying Content-Length | kind `unreachable` in all eight |
  | 5 body cap | 8 389 714-byte valid body = 8 388 608 + 1 106 | exit 0, whole body parsed |
  | 6 title | 8 323 072-rune title, body 8 323 429 B | title echoed at 8 323 072 runes, `truncated: false` |
  | 6 url | 8 323 092-rune url, body 8 325 798 B, 10 fillers | oversized result kept at index 0 |
  | 6 published | array `[1,2]` / object `{"y":2024}` pass; 8 323 072-rune string, body 8 323 449 B | array = `[]interface{}{1,2}`, object kept, long string echoed |
  | 7 20 000 entries | body 549 247 B | envelope keeps 20 000; stderr = 20 000 warning lines |
  | 8 `--query -` | 70 000-byte stdin (4 464 over 65 536) | exit 2 via the 500-rune cap: `query is 70000 runes, the maximum is 500` |
  | 8 `read -` | 1 048 599-byte stdin (blank padding + one live page URL) | exit 0, the page returned |
  | 9 `--for` echo | 1000-term query = 6 006 runes, `MARKERNEEDLE` at rune 1 800, 5 URLs | `error.message` 6 027 runes per entry, stdout 30 562 B, exit 7 |
- ran: the real binary (`go build -o /tmp/0271/blip .`, fixtures under
  `/tmp/0271`, served by `python3 -m http.server`), peak RSS from
  `resource.getrusage(RUSAGE_CHILDREN).ru_maxrss` in a one-child python
  wrapper — **`/usr/bin/time` is not installed here** (`rpm -q time` →
  not installed), so the job's `/usr/bin/time -v` instruction was
  carried out with the equivalent rusage measurement:
  - baseline `blip --version`: peak RSS 23 024 KiB;
  - **32 MiB valid `/search` body** (33 554 514 B, one 32 MiB `content`
    field): exit 0, 1.68 s, **peak RSS 386 420 KiB (377 MiB)**, stdout
    686 B. (The job's 167–179 MiB was a different body shape; this
    single-huge-field shape costs more — recorded, not smoothed.)
  - 8 MiB-class title body (8 389 289 B): exit 0, **stdout 8 389 293 B**
    — the whole title is echoed into the envelope — peak RSS 91 392 KiB;
  - **128 MiB stdin query**: exit 2 (0.03 s), **peak RSS 300 004 KiB
    (293 MiB)**, message `query is 134217728 runes, the maximum is 500`;
  - 70 000-byte stdin query: exit 2, peak RSS 21 404 KiB;
  - `read -` over 1 048 603 B: exit 0 today, stdout 445 B, peak RSS
    45 064 KiB;
  - 20 000 `unresponsive_engines` (549 133 B body): exit 0, stdout
    549 085 B, **stderr 968 890 B = 20 000 lines**, peak RSS 31 884 KiB;
  - `--for` no_match over 5 URLs, 6 006-rune query: exit 7, stdout
    30 562 B.
- ran: `go build ./... && go vet ./... && gofmt -l .` → clean; `go test
  ./... -count=1` → fails on exactly these, each for the intended
  reason, everything else green (config, egress, instance, read,
  runtime, state, and all other cli/search tests):
  - search: `TestHTMLOnly200IsInvalidResponse`, `TestNonSearchJSON200IsInvalidResponse`,
    `TestResultsNullIsInvalidResponse`, `TestResultsWrongShapeIsInvalidResponse`,
    `TestWhitespaceAroundNullResultsIsInvalidResponse`,
    `TestTrailingJunkAfterJSONIsInvalidResponse`, `TestShortBodyIsInvalidResponse`
    — kind `unreachable`, want `invalid_response`;
    `TestSameOriginRedirectIsUnexpectedRedirect` — kind `external_bang`;
    `TestBodyOverCapIsTooLarge` — no error (exit-0 path);
    `TestTitleCappedAtFiveHundredRunes` — 8 323 072 runes, `truncated: false`;
    `TestOversizedResultURLDroppedBeforeLimit` — oversized result kept;
    `TestPublishedPassesScalarsOnly` — array/object passed through;
    `TestOversizedPublishedStringIsNull` — string echoed.
  - cli: `TestSearchFailureTaxonomy/format_refused` (message states no
    403, advice unconditional), `/unexpected_redirect` (exit 2),
    `/invalid_response` (exit 4); `TestSearchBodyOverCapIsTooLarge`
    (exit 0); `TestSearchQueryStdinOverCap` (message names the 500-rune
    cap, not the 64 KiB stdin cap); `TestUnresponsiveWarningsCapped`
    (20 000 stderr lines); `TestReadStdinOverCap` (exit 0);
    `TestReadForNoMatchEchoBounded` (6 027-rune messages).

## Notes (decisions that were the case list's, recorded for the runner)

- **Oversized fields are 8 MiB − 64 KiB, not 8 MiB.** The case lines ask
  for an 8 MiB `title`/`url`/`published`, but such a field makes the
  response body exceed the 8 MiB body cap by the JSON wrapper (~400 B),
  i.e. it would become the `too_large` case instead. The fixtures use the
  largest field the cap admits (body sizes measured above, all under
  8 388 608) and pin the same thresholds (500 runes / 4096 runes /
  scalar-only). Assertions are unchanged; only the fixture size moved.
- **`TestResultsKeyIsCaseSensitive` kept at `unreachable`,** as the case
  line's "keep the pins that still hold (… results-key case
  sensitivity)" directs, although the same case line makes every other
  2xx-unusable body `invalid_response` and DESIGN §6 says a 2xx unusable
  body is "never `unreachable`". It is green today and must stay green;
  if the writer classifies the wrong-case key as `invalid_response`
  instead, this is the one assertion to bring back to the runner — it was
  not relaxed or changed here.
- **The stdin cases also pin that the refusal names its cap** (64 KiB /
  1 MiB, byte value or human form). The case line's own assertions
  (exit 2, `invalid_flag`, no echo) already hold today for `--query -`
  because the 500-rune query cap fires after the whole stdin has been
  read; without a cap-naming pin the case would be green today and stay
  green if the stdin cap were never implemented. `read -` is red on the
  exit code alone.
- The 403 keeps the existing `search.formats` token assertion (the
  advice names the setting) and adds the structure pin: the message
  states the 403 and any `settings.yml` advice is guarded by a
  conditional. If the writer's conditional advice stops naming
  `search.formats`, that kept token is the assertion to revisit.
- Short body (a lying Content-Length, body read fails after a 2xx header)
  is pinned `invalid_response` because the case line lists it among the
  pins that change; today the read error is `unreachable`.
- The `published` scalars pin compares the **marshalled envelope** (`42`,
  `"2024-01-02"`, `null`, `null`), not Go types, so a writer that keeps
  the upstream number text (`json.Number`) is not penalised for it.
- The end-to-end runs used a scratch binary and servers under `/tmp/0271`
  (`go build -o /tmp/0271/blip .`), removed from the working tree's view:
  no project file outside the three test files and this log was touched.
