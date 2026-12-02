---
agent: writer
files:
  - internal/cli/help.go
---

## Why

Job 0299's audit found five false or missing statements in the help texts —
six lines of internal/cli/help.go. Job 0301 froze the corrections as six red
tests plus byte-for-byte freeze goldens on every untouched region; this job
makes the six red tests green without reddening anything else. Only the named
lines may change.

## Do

Edit internal/cli/help.go only — these lines:

1. helpSearch exit-codes line (~:106): the exit-5 parenthetical names
   exactly DESIGN §6's causes — a 403 html-only instance (format_refused),
   an unusable 2xx body (invalid_response), the 8 MiB body cap (too_large)
   — prose or codes, and neither "paywall" nor any redirect cause.
2. helpSearch query-syntax `!!` sentence (~:97): state the truth — the
   request is made, SearXNG answers with a 302 to a third-party engine, and
   blip refuses to follow it, exit 2 external_bang naming the target. No
   "before the request".
3. helpRead exit-codes line (~:150): 5 names a refused cross-site redirect
   (redirect_blocked), an unsupported media type (unsupported_type,
   leading with PDFs), a body over the internal cap (too_large).
4. helpHeader exit-code table 5-row (~:65): gains "unsupported media type"
   among the examples.
5. helpInstance exit-codes block (~:198-200): per-subcommand codes — up
   0/4/5 (4: no runtime, pull, start or backend failure; 5: adopt refused,
   state mismatch, settings write), down 0/4 best-effort, never 5. The
   `--image` flag line (~:193) says up-only.
6. helpHeader language-bang example line (~:19): swap `:fr !wp Wau Holland`
   to a kept-bang example — `:de !so string formatting` (stackoverflow is
   in the embedded keep_only). The !gh and !images examples stand.

The drafter's freeze test (TestHelpUntouchedRegionsStayByteForByte in
internal/cli/cli_test.go) pins every untouched region byte-for-byte: keep
reflowed wording strictly inside the named lines. Every text still ends with
exactly one newline; each section's --help output stays byte-identical inside
the composed document.

Acceptance: `go build ./... && go vet ./... && gofmt -l .` clean, and
`go test ./internal/cli/... -count=1` fully green. Run it yourself until green.
Do not commit — the runner reviews and commits.

## Read

- work/0299-help-truths.architect/job.md — task 1, the contract
- work/0301-help-truth-cases.drafter/job.md and the six tests it filed — the
  exact assertions to satisfy (internal/cli/search_test.go, read_test.go,
  instance_test.go, cli_test.go)
- internal/cli/help.go — the lines; DESIGN §6/§7, DECISIONS 2026-11-24
  (paywall reserved), 2026-11-27 (unsupported_type, the pruned wikipedia)
- internal/instance/settings.yml — the keep_only set the example must respect

## Done when

- the six 0301 case tests are green
- the rest of the suite is green — no other pin reddened
- build/vet/gofmt clean

## Stop if

- a green fix seems to require touching any file beyond internal/cli/help.go
  — refused, report instead
- a frozen pin forces a wording that contradicts the contract
