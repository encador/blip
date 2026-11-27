---
agent: worker
files:
  - internal/read/fetch.go
---

# 0044 — fix review 0043 findings (M3 task 1, second fix-forward)

## Why

Review 0043 of fix-forward 0042 found the redaction rule was implemented
incompletely: `url.Redacted()` keeps the userinfo username (a bearer
token in userinfo is a credential), and the unparseable-`Location` branch
echoes the raw string — which may carry credentials — into `Target` and
`Message`. The architect pinned both in e30e390, where exactly those two
cases fail against the current implementation. Everything else in task 1
is green and stays untouched. This job closes the two cases.

## Do

**`internal/read/fetch.go`** — the refused-hop error construction, one
rule for every refusal path (refused hop, hop-count exhaustion,
unparseable `Location`):

- `Target` and `Message` never carry userinfo: a parseable target is
  named as `scheme://host[:port]/path` with the userinfo removed
  entirely (not `Redacted()`, which keeps the username). The refused host
  stays named.
- An unparseable `Location` is refused as `redirect_blocked` — not
  `unreachable` — and the raw string is never echoed: `Target` is empty
  and the `Message` names the referring URL as carrying a malformed
  `Location`, with no raw text.
- The hop-count refusal keeps naming the hop count, with the same
  userinfo-free target naming.

The frozen cases you must turn green (the only ones currently failing):

`internal/read/fetch_test.go`: `TestFetchRedactsUserInfoEntirely`,
`TestFetchUnparseableLocationHidesRawTarget`.

`TestFetchRedactsTargetCredentials` (already green) pins the
password-masked form; after your change it must still pass — a target
without any userinfo satisfies it. Run the suite yourself as your
development loop; the architect runs the acceptance independently.

## Do not

- No other behaviour: the hop policy, taxonomy mapping, rule derivation
  and every other green case are frozen as they stand; nothing beyond
  your role file.

## Read

- `internal/read/fetch.go` — the refused-hop error construction and the
  unparseable-`Location` branch.
- `internal/read/fetch_test.go` — the two failing cases;
  `TestFetchRedactsTargetCredentials`, `TestFetchRefusesCrossSiteHop`,
  `TestFetchHopLimitRedactsCredentialedTarget` — the neighbouring pins
  your change must keep green.

## Write

- `internal/read/fetch.go`. Scratch in `/tmp/0044/`. Your own log beside
  this job.

## Done when

- The two named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
