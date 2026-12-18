---
agent: architect
milestone: M29
files:
  - main.go
  - internal/cli/cli.go
  - internal/cli/read.go
  - internal/cli/search.go
  - internal/cli/help.go
  - internal/cli/skill.go
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
  - internal/cli/search_test.go
  - internal/read/extract.go
  - internal/read/model.go
  - internal/read/slug.go
  - internal/read/views.go
  - internal/read/fetch.go
  - internal/read/extract_test.go
  - internal/read/fetch_test.go
---

## Why

Make bounded reads predictable for agents without redesigning the CLI: let
an agent stop a pipe-fed command, keep stderr parseable, send no URL
fragment in `Referer`, and distinguish identifiable fetch failures from a
bad response. Return the original decoded text when it fits, and tell the
agent how many runes the full selected body contains before it decides to
read more. Make the two human-run skill management commands report their
results as plain text without changing what they do to files.

The 2026-12-17 stress report (`~/plans/blip/stress-test-2026-12-17.md`) tested
HEAD `5a90233` and supplies the measurements for S1–S6. The code agrees:
`NotifyContext` cannot interrupt the existing blocking stdin read; a
standard `net/http` diagnostic can bypass `cli.failAs`; same-origin
`Referer` and `final_url` currently share a rendering that keeps fragments;
`Fetch` discards transport failure classes and maps gzip corruption to
`unreachable`; and the default view reassembles pass-through text through
normalized section joins even with budget to spare. The help and guide
describe the stdout array without clearly stating the single-failure
exception. Keep the current views, budgets, address guard, redirect hops,
proxy policy, caps, and per-URL routing metadata. Add only `full_chars`, not
another field for the minimum view budget.

## Do

One milestone, four tasks. On explicit execution, reconcile with HEAD,
open M29 in `PLAN.md`, freeze the rules below in `DESIGN.md` (including the
read contract changes and the skill stream exceptions in §3), and append
the rationale to `DECISIONS.md` before dispatch. This draft is
not the shipped contract. S7 does not justify changes to flag parsing, URL
validation/escaping, or the statuses followed; the report does not show a
valid request failing because of these edge behaviors. Leave them and the
existing stdin BOM open issue out of scope. No changes to dependencies,
Go version, build tooling, installed binary or skill wrappers.

### Task 1 — Interrupt stdin and keep read/search stderr structured (S1, S5)

Both `search -` and `read -` must stop waiting for stdin when their command
context is canceled, without needing EOF or a byte from the producer. Map
cancellation while reading input to the existing stdin `invalid_flag`
error path (exit 2), with a short stdin-interrupted message, empty stdout,
and no request. Do not change stdin caps, input parsing, or cancellation
after input has been collected. Keep the fix at the shared bounded read;
this is a one-shot process, not a new stdin service or timeout. Prevent
Go's default logger from writing unsolicited `net/http` lines to the
binary's stderr. Apply that at process entry, not by mutating logging in
library calls; Blip's own structured errors still go to their normal stream.

| Fixture and action | Expected outcome |
|---|---|
| An open empty pipe, writer left open. Cancel each CLI command during stdin collection; on the built binary repeat for both SIGINT and SIGTERM. | Exits promptly before EOF (within 2 s of the signal for the process checks), with empty stdout and exactly one `invalid_flag` JSON line naming interrupted stdin. No fetch/search request. |
| EOF from an empty pipe, a finite URL list, and the existing over-cap cases for both commands. | Existing empty/over-cap refusals and valid input behavior survive, including the 1 MiB read and 64 KiB search stdin limits. Use existing offline search validation cases rather than sending a live query. |
| A loopback fixture accepts a read request but stalls before headers; signal after it has accepted the request. | Still exit 4, `unreachable`, empty stdout, with one JSON error line. |
| On loopback, replay the report's 304 response with an unexpected body on the persistent HTTP/1.1 connection. Reproduce the pre-fix stderr noise as a fixture control; allow time for the transport to process the anomaly. | Single URL: empty stdout, exit 5, stderr exactly one `http_error` JSON line for status 304. A mixed multi-URL case with a subsequent success has the normal array and empty stderr. |

**Edit scope.** Source: `main.go`, `internal/cli/{cli,read,search}.go`.
Tests: `internal/cli/{read,search}_test.go` for command-context and stdin
cases; signal delivery and standard logger output are process checks, not
assertions about the library's implementation.

