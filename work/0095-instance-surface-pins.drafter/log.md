---
status: done
---
## State
Base: 22b7cce53f8c9708b10790d9fa8fddfe402d46f5
Done: four pins transcribed from review 0094 cases 2-5, full gate green
Blocked: -
## Work
- read: work/0095-instance-surface-pins.drafter/job.md
- read: work/0095-instance-surface-pins.drafter/log.md
- read: work/0094-instance-surface-review.reviewer/log.md
- read: internal/search/search_test.go
- read: internal/search/instance.go
- read: internal/testutil/testutil.go
- read: internal/search/search_test.go (job-0092 section and TestExternalBangIsNeverFollowed / TestBaseWithPathPrefix idioms)
- changed: internal/search/search_test.go - appended the job-0095 section after TestProbeLatencyMS: TestProbeUnresponsiveOtherEngine, TestInstanceSurface302, TestInstanceSurfacePathPrefix, TestInstanceSurfaceBadBase; reuses onlyRequest and the testutil Respond* idioms
- note: bad-base non-http case uses "ftp://" + the fake's host (instead of the job's example ftp://127.0.0.1:1) so the zero-recording assertion would catch a dial; hostless base is "http://" as specified
- note: review 0094's fifth uncovered case (probe of a 2xx {} body) was not transcribed; the job discards it
- ran: gofmt -l internal/search/search_test.go -> no output (clean)
- ran: go test ./internal/search/ -count=1 -run 'TestProbeUnresponsiveOtherEngine|TestInstanceSurface302|TestInstanceSurfacePathPrefix|TestInstanceSurfaceBadBase' -v -> all PASS (302 subtests healthz/config both PASS)
- ran: go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... -count=1 -> build/vet/gofmt clean; cli ok, config ok, egress ok, read ok, search ok (1.539s), state ok
