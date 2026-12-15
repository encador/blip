---
agent: architect
milestone: M25
files:
  - go.mod
  - go.sum
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/egress/egress_test.go
  - internal/proxyconfig/config.go
  - internal/search/search.go
  - internal/search/search_test.go
  - internal/read/fetch.go
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

M25 repairs the failover shipped by M24
([job 0443](../0443-site-and-proxy-failover.architect/job.md)) and fixes the
independently tracked IDNA advisory. Keep the working validation, pool,
fetch and output design. On the M24 close `9346718`, a freshly built
candidate in an isolated synthetic lab showed:

- **A malformed gzip body was mistaken for a network interruption.** An
  HTTP 200 delivered exactly the declared Content-Length, but its gzip
  member lacked four trailer bytes. Both search and read issued two GETs
  through two proxies, instead of stopping after one. Increasing only the
  declared length by four (a real wire shortfall) also issued two GETs,
  as intended. The decoder and the HTTP body can both report
  `io.ErrUnexpectedEOF`; `egress.BodyInterrupted` sees only the merged
  error and also treats unknown errors as retryable.
- **Read silently replayed a GET through the same proxy.** With a two-entry
  pool, `/first` succeeded on a reusable HTTP/1.1 tunnel, then `/second`
  reached the origin on that tunnel and the origin closed before responding.
  Go opened a second tunnel on the same endpoint and replayed `/second`.
  The alternate got zero contacts, and the second entry reported zero
  rotations. `http.Client.Do` did not expose the failed exchange to the
  rotation loop.
- **One proxy address counted twice.** A pool with `127.0.0.1` and
  `[::ffff:127.0.0.1]` at the same port made two accepts on the same
  rejecting SOCKS listener. The canonical key kept the mapped form separate.

The expected failover behavior already follows from DESIGN §§4, 6, 7 and
11. This is not a retry-policy redesign or a rewrite of M24.

The `PLAN.md` open issue is still valid: on `9346718`,
`govulncheck -show verbose ./...` completed with exit 3 and reported
[GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) at the symbol level: `internal/egress/egress.go:27`, `normaliseHost` →
`idna.Profile.ToASCII`, in `golang.org/x/net` v0.63.0. This establishes
reachability, not a reproduced denial of service. The same scan reports
[GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052) at module level only,
with no call path from Blip. Both list v0.64.0 as the first fixed version.
The published v0.64.0 module declares Go 1.26.0 and the already selected
`golang.org/x/text` v0.44.0; Blip's Go 1.27.3 floor need not change.

## Do

One milestone, two tasks. On approval, open M25 in `PLAN.md` without
rewriting M24's historical close; move the tracked GO-2026-7051 issue into
M25 scope and keep it unresolved until verified. Do not change
`DESIGN.md` or `DECISIONS.md`: neither task changes the contract.

### Task 1 — Enforce the existing failover boundaries

**Response body.** Separate the framed HTTP body read from gzip decoding
where a rotation is possible. A response body error advances the pool only
on affirmative transport evidence of an interrupted transfer, not on an
unknown error, a decoder error in isolation, or equality with an error value
that either layer can produce. Keep the same on-wire `Accept-Encoding:
gzip` and successful gzip decoding, the decoded-body cap and streaming
bounds. Use Go's existing HTTP and gzip support; do not buffer a separate
whole encoded body or consume a terminal status's body to classify it.
Preserve existing error taxonomy, messages and status-before-body behavior.
A completed decoded search page the parser cannot use still rotates under
M24's separate rule. Direct and single-proxy requests keep their routing
and response behavior.

**Read hop.** With an alternate available, a GET that reaches the peer and
fails before headers must be visible to the existing failover loop before
any HTTP replay on the same proxy. Prefer the single-exchange mechanism
already used by search, with read's existing guarded SOCKS dialer and its
same-proxy target-address iteration. Check both HTTP/1.1 and HTTP/2; turning
off HTTP/1.1 keep-alive alone does not remove Go's HTTP/2 retry path. A
fresh connection for that hop is acceptable; do not build a connection
cache. Preserve the existing no-alternate path (direct, explicit single
proxy, or no remaining pool alternate), named-site checks, allowed
redirects, malformed-Location handling, hop count, Referer rule, authority
handling and verified TLS with HTTP/2 negotiation. Retry only the failed
hop, and retain the chosen proxy for later URLs.