**Acceptance.** `task check` plus independent process evidence on the exact
built candidate for the four held-pipe/signal combinations, a finite and
empty input control, the stalled-network control, and the 304 stream cases.

### Task 2 — Redact Referer fragments and distinguish read failures (S3, S4)

Same-origin `Referer` is the previous URL with both userinfo and fragment
removed; keep the path and query. Cross-origin still gets no `Referer`.
Keep `url` and `final_url` semantics: userinfo stripped, fragments retained
when present. Keep the guard, auth, hop and replay rules unchanged.

Keep `unreachable` (exit 4) for transport failures. Use fixed, safe message
classes when the existing errors give evidence: DNS resolution failure,
connection refused, TLS failure, cancellation, timeout, and interrupted
response transfer. Reuse typed/wrapped errors and the existing interruption
signal; do not echo raw transport errors or parse their strings to guess
causes. Existing safe generic messages remain the fallback when the class
is unknown. A known gzip decoding failure is `invalid_response` (exit 5),
with a safe decoding message. This includes bad gzip headers or checksums
on any route and a complete HTTP transfer whose gzip stream is incomplete
when the existing framed pool path distinguishes it. An EOF that the
normal transparent gzip path cannot distinguish from a wire interruption
keeps the existing `unreachable` fallback. Do not replace the decoder,
change `Accept-Encoding`, add retries, or change pool rotation decisions.
Use the existing redacted target rendering and the same CLI error envelope;
add the exit-5 case to read help. No search changes in this task.

| Fixture and action | Expected outcome |
|---|---|
| Read a URL with Basic auth, a non-empty query and an escaped fragment; send a same-origin redirect with a fragment of its own. Repeat across origins. | Same-origin target sees the previous path and query in `Referer`, with neither credentials nor fragment. Cross-origin receives none. The named and final URL fields retain their respective fragments, no userinfo, and the next request gets no inherited Basic auth. |
| Try a closed loopback port, synthetic local NXDOMAIN, an untrusted loopback TLS certificate, and a loopback request canceled or timed out after start. Include a credentialed, fragmented target in a failure. | `unreachable` with a message naming refusal, DNS, TLS, cancellation, or timeout respectively, not raw underlying error text. Diagnostics name only the redacted target (no userinfo or fragment). Keep the existing generic fallback for an unclassified error. |
| A successful status with a fully delivered bad gzip header or bad checksum. Exercise direct and a two-entry fake SOCKS pool; keep single-proxy behavior on the same transparent decoding path as direct. | `invalid_response` (single URL: exit 5, empty stdout, one stderr JSON object); no rotation on confirmed corruption, alternate untouched. In a mixed multi-URL run, failed entry reports the same code with normal routing fields, without new content keys. |
| A complete framed transfer with a truncated gzip trailer versus the same bytes with a declared length greater than delivered, using an available alternate. Include a short plain body with an overstated Content-Length on direct. | First is `invalid_response`, no rotation. Framed wire shortfall still rotates to the healthy alternate. Plain shortfall is `unreachable` with a transfer interruption message. Valid gzip and all existing rotation/status and redirect controls still pass. |

**Edit scope.** Source: `internal/read/fetch.go`,
`internal/cli/{read,help}.go`. Tests: `internal/read/fetch_test.go`,
`internal/cli/read_test.go`. Reuse the controlled DNS, SOCKS and TLS
fixtures where applicable. No public DNS for new cases.

**Acceptance.** `task check` plus independent candidate checks for the two
`Referer` cases and retained URL fragments, refused connection, TLS and
short-body messages, malformed gzip in direct and pool mode, and pool wire
shortfall rotation. Controlled tests cover DNS and both context outcomes.

### Task 3 — Preserve full decoded text and report its size (S2, S6, user request)

On default reads, if a pass-through body fits, emit valid decoded UTF-8
byte for byte, with no added final newline, section seam normalization, or
blank line trimming. Charset decoding, BOM stripping, the whitespace-only
`empty` check and JSON's replacement of invalid UTF-8 bytes stay as they
are. Keep Markdown sniffing, IDs, fences, outline and selected sections;
a `--section` view still joins selected chunks as it does today, not as a
byte-range download. When the body does not fit, use the existing cascade
for the bounded preview, including its block and heading rules, joins, and
markers. Preview whitespace can still be normalized; if that loses decoded
body text or whitespace, report `truncated: true` even when the normalized
preview would fit. Keep the existing final-terminator exception when a preview is in fact
the whole body, and existing omission markers for cascade cuts. Leave the
HTML rendering and its cascade unchanged.

