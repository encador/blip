---
agent: reviewer
files: []
---

## Why

Architect 0221 task 5 (runner 0255): the egress guard's refused set,
credential stripping and control-byte Location classification, as
implemented by writer 0257 over frozen cases 0256.

## Do

Read the patch at `/tmp/0258/diff.patch` (range
`2cb3dea8f05cb54ecd5c75318889c9fba7aa961a..42cddae8c347c7a08f29ec2c094a3cdbf947b700`).
Judge the change against the frozen cases; every finding with
evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

Measured facts you can rely on (runner-measured through the real
pipeline, 2026-11-29):

- Control-byte Locations, raw client error shapes: tab →
  `Get "…": failed to parse Location header "…": … net/url: invalid
  control character in URL`; DEL (0x7f) and NUL (0x00) → `Get "…":
  net/http: HTTP/1.x transport connection broken: malformed MIME
  header line: "Location: …"`. The classifier matches text only and
  must never surface it.
- Contract pin for the refused set (DESIGN §11.3): everything not
  global unicast plus RFC1918/ULA, CGNAT 100.64.0.0/10, benchmarking
  198.18.0.0/15, 192.0.0.0/24, 192.88.99.0/24, 240.0.0.0/4 (broadcast
  included), all multicast; IPv4-mapped unmapped first; the set is
  exact (TEST-NET 192.0.2.1 stays dialled); `--allow-private` skips
  the guard entirely.

## Read

- `/tmp/0258/diff.patch` - the patch under review
- `internal/egress/site.go` - changed by the patch
- `internal/read/fetch.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- internal/egress/egress_test.go, internal/read/fetch_test.go,
  internal/cli/read_test.go - the frozen contract cases
- work/0221-m9-bounded-truths.architect/job.md - task 5, the source
  contract
- DESIGN.md §7 credentials, §7/§11.3 refused set

## Done when

- every hunk judged and every finding carries file:line evidence
- up to five uncovered cases a real input could reach, composed from
  the patch's own rules
- your log records the verdict and the findings

## Stop if

- the patch cannot be read, or the acceptance cannot be judged from
  the named evidence
