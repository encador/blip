---
agent: reviewer
files:
  - /tmp/0209/diff.patch
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/read/fetch.go
---

## Why

Task 5 of work/0173-m8-defects.architect/job.md (browser-shaped reads,
user decision 2026-11-27; DESIGN §7 UA paragraph, §11 fingerprint note).
The patch adds the pinned browser header set to read requests while
instance-facing requests keep blip's UA. The contract is frozen in
DESIGN §7/§11 and the two test files.

## Do

Read the patch at `/tmp/0209/diff.patch` (range
`7a20a54058eb4b1669ff9cf1b1ea2fc053b0e876..602aea971f0f985fafa5fc93c337c94b52223661`).
Judge the change against the frozen cases; every finding with evidence,
up to five composed uncovered cases.

The contract, pinned:

- Read requests (first hop and every redirect hop) carry exactly:
  `User-Agent: Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36
  (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`;
  `Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`;
  `Accept-Language: en-US,en;q=0.9`; `Sec-Fetch-Dest: document`;
  `Sec-Fetch-Mode: navigate`; `Sec-Fetch-Site: none`;
  `Sec-Fetch-User: ?1`; `Upgrade-Insecure-Requests: 1`. Accept-Encoding
  is NOT set by hand (Go's transport advertises its own gzip).
  Referer same-origin only, as before. The pinned UA string must appear
  exactly once in non-test source, in egress.
- The read transport gets ForceAttemptHTTP2; instance-facing transports
  do not change. `NewRequest` (blip/<version>, nothing else) is
  unchanged and remains the builder for search, doctor, the readiness
  poll and internal/instance.
- Everything else — the egress dial rule, private-address guard,
  redirect policy — unchanged.

Questions worth checking with evidence, beyond reading the patch:

1. Header injection/canonicalisation: `http.Header.Set` canonicalises;
  verify no pinned value needs a non-canonical form, and that the
  values survive the wire as pinned (the tests measured them, but check
  the test's no-extra-header guard covers what the patch could add).
2. `NewBrowserRequest` is GET-only with no method parameter — is any
  read path able to issue a non-GET, and does the fetch loop's error
  path still render correctly? The loop's only call site is a GET.
3. ForceAttemptHTTP2 with a custom DialContext: confirm the flag is on
  the read transport only, and that no test seam (NewSiteWithTLSRoot)
  is broken by it.
4. Does any instance-facing path accidentally gain a browser header or
  lose the blip UA? grep the call sites of NewRequest vs
  NewBrowserRequest.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1 && [ $(grep -rl 'Mozilla/5.0 (X11; Linux aarch64)'
--include='*.go' . | grep -cv _test) -eq 1 ]`

## Read

- `/tmp/0209/diff.patch` - the patch under review
- `internal/egress/egress.go` - changed by the patch
- `internal/egress/site.go` - changed by the patch
- `internal/read/fetch.go` - changed by the patch
- internal/egress/egress_test.go, internal/read/fetch_test.go - the
  contract (read only)
- DESIGN.md §7 (UA paragraph), §11 (fingerprint note); DECISIONS.md
  2026-11-27 rows on header shaping and the fingerprint
- work/0173-m8-defects.architect/job.md - task 5, the source contract

## Done when

- every finding has file:line evidence and a composed input that reaches
  it, or is dismissed with a reason
- the acceptance verdict is stated with the evidence

## Stop if

- the patch contradicts the frozen contract or DESIGN
