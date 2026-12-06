---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 1 makes prefix fit linear without any behavioral change. Both cases must be green on baseline; use the real public pipeline and no timing assertions.

## Do

Add behavioral pins and allocation-reporting benchmarks in `internal/read/extract_test.go` only, following existing idioms. Use fresh fixture URLs, `text/markdown; charset=utf-8`, default `read.Extract` view and decoded field assertions, not serialized byte counts. Benchmark both public extraction cases, with fixture generation outside the timed operation.

1. `"abc def ghi\n\n"` repeated 32,000 times, cap 16. Exact content `"abc def ghi\n\n… 31999 paragraphs omitted (351989 chars)\n"`; `chars=55`, empty outline, truncated true.
2. For i=0..11999 append `"## Topic <decimal i>\n\n"`, `"content "` repeated 12 times, and `"\n\n"`, cap 1,500,000. Outline keeps all 12,000 entries; content keeps Topic 0 through Topic 10712, not Topic 10713; tail `"… 1287 sections omitted (144144 chars)\n"`, `chars=1210211`, truncated true.

Leave all existing fixtures, caps, markers and output assertions unchanged. Do not commit.

Freeze review: the initial draft checks the outline count and two retained endpoints plus the first dropped heading. Strengthen that same section pin to check the complete ordered content heading sequence and complete ordered outline titles (not just the endpoints/count). This is still a green baseline assertion. Keep marker, chars and the other pin unchanged.

## Read

- `internal/read/extract_test.go` — existing public test idioms

## Done when

Both cases pass on baseline, benchmarks report allocations, and your log names the tests/benchmarks and reports the checks.

## Stop if

A specified measured result cannot be reproduced in the real pipeline; record actual output and do not loosen the case.
