---
status: done
---
## State
Base: 607fddce388b4241fa7f61d4000b2998d214e6e2
Done: both job 0274 pins written in the two test files; each is red for its intended reason, the rest of the suite green; each fixture measured through the real pipeline and re-measured against a scratch minimal fix
Blocked: -
## Work
- read: work/0274-echo-pins.drafter/job.md
- read: work/0274-echo-pins.drafter/log.md (stamped base)
- read: work/0273-search-bounds.reviewer/log.md (findings and the uncovered cases)
- read: DESIGN.md:215-232 (§6 echo sentence), :363-380 and :448 (§7 no_section row)
- read: internal/read/views.go:255-415 (sectionPayload no_section message, forPayload echo, truncateEcho/maxEchoRunes)
- read: internal/cli/search.go:80-150 (flag validation order, invalid --time-range and --query messages)
- read: internal/cli/read_test.go:1-120 (helpers, readBodyPage), :920-1140, :1140-end (the job 0270 --for echo pin idiom)
- read: internal/cli/search_test.go:1-70 (isolate idiom), :221-390, :700-725, :1165-end
- grep: internal/cli/*.go (checkURLFlag, codeInvalidFlag, runCLI/decodeErr/fail), internal/cli/read_test.go (fixtures, --section cases), internal/cli/search_test.go (time-range cases)
- changed: internal/cli/read_test.go - appended TestReadSectionNoSectionEchoBounded and TestReadSectionNoSectionEchoBoundedMultiURL (job 0274 section after the job 0270 pins): 300-rune --section value with MARKER at runes 201-206, exit 3 / 7, first 200 runes echoed, MARKER absent, message <= 280 runes
- changed: internal/cli/search_test.go - appended TestSearchTimeRangeEchoBounded: 300-rune --time-range value with MARKER at runes 201-206, exit 2 invalid_flag, first 200 runes echoed, MARKER absent, message <= 300 runes; comment records that --query %q is the same rule at another call site and is not pinned separately
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 (before drafting) -> green, all packages ok, no gofmt hits
- ran: go build -o /tmp/0274/blip . and served readBodyPage from /tmp/0274/serve.go -> fixture URL printed
- ran: /tmp/0274/blip read --allow-private --section <200 q + MARKER + 94 q> <fixture> -> exit 3, stdout 0 bytes, error.code no_section, message 319 runes, MARKER present, first-200 prefix present (whole 300-rune value echoed, views.go:280)
- ran: the same value over a 5-URL batch of the fixture -> exit 7, 5 entries, each message 319 runes with MARKER present, stdout 1987 bytes
- ran: isolated search (BLIP_SEARXNG_URL/SEARXNG_URL empty, temp XDG_STATE_HOME) search x --time-range <200 z + MARKER + 94 z> --url http://127.0.0.1:1/ -> exit 2, error.code invalid_flag, message 354 runes, MARKER present, first-200 prefix present; the --query variant measured the same at 353 runes (not pinned)
- ran: same search call with no --url -> exit 2 invalid_flag, confirming the flag refusal precedes instance resolution
- ran: go test ./internal/cli/ -count=1 -run 'TestReadSectionNoSectionEchoBounded|TestSearchTimeRangeEchoBounded' -> all three fail with "carries the value past the 200-rune echo: 319/319/354 runes"
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> only the three new cases fail, every other package green, no gofmt hits
- ran: scratch lint (copy at /tmp/0274/check, not the tree): truncated the no_section echo per missing value with a (section truncated at 200 runes) note, and the --time-range echo with a (value truncated at 200 runes) note -> all three new cases pass and the whole gate is green, so the pins are satisfiable by a minimal fix and, as written, survive it
## Notes
- The MARKER sits at runes 201-206, sharper than the reviewer's 251, so an echo that overruns the 200-rune bound at all downstream of rune 206 carries it; message rune bounds are wording slack around the 200-rune echo (219 + note for read, 254 + note for search), measured today at 319 and 354.
- Nothing was relaxed: TestReadSectionNoSectionExit and TestSearchTimeRangeEmpty still pass unchanged.
