---
agent: reviewer
files: []
---

# 0098 — review the /config engines-key usability fix (job 0091, task 1b)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 1b: the
review-0094 usability fix, delivered by writer 0097 on the frozen pins
of drafter 0096. You judge the patch against the frozen cases and the
task contract restated below.

## Do

Read the patch at `/tmp/0098/diff.patch` (range
`cda94f5e309b46902046e1eeb64711d440a8198f..573f91da86ea1d636e6b5a31e142b68c707f3aa3`).
Judge the change against the frozen cases; every finding with evidence,
up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

The task contract, your whole standard:

- `Config` requires, after the 2xx and JSON checks, the body's
  `engines` key present as a non-null array before decoding — the M2
  `resultsValue` precedent: the raw object is probed for the **literal
  lowercase** key because encoding/json matches struct fields
  case-insensitively (`{"Engines": []}` must not pass). A 2xx body
  without it is an error. The three scalars (`version`,
  `limiter.enabled`, `public_instance`) decode as found — absent means
  zero values, not an error. `{"engines": []}` is usable.
- `Probe` is unchanged: request-level ok (2xx, engine absent from
  `unresponsive_engines`) is pinned contract — any body-usability
  check added to it is a contract violation, not a hardening.
- Three comment corrections ride the diff and only the comments may
  change in `internal/testutil/testutil.go`: (1) `testutil.ConfigBody`'s
  doc no longer reads "Stub: not implemented"; (2) `transportMessage`'s
  comment admits the client's own 20 s budget expiry also renders as
  `context deadline exceeded` (behaviour correct — the budget is a
  deadline; net/http transport.go:2956, client.go:749); (3) `Config`'s
  doc states the engines-required rule.
- `search.Do` and the M2 pins stay untouched; the frozen test file is
  read-only for this patch (the pins were committed at the range's
  base).

Frozen cases (the four of drafter 0096, already green at head):
config 200 `{}` → error; config 200 `{"engines": null}` → error;
config 200 engines present with version/limiter/public_instance
absent → success, zero-value scalars, engines as in the body; config
200 `{"engines": []}` → success, zero engines. The 21 task-1 pins and
all M2 pins must be green untouched.

Measured facts on record from the drafter's pipeline probe
(work/0096-config-usability-tests.drafter/log.md): `{}` and
`{"engines": null}` decode cleanly with nil error into
`rawInstanceConfig` today (the defect); `{"Engines": []}` likewise
(case-insensitive match) — so only the raw-object probe enforces the
literal spelling, and no frozen case pins the case-variant spelling;
`{"engines": {}}` errors via the struct decode's shape mismatch. Your
corner constructibility claims about encoding/json or net/http must be
measured against the pinned sources the same way, not assumed.

## Read

- `/tmp/0098/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- `internal/testutil/testutil.go` - changed by the patch
- `internal/search/search_test.go` - the contract
- `internal/search/search.go` - `resultsValue`/`usableResults`, the M2
  precedent the fix mirrors; `search.Do`, which must be untouched
- `work/0096-config-usability-tests.drafter/log.md` - the measured
  facts the cases assume

## Done when

- Findings with evidence (file:line, and the source line or pipeline
  fact each rests on), each judged against the contract above.
- Up to five uncovered cases, each constructible through the real
  pipeline (name the composition; a case a real input cannot reach is
  not uncovered, it is discarded with the reason on the record).
- The log's `## Findings` and `## Uncovered` filled; `## State` set.

## Stop if

- The patch or the contract needs a decision this job does not cover →
  report it in the log under Blocked; never invent contract.