**Pool key.** Normalize IPv4-mapped literals to their IPv4 form when forming
the existing host/port deduplication key. Do not resolve names, change
validation or dial spelling, or change the first trimmed spelling reported
in `proxy_url`. Existing scheme/case/port/IP equivalences and random
selection without replacement still apply. Different ports remain distinct.

Across all changes preserve the initial endpoint plus up to three distinct
alternates per invocation, one 30 s search or per-URL read budget, the
1 s search and 5 s read connect budgets clipped to time remaining, and no
advancing on cancellation or expiry. Preserve proxy precedence, checked
numeric SOCKS destinations, the fixed search origin, redirect policy,
no direct fallback, and the existing stdout and stderr contracts including
per-entry `proxy_rotations`. Leave `site:` validation, provider parsing,
extraction, CLI help and unrelated transport behavior out of scope.

| Fixture and action | Expected outcome |
|---|---|
| For each command, use a two-endpoint pool and a 200 with gzip missing four trailer bytes, delivered with a matching HTTP Content-Length. Include a valid gzip answer as a control. | Malformed gzip: one GET through one endpoint, no alternate, unchanged `invalid_response` (search) / `unreachable` (read) and no single-failure stdout. Valid gzip: decoded search results or read content, no rotation. |
| Use the same gzip bytes but declare four more bytes than delivered and close during HTTP transfer; the alternate supplies a healthy answer. Preserve the existing uncompressed short-body cases and decoded-size-cap cases. | Both commands retry exactly the failed GET on the alternate and return its payload with one rotation and the winning spelling. The oversized decoded body still stops without rotation. |
| A terminal error status is delivered with a body that would fail; give the alternate a healthy response and separately exhaust the route with a different terminal status. | Status controls that attempt without reading its body; rotate on the status, report the last status on exhaustion, and do not substitute a body-read diagnostic. |
| Pooled read: `/first` succeeds with an origin willing to reuse the connection, `/second` reaches that same endpoint and the origin closes before headers, an alternate answers `/second` successfully, then `/later` succeeds. Trap a second `/second` on the first proxy. Use a fixture that fails the first `/second` even when the candidate uses a fresh connection, and demonstrate that the M24 baseline exposes the same-endpoint replay. | `/first` is not replayed; `/second` hits the first proxy once then the alternate once; `/later` uses the alternate; per-entry rotations are `[0,1,0]` and endpoints are `[first,alternate,alternate]`. Do not pin reuse or connection counts for successful hops. |
| Exercise the pooled read change with a trusted HTTP/2 fixture and a before-header failure. Keep the existing same-URL redirect-hop, local-refusal, no-fallback and cancellation cases green. | The healthy HTTPS attempt negotiates HTTP/2 with hostname verification; a failed exchange does not silently replay on the same route before rotation. Earlier hops/URLs are not replayed; a refused hop does not cause a rotation. |
| At the CLI boundary, use one rejecting SOCKS listener named by a padded first IPv4 line and a mapped-IPv6 alias at the same port in a two-URL read. Also demonstrate that different ports are not collapsed. | The alias pool has one distinct endpoint: one accept per named URL, zero rotations on both entries, first trimmed IPv4 spelling for both, and exit 7 with the existing per-URL errors (empty stderr). Different ports remain distinct; no assertion depends on random order. |

**Source edit scope:** `internal/egress/{egress,site}.go`,
`internal/proxyconfig/config.go`, `internal/search/search.go`,
`internal/read/fetch.go`. **Test edit scope:** `internal/egress/egress_test.go`,
`internal/search/search_test.go`, `internal/read/fetch_test.go`,
`internal/cli/read_test.go`. Use existing boundary fixtures and keep red
cases independently attributable to the intended failures. Tests should
assert requests, endpoints and payloads, not private implementation
structure or the existence of a particular transport helper.

