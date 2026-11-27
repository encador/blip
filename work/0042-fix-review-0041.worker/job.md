---
agent: worker
files:
  - internal/egress/site.go
  - internal/read/fetch.go
---

# 0042 — fix review 0041 findings (M3 task 1 fix-forward)

## Why

Review 0041 of task 1 (worker 0040) found three in-scope defects; the
architect pinned them as frozen cases in c7dc7ac, where exactly those
three fail against the current implementation. Everything else in task 1
is green and stays untouched. This job makes the three cases green
without changing any other behaviour.

## Do

**`internal/egress/site.go`:**

- `isPrivateIP` (or the guard's classifier) must also refuse
  **unspecified** addresses (`net.IP.IsUnspecified`: 0.0.0.0, ::) — on
  Linux a dial to 0.0.0.0 connects to the local host, so without
  `allowPrivate` it must be refused like any other private target,
  wrapping `ErrPrivate`. Pinned by
  `TestSiteClientRefusesUnspecifiedWithoutAllow`.
- Doc ride-along, no behaviour change: `NewSiteWithTimeout`'s comment
  says it has "NewWithTimeout's shape", but the decided behaviour is that
  the client's own `Timeout` stays 0 and the whole-chain budget is the
  caller's context (the `total` parameter is accepted and unused — the
  frozen tests pin that signature). Correct the comment to say that.

**`internal/read/fetch.go`:**

- The final status decides before the body is read: a non-2xx final
  response is `http_error` with its `Status`, whatever its body size —
  the body is not buffered and the 5 MiB cap never applies to it. Pinned
  by `TestFetchHTTPErrorWinsOverTooLarge`.
- `Error.Target` for a refused hop must be the **redacted** form of the
  resolved target URL (`url.URL.Redacted()`, as `Message` already uses),
  so credentials in a `Location` never reach the error output; the
  refused host stays named. Pinned by `TestFetchRedactsTargetCredentials`
  (and `TestFetchRefusesProtocolRelativeHop`, already green, keeps
  passing).

The frozen cases you must turn green (the only ones currently failing):

`internal/egress/egress_test.go`:
`TestSiteClientRefusesUnspecifiedWithoutAllow`.
`internal/read/fetch_test.go`: `TestFetchHTTPErrorWinsOverTooLarge`,
`TestFetchRedactsTargetCredentials`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour: the hop policy, taxonomy mapping, rule derivation
  and every other green case are frozen as they stand; nothing beyond
  your role file.

## Read

- `internal/egress/site.go` — the guard classifier and the
  constructors' comments.
- `internal/read/fetch.go` — the final-response path and the refused-hop
  error construction.
- The three failing tests named above; `TestFetchRefusesCrossSiteHop`,
  `TestFetchRefusesProtocolRelativeHop` and `TestFetchTooLarge` — the
  neighbouring pins your change must not disturb.

## Write

- `internal/egress/site.go`, `internal/read/fetch.go`. Scratch in
  `/tmp/0042/`. Your own log beside this job.

## Done when

- The three named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
