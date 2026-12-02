---
status: done
---
## State
Range: ce221d9da26eca6db190e669cde5239910308bd5..7e6ad50f0b3996df5b1a70d4a9639a7233e53d08
Blocked: DESIGN.md §3/§5 not opened: the addendum excludes DESIGN.md though the job's Read list names it; exit-code semantics judged from the header's own table and the 0287 task 2 list.
## Work
- read: /tmp/0297/diff.patch
- read: work/0297-help-content-review.reviewer/job.md
- read: work/0297-help-content-review.reviewer/log.md
- read: work/0287-agent-help.architect/job.md (lines 100-280, task 2 and Read/Done/Stop sections)
- read: internal/cli/cli.go (lines 100-210, instance branch)
- read: internal/cli/cli_test.go (lines 220-280, runHelp, usageBlock, wantSectionUsage)
- grep: internal/cli/help.go (line numbers for cited text)
- grep: internal/cli/*_test.go (existing pins: exit 2 cases, `--help` routing spellings)
## Findings
- internal/cli/help.go:106 - search's exit 5 is "problems found" (doctor's wording), but the header table (help.go:65) defines 5 as "upstream or policy error" and instance (help.go:199) defines 5 as "state mismatch"; one code carries three meanings. The frozen search exit row (search_test.go:1409) checks only that the number appears.
- internal/cli/help.go:173 (doctor) and help.go:199 (instance) - the exit lists omit 2, yet both commands exit 2 on bad flags (doctor_test.go:433-447 "exit 2, invalid_flag"; instance_test.go:434 `instance down --bogus` exit 2) and the header defines 2 as "bad flag or value". The patch follows the contract's 0/4/5 list literally; that list is what contradicts the existing pins, and doctor_test.go:1634 and instance_test.go:922 pin 0/4/5, so they stay green.
- internal/cli/instance_test.go:909-913 - the "down is best-effort" row's wantAny group {"best-effort","best effort","nothing","no output"} is satisfied by "best-effort" alone, and "stdout" by up's sentence. Deleting "and nothing is printed on stdout" (help.go:190) leaves the row green, so the contract's "down prints nothing on stdout" is unpinned.
- internal/cli/cli_test.go:833 ("what blip is" row) - the wantAny group {"instance up"} matches the pre-existing command index line (help.go:32), not the new prose. The contract's "configured or blip instance up" fact (help.go:35-37) can be deleted without reddening the row.
- internal/cli/help.go:128 - `--allow-private` lost "(shared-address, benchmarking, reserved and multicast ranges)" from the existing read text (removed in the diff); no frozen row pins it (read_test.go:1967 checks only the marker). An agent can no longer learn which non-public ranges the flag permits.
## Uncovered
- `blip read --help`: delete the sentence "--max-chars composes with each of them, capping the whole output of every view." from the read views paragraph. Expected: a row reddens. The read "flags" row (read_test.go:1967) checks only the flag markers, "mutually exclusive" and the two wantAny groups, so the composition with the cap the contract names is unpinned.
- `blip instance --help down` and `blip instance --help up --url garbage`: expected exit 0 and output byte-identical to `blip instance down --help`. The existing routing pin (search_test.go:977-990) covers only `instance --help up` with no --url, and no test covers `--help down` before the word; the new branch at cli.go:145-150 is unpinned for both.
- `blip instance --help up` against `blip instance up --help`: expected byte-identical output. The frozen case (search_test.go:977-990) asserts only the usage block and the absence of "Commands:", so a section missing its flags or down text passes.
- For each of search, read, doctor and instance: run `<cmd> --bogus` (exit 2 invalid_flag per doctor_test.go:447 and instance_test.go:434), then assert the section's "Exit codes:" block names 2. The doctor and instance rows pin 0/4/5 only, so the omission in the second finding passes all frozen cases.
