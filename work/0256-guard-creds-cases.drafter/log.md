---
status: done
---
## State
Base: 942d332cf41806e8538a02c944086382d66f4b8c
Done: All nine frozen cases are written into the three test files and each fixture measured through the real pipeline; `go build ./... && go vet ./... && gofmt -l .` is clean, and the suite is red only for the intended frozen cases.
Blocked: -
## Work
- read: work/0256-guard-creds-cases.drafter/job.md
- read: work/0256-guard-creds-cases.drafter/log.md
- read: internal/egress/egress_test.go
- read: internal/read/fetch_test.go
- read: internal/cli/read_test.go
- read: internal/egress/site.go
- read: internal/read/fetch.go
- read: internal/cli/read.go
- read: work/0221-m9-bounded-truths.architect/job.md
- read: work/0255-guard-creds.runner/job.md
- read: DESIGN.md (the §7/§11.3 guard, credentials and Location contract sections)
- read: internal/cli/cli_test.go
- read: internal/egress/egress.go
- read: internal/read/extract.go
- changed: internal/egress/egress_test.go - added the exact refused-set table, the IPv4-mapped loopback pin, the global-unicast non-over-refusal guard, and the allow-private both-sides pin.
- changed: internal/read/fetch_test.go - added the read-level guard twins, the same-origin Referer credential pin, and the raw control-byte Location fixture with its tab/DEL/NUL cases; added the `time` import for the short context.
- changed: internal/cli/read_test.go - added the CLI CGNAT blocked-target exit case and the payload userinfo-stripping cases for a successful single read and a failed multi-URL entry.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no output.
- ran: `go test ./internal/egress -run 'TestSiteClientRefusesPinnedNonPublicSet|TestSiteClientRefusesIPv4MappedLoopback|TestSiteClientDoesNotRefuseGlobalUnicast|TestSiteClientAllowPrivatePermitsPinnedSet' -count=1 -v` -> case 1: 100.64.0.1, 100.100.100.200, 198.18.0.1, 192.0.0.1, 240.0.0.1 red with dial i/o timeout (not ErrPrivate); 255.255.255.255, 224.0.1.1, 239.1.2.3 red with connect "network is unreachable" (not ErrPrivate); regressions 127.0.0.1, 10.0.0.1, 192.168.1.1 green (ErrPrivate). Case 2 green (ErrPrivate on `::ffff:127.0.0.1`). Case 3 green (192.0.2.1 dial timeout, not ErrPrivate). Case 4 without-allow red (dial timeout, not ErrPrivate), with-allow green (transport failure, not ErrPrivate).
- ran: `go test ./internal/read -run 'TestFetchRefusesPinnedNonPublicSet|TestFetchStripsUserinfoFromSameOriginReferer|TestFetchControlByteLocationRefused' -count=1 -v` -> case 5: 100.64.0.1 and 100.100.100.200 without allow both red, code "unreachable" not blocked_target; both with allow green, code "unreachable" not blocked_target. Case 7 red: observed hop Referer was `http://user:sekret@127.0.0.1:<port>/start`, not the stripped URL; final_url was already stripped. Case 9 tab green (redirect_blocked, message names the referring URL, neither Target nor Message echoes the raw header); DEL and NUL red, code "unreachable" not redirect_blocked.
- ran: `go test ./internal/cli -run 'TestReadRefusesPinnedNonPublicTarget|TestReadStripsUserinfoFromPayload' -count=1 -v` -> case 6 red: exit 4, want 2. Case 8 single-success red: payload `url` echoed `http://user:sekret@…`; multi-failure-entry red: the failure entry's `url` echoed the credentials; `final_url` was stripped in both measured outputs.
- ran: `go test ./... -count=1` -> only the intended frozen cases fail (the eight new guard addresses, the allow-private without-side, the read-level without-allow twins, CLI exit 2, Referer credentials, payload userinfo, DEL/NUL); every other package is ok.
- ran: `go test ./internal/egress ./internal/read ./internal/cli -run '<the listed existing pins>' -count=1 -v` -> all listed pins PASS, including TestFetchFinalURLStripsUserinfo.
