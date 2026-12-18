---
status: done
---
## State
Range: 6dca8b2bfc4200ca81e6f5887c0b867f17ccfe08..a4a2769835f811c221bebfeee54e8ba6c1852c1f
Blocked: -
## Work
- read: /tmp/pi-reviewer-0525-bcuzuqml/diff.patch
- read: work/0525-read-failure-evidence-freeze.reviewer/log.md
- read: internal/read/fetch.go (full)
- read: internal/read/fetch_test.go (lines 1-1490 of 3976; the patched hunks at ~1185-1220, ~1779-1816, ~2244-2262 are inside this range)
- read: internal/egress/site.go (full)
- limitation: the scheme-mismatch fixture's claim that net/http maps the HTTP-looking TLS record to ErrSchemeMismatch (and the forbidden text "server gave HTTP response to HTTPS client") is taken from the job; no Go net/http source was opened, so the exact error text and type are unverified.
- limitation: runReadIDNChild and newTestDNSServer (used by the new proxy-DNS subtest) are defined outside the read range (after line 1490); their NXDOMAIN and DNS redirection behaviour is taken from the job, not checked.
- limitation: patch is test-only; no fetch.go or egress change in the range, so the diagnosis itself is judged only via the tests' expectations against the current source.
## Findings
- none
## Uncovered
- material: hostname target (e.g. http://missing-target.invalid:PORT/) through a single named SOCKS endpoint with the same synthetic NXDOMAIN resolver; expected code unreachable, message keeps the "target DNS name could not be resolved" wording, ProxyURL is the single endpoint, Rotations 0. This is the control a fix for the numeric-target case must preserve; the patch adds no case for it, and I could not confirm an existing one in the unread part of fetch_test.go.
- optional: two-endpoint pool where the first endpoint's hostname does not resolve and the second accepts; expected success on the second endpoint with Rotations 1. Checks that the new proxy-DNS classification does not change rotation.
- optional: scheme-mismatch fixture through a two-endpoint pool (connTransports path via NewClientConn); expected unreachable with a TLS message after rotation, showing the TLS classification holds on the single-exchange path too.
