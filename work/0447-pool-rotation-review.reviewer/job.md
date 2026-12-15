---
agent: reviewer
files: []
---

## Why

M24 task 2 (architect job 0443, task 2): bounded SOCKS5 pool rotation for
search and read plus the debug routing fields. Settled rules the patch must
uphold (DESIGN §§4/6/7/11, DECISIONS 2026-12-14):

- A winning pool (`--proxies FILE` / `BLIP_PROXIES`) draws an ordered random
  selection without replacement from distinct endpoints: one initial plus at
  most three alternates per invocation, dedup by host and numeric port across
  `socks5`/`socks5h`, DNS case and equivalent numeric/IP spellings, no name
  resolution for dedup, first trimmed spelling reported. Single `--proxy` and
  direct never retry; no mode falls back to direct. Only the winning input is
  validated; flag/env precedence unchanged.
- Rotation eligibility is decided where each failure happens, never from the
  final error kind or message text: terminal sentinels (ErrPrivate, new
  ErrTargetDNS, ErrOutsideRule, ErrScopedTarget) mark route-independent
  local refusals in egress; every other transport failure rotates. Measured
  shapes: SOCKS failures arrive as plain wrapped errors (not net.OpError),
  premature close as bare io.EOF, truncated fixed-length body and cut gzip
  stream as io.ErrUnexpectedEOF (h1, h2 and the ClientConn path), malformed
  gzip as gzip.ErrHeader, untrusted/wrong-name TLS as
  *tls.CertificateVerificationError surfacing at NewClientConn on the search
  path. Search dial/TLS failures therefore classify at openOrigin, whose own
  authority refusal stays a local *Error that never rotates.
- Search rotates on terminal HTTP statuses including 202, unexpected
  redirects, and the whole parser invalid_response class; a body-read error
  rotates only when identified as a network interruption; too_large never
  rotates. Read rotates on the same transport verdicts plus non-2xx statuses;
  a local target DNS failure, site rule, private guard, redirect refusal,
  oversized body or extraction outcome never rotates; read's allowed
  redirects are followed, not errors. Exhaustion reports the last attempt's
  existing classification; classifications and exit codes are unchanged.
- Retry only the failed GET (read: only the failed hop — no replay of earlier
  redirects or completed URLs, hop count and Referer rule unchanged; the
  selected endpoint persists into later URLs, which inherit the remaining
  alternates). One 30 s request/chain budget including every retry; connect
  budgets (1 s search, 5 s read) clipped to time remaining; cancellation or
  expiry starts no later attempt (loops check ctx.Err() before advancing).
- Output: search envelope gains proxy_url (proxied only, first trimmed
  spelling of the winning attempt) and always-present proxy_rotations; read
  entries (success and failure alike) gain proxy_url plus always-present
  proxy_rotations counting that entry's own advances; stderr error bodies
  keep their existing shape with no addresses. model.go is outside the task's
  edit scope, so the CLI composes proxy_rotations on read entries by
  embedding the library Document.
- Both help sections describe the pool retry limit, the qualifying-failure
  rule (external errors retry through alternates; local policy refusals and
  oversized bodies do not) and the two debug fields; the stale claims
  (search does not report the proxy; one endpoint serves every URL) are gone.
- Acceptance is task check plus the controlled built-candidate lab (all 40
  checks recorded PASS at /tmp/0446/lab/results.txt, incl. sampling counts
  4-of-5, dedup-to-1, 202 rotation with envelope fields, per-entry 1-then-0
  rotations, private-target 0 proxy contacts, 30 s expiry one attempt).
- Known accepted costs, not defects: an upstream markup change repeats across
  up to four bounded attempts (owner decision 2026-12-14); connection
  keep-alive means later URLs on one endpoint may share a single SOCKS
  tunnel; the lab pins the Lite mapping through a namespace-local DNS
  responder because this host denies userns mounts and its nss resolve module
  escapes the namespace.

Supporting tests beyond the patch are unnecessary: all behavioral coverage
lives in the changed test files.

## Do

Review `79fb737b40f1ecee65d50fe9d3fbcd9c5d797b94..e0f9b84bd3351fd2b3570749fe202209359847ea` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0447-coj7voyq/diff.patch` - patch
- `internal/proxyconfig/config.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/egress/egress_test.go` - source at review head
- `internal/search/search.go` - source at review head
- `internal/search/search_test.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/read/fetch_test.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/help.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