Add `full_chars` as an integer to every successful body-bearing object,
including uncapped, marker-only and budget-omitted section responses.
It counts Unicode runes in the complete selected body before the cap: the
decoded body for default pass-through; the untruncated assembled Markdown
with its own joins and terminator for default HTML; or the untruncated
assembled body of all matched and deduplicated sections in document order
for `--section`, before either metadata or content allocation. No omission
markers, metadata weights, encoded JSON bytes, or transport bytes are part
of `full_chars`. `chars` still counts emitted content including markers.
`full_chars` is sufficient as `--max-chars` for a normal read of the same
content; section metadata draws extra. No field on outline, links or failed
entries, and no minimum-budget field. Use the existing join/count rules;
do not build a second full rendered body just to count it. Keep the size
calculation linear and the upstream caps unchanged.

In `read --help` and `skill show`, explain the size field, normal-read rerun
and the extra budget for section metadata. Also distinguish one successful
URL (one-element stdout array) from one failed URL (empty stdout, JSON
error on stderr and the specific exit); distinguish both from multi-URL
partial/all-failure arrays with exits 0/7. The guide should explain how to
use the field, not duplicate the entire command reference.

| Fixture and action | Expected outcome |
|---|---|
| Table of decoded pass-through bodies: `# A\ntext\n# B\nmore\n`, markdown with leading/trailing blank lines and multiple seam newlines, the same kind of two-heading body sniffed as `text/plain`, plain `line1\n\n\nline2\n\n`, and JSON without a final newline. Include CRLF and non-ASCII text in the table. Read with the exact decoded rune count. | `content` exactly matches the expected decoded string; `chars` and `full_chars` are that rune count, `truncated` false. Existing charset/BOM and empty-body cases remain. Raw Markdown outline and section lookup still work, including a fenced fake heading excluded from the outline. |
| Read pass-through text with a small cap that drops sections, then rerun at `full_chars`. Also use a cap where the normalized preview fits but the original extra blank lines do not. | Preview is bounded under the existing cascade and marker rules, reports `truncated: true` and the full original count, even in the whitespace-only omission case. Rerun restores exact text and clears `truncated`. |
| A measured HTML article with Unicode, preamble and multiple headings. Read at a small cap, then rerun with the reported `full_chars`. | Count matches the rune count of the full, rendered body including separators and final newline, not source or JSON bytes. Rerun yields the unchanged full rendering; `chars` on the first read is still the emitted rune count including markers. |
| Request multiple existing sections in reverse order with a duplicate; compare a roomy budget to one with no metadata entry fitting. Check a mixed success/failure array, `--outline` and `--links`. | Both section results report the same `full_chars`: the combined full selected body, in document order with no duplicate, not the whole page, shown sections or their weights. Count is absent in array-only views and failed entries. Existing no-section and multi-URL exits still apply. |
| Capture read help and the guide. Compare their one-success, one-failure, mixed and all-failed advice with local CLI runs. | Both teach the actual streams and exits plus `full_chars`; no suggestion to parse stdout on a single-URL failure or to use the field as the whole section-view budget. |

**Edit scope.** Source: `internal/read/{extract,model,slug,views}.go`,
`internal/cli/{help,skill}.go`. Tests: `internal/read/extract_test.go`,
`internal/cli/{read,cli}_test.go`. Measure fixtures through the public
extraction pipeline before pinning; update only older assertions that
conflict with the intentional exact-text or additive-schema changes.

**Acceptance.** `task check` plus independent candidate evidence for a
small-cap and exact-cap rerun on both raw Markdown and HTML, a section
result whose metadata did not fit, absence on array-only and failure
entries, and agreement between the help/guide and actual streams/exits.

### Task 4 — Print skill install and remove outcomes as plain text

This is an output-only change to the existing `blip skill install` and
`blip skill remove` operations. No `uninstall` alias, JSON flag, TTY-only
mode, color, or new dependency. Reuse the existing destination outcomes
and text diagnostics rather than adding another reporting path.

