---
agent: reviewer
files: []
---

## Why

Round 3 of architect 0221 task 5 (runner 0255): the review-0262
fixes — quoted-tab Location names and the textual userinfo cut — as
implemented by writer 0264. This is the final small layer over an
already twice-reviewed change; judge it on its own rules and its
interactions with the pinned set.

## Do

Read the patch at `/tmp/0265/diff.patch` (range
`7000533^..7000533`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

Measured facts you can rely on (runner-measured through raw-socket
302s against net/http, 2026-11-29):

- textproto's malformed-line error quotes the raw line with `%q`:
  a real tab in the header name renders as the two characters `\t`,
  noCanon (space before colon) names stay as written, valid names
  are canonicalized in place.
- Contract pins: a 3xx whose Location cannot be used — any reason —
  is `redirect_blocked` naming the referring URL, raw header never
  echoed (DESIGN §7); the payload's `url` is the named URL with
  userinfo stripped and nothing else changed (DESIGN §7).

## Read

- `/tmp/0265/diff.patch` - the patch under review
- `internal/read/fetch.go` - the changed file
- internal/read/fetch_test.go, internal/cli/read_test.go - the
  frozen contract cases
- work/0262-guard-creds-fix-review.reviewer/log.md - the round-2
  findings this patch answers
- DESIGN.md §7 credentials, redirect refusal paragraph

## Done when

- every hunk judged and every finding carries file:line evidence
- up to five uncovered cases a real input could reach, composed from
  the patch's own rules
- your log records the verdict and the findings

## Stop if

- the patch cannot be read, or the acceptance cannot be judged from
  the named evidence
