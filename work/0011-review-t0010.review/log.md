---
status: done
---
## State
Range: 281bc87..912494c
Blocked: -
## Work
- read: work/0011-review-t0010.review/job.md
- read: /tmp/0010/diff.patch
- read: internal/egress/egress_test.go
- read: internal/egress/egress.go
- read: go.mod
- read: go.sum
## Findings
- internal/egress/egress.go:63 - the dialer connects to the raw `host` from `addr`, while the allow check at line 60 runs on `normaliseHost(host)`; the check and the connection use different spellings of the name. Latent only if net/http always canonicalises `addr` before DialContext, which the patch does not show.
- internal/egress/egress.go:25-27,35-44 - for IDNA-unmappable hosts (e.g. underscore) the comparison falls back to the as-written form, so a rule entry such as `a_b.bücher.example` does not match the punycode request `a_b.xn--bcher-kva.example`, though the doc comment at lines 19-22 and 31-33 says both sides are IDNA-normalised. Fails closed, but breaks the stated unicode/punycode equivalence.
## Uncovered
- Rule{Hosts: ["bücher.example"]}-style in-rule server answers 302 with Location to an out-of-rule httptest server; client.Do must return an error and the out-of-rule server must record 0 hits (dial check at lines 60-62 applies per redirect hop).
- Rule{Hosts: ["a_b.bücher.example"]}.Allows("a_b.xn--bcher-kva.example") is the mixed fallback case from finding 2; expected per the doc comment is true, code returns false (lines 25-27, 35-44).
- Rule{Hosts: ["example.com"]}.Allows("example.com.") with a trailing dot: expected true (trailing dot trimmed at line 24), and a client request to "http://example.com./" through the dialer must reach the in-rule host.
- Rule{Hosts: nil} (New() with no hosts) and Rule{Hosts: [""]} or [","]: Allows("") and Allows(".") must return false, and client.Do to any httptest server must fail with 0 hits (lines 36-38, 60-62).
- New("::1") with an httptest server bound to [::1]: the dial addr "[::1]:port" must split to "::1", match the rule via the fallback path (lines 35-44, 56-63), and the request must succeed (IP-literal dimension untested).
