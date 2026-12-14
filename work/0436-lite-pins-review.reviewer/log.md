---
status: done
---
## State
Range: c8daca6d412cf93b656387ee4e9eb7d69ca467b6..e37a33e0b080534fa6fd0621f47b02f068cc1b93
Blocked: -
## Work
- read: work/0436-lite-pins-review.reviewer/job.md
- read: /tmp/pi-reviewer-0436-q5mspdfm/diff.patch
- read: internal/search/lite.go
- read: internal/search/search_test.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.55.0/html/parse.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.55.0/http2/transport.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.55.0/http2/transport_test.go
## Findings
- none
## Uncovered
- material: class="foo\n\tno-results__message" (likewise "foo\tresult-link" organic rows) plus the phrase, served by doTestReply -> empty envelope (exit 3) or the organic result; a splitter handling only U+0020, or none, would return invalid_response (exit 5) on a legitimately empty or well-formed results page. Existing pins use single-token classes.
- material: a row with class="other&nbsp;result-link" plus a valid no-results message -> empty envelope (exit 3), since no real result-link token exists; if candidate detection still split on Unicode whitespace, the phantom candidate would veto emptiness and return invalid_response (exit 5).
- material: class="no-results__message,extra" or class="other.no-results__message" with the phrase -> invalid_response (exit 5) with no envelope; punctuation inside a token must not create a match, otherwise an unrecognized or challenge page yields a false empty success. No pin covers punctuation boundaries.
- material: local HTTP/2 peer sends SETTINGS then GOAWAY(ErrCodeNo, LastStreamID 0) after the first HEADERS instead of RST_STREAM -> exactly one stream, one dial, "unreachable" with no envelope; x/net/http2 transport_test.go TestTransportRetryAfterGOAWAYRetry shows a pooled RoundTrip retries on a new connection, so a fix that only special-cases REFUSED_STREAM would escape the new pin and double the request.
- optional: a result-link row hidden by inline style rather than the hidden attribute, one visible organic row, and a valid no-results message -> only the visible result, with the message ignored; composes hidden detection, candidate veto, and results-wins precedence.