**Acceptance:** `task check`, the controlled regression cases above, and
built-candidate CLI evidence for the two gzip outcomes in both commands,
the read replay sequence, and the mapped-alias case. Use a disposable
network namespace with no external route; local synthetic SOCKS endpoints
and read origin; a locally mapped Lite origin at a checked documentation IP
with a trusted fixture cert and normal TLS hostname verification. The M24
namespace-local DNS and pure-Go resolver setup is acceptable on hosts
where a hosts bind-mount is unavailable; do not edit host files. Use a
freshly built candidate, not the installed executable. No live
DuckDuckGo or remote HTTP, no user's pool, no production test overrides.
Bound each CLI invocation with `timeout --foreground 35s` and limit the
controlled run to ten minutes. Record the candidate identity, exit/payload
or diagnostic, endpoint and per-path GET counts, and expected vs observed
results. Tear down services and keep evidence for any failed checks.

### Task 2 — Upgrade x/net to fix GO-2026-7051

Upgrade `golang.org/x/net` from v0.63.0 to v0.64.0, the first fixed release.
Keep the Go toolchain and all unrelated dependency selections unchanged.
Use the upstream fix rather than changing Blip's hostname normalization,
redirect policy, SOCKS routing, or UI. Only the module manifests may change;
if the pinned update needs a wider change, stop instead of widening scope.

| Fixture and action | Expected outcome |
|---|---|
| Compare the selected module graph before and after, and run `govulncheck -show verbose ./...` from the repository root on the candidate. | x/net resolves to v0.64.0, the Go version and unrelated selections are unchanged, the scan completes without GO-2026-7051 or GO-2026-7052 and introduces no new reachable finding. Record the scan's exit, findings and any scan failure; do not count an unavailable scan as a pass. |
| Run the existing `Rule` and `SiteRule` cases under `task check`, including Unicode/punycode equivalence in both directions, mixed-label fallback, registrable domains, exact fallback for unknown suffixes, and exact IP matching. | The update preserves the existing hostname and site-rule behavior. No exploit or timing fixture is needed. |
| On the built candidate use a two-endpoint synthetic SOCKS pool for `read`; exercise a same-site redirect to a content origin and, separately, a cross-site redirect to a trapped origin. | The allowed chain succeeds through the selected SOCKS endpoint with checked numeric CONNECT targets and unchanged output; the refused hop returns `redirect_blocked`, reaches neither the trapped origin nor the unselected endpoint, and does not fall back to direct. |

**Edit scope:** `go.mod` and `go.sum` only. Reuse existing tests; do not
change their expectations or add a hostname workaround.

**Acceptance:** `task check`, the module-graph comparison and successful
scan above, plus the controlled `read` CLI checks under Task 1's isolated
runtime prerequisites and limits. Module download and vulnerability-data
access are for verification outside the CLI lab; no live provider
requests or user proxy input are needed.

## Read

- `AGENTS.md`, `PLAN.md` M24 and Open Issues, `DESIGN.md` §§4, 6, 7, 11,
  and `Taskfile.yml`.
- [M24 job 0443](../0443-site-and-proxy-failover.architect/job.md),
  [runner 0446 log](../0446-site-and-proxy-failover.runner/log.md), and
  [tester 0448 log](../0448-pool-rotation-explore.tester/log.md) for the
  existing behavior and controlled lab constraints. The prior lab scratch
  is not a prerequisite.
- The source and tests in scope above; Go's `net/http` documentation for
  `Transport.NewClientConn`, `ClientConn.RoundTrip` and gzip negotiation.
- `go.mod`, `go.sum`, `internal/egress/{egress,site,egress_test}.go`, and the
  [original advisory evidence](../0416-managed-search-proxies.runner/log.md).

## Done when

Integrate each task only with the project gate, the case evidence, reviewed
writer returns and independent runtime evidence for the delivered candidate.
At milestone close, rerun `task check`, `govulncheck -show verbose ./...`,
and both tasks' built-candidate checks on integration under the same
constraints. Record the verified evidence, close M25 and its IDNA issue,
and remove scratch in the closing commit. M24 stays closed.

## Stop if

The regressions cannot be reproduced for the intended reason, the isolated
acceptance prerequisites are unavailable, the acceptance cannot pass within
scope, or a fix would change the approved behavior. Do not relax TLS or
destination checks, change the retry contract, or substitute live traffic.
