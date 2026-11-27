---
agent: writer
files:
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/read/fetch.go
---

## Why

Task 5 of work/0173-m8-defects.architect/job.md (D8, user decision
2026-11-27; frozen in DESIGN §7's UA paragraph and §11's fingerprint
note, DECISIONS.md 2026-11-27): read requests become browser-shaped at
the header layer for maximum acceptance — all measured access wins were
header-level — while instance-facing requests keep blip's UA. The tests
are frozen at commit 7a20a54 (work/0207): exactly two intended reds,
both in internal/read, asserting the full pinned browser set on the
wire, first hop and every redirect hop.

## Do

Make the frozen tests green with the smallest change consistent with the
contract:

1. `internal/egress/egress.go`: add a browser-shaped request builder —
   a new exported constructor (name it well; `NewBrowserRequest` or
   similar) that builds a GET-capable request carrying exactly the
   DESIGN-pinned set:
   - `User-Agent: Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36` — this string appears exactly once in the whole tree, here (the acceptance greps for it; keep the egress_test.go pin literal as-is — tests quote it for assertion, the grep's "exactly once in the tree (egress)" means once in non-test source)
   - `Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`
   - `Accept-Language: en-US,en;q=0.9`
   - `Sec-Fetch-Dest: document`, `Sec-Fetch-Mode: navigate`,
     `Sec-Fetch-Site: none`, `Sec-Fetch-User: ?1`,
     `Upgrade-Insecure-Requests: 1`
   - Do NOT set Accept-Encoding: Go's transport advertises gzip itself
     (DESIGN: advertise only what is decoded). Do not set Referer —
     that stays the fetch loop's same-origin decision.
   `NewRequest` (blip UA, nothing else) is unchanged: search, doctor,
   the readiness poll and instance/instance.go keep calling it.
2. `internal/egress/site.go`: the read transport gets
   `ForceAttemptHTTP2: true` (HTTP/2 was part of the measured 200) in
   `newSiteClient`. Leave `New`/`NewWithTimeout` (instance-facing)
   alone.
3. `internal/read/fetch.go`: the fetch loop builds each hop's request
   with the new browser builder instead of `egress.NewRequest`; the
   Referer same-origin logic is untouched.

The frozen cases by name (commit 7a20a54, all currently red or guarding
the above): `TestFetchFollowsSameHostRedirect`,
`TestFetchSendsRefererOnSameOriginHop` (the two intended reds — full
browser set on first hop and hop, Referer same-origin only),
`TestUserAgentIsBlipVersion` (egress NewRequest pin, must stay green),
every dial-rule/private-guard pin (must stay green), and the
instance-facing UA pins in internal/search and internal/instance (must
stay green — you do not touch those files).

Run the full gate yourself: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1`, all green. Then also verify the
acceptance grep: the Chrome UA string appears exactly once in non-test
source, in internal/egress. Do not edit any test file — they are
frozen; if a test seems wrong, stop and report it instead of adjusting
it. Do not edit DESIGN.md, DECISIONS.md, or anything under work/
outside your own job directory (which the scaffold owns).

Commit on task/0206-browser-headers, subject
`0208 browser-headers: <what changed>`, body
`Log: work/0208-browser-headers.writer/log.md`. One commit, files
exactly as your `files:` list plus your log.

## Read

- work/0173-m8-defects.architect/job.md — task 5
- DESIGN.md §7 UA paragraph, §11 fingerprint note
- DECISIONS.md 2026-11-27 (header-shaping and fingerprint rows)
- internal/egress/egress.go, site.go; internal/read/fetch.go
- internal/egress/egress_test.go, internal/read/fetch_test.go (the
  frozen contracts — read only)

## Done when

- the full project gate is green, including the two formerly-red read
  tests
- the Chrome UA string appears exactly once in non-test source (egress)
- one commit on task/0206-browser-headers with exactly your files plus
  your log, tree clean

## Stop if

- a frozen test cannot be made green without contradicting the
  contract, or the acceptance grep cannot be satisfied
