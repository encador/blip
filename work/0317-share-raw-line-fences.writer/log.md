---
status: done
---
## State
Base: 0692d8f38a80ec907046cecbb54eab7e40500a25
Done: Shared raw-line fence opener/closer in extract.go is now used by all six named consumers (markdownSniff, splitSections, splitParagraphs, rankingText, capBlocks, hasFence/capCutOne); frozen raw-line-fence tests and the full project gate are green.
Blocked: -
## Work
- read: work/0317-share-raw-line-fences.writer/job.md - the task, scope and acceptance.
- read: work/0317-share-raw-line-fences.writer/log.md - the stamped Base and log skeleton.
- read: internal/read/extract.go - markdownSniff, fenceLine/fenceClose, plainBody, the surrounding extraction flow.
- read: internal/read/slug.go - splitSections, splitFenceStart/splitFenceEnds, capCascade, capCutOne, capBlocks, hasFence/capFenceStart/capFenceEnd, budget math.
- read: internal/read/rank.go - splitParagraphs/fenceStart/fenceEnds, rankingText, stripDestinations, passage packing.
- read: work/0308-read-bounds-and-fences.architect/job.md (Task 2) - the named opener/closer rule and the four case literals, as the job's Read names it.
- read: internal/cli/read_test.go lines ~2090-2203 - the frozen --for cases and their fixture helper; opened the helper because the case fixtures define the exact closer/tab/CRLF shapes.
- read: internal/read/extract_test.go lines ~7890-8056 - the three frozen read cases and fixture helpers; beyond the frozen block I opened ~5200 (plainIndentedCloserBody), ~7210 (indentMarkdownBody/leadMarkdownBody), ~7335 (crlfFenceBody), ~3005-3200 (oversize and four-backtick atomic-fence caps), ~3435 (hard-broken-lines cap), ~4975 (span-not-fence sniff), ~6420-6530 (--for fence atomicity and pipe rows). Reason: changing cap/packing trimming and fence classification can move pins in those existing tests, so they were read before the shared rule was written rather than discovered later by a red suite.
- changed: internal/read/extract.go - removed fenceLine and the indent-stripped fenceClose; added fenceIndent (0-3 ASCII spaces, no leading tab), fenceOpen (3+ identical backticks/tildes, backtick info disqualifies only a backtick fence) and fenceClose (same indent, run >= opener, only spaces/tabs, exactly one trailing CR ignored for the test); markdownSniff now drives those on the raw line.
- changed: internal/read/slug.go - splitSections now uses fenceOpen/fenceClose on the raw line (tilde info with backticks opens, CRLF/tab closer closes); deleted splitFenceStart/splitFenceEnds, capFenceStart/capFenceEnd; capBlocks classifies raw lines and keeps block leading indentation (TrimRight edge only) so hasFence cannot see a four-space marker as a fence; hasFence uses fenceOpen on stored lines.
- changed: internal/read/rank.go - deleted fenceStart/fenceEnds; splitParagraphs and rankingText track mark+run with fenceOpen/fenceClose on raw lines; splitParagraphs blocks keep leading indentation (TrimRight edge only) so rankingText cannot be fooled by a trimmed indented marker. Table-row, ATX, inline-code and destination-strip rules untouched.
- ran: grep -rn "splitFence|capFence|fenceLine|fenceStart|fenceEnds" internal/ -> only a stale comment mention in the frozen extract_test.go; no competing fence recognizer remains in the three source files. `plainBody` still has its own ``` / ~~~ prefix skip, preserved on purpose (needs_js heuristic, not one of the six views).
- ran: gofmt -l internal/read/ -> no output.
- ran: go test ./internal/read/ ./internal/cli/ -run 'RawLineFence' -count=1 -> ok internal/read, ok internal/cli (all 12 intended reds now green).
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, gofmt printed nothing, every package ok (cli, config, egress, instance, read, runtime, search, state); no failures.
- ran: no git command was used; no test, plan document or path outside files: was edited.
