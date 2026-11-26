---
status: done
---
## State
Base: 541a18fb68c1185ef3df04ee59c939e29c000542
Done: Preflight's doc comment now claims only the results-key rules; the gate (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`) is green and no code line changed.
Blocked: -
## Work
- read: work/0121-preflight-doc-scope.writer/job.md
- read: work/0121-preflight-doc-scope.writer/log.md (scaffold)
- read: internal/search/instance.go (lines 195-249 before the edit; lines 232-253 after it)
- read: internal/search/search.go (lines 100-229: `Do`, `rawEnvelope`, `rawResult`, `resultsValue` — to place the mirrored and unmirrored steps precisely)
- read: work/0120-preflight-entry-shape-fix-review.reviewer/log.md (the finding: header sentence overstates, results step accurate)
- changed: internal/search/instance.go — replaced the general sentence's "a 2xx body unusable as a search response is KindUnreachable" with "a 2xx body that fails the results-key checks below is KindUnreachable", and reflowed the following sentences so usability is stated as "search.Do's results steps verbatim, and nothing else", with an explicit "That narrower scope is deliberate: search.Do's rawEnvelope decode ... is not mirrored here, so such a body passes the preflight". Results-step claims, the 403/HTTP/transport clauses and every code line are untouched.
- decided: kept the em-dash/parenthetical idiom already in the comment and in `rawEnvelope`'s doc rather than adding a new paragraph or a bulleted list — job asks for the file's existing comment idiom and no restructuring.
- decided: named `rawEnvelope` as the contrast in the comment because that is the step that actually differs (the finding's own wording); `query` is cited alongside `unresponsive_engines` since both live in that struct's decode.
- decided: logged under `## Work` rather than a separate `## Decisions` heading — the scaffold log.md has no such heading and the writer instructions make `## State` and `## Work` the whole log.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, `gofmt -l` printed nothing, every package `ok` / `[no test files]` (cli 0.047s, config 0.003s, egress 0.004s, read 0.060s, search 1.558s, state 0.003s)
- verified comment-only by re-reading internal/search/instance.go:234-252: every changed line begins with `//`; `func Preflight` and its body start unchanged at line 249. No test file, no other file touched. No git command run.
