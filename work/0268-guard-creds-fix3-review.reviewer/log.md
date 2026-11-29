---
status: done
---
## State
Range: 443edda428bfa5881fd5a6753f618688724d7545..76b1f1930fc2ee471008d5dd8e3213999160378e
Verdict: pass on the frozen rows I traced; one finding (fetch.go:373). Acceptance not run (no shell); judged by reading.
Blocked: -
## Work
- read: work/0268-guard-creds-fix3-review.reviewer/job.md
- read: work/0268-guard-creds-fix3-review.reviewer/log.md
- read: /tmp/0268/diff.patch
- read: internal/read/fetch.go
- read: internal/read/fetch_test.go (lines 1065-1330: the control-byte Location cases)
- grep: internal/cli/read_test.go (Location/malformed/redirect_blocked; no Location case there)
- not opened: work/0267-guard-creds-fix3.writer/log.md and DESIGN.md §7, both named in the job's Read list but excluded by the reviewer addendum; the writer's deviation and the §7 wording are judged from the patch and job text only.
## Findings
- internal/read/fetch.go:373-374 - the trailing trim uses unicode.IsControl on decoded runes, so a raw byte 0x80-0x9F or any invalid UTF-8 byte (decoded as U+FFFD, not control) is not trimmed: `Location\x85: http://attacker.invalid/x` is classed as a non-Location header and the response breaks as unreachable, while the valid-UTF-8 `Location\xc2\x85:` is redirect_blocked; the doc at fetch.go:351 claims "whatever trailing bytes the name carries". Whether 0x80-0x9F count as "control bytes" under the contract is not settled by the named evidence (DESIGN §7 not opened).
## Uncovered
- Two-hop chain: hop 1 is a same-site 302 to /hop2 on the same server; hop 2 answers 302 with raw line `location\x7f: http://attacker.invalid/x`. Expect redirect_blocked, Message naming the hop-2 URL (not the first URL), Target empty, no raw text echoed. No test puts a raw-byte Location on a followed hop (TestFetchMalformedLocationAfterHop uses `http://[bad`).
- Raw line `Location\\t: http://attacker.invalid/x\x7f` (literal backslash and letter t, no real tab) on the noCanon path. Expect unreachable ("the request failed"): the name decodes to `Location\t`, which is not trimmed to `Location`. No test covers a literal backslash in the name; it separates the decode from a naive `\t` trim.
- Raw line `Location\xc2\x85: http://attacker.invalid/x` (valid UTF-8 U+0085 trailing). Expect redirect_blocked, the trim removing it; this is the counterpart that exposes finding fetch.go:373 (the 0x85 byte form). No test has a non-ASCII trailing control.
- 200 OK response carrying a raw `Location\x7f: http://attacker.invalid/x` header (no 3xx). Expect the outcome the contract assigns to a malformed Location: redirect_blocked naming the referring URL, the body never read. Every control-byte row is a 3xx; the status-independence of the classifier is untested.
