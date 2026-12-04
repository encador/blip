---
status: done
---
## State
Base: 7e6ad50f0b3996df5b1a70d4a9639a7233e53d08
Done: job 0298's rows added/tightened in the four files: read's views-compose row, instance's down-stdout tightening and three routing byte-identity rows, the header's prose-scoped `instance up` tightening, and search's code-5 §5 row. Lint run on every fixture. Gate: build/vet/gofmt clean; the only failing subtest is `TestSearchHelpContent/exit_5_is_upstream_or_policy`, red on HEAD's "5 problems found". The other new/tightened rows are green at HEAD (0296 already wrote those sentences) and are mutation pins: the lint confirms each reddens when its own sentence is deleted.
Blocked: -
## Work
- read: work/0298-help-content-pins2.drafter/job.md
- read: work/0298-help-content-pins2.drafter/log.md
- read: work/0297-help-content-review.reviewer/log.md (the five findings and the uncovered list this job pins)
- read: work/0296-help-content-texts.writer/job.md, work/0296-help-content-texts.writer/log.md (what the writer placed at the base)
- read: internal/cli/cli_test.go (helpFactCase/runHelpFactCases, helpHeaderText, flagListings, TestHelpHeaderContent)
- read: internal/cli/read_test.go (TestReadHelpContent table and its tail)
- read: internal/cli/instance_test.go (TestInstanceHelpContent table and its tail, routing-adjacent cases)
- read: internal/cli/search_test.go (TestSearchHelpContent, TestInstanceSubcommandWithGlobalsBeforeWord, isolate)
- read: internal/cli/help.go (the header/search/read/instance text as measured; no edits)
- changed: internal/cli/read_test.go - added row "views compose with the cap" to TestReadHelpContent: `(view flags|mutually exclusive)[\s\S]{0,240}--max-chars[\s\S]{0,80}(composes|capping)`, which crosses the view sentence's period but not into the flag listing.
- changed: internal/cli/instance_test.go - replaced the down row's wantAny {"best-effort","best effort","nothing","no output"} with a same-sentence regexp `down[^.]{0,240}best-effort[^.]{0,240}((nothing|no output)[^.]{0,120}stdout|stdout[^.]{0,120}(nothing|no output))`; added `TestInstanceHelpRoutingByteIdentity` (table: `instance --help down` vs `instance down --help`, `instance --help up --url garbage` vs `instance up --help`, `instance --help up` vs `instance up --help`) comparing whole outputs via runHelp, so exit 0 and byte identity are both asserted.
- changed: internal/cli/cli_test.go - tightened the header "what blip is" row: removed the wantAny {"instance up"} (satisfied by the Commands index line) and added regexp `(?i)configured[^.]{0,240}instance up`, which only the prose can satisfy; still header:true.
- changed: internal/cli/search_test.go - added row "exit 5 is upstream or policy" to TestSearchHelpContent after the unchanged "exit codes" row: codes {5}, regexp scoped to the block's code-5 line `exit codes:[^0-9]{0,80}0...4[^0-9]{0,160}5[^0-9]{0,60}(upstream|policy|403|paywall)`, absent "problems found".
- note: the job's "every new/tightened row must fail at its intended reason at HEAD" holds only for the search row. The read composition sentence, the instance "nothing on stdout" clause and the header prose are all present at this base (0296 wrote them), so those rows plus the routing rows measure green; their pin is mutation coverage, verified below. I did not weaken them to force a red.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build ok, vet ok, gofmt clean (no paths); `FAIL github.com/encador/blip/internal/cli`; all other packages ok. `go test ./internal/cli -count=1` failing subtests: exactly `TestSearchHelpContent/exit_5_is_upstream_or_policy` ("the help text does not match ...; measured ... 5 problems found"). Every other help-content, routing and composition subtest passes.
- ran: `go test ./internal/cli -run 'TestHelpHeaderContent|TestReadHelpContent|TestInstanceHelpContent|TestInstanceHelpRoutingByteIdentity|TestSearchHelpContent|TestInstanceSubcommandWithGlobalsBeforeWord' -count=1 -v` -> only TestSearchHelpContent/exit_5_is_upstream_or_policy FAIL; TestHelpHeaderContent/what_blip_is, TestReadHelpContent/views_compose_with_the_cap, TestInstanceHelpContent/down_is_best-effort, all three TestInstanceHelpRoutingByteIdentity rows and TestInstanceSubcommandWithGlobalsBeforeWord/help_before_up PASS.
- ran: `/tmp/blip0298/blip` measured fixtures -> `--help` 6365 B; `read --help` 1715 B; `search --help` 1448 B; `instance --help`, `instance down --help`, `instance up --help`, `instance --help down`, `instance --help up`, `instance --help up --url garbage` all 692 B, md5 5141f6cbf7b11ba0a1ac57238fad74e5 (byte-identical).
- ran: `/tmp/0298-lint` (scratch; flattens the measured outputs exactly as runHelpFactCases does, then applies each new regexp and a sentence-deletion mutation, header delimited at search's usage block as helpHeaderText does) -> read/composition real=true deleted=false; instance/down real=true clause-deleted=false up-sentence-only=false; header/prose real=true prose-deleted=false (Commands index retained and still not enough); search/exit-5 HEAD=false, intended-fix ("5 upstream or policy error: …")=true, problems-found=false. All OK.
