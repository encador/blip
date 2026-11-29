---
status: done
---
## State
Range: 25f79d1ba15c3186e62550dcc13e7233422f950d..d75b48cc4066fb622ef8980f7933cd8c7a469a0f
Blocked: -
## Work
- read: /tmp/0273/diff.patch
- read: work/0273-search-bounds.reviewer/job.md
- read: work/0221-m9-bounded-truths.architect/job.md (task 6 contract text; DESIGN.md itself not opened, barred by reviewer rules)
- read: internal/search/search.go, internal/search/sanitise.go, internal/search/bangs.go
- read: internal/search/search_test.go (lines 1-1495 and 1495-end)
- read: internal/cli/search.go, internal/cli/search_test.go (lines 195-220, 421-555, 679-706, 1120-end)
- read: internal/cli/read_test.go (lines 1735-end)
- read: internal/read/views.go (lines 255-305, 340-410)
- grep: internal/cli/read.go, internal/read/*.go (echo sites; no other file opened)
## Findings
- internal/read/views.go:280 - the no_section error echoes every unmatched --section argument untruncated ("no section named " + %q per arg); the 200-rune echo rule the contract applies to any caller-input echo covers only no_match (views.go:350), so a 300-rune --section reaches error.message whole, repeated per URL in a batch
- internal/cli/search.go:115 and :123 - `invalid --time-range %q` and `invalid --query %q` echo the caller's flag value untruncated to stderr; the contract's any-caller-echo truncation is not applied in this touched file
- internal/search/search.go:183 - any body-read error after a 2xx, including the 30 s client timeout or caller-ctx cancel mid-body, becomes invalid_response ("body could not be read", exit 5); the KindUnreachable doc at search.go:54-55 says a timed-out call is unreachable, so a stalled instance is reported as an unusable response instead of exit 4
- internal/cli/search.go:238 - unknown-bang warnings are uncapped: one stderr line per unique token in env.UnknownBangs (bangs.go:10-20), derived from the instance's echoed query (search.go:204) and bounded only by the 8 MiB body; the 10-entry cap at cli/search.go:241-251 covers unresponsive entries only (contract names only those; runner to triage scope)
## Uncovered
- read: `read --allow-private --section <S*250 + "MARKER" + S*44> <URL>` over a fixture page (readPage(t, readBodyPage)), and the same over a 5-URL batch; expect each error.message to carry the first 200 runes of the argument, not contain "MARKER", and stay near 200 runes plus wording; actual: the full 300-rune argument in every entry
- search: `search x --time-range <Z*250 + "MARKER"> --url <fake>` (after isolate), and the `--query <Z*250 + "MARKER">` variant; expect exit 2 invalid_flag, stderr message without "MARKER" and carrying at most 200 runes of the value; actual: the full value echoed
