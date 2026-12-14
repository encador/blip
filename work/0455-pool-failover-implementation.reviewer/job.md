---
agent: reviewer
files: []
---

## Why

Source review after freeze. Rotation of response-body failures requires affirmative evidence from the framed HTTP body layer before gzip; decoder-only and unknown errors are terminal even if EOF-shaped. Same gzip negotiation/decoding, caps on decoded bytes and streaming, no terminal-status body consumption and same diagnostics; search's completed parse-failure rotation remains separate. When an alternate exists read must expose a before-header failed GET without replay at the same SOCKS endpoint (H1 and H2), retry only that hop, keep the winner for later URLs. Preserve checked numeric destinations, read's same-proxy IP iteration, named-site/private refusal, local/no-fallback decisions, verified TLS/ALPN and original request authority, malformed Location/hops/Referer rules and no-alternate http.Client behavior. Normalize mapped IP only in dedup key, not reported spelling or dialing. Same four-attempt bound, shared per-request/per-URL budget and 1s/5s connect limits, no rotation on cancellation or expiry.

Runner `task check` exit 0; frozen tests unchanged and green (both H1/H2 replay traps, valid/malformed/wire-short gzip in both commands, uncompressed short, caps, status precedence, aliases/different ports). Baseline was red for the expected same-endpoint replay, merged decoder EOF and duplicate alias. The runner plans artifact H2 gzip, post-rotation isolation and stalled-status evidence as well as required CLI matrix. Look for concrete behavioral regressions, especially stdlib equivalence on framing, status and authority. Do not propose a replay change with no alternate.

## Do

Review `a79bd1412a7ad41d21689b1806fe393f3ae65d53..cbdbd78714a4335d9d5fe56484c9f5960bee1e10` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0455-msdat7ic/diff.patch` - patch
- `internal/egress/site.go` - source at review head
- `internal/proxyconfig/config.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/search/search.go` - source at review head
- `internal/egress/egress.go` - source at review head
- `internal/search/search_test.go` - frozen test at review head
- `internal/read/fetch_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
