---
agent: reviewer
files: []
---

## Why

Round 2 of architect 0221 task 5 (runner 0255): the triaged
review-0258 fixes — noCanon Location lines, verbatim payload url,
truthful --allow-private help — as implemented by writer 0261.

## Do

Read the patch at `/tmp/0262/diff.patch` (range
`49b10bf8be0713ba48804c47ffbe1f2e6f0064bb4..1d71b33a879c3f7f1b08ea0e02f3931a917f7ce`).
Judge the change against the frozen cases; every finding with
evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

Measured facts you can rely on (runner-measured through raw-socket
302s against net/http, 2026-11-29):

- `net/textproto` canonicalizes a valid header name in place before
  quoting the malformed line (lowercase `location:` surfaces as
  `"Location: …"`), but the noCanon path — a space before the colon
  — leaves the name as written (`"Location : …"`,
  `"location : …"`).
- The quoted line in the MIME error is the raw header line; the
  classifier must match only names equal to `location` modulo case
  and spacing, never other headers (`X-Where: …\x7f` breaks the
  response before any Location exists to refuse → unreachable).
- Contract pin for the payload `url` (DESIGN §7): the named URL with
  userinfo stripped; a userinfo-free name is echoed as named.

## Read

- `/tmp/0262/diff.patch` - the patch under review
- `internal/read/fetch.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- internal/read/fetch_test.go, internal/cli/read_test.go - the frozen
  contract cases
- work/0258-guard-creds-review.reviewer/log.md - the round-1
  findings this patch answers
- work/0261-guard-creds-fix.writer/log.md - the writer's log
- DESIGN.md §7 credentials, §11.3 refused set

## Done when

- every hunk judged and every finding carries file:line evidence
- up to five uncovered cases a real input could reach, composed from
  the patch's own rules
- your log records the verdict and the findings

## Stop if

- the patch cannot be read, or the acceptance cannot be judged from
  the named evidence
