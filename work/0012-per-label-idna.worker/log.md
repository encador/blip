---
status: done
---
## State
Done: `internal/egress/egress.go` normalisation is now per label; `go build ./...` clean and `go test ./...` green, including `TestMixedIDNAEquivalence`. Nothing else touched.
Blocked: -
## Work
- read: work/0012-per-label-idna.worker/job.md - the task.
- read: internal/egress/egress.go - current whole-host `idna.Lookup.ToASCII` with a lowercasing fallback.
- read: internal/egress/egress_test.go - the frozen cases, incl. `TestMixedIDNAEquivalence` (`a_b.bücher.example` must allow `a_b.xn--bcher-kva.example`), pure unicode↔punycode both ways, case-insensitivity, trailing dot, empty-host refusal, IPv6 literal exact match.
- changed: internal/egress/egress.go - `normaliseHost` now trims the trailing dot, splits on `.`, runs `idna.Lookup.ToASCII` per label, and falls back to `strings.ToLower` on that label alone when idna rejects it; the labels are rejoined with `.`. Whole-host fallback removed, so an IDNA-invalid label no longer suppresses punycode mapping of its siblings.
- ran: `go test ./internal/egress/ -run 'IDNA|Rule|Trailing|Empty|IPv6'` (before the change) -> FAIL `TestMixedIDNAEquivalence: a_b.bücher.example must match its punycode form`.
- ran: `gofmt -l internal/egress/` -> no output (formatted).
- ran: `go vet ./internal/egress/` -> clean.
- ran: `go build ./...` -> BUILD_OK.
- ran: `go test ./...` -> `ok github.com/encador/blip/internal/egress`, `ok internal/cli`, `ok internal/config`, `ok internal/state`, root and `internal/build` have no test files; no failures.
- ran: `go test ./internal/egress/ -run 'TestMixedIDNAEquivalence|TestRuleMatchesIDNAForms|TestTrailingDotMatches|TestEmptyRuleRefusesEverything|TestIPv6LiteralExactMatch' -v -count=1` -> all PASS (uncached re-run of the pinned behaviour).
- note: empty host still normalises to `""` (single empty label -> fallback `""`), so `Rule.Allows("")` remains false; `::1` has no dots, idna rejects it, and the label falls back to `::1` unchanged, so IPv6 literals still match exactly.