On exit 0, write two plain-text outcome lines to stdout in shared-then-Claude
order and nothing to stderr. Each line names the exact resolved wrapper path
and the outcome: installed, unchanged, skipped, removed, or absent. A skip
explains `claude not found on PATH`. On an operation failure, keep exit 2
and empty stdout. Write a plain-text diagnostic to stderr naming the failed
operation and the reason. If paths resolved, report both destination
outcomes in the same order, including each failure's reason and any change
already made or skip. It must be clear whether the problem is a conflict or
a home/filesystem error; no JSON error keys or aggregate code are required.
Use the same format when captured or interactive. Escape control characters
in paths and diagnostic values so reporting to a terminal cannot inject
control sequences or fake extra outcome lines (the old JSON escaped them).

Keep exact-match ownership, skip/detection behavior without invoking
Claude, no rollback, and wrapper bytes unchanged. Skill syntax/dispatch
errors still use the existing JSON usage contract; help, `skill show`,
search and read output are unchanged by this task.

| Fixture and action | Expected outcome |
|---|---|
| Temporary home and `PATH` without Claude; install twice. Add a fake executable Claude and install twice again. Then remove it from `PATH` and run `skill remove` twice. | Text on stdout only, exact paths in shared-then-Claude order; installed/unchanged and skipped with reason, then Claude installed/unchanged, then both removed/absent. Repeats preserve existing behavior. Fake Claude never runs. |
| Foreign wrapper at one destination, with the other able to install/remove. Repeat with a missing Claude on install, and with conflict and filesystem failures on separate destinations. | Exit 2, empty stdout; plain stderr names both paths and their actual outcomes, including the reason for each failure or skip. Other permitted work still happens; foreign bytes and filesystem objects stay untouched. |
| Missing/invalid home, and a disposable absolute home whose name contains a newline and an escape character. | Home resolution failure is readable text on stderr with exit 2 and no stdout. For the unusual home, rendered paths are readable with control characters escaped; no forged line or terminal control sequence. File operations still use the actual paths. |
| Pass an unknown flag to `skill install`, and capture help and `skill show`. | Usage failure still emits JSON and exits 2; existing help and guide behavior survives. |

**Edit scope.** Source: `internal/cli/skill.go`. Tests:
`internal/cli/cli_test.go`. Update the existing lifecycle and conflict
cases from JSON assertions to text; retain filesystem and safety checks.

**Acceptance.** `task check` plus independent candidate evidence for
captured install, repeat install, skip, remove and repeat removal, a partial
foreign-file conflict, a home error, and an unchanged JSON usage error.
Use disposable `HOME` and a controlled `PATH` with a fake Claude sentinel;
never read or modify actual user skill paths. No network for this task.

**Common smoke limits.** Run only the exact candidate `./bin/blip` built
by the gate; record the artifact and preserve failed checks. For network
fixtures use disposable loopback HTTP(S), local DNS where needed and fake
SOCKS endpoints only. For read/search, clear ambient proxy configuration,
force `--no-proxy` except for named fake-proxy cases, and use
`--allow-private` only where the local fixture requires it. No provider/live
traffic, CLI binary installation, or persistent configuration. Bound
ordinary CLI launches with `timeout --foreground 5s`; for signal fixtures
use bounded launches that send the intended signal and have a kill
backstop, keeping the pipe open
until the exit is observed. Bound each task smoke with
`timeout --foreground 90s`. Repeat the scoped independent smoke scenarios
on integration at close under the same per-task limits.

## Read

- `~/plans/blip/stress-test-2026-12-17.md` (findings S1–S7), `AGENTS.md`,
  and `DESIGN.md` §§3, 5–7 and 11.
- Task 1: `main.go`, `internal/cli/{cli,read,search}.go` and existing stdin
  and CLI cancellation cases.
- Task 2: `internal/read/{fetch,fetch_test}.go`, `internal/egress/site.go`
  (read-only), and `internal/cli/{read,help,read_test}.go`.
- Task 3: `internal/read/{extract,model,slug,views,extract_test}.go` and
  `internal/cli/{help,skill,read_test,cli_test}.go`.
- Task 4: `internal/cli/{skill,cli_test}.go` for the existing operation
  outcomes, ownership checks and lifecycle fixtures.

## Done when

All four tasks are audited and integrated. `task check` and the scoped
closing candidate smokes pass on integration, and the M29 closing commit
records delivery.

## Stop if

A task cannot meet the approved behavior, independent candidate acceptance
or project gate inside its scope. Record the evidence; do not extend the
parser, transport, budget policy or runtime setup to make a check pass.
