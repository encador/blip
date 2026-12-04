---
agent: reviewer
files: []
---

## Why

The second fix round: the 0303 review's two surviving findings (the `!so`
bang stock SearXNG does not define, and read's omitted `http_error`),
corrected in two help.go lines after job 0304 froze them as red pins.

## Do

Read the patch at `/tmp/0306/diff.patch` (range `214a6aa83e1e818c190eb73a61437a5edced47d7..3727fdaa6571977bb9f480897b03ae77dc8114d0`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Judge the two changed lines only: the `:de !st` example must resolve on a
blip-managed instance (stackoverflow's measured stock shortcut is `st`, and
stackoverflow is in the embedded keep_only - internal/instance/settings.yml);
read's exit-5 line must name http_error, redirect_blocked, unsupported_type
(led by PDFs) and too_large without naming a cause read cannot emit, and the
generalized wording ("refused or unreadable redirect", "size or start-tag
caps") must be true against internal/read/fetch.go and extract.go. Confirm
the diff touches nothing else. Findings that map to already-pinned behaviour
are not findings; composed uncovered cases with exact inputs may be filed,
up to five.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0306/diff.patch` - the patch under review
- `internal/cli/help.go` - changed by the patch
- internal/cli/search_test.go,internal/cli/read_test.go - the contract


## Done when

- both changed lines judged against the code, with evidence
- findings or uncovered cases filed in the log, or none
