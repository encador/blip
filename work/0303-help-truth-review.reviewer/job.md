---
agent: reviewer
files: []
---

## Why

The help-text fix: six lines of internal/cli/help.go corrected against job
0299 task 1's contract, with job 0301's cases and the 0288/0294 pins as the
frozen contract.

## Do

Read the patch at `/tmp/0303/diff.patch` (range `f9de63ad4717e0d8da076e94731cbcdfc4d925bb..bf8391eb5977a6431387f89a7cb931146daba04b`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Judge the changed lines against work/0299-help-truths.architect/job.md task 1:
search's exit-5 parenthetical names exactly DESIGN §6's causes and neither
paywall nor a redirect cause; the `!!` sentence states the request is made,
the 302 answer and the refused follow; read's exit-5 names redirect_blocked,
unsupported_type (PDF-led) and too_large; the header 5-row gains unsupported
media type; the instance section states up 0/4/5 with the three 5-causes and
down 0/4 never 5; `--image` is scoped to up; the example bang is in the
embedded keep_only. Also judge every NEW claim against the code: the codes
spelled (format_refused, invalid_response, too_large, redirect_blocked,
unsupported_type, adopt_refused, state_mismatch, settings_write) must be codes
the packages actually emit — verify in the source; "8 MiB" must be the real
cap; and the diff must touch nothing outside the six named regions (the
freeze test guards this — confirm the diff hunk boundaries agree). Findings
that map to already-pinned behaviour are not findings; composed uncovered
cases (e.g. the header 5-row now naming a cause read emits but search does
not — is any row now ambiguous per-command?) may be filed, up to five, each
with the exact CLI input and the expected behaviour.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0303/diff.patch` - the patch under review
- `internal/cli/help.go` - changed by the patch
- internal/cli/cli_test.go,internal/cli/search_test.go,internal/cli/read_test.go,internal/cli/instance_test.go - the contract


## Done when

- every changed line judged against the contract and the code, with evidence
- uncovered cases filed with exact inputs and expected behaviour, or none
- findings written to the log with the evidence for each
