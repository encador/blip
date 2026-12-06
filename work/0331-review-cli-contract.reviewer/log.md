---
status: done
---
## State
Range: 9ab69bc9fee735db69ecfbe0494224cf3a358241..7f9c409a79ef199a83e64279a0ee9d93051dc979
Blocked: -
## Work
- read: /tmp/0327/pi-reviewer-0331-7xwr7l4o/diff.patch
- read: internal/cli/cli.go
- read: internal/cli/help.go
- read: internal/cli/cli_test.go (full, in three reads; includes helpGoldenRead and the help-routing pins)
- read: internal/cli/read_test.go (full, in two reads; includes TestReadLinksViewPayloadBounded, TestReadOutlineMaxCharsZeroIsDefault, TestReadViewMaxCharsComposes)
- read: internal/cli/search_test.go (first 1384 of 1697 lines; the remainder was not opened)
- limitation: the leaf runners (runSearch, runRead, runDoctor, runInstance) and internal/read are not in the read list and the patch does not touch them. The leaf `--version` rows are judged from the frozen tests only.
- limitation: the budget claims in helpRead (per-URL, shared with arrays, notice-only overshoot) are judged against the help text and the job's measured numbers. internal/read was not opened, so the budget implementation is unverified.
- limitation: search_test.go lines 1385-1697 were not read. They were not needed for any hunk: the patch leaves search.go and its flagset untouched.
## Findings
- internal/cli/help.go:helpRead "Bounding output" (`Bound every call with --max-chars; ... one array is the whole output`) - with the budget now per URL, a multi-URL call can emit up to N x --max-chars, so the line's claim that --max-chars bounds the call is false for N > 1. The line is frozen by helpGoldenRead in cli_test.go, so the spec directed it; the runner should weigh it against that freeze.
- internal/cli/help.go:helpRead views paragraph ("omission notices ... can put output over it") vs the measured budget - the job's measured cap-5 loopback read keeps a 12-char outline entry and reports `truncated:true`, so an in-array entry overshoots the budget with no notice involved. The help names only notices as an overshoot source. Same first-entry-over-cap condition: cap 1 on the 5000-heading fixture (read_test.go TestReadLinksViewPayloadBounded) drops every 7-11-rune entry. Either the floor is intended and undocumented, or the budget is not applied to arrays uniformly. Evidence is the measured numbers only; internal/read was not opened.
## Uncovered
- `typo --help --version` (unknown-word branch): exit 2, invalid_flag naming --version, stdout empty, no help text. Parse error precedes help in runUnknownCommand. The pins cover only the instance and search analogues.
- `instance typo -- --version`: exit 2, unknown_command, message "instance typo" (no --version), stdout empty. The instance branch's pre-parse terminator path is unpinned; only top-level `typo -- --version` is.
- `instance -- --version`: exit 2, unknown_command, message names "instance --version" (the literal after `--`), not invalid_flag. Unpinned.
- `instance --help up --version`: exit 0, stdout byte-identical to `instance --help`; a post-word --version under help-before-subcommand routing is never parsed. The pins cover `instance --help up` without the trailing flag.
- `read --max-chars 60 <pageA> <pageB>` with both pages over 60 runes: each entry is truncated against its own budget with its own notice, so total output is about 2 x budget. No test combines --max-chars with more than one URL.
