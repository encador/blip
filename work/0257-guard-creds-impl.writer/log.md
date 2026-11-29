---
status: done
---
## State
Base: 4ad19f7d586607dfa46fb54d70cde1c916774076
Done: all three changes landed; every frozen case from drafter 0256 green and the full acceptance gate green (exit 0).
Blocked: -
## Work
- read: work/0257-guard-creds-impl.writer/job.md - the task
- read: work/0257-guard-creds-impl.writer/log.md - the stamped log
- read: work/0221-m9-bounded-truths.architect/job.md - task 5, the contract
- read: work/0255-guard-creds.runner/job.md - the runner job
- read: work/0256-guard-creds-cases.drafter/job.md - the frozen cases and the measured raw Location error shapes; this job states the acceptance grep but not its tokens, so the drafter's source was needed
- read: internal/egress/site.go - the guard today
- read: internal/read/fetch.go - Referer build, isBadLocationError, finalURLName
- read: internal/cli/read.go - runRead's loop, the payload assignment sites
- read: internal/egress/egress_test.go - the pinned-set, unmapped, global-unicast and allow-private cases
- read: internal/read/fetch_test.go - the read-level guard case, the Referer/userinfo case, the control-byte Location case, and the regression pins around them
- read: internal/cli/read_test.go - the CLI guard-refusal case, the payload/failure-entry userinfo case, and the help-text assertions
- read: DESIGN.md §7 and §11.3 (credentials, redirects, the refused set)
- read: internal/read/extract.go, internal/read/model.go, internal/read/views.go - beyond the job's Read list, to confirm the payload `url` is set from the CLI-supplied name in ExtractView and not overwritten by a view, i.e. that the one application point in cli/read.go is complete
- changed: internal/egress/site.go - isPrivateIP now refuses the exact §11.3 set: unmaps first, refuses everything not global unicast, then RFC1918/ULA via IsPrivate and the IPv4 blocks 100.64.0.0/10, 198.18.0.0/15, 192.0.0.0/24, 192.88.99.0/24, 240.0.0.0/4 (broadcast included); a comment block names the full pinned set and TEST-NET 192.0.2.1 as still dialled; ErrPrivate's doc comment widened to the pinned set
- changed: internal/read/fetch.go - the same-origin Referer is built from the userinfo-stripped URL; added exported StripUserinfo (parse, nil User, re-render; unparseable input returned unchanged) and a shared strippedURLName helper that finalURLName and the Referer both use; isBadLocationError also matches the transport shape `malformed MIME header line: "Location: ` alongside the existing `failed to parse Location header ` prefix, both still routed through badLocationRefusal
- changed: internal/cli/read.go - runRead strips each named URL once before readOne, so the same credential-free name feeds Fetch, ExtractView and the multi-URL failure entry's url; the --allow-private help text (usage block and flag description) now names the §11.3 non-public set instead of the now-false loopback/private/link-local wording
- ran: `go test ./internal/egress ./internal/read ./internal/cli -run '<the 0256 cases>' -count=1` before the changes -> red for the intended reasons (CGNAT/benchmarking/192.0.0.0/24/240/4/multicast reached the dial; Referer carried user:sekret; DEL/NUL gave unreachable; CLI exit 4 and the payload url echoed userinfo)
- ran: `go test ./internal/egress ./internal/read ./internal/cli -count=1 -v -run 'TestSiteClientRefusesPinnedNonPublicSet|TestSiteClientRefusesIPv4MappedLoopback|TestSiteClientDoesNotRefuseGlobalUnicast|TestSiteClientAllowPrivatePermitsPinnedSet|TestFetchRefusesPinnedNonPublicSet|TestFetchStripsUserinfoFromSameOriginReferer|TestFetchControlByteLocationRefused|TestReadRefusesPinnedNonPublicTarget|TestReadStripsUserinfoFromPayload'` -> every case and subtest PASS (del/nul now redirect_blocked, tab unchanged)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, gofmt listed nothing, every package ok (cli/config/egress/instance/read/runtime/search/state)
- ran: `grep -c '<pinned blocks>' internal/egress/site.go` -> 10 comment tokens; `grep -n 'IsPrivate()' internal/egress/site.go` -> only the seeded `!ip.IsGlobalUnicast() || ip.IsPrivate()` check, no bare IsPrivate()-only form
