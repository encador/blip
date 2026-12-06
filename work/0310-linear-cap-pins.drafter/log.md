---
status: done
---
## State
Base: 04f0d8c6c9a05c201d9c25a7cdf194694a02ab9d
Done: restored the verified draft, strengthened the section pin to the complete ordered outline title and content heading sequences per the Freeze review, and re-verified both pins and both allocation benchmarks; package and project gates pass.
Blocked: -
## Work
- read: work/0310-linear-cap-pins.drafter/job.md
- read: work/0310-linear-cap-pins.drafter/log.md
- read: /tmp/0309/0310-initial.patch
- read: internal/read/extract_test.go
- read: internal/read/extract.go
- read: internal/read/views.go
- read: internal/read/slug.go
- read: internal/read/model.go
- changed: internal/read/extract_test.go - restored the initial draft, then replaced the section pin's endpoint checks with a full ordered `## Topic 0`..`## Topic 10712` content heading sequence and a full ordered `Topic 0`..`Topic 11999` outline title sequence (slices.Equal); marker, chars, truncated and the other pin untouched.
- ran: git apply /tmp/0309/0310-initial.patch -> restored the verified initial draft; no commit.
- ran: go test ./internal/read -run 'TestExtractLinearCap' -count=1 -v -> TestExtractLinearCapKeepsWholeParagraph PASS (11.29s), TestExtractLinearCapKeepsWholeSections PASS (7.81s).
- ran: overlay measurement test through read.Extract (fixture generation outside timing) -> case 1 content "abc def ghi\n\n… 31999 paragraphs omitted (351989 chars)\n", chars=55, outline=0, truncated=true; case 2 outline=12000, titlesOrdered=true, contentHeadings=10713, first="## Topic 0", last="## Topic 10712", headingsOrdered=true, chars=1210211, truncated=true, lastLine="… 1287 sections omitted (144144 chars)\n".
- ran: go test ./internal/read -run '^$' -bench 'BenchmarkExtractLinearCap' -benchtime=1x -count=1 -v -> BenchmarkExtractLinearCapParagraph 1 12482258007 ns/op 15103030672 B/op 64551 allocs/op; BenchmarkExtractLinearCapSections 1 8917465021 ns/op 40345266248 B/op 382301 allocs/op; PASS.
- ran: gofmt -l internal/read/extract_test.go -> no output.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build and vet clean, no gofmt hits, every package ok (internal/read 22.463s).
