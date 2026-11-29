---
agent: drafter
files:
  - internal/egress/egress_test.go
  - internal/read/fetch_test.go
---

## Why

Task 5 of work/0173-m8-defects.architect/job.md (D8, user decision
2026-11-27, frozen in DESIGN §7's No-robots/UA paragraph and §11's
fingerprint note, DECISIONS.md 2026-11-27 rows 4 and 7): read requests
become browser-shaped at the header layer — the DESIGN-pinned Chrome UA
plus the full accept/sec-fetch set — while instance-facing requests
(search, doctor, the readiness poll) keep `User-Agent: blip/<version>`
and nothing else. Today every request carries the blip UA via
egress.NewRequest, and the existing fetch_test pin asserts exactly that;
this task narrows the blip UA to instance-facing and gives reads the
pinned browser set. The tests are written before the source changes, so
they must fail for the intended reason now.

## Do

Write the frozen cases into the two named test files, in those files'
existing idioms (the probe recorder in fetch_test.go, the recorder in
egress_test.go). Measure every fixture through the real pipeline
(httest servers, real Fetch/NewFetcher calls) before pinning — never
assert what you did not observe.

Pinned Chrome UA (exactly as in DESIGN §7):

    Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36

Read request header set (first hop and every redirect hop):
- User-Agent: the pinned Chrome UA above
- Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
- Accept-Language: en-US,en;q=0.9
- Sec-Fetch-Dest: document
- Sec-Fetch-Mode: navigate
- Sec-Fetch-Site: none
- Sec-Fetch-User: ?1
- Upgrade-Insecure-Requests: 1
- and nothing else beyond Go's own (Host, Accept-Encoding: gzip — Go's
  transport adds it; never set Accept-Encoding by hand) and Referer on
  same-origin hops as today. Do not assert "no other headers" in a way
  that would fail on Go's own Accept-Encoding/Host.

Cases (from the task contract; egress_test.go and fetch_test.go only —
search/doctor/readiness pins live in their own files and must simply
stay green):

1. fetch_test.go: a read fetch observed by an httptest server → the
   full pinned header set above, including the Chrome UA and
   Accept-Language. Extend or replace the existing blip-UA assertion in
   TestFetchFollowsSameHostRedirect (and any other read-side UA pin) so
   the file asserts the browser set, not `blip/<version>`.
2. fetch_test.go: a redirect hop (same-host or cross-port as today's
   redirect tests) → the same full set on the hop; Referer present only
   on same-origin hops, absent on cross-origin, as today's two Referer
   tests already pin.
3. egress_test.go: keep NewRequest's pin (`User-Agent: blip/<version>`,
   and no accept headers — narrow the M1 pin to instance-facing: search,
   doctor, readiness all call egress.NewRequest, so the egress-level pin
   is exactly this) green and unchanged. If the file has a UA pin that
   claims read requests carry blip's UA, narrow it to NewRequest's own
   behaviour.
4. egress_test.go: the dial-rule regression — no request dials outside
   its rule. Keep the existing dial-rule pins green; do not weaken them.
5. The readiness poll's blip UA: it is pinned where it lives
   (internal/search instance tests); confirm by running the whole suite,
   not by adding a case here.

If a case needs a source symbol that does not exist yet (the browser
request builder), assert through the observable pipeline: the header set
on the wire via Fetch. Do not invent internal-structure tests. If you
must name a new egress symbol to keep the tests compiling after the
source change, write the tests to the wire behaviour and leave them
failing for the intended reason (missing browser set / wrong UA) rather
than stubbing anything.

Freeze: every new or narrowed case failing for its intended reason
(browser set absent → blip UA still sent), every other test green,
project gate otherwise green (go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1). Commit the tests with subject
`0207 browser-headers-tests: <what>` and body `Log:
work/0207-browser-headers-tests.drafter/log.md`.

## Read

- work/0173-m8-defects.architect/job.md — task 5 (the contract)
- DESIGN.md §7 UA paragraph and §11 fingerprint note
- DECISIONS.md 2026-11-27 (the header-shaping and fingerprint rows)
- internal/egress/egress.go, site.go — the transports and NewRequest
- internal/read/fetch.go — the fetch loop and its Referer handling

## Done when

- the two test files carry the cases above, measured through the real
  pipeline
- the suite is frozen: intended failures only, everything else green
- tests are committed on task/0206-browser-headers with the log body

## Stop if

- a case cannot be produced through the public pipeline, or the existing
  pins contradict the contract
