---
status: done
---
## State
Done: all three frozen cases are green; `go build ./...`, `go vet ./...` and `gofmt -l .` are clean; `go test ./... -count=1` passes every package. Job's `## Done when` met, no test touched.
Blocked: -
## Work
- read: work/0042-fix-review-0041.worker/job.md - the task.
- read: internal/egress/site.go - guard classifier, `ErrPrivate` doc and `NewSiteWithTimeout` comment.
- read: internal/read/fetch.go - final-response path and refused-hop errors.
- read: internal/read/fetch_test.go - grepped and read the three frozen cases plus the neighbouring pins (`TestFetchRefusesCrossSiteHop`, `TestFetchRefusesProtocolRelativeHop`, `TestFetchTooLarge`, `TestFetchHTTPError`, `TestFetchHTTPErrorOnLocationlessRedirect`), and the `probe` helper, to confirm a 5 MiB non-2xx body cannot hang a close-early client and that a credential-free URL's `Redacted()` equals `String()`.
- read: internal/egress/egress.go - beyond `## Read`: needed `NewWithTimeout`'s actual body to state the timeout difference correctly in the corrected `NewSiteWithTimeout` comment (it sets `Timeout: total`; the site client does not).
- read: internal/egress/egress_test.go - only the `TestSiteClientRefusesUnspecifiedWithoutAllow` block (grepped/read via grep), to see the exact refusal contract (wraps `ErrPrivate`, zero hits).
- changed: internal/egress/site.go - `isPrivateIP` now also refuses `IsUnspecified()` (0.0.0.0, ::) before the other checks; `ErrPrivate` and `isPrivateIP` doc comments name the unspecified case; `NewSiteWithTimeout` comment now says the client's `Timeout` stays 0, `total` is accepted only for the shared signature and unused, and the chain budget is the caller's context, instead of implying NewWithTimeout's shape including its Timeout.
- changed: internal/read/fetch.go - the non-2xx final status is checked (and the body closed unread) before `io.ReadAll`, so `http_error` wins over `too_large` and the body is never buffered; the refused-hop `Error.Target` (hop-count refusal and `refuseHop` refusal) uses `next.Redacted()` so `Location` credentials cannot leak while the host stays named; `Error` doc notes the redacted form.
- ran: `go build ./...` -> ok
- ran: `go vet ./...` -> ok (no output)
- ran: `gofmt -l .` -> empty
- ran: `go test ./... -count=1` -> all packages ok (egress, read, cli, config, search, state); grep of the output shows no FAIL
- ran: `go test ./internal/egress -run TestSiteClientRefusesUnspecifiedWithoutAllow -count=1 -v` -> PASS
- ran: `go test ./internal/read -run 'TestFetchHTTPErrorWinsOverTooLarge|TestFetchRedactsTargetCredentials|TestFetchRefusesCrossSiteHop|TestFetchRefusesProtocolRelativeHop|TestFetchTooLarge' -count=1 -v` -> all PASS
