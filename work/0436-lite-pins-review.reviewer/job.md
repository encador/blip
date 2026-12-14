---
agent: reviewer
files: []
---

## Why

Review the follow-up patch and pins only. An HTML class token is ASCII-whitespace-delimited; punctuation and non-ASCII whitespace inside a token do not create a match. Candidate previously returned an empty envelope on `class="other&nbsp;no-results__message"` with the no-results phrase. Now exit 3 needs an actual class token plus the case-sensitive phrase with a nonblank suffix after natural-language whitespace normalization, no candidates and no challenge. Other pins verify hidden candidates (not results, still veto emptiness), validate a decoded wrapper destination exactly once (a valid nested HTTP(S) URL remains unchanged), and reject retried HTTP/2 streams even on REFUSED_STREAM. Tests use only local TLS. The retry pin passed with one stream/one dial, and an otherwise-identical scratch overlay using a pooled RoundTrip failed with two streams/two dials. Class case failed at the earlier commit and passes now. `task check` and search race runs passed; committed CLI rechecked through real fixed origin in an isolated namespace, including NBSP-as-unrecognized (exit 5) and the legitimate empty fixture (exit 3). No production network was contacted. Check classifier correctness and that the new tests would judge the intended behavior, not require unrelated changes.

## Do

Review `c8daca6d412cf93b656387ee4e9eb7d69ca467b6..e37a33e0b080534fa6fd0621f47b02f068cc1b93` against the settled rules in this job.

Acceptance (context only): `task check; repeated local exact-origin artifact acceptance`


## Read

- `/tmp/pi-reviewer-0436-q5mspdfm/diff.patch` - patch
- `internal/search/lite.go` - source at review head
- `internal/search/search_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
