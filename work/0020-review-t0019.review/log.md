---
status: done
---
## State
Range: - (job names the patch at /tmp/0019/diff.patch; no base..head given)
Blocked: -
## Work
- read: work/0020-review-t0019.review/job.md
- read: /tmp/0019/diff.patch
- read: internal/search/search_test.go
- read: internal/search/search.go
- read: internal/search/sanitise.go
## Findings
- internal/search/sanitise.go:24 - the optional CSI final byte stops the match at the first rune outside `[0-?]`, `[ -/]`, `[@-~]`, so an unterminated sequence with a non-class tail leaks it: `"fl\u009b31é"` yields `"flé"` where requirement 2 gives `"fl"`. The comment at sanitise.go:22-23 says it consumes to end of text, which the regex does not do. Entity form `"fl\u009b31&#233;"` leaks the same way, since sanitiseText unescapes before ansiRE runs.
- internal/search/search.go:111 - `rawEnvelope.Results` is matched by encoding/json case-insensitively, so `{"Results":[]}` passes usableResults (search.go:212) and returns a successful empty search; requirement 1 needs the `results` key, so this should be KindUnreachable. Pre-existing decode behaviour, not introduced by this patch; the new gate at search.go:163 inherits it.
## Uncovered
- Content `"fl\x1b[31"` (ESC-introduced, unterminated, end of text): expected `"fl"`. Only the U+009B form is pinned (TestUnterminatedCSISwallowsTail); patch returns `"fl"`.
- Body `{"query":"x","results":[null]}`: list-shaped, so usableResults and Unmarshal pass; patch returns success with one blank Result (empty title/url). Requirement 1 does not say; no case pins it.
- Body `{"query":"x","results":[],"unresponsive_engines":"x"}`: results is a valid list, but the decode error on unresponsive_engines makes Do return KindUnreachable (search.go:163 gate reads err). Requirement 1 only says "only when" results is usable, so the outcome is unpinned.
- Body `{"query":"x","results": \n null }` (whitespace around null): RawMessage holds `null` after decoder trimming, so usableResults returns false and the result is KindUnreachable. Correct per requirement 1, but no case has whitespace around the null.
