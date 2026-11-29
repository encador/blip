---
status: done
---
## State
Base: 7a20a54058eb4b1669ff9cf1b1ea2fc053b0e876
Done: read requests are browser-shaped at the header layer: `egress.NewBrowserRequest` carries the pinned Chrome UA + accept/sec-fetch set, the read transport forces HTTP/2, and the fetch loop builds every hop with it; the full gate is green (both formerly-red read tests included) and the Chrome UA string appears exactly once in non-test source (`internal/egress/egress.go`). Committed on `task/0206-browser-headers` as one commit over the three source paths plus this log (its own sha is not written here: any edit after the commit would need an amend and change it again; the runner's tree check reads it).
Blocked: -
## Work
- read: work/0173-m8-defects.architect/job.md — task 5 and the 2026-11-27 probe decisions behind it.
- read: DESIGN.md §7 UA paragraph (the pinned header list and "instance-facing keeps blip/<version>") and §11 fingerprint note (headers Chrome-shaped, Accept-Encoding Go's own).
- read: DECISIONS.md rows 2026-11-27 (header-shaping at row 40, fingerprint at row 43; the 8-site × three-shape probe evidence).
- read: internal/egress/egress.go, internal/egress/site.go, internal/read/fetch.go — the three paths to change.
- read: internal/egress/egress_test.go, internal/read/fetch_test.go — the frozen contracts, read only (pinnedReadHeaders/assertReadHeaders and TestUserAgentIsBlipVersion).
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md — beyond `## Read`; to confirm whether the writer or the runner owns the commit that the job's `## Do` asks for. The skill says the runner stamps Base: and dispatches; the job text itself still asks the writer for one commit, so the job text is followed.
- changed: internal/egress/egress.go — added `browserHeaders` (the DESIGN-pinned set minus Accept-Encoding, which stays Go's own gzip and is documented as such) and the exported `NewBrowserRequest(ctx, rawURL)` GET builder; `NewRequest` unchanged and its comment now names it the instance-facing builder.
- changed: internal/egress/site.go — `ForceAttemptHTTP2: true` in `newSiteClient`'s transport only (a custom dialer otherwise leaves the read client on HTTP/1.1); `New`/`NewWithTimeout` untouched.
- changed: internal/read/fetch.go — the per-hop request is built by `egress.NewBrowserRequest` instead of `egress.NewRequest`; the same-origin Referer logic is untouched (the builder sets no Referer).
- changed: work/0208-browser-headers.writer/log.md — this log.
- ran: `go test ./internal/read/ ./internal/egress/ -count=1` before the change -> exactly the two intended reds, `TestFetchFollowsSameHostRedirect` and `TestFetchSendsRefererOnSameOriginHop`, both failing on `User-Agent = "blip/dev"` on the first hop; egress ok.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> all green: gofmt printed nothing, vet printed nothing, and every package passed (cli, config, egress, instance 14.1 s, read, runtime, search, state).
- ran: `grep -rn "Mozilla/5.0 (X11; Linux aarch64)" --include='*.go' . | grep -v '_test\.go:'` -> exactly one hit, `internal/egress/egress.go:138`; non-test source files containing the UA string: 1. The test pins in `internal/read/fetch_test.go` are untouched.
- ran: `git add`/`git commit` of the three source paths plus this log on task/0206-browser-headers (one commit, no switch/merge/push) -> subject `0208 browser-headers: browser-shaped read requests`, body `Log: work/0208-browser-headers.writer/log.md`, 4 files, 59 insertions, 2 deletions; the runner's own log edit and the scaffold's uncommitted job.md were left alone.
