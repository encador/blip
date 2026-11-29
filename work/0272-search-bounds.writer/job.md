---
agent: writer
files:
  - internal/search/search.go
  - internal/search/sanitise.go
  - internal/cli/search.go
  - internal/cli/read.go
  - internal/read/views.go
---

## Why

Task 6 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`,
read in full): search's taxonomy guesses causes it cannot know and its
total work is unbounded (R7/R8, the envelope rows; DESIGN §6 as revised
2026-11-28). The red suite is frozen in commit 544b495 — run it first,
confirm every failure is an intended case, and make it green without
relaxing a single assertion. The contract decisions are settled; the
implementation choices (message wording, helper shapes) are yours.

## Do

Make the frozen cases in `internal/search/search_test.go`,
`internal/cli/search_test.go` and `internal/cli/read_test.go` green by
changing exactly the five files in the `files:` list. Contract, per
DESIGN §6 (and §7's `read -` stdin cap line):

- **Body cap:** the /search response body caps at 8 MiB. Read bounded
  (never `io.ReadAll` on the raw body — cap + 1 bytes then abandon),
  over → new kind `too_large` (exit 5).
- **Redirect truth table:** a 3xx whose `Location` is an absolute
  http(s) URL with a host other than the instance's is `external_bang`
  (2) as ever; anything else — relative, same-host absolute, empty,
  unparseable — is new kind `unexpected_redirect` (4), `Target` as
  written, never followed either way.
- **2xx unusable body:** new kind `invalid_response` (5), replacing
  every `unreachable` the Do path currently answers for a 200 (missing
  results key, null results, wrong shape, non-JSON, trailing junk,
  short body, `Results` case mismatch). The message names what failed —
  carry the body-failure noun (add a field to `Error` if the CLI
  message needs it) — never "unreachable". Dial/transport failures and
  non-2xx/3xx/403 statuses keep their kinds.
- **403:** stays `format_refused` (5); the CLI message states the 403
  and the advice is conditional (the cause is not knowable from the
  status). The pin checks: contains "403", contains "search.formats",
  conditional wording before the settings.yml clause.
- **Sanitising:** `title` capped at 500 runes like content, `truncated`
  true when either field fired; a result `url` over 4096 runes is
  dropped by the usability rule, before limit slicing; `published`
  passes JSON scalars only — a number or bool passes, a string over
  500 runes becomes null, arrays and objects become null.
- **Warnings:** stderr unresponsive-engine warnings cap at 10 entries
  plus one summary line naming the suppressed count. The envelope's
  `unresponsive_engines` array itself stays whole (bounded by the body
  cap).
- **Stdin caps:** `--query -` reads at most 64 KiB (over → exit 2
  `invalid_flag` naming the 64 KiB cap, message never echoing the
  query); `read -` reads at most 1 MiB (over → exit 2 `invalid_flag`
  naming the 1 MiB cap). Read bounded — never slurp first.
- **Echo truncation:** the `--for` no_match message's query echo
  truncates at 200 runes (the echo, not the whole message). The pin
  wants the message to carry the query's first 200 runes and nothing
  past rune 200. This is why `internal/read/views.go` is in your
  scope — it is where the echo is built.

Do not touch `internal/search/instance.go` (task 7's scope — the probe
and preflight taxonomy stand) or any test file. Do not relax or reword a
frozen assertion; if one seems unsatisfiable, stop and report it.

The acceptance gate, run as written, is your close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 6, the contract
- DESIGN §5–§6, and §7's `read -` stdin cap sentence
- the three test files and their frozen failures (run them first)
- `internal/search/search.go`, `internal/search/sanitise.go`,
  `internal/cli/search.go`, `internal/cli/read.go`,
  `internal/read/views.go` (forPayload's no_match message)
- `internal/cli/cli.go` (fail/failAs) and `internal/cli/doctor.go`
  (KindFormatRefused consumer — do not break it)
- AGENTS.md

## Done when

- The frozen suite is green, the gate passes, the tree is clean.
- Your log records the message wording you chose and anything you had
  to decide that the job left open.

## Stop if
- A frozen assertion cannot be satisfied within the file scope above —
  report it with the measurement; never relax or reword a pin.
