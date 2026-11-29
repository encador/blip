---
agent: drafter
files:
  - internal/search/search_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
---

## Why

Task 6 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`,
read in full) makes search's failure taxonomy honest and bounds search's
total work. The contract decisions are settled in DESIGN §6 (revised
2026-11-28): the 8 MiB instance-facing response-body cap (`too_large`, exit
5); the redirect truth table — an absolute foreign `Location` is
`external_bang` (2), a same-origin/relative 3xx is `unexpected_redirect`
(4) naming the target and stating it was not followed; a 2xx whose body
is not a usable search response is `invalid_response` (5) naming what
failed; 403 keeps `format_refused` (5) with the message stating the fact
and the advice conditional; `title` capped at 500 runes with `truncated`
true when either title or content fired; a result `url` over 4096 runes
dropped before limit slicing; `published` passes only JSON scalars, a
string over 500 runes → null; stderr unresponsive warnings cap at 10
entries plus one summary line; `--query -` stdin caps at 64 KiB, `read -`
stdin at 1 MiB (over → `invalid_flag`, exit 2); any error message echoing
caller input truncates the echo at 200 runes.

You write only the failing tests — red is the deliverable. Run the
project gate first and confirm it is green before you start.

## Do

Write the tests for these cases, in the existing files' idioms. Measure
every fixture through the real pipeline (the testutil SearXNG fake, or a
loopback httptest server for shapes testutil cannot express) before
pinning an assertion — never assume a number.

Cases:

1. Same-origin 302 (`Location: /search2?q=x`) → exit 4
   `unexpected_redirect`, message naming the target and stating it was
   not followed (today exit 2 `external_bang`).
2. An absolute foreign 302 → `external_bang` (2) unchanged.
3. 403 with an html body → exit 5 `format_refused`, message stating the
   403 and giving conditional advice (no unconditional settings.yml
   instruction) — pin the structure: it names the 403 and its advice is
   conditional.
4. 200 `{}` → exit 5 `invalid_response` naming the body failure (today
   exit 4 `unreachable`). Update the existing pins that change with it
   (2xx unusable body): html-only 200, non-search JSON 200, results
   null, wrong shape, trailing junk, short body — these are
   `invalid_response` now. Keep the pins that still hold (dial failure,
   http_error, results-key case sensitivity).
5. A body over 8 MiB (32 MiB is the measured shape; an 8 MiB + 1 KiB
   fixture is fine for speed — measure the real 32 MiB one manually
   once) → exit 5 `too_large`. Also measure peak RSS of a real over-cap
   fetch manually (`/usr/bin/time -v`) and record the number in your
   log — the test pins the classification, the log carries the memory
evidence.
6. An 8 MiB `title` → 500 runes, `truncated: true`; an 8 MiB result
   `url` → dropped before limit slicing (limit 10, one oversized result
   plus fillers → only the fillers, none of the limit consumed); an 8
   MiB `published` string → null. Also pin: `published` passes JSON
   scalars only — a number and a short string pass, an array or object
   → null.
7. 20 000 `unresponsive_engines` entries (small entries, total under the
   body cap) → the envelope still emits the array (bounded by the body
   cap, that is the pin) and stderr carries exactly 10 warnings plus one
   summary line naming the count.
8. stdin over 64 KiB of query (`--query -`) → exit 2 `invalid_flag`, the
   message does not echo the query. Measure a real 128 MiB stdin
   manually once and record peak RSS in your log. `read -` stdin over
   1 MiB → exit 2 `invalid_flag`.
9. The `--for` no_match echo: a 1000-term query over a multi-URL read
   batch (30 URLs is the measured shape; use what keeps the test fast)
   → every `error.message` bounded, the query echo truncated at 200
   runes, stdout bounded.
10. Regression: the existing sanitising, bangs, `--limit`, zero-results
    and unreachable pins stay green; re-run the whole package suites
    before you finish.

Where a case needs a kind or code that does not exist yet, the test
asserts it by string (the value the contract names), so it compiles today
and fails for the right reason.

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 6, the contract
- DESIGN §5–§6 and §7's read `-` stdin cap line
- `internal/search/search.go`, `internal/search/sanitise.go`,
  `internal/cli/search.go`, `internal/cli/read.go` — the code under test
- `internal/testutil/testutil.go` — the fake; a raw `Respond` handler
  covers most shapes
- `AGENTS.md` — fixture traps

## Done when

- Every new case fails for its intended reason; everything else green.
  The gate runs and fails on exactly the new cases.
- Your log records every measurement (RSS, sizes) and every fixture
  measurement.

## Stop if
- A case cannot be produced through the real pipeline, or an existing
  pin must be relaxed to make one pass — report it, never relax silently.
