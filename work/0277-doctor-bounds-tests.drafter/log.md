---
status: done
---
## State
Base: 0db1e6bcd9bf243545325b6c408d8b104e0f9cb1
Done: all 8 case-list items are pinned in internal/search/search_test.go. Cases 1-6 are red for the intended reason; case 7 (at-cap config) and the pre-existing case-8 surface/regression tests are green. Every fixture was measured through search.Config/Preflight/Probe before pinning; the 32 MiB /config memory evidence is below.
Blocked: -
## Work
- read: work/0277-doctor-bounds-tests.drafter/job.md
- read: work/0277-doctor-bounds-tests.drafter/log.md
- read: work/0221-m9-bounded-truths.architect/job.md (task 7, the contract)
- read: DESIGN.md (§8 and the instance-facing cap/echo lines)
- read: DECISIONS.md (2026-11-28 doctor-bounds entries)
- read: internal/search/search.go (maxBodyBytes, cap+1 read, TestBodyOverCapIsTooLarge precedent)
- read: internal/search/instance.go (Config/Preflight/Probe reads and echo sites)
- read: internal/search/search_test.go (existing instance-surface idioms)
- read: internal/testutil/testutil.go (SearXNG fake, ConfigBody/SearchBody)
- read: internal/cli/doctor_test.go (CLI mapping already pinned; kept out of scope)
- read: internal/cli/search.go (the existing too_large message shape)
- read: go.mod
- changed: internal/search/search_test.go - added doctorCap/doctorEchoRunes and seven pins for the /config, preflight, probe-body, engine-name/error-echo and at-cap cases, plus the unicode/utf8 import; measured fixtures first.
- changed: work/0277-doctor-bounds-tests.drafter/log.md - this record.
- measured (scratch module /tmp/0277-doctor-bounds-tests.drafter/measure, real search.Config/Preflight/Probe against httptest/testutil bodies):
  - case 1: valid /config 8 389 926 bytes (1 318 over the 8 388 608 cap); today Config returns nil error and a 8 389 632-rune version. Pin: error, cfg nil.
  - case 2: valid /search body 8 389 724 bytes (1 116 over); today Preflight returns nil (the results key passes its check). Pin: KindUnreachable. (A no-results over-cap body already measured unreachable today; the valid-body fixture is used so the missing bound is what fails.)
  - case 3: the same 8 389 724-byte valid body; today Probe is OK=true, Results=1, Error empty. Pin: !OK and Error contains "8 MiB".
  - case 4: /config exactly 8 388 608 bytes with an 8 388 319-rune engine name; today Config echoes all 8 388 319 runes. Pin: exactly the first 500 runes.
  - case 5: /search exactly 8 388 608 bytes with an 8 388 228-rune unresponsive reason; today Probe's Error is the full 8 388 228 runes. Pin: exactly the first 500 runes.
  - case 6: closed loopback port with an 8 388 608-rune engine name in the URL; today Probe's transport Error is 8 388 733 runes. Pin: at most 500 runes.
  - case 7: minimal valid /config exactly 8 388 608 bytes (8 388 314-rune version); today Config succeeds and echoes the version. Pin: success (already green).
  - case 1 memory evidence (before the cap): real 32 MiB /config body 33 554 726 bytes -> Config succeeds; peak RSS VmHWM 251 536 kB. 64 MiB body -> 416 604 kB; 1 KiB baseline body -> 19 148 kB. `/usr/bin/time -v` is not installed on this host, so the scratch rss binary read /proc/self/status VmHWM (the same peak-RSS metric). The verification run's 355 MiB for 64 MiB is the same shape; this host measured 407 MiB.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 (baseline, before edits) -> all packages ok, no gofmt output, baseline green.
- ran: gofmt -l internal/search/search_test.go -> no output.
- ran: go test ./internal/search -run '<seven new tests>' -count=1 -v -> cases 1-6 FAIL for the intended reasons above; case 7 PASS.
- ran: go test ./internal/search -count=1 -> only the six new cases fail; every other search test passes.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 (closing gate, as written) -> build, vet and gofmt clean; every package other than internal/search ok; internal/search fails only the six new pins (case 1-6), with case 7 and the rest of the package green. Expected red for the writer cycle.
