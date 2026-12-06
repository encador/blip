---
status: done
---
## State
Range: 8f693b626733e7450e9ea13030886c4d15c896b1..4eec5e6a654a9346c163a607a7ed0bb4bc1d04f9
Blocked: -
## Work
- read: /tmp/0346/pi-reviewer-0350-9e_k8c9z/diff.patch
- read: internal/search/instance.go (review head)
- read: internal/cli/doctor.go (review head)
- read: internal/search/search_test.go (lines 1-1730; the tail 1731-2166 holds no identity pin)
- read: internal/cli/doctor_test.go (lines 1-1330, 1493-1540, 1640-1940)
- limitation: internal/cli/doctor_test.go lines 1331-1492 and 1541-1639 not read (config/preflight/state cases of the pre-existing probe suite); no hunk depends on them.
- limitation: Config's cap removal changes every caller of search.Config; the read list names only doctor.go as a consumer, so other callers (if any) were not judged.
- checked: explicit-name path (trim, known-check before preflight, exact match incl. disabled), Probe request value and exact unresponsive match, 500-rune display cap on name only, reason cap via Probe's defer, 8 MiB body bound unchanged in Config, null/explicit-empty envelope unchanged.
## Findings
- none
## Uncovered
- Default `doctor --probe` (no flags) with /config A and B, both enabled, sharing a 500-rune prefix; the /search reply to engines=B lists [B, reason], the reply to engines=A lists nothing. Expect rows A ok:true error null and B ok:false error=reason, exit 5, requests engines=A then engines=B with full values. The identity fixture always lists A, so a prefix-sharing neighbour is never the unresponsive entry on the default path.
- search.Probe(A) where unresponsive_engines is [[B, "reason"]] and B shares A's 500-rune prefix but A is absent. Expect OK true, Error "". Existing neighbour pins use google/brave, never a prefix-sharer.
- `doctor --probe` (default set) with one enabled /config engine of 8,388,319 runes (the at-cap fixture). Expect the emitted name to be exactly its first 500 runes, the recorded engines value to be the full 8,388,319-rune name, and the exit to follow the reply. No CLI test sends an at-cap name.
- /config engine " A" (leading space, enabled). `doctor --probe --engines " A"` trims to "A", which is not known, so expect exit 2 invalid_flag with zero /search. `doctor --probe` with no flags must probe the name verbatim as engines=" A". Existing padding pin covers padded input against a clean /config name only.
- /config lists A enabled then A disabled (same full name). `doctor --probe --all-engines --engines A` should send two /search requests, both engines=A, and emit two rows named A with enabled true then false, each keeping its own enabled bit. Not covered.
