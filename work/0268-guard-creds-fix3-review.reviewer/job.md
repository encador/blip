---
agent: reviewer
files: []
---

## Why

Round 4 of architect 0221 task 5 (runner 0255): the categorical
Location-name match — unquote the %q line, cut at the colon, trim
trailing spaces and control bytes — as implemented by writer 0267.
The writer's log records one measured deviation from the job text
(the trim covers all control bytes, not spaces and tabs only),
which the runner has accepted: the frozen `location\x7f:` row
demands it.

## Do

Read the patch at `/tmp/0268/diff.patch` (range
`443edda..76b1f19`, the single commit over internal/read/fetch.go).
Judge the change against the frozen cases; every finding with
evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

Measured facts you can rely on (runner-measured, 2026-11-29):
textproto's malformed-line error is `malformed MIME header line:
%q` and the quoted line runs to the end of the message, so
`strconv.Unquote` restores the raw line. Contract pins: a 3xx whose
Location cannot be used — any reason — is `redirect_blocked`
naming the referring URL, raw header never echoed; a malformed
non-Location header breaks the response as `unreachable`.

## Read

- `/tmp/0268/diff.patch` - the patch under review
- `internal/read/fetch.go` - the changed file
- internal/read/fetch_test.go, internal/cli/read_test.go - the
  frozen contract cases
- work/0267-guard-creds-fix3.writer/log.md - the writer's measured
  deviation
- DESIGN.md §7 redirect refusal paragraph

## Done when

- every hunk judged and every finding carries file:line evidence
- up to five uncovered cases a real input could reach, composed from
  the patch's own rules
- your log records the verdict and the findings

## Stop if

- the patch cannot be read, or the acceptance cannot be judged from
  the named evidence
