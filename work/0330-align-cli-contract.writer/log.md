---
status: done
---
## State
Base: b104492526886ce440a60cd06c4a7c3118c53d13
Done: version registrations/branches removed from the three post-word parses in `Run` and `runUnknownCommand`; stale comments updated; `helpRead` flag line and cap clause matched to the frozen `helpGoldenRead`; project gate green; built-CLI version table and loopback read control reproduced the measured baseline.
Blocked: -
## Work
- read: work/0330-align-cli-contract.writer/job.md - the job.
- read: work/0326-cli-contract-cleanup.architect/job.md - task 1's exact contract and acceptance table.
- read: internal/cli/cli.go - the three parses to change.
- read: internal/cli/help.go - `helpRead` to align with the golden.
- read: internal/cli/cli_test.go (TestVersionAfterCommandWordIsAnUnknownFlag, TestHelpUntouchedRegionsStayByteForByte and helpGoldenRead) - the frozen expectations the change must meet.
- read: internal/cli/read_test.go (TestReadHelpContent) - the pinned budget/omission facts.
- read: internal/cli/search_test.go (TestInstanceSubcommandWithGlobalsBeforeWord, TestInstanceBranchLocks) - the two frozen legacy inversions and their surrounding controls.
- changed: internal/cli/cli.go - dropped the `--version` registration and branch from the instance pre-subcommand parse, the instance fallback parse and `runUnknownCommand`, so a post-word `--version` (including `=false`) is an unknown flag from the same parse; comments now say version is top-level only while help/parse-first ordering, help routing, `--` semantics and last-wins `--url` stay untouched.
- changed: internal/cli/help.go - `--max-chars` line states a character budget per URL; the views clause says the budget is shared by content and the view's arrays and that omission notices do not count and can push output over it; `helpRead`'s summary comment updated to match.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build and vet clean, no gofmt hits, all packages ok (cli 0.210s, instance 16.030s).
- ran: fresh `go build -o /tmp/0327/blip .`, then the 21 version/help/URL acceptance arguments with HOME/XDG dirs in `/tmp/0327` and no SearXNG -> every row matched the contract's table: 15 exit-2 `invalid_flag` naming `--version` (five leaf controls included), `typo -- --version` exit 2 `unknown_command` naming `typo --version`, both top-level `--version` rows exit 0 with the three build lines and empty stderr, the three help rows exit 0 with section/composed bytes and empty stderr, and the two last-wins URL rows exit 2 `unknown_command`/`invalid_flag` as specified.
- ran: loopback control (python http.server on 127.0.0.1:18732, `text/markdown; charset=utf-8`, body `# K\n\n    ```\n`) with `blip read --allow-private --max-chars 5 <url>` single and repeated -> exit 0, empty stderr, one/two identical entries: outline `[{"id":"k","level":1,"title":"K","chars":12}]`, empty sections/links, `truncated:true`, `chars:32`, content `"… 1 sections omitted (12 chars)\n"` — the measured baseline, unchanged by the help fix.
- ran: `blip read --help` vs its section in `blip --help` -> byte-identical (section is a verbatim substring of the document).
