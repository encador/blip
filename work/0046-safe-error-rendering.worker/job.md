---
agent: worker
files:
  - internal/read/fetch.go
---

# 0046 — uniform safe error rendering (M3 task 1, re-split tail)

## Why

Task 1's reviews (0041, 0043, 0045) kept finding the same property
incomplete on new paths: credentials and raw header text leaking into
error output. That is a split failure, not a worker failure — each fix
job enumerated paths too narrowly. The architect re-split the remaining
tail into this one task, decided up front, with the complete case list
frozen in 35bcab7: exactly four of those cases fail against the current
implementation, and nothing else changes.

## Do

**`internal/read/fetch.go`** — one rendering rule for every error path.
Introduce (or keep) one target-rendering helper and use it everywhere
an error names a URL:

- The target form is `scheme://host[:port]/path` plus the **query**, with
  **no userinfo** and **no fragment**; a path-less target renders the
  canonical `scheme://host[:port]/` form. The query stays because a
  refused hop must remain fetchable explicitly by the agent; the
  fragment goes because it is never transmitted.
- A target with no host (opaque or otherwise) or an unparseable
  `Location` is refused as `redirect_blocked` with an **empty**
  `Target` and a message naming the **referring URL** (the URL that
  carried the bad `Location`), never the raw header text.
- Every message is built from the rendered target or the referring URL:
  **no `%v`/`%q` of a transport error, a `*url.Error` or a raw
  `Location` string anywhere.** `unreachable` names the rendered target
  host; `blocked_target`'s message names the rendered target the same
  way (no test can reach the followed-hop variant in a loopback
  environment — the shared helper is what covers it); `http_error` keeps
  its status and names the rendered final URL; `redirect_blocked` names
  the rendered target and the hop count where it applies.
- The malformed-`Location` classification may keep matching the stdlib
  error text, but a mis-classification must degrade safely: every
  message renders through the helper, so a changed stdlib prefix can
  only turn a refusal into an unreachable that still carries no raw
  text — never a leak.

The frozen cases you must turn green (the only ones currently failing):

`internal/read/fetch_test.go`: `TestFetchUnreachableMessageHasNoUserInfo`,
`TestFetchHostOnlyLocationCanonical`,
`TestFetchOpaqueLocationRefusedCleanly`,
`TestFetchTargetKeepsQueryDropsFragment`.

`TestFetchMalformedLocationAfterHop` (already green) pins the referrer
naming; it and every other green case must stay green — notably
`TestFetchRefusesCrossSiteHop`, `TestFetchRedactsUserInfoEntirely`,
`TestFetchUnparseableLocationHidesRawTarget`,
`TestFetchRedactsTargetCredentials`, `TestFetchHopLimitRedactsCredentialedTarget`,
`TestFetchFollowsSameHostRedirect`, `TestFetchUnreachable`,
`TestFetchHTTPError`, `TestFetchHTTPErrorWithTruncatedBody`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour: the hop policy, taxonomy mapping, rule derivation
  and every green case are frozen as they stand; nothing beyond your
  role file.

## Read

- `internal/read/fetch.go` — the error constructions: refused hop,
  hop-count exhaustion, malformed `Location`, `blocked_target`,
  `unreachable`, `http_error`.
- `internal/read/fetch_test.go` — the four failing cases and the green
  neighbours named above.

## Write

- `internal/read/fetch.go`. Scratch in `/tmp/0046/`. Your own log beside
  this job.

## Done when

- The four named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
