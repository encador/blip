---
status: done
---
## State
Done: all four view flags wired on `runRead` (`--outline`, repeatable `--section`, `--for`, `--links`), pairwise mutual exclusion with exit 2 `invalid_flag` naming both flags, `--for ""` refused, `read.ExtractView` replacing `read.Extract` with `no_section`/`no_match` mapped to exit 3 (single) and to the per-URL error entry with exit 7 when nothing produced content, read's `--help` listing the flags and their exclusion. All 12 frozen M4 cases green, the whole `internal/cli` suite green, full gate clean.
Blocked: -

## Work
- read: `work/0085-read-views-cli.worker/job.md` — the task.
- read: `internal/cli/read.go` — `runRead`, `readNamedURLs`, `readOne`, `readExitCode`, `readFailure`; the file to change.
- read: `internal/cli/read_test.go` — the 12 frozen M4 cases and the M3 pins around them (the contract).
- read: `internal/read/views.go` — `View`, `ViewKind`, `ExtractView`, and the per-view payload/cap rules the flags must ride.
- read: `internal/read/model.go` — `Document` shape, `CodeNoSection`, `CodeNoMatch`.
- read: `internal/cli/cli.go` — dispatch, `fail`/`failAs`, `usageText`; needed to see what `runRead`'s `--help` printed and whether cli.go had to change (it did not).
- read: `DESIGN.md` §7 (lines 196–325) — the flag table, mutual exclusion, cap composition, view payload block, failure taxonomy exits.
- read: `internal/cli/cli_test.go` lines 40–110 and `internal/cli/search_test.go` lines 470–540 — beyond `## Read`, forced by a full-suite failure: `TestGlobalsAfterCommandWord/read --help` pins that read's help contains the word "Commands", so read's usage text had to compose the global command list rather than replace it.
- changed: `internal/cli/read.go` — added the four flags to `runRead` (`--outline` bool, `--section` `pflag.StringArray`, `--for` string, `--links` bool); new `readView` builds the `read.View`, refuses any two set flags with `the view flags --x and --y cannot be combined` and an empty `--for` with `invalid --for: …`; `readOne` now calls `read.ExtractView` with the view; `readExitCode` maps `CodeNoSection`/`CodeNoMatch` to exit 3; new `readUsageText` (global `usageText` plus read's flags and the mutual-exclusion note) printed on `--help`, keeping it text.
- changed: `internal/cli/cli.go` — not touched; the existing dispatch already calls `runRead` and the new flags live entirely in its own flagset.
- ran: `go test ./internal/cli -run 'TestRead' -count=1` before the change -> the 11 expected failures, all `unknown flag: --outline|--links|--for` (exit 2 want 0/3) plus the exclusion case seeing `message "unknown flag: --outline", want both flags named`; `TestReadForEmptyQueryRefused` passed already, as the job said.
- ran: `go test ./internal/cli -run 'TestRead' -count=1` after the change -> ok.
- ran: `go test ./internal/cli -run 'TestReadOutlineView|TestReadLinksView|TestReadSectionView|TestReadSectionRepeatable|TestReadForView|TestReadViewFlagsMutuallyExclusive|TestReadSectionNoSectionExit|TestReadForNoMatchExit|TestReadForEmptyQueryRefused|TestReadViewMultiMixedExit0|TestReadViewMultiAllFailedExit7|TestReadViewMaxCharsComposes' -v -count=1` -> all 12 PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> first attempt failed one pre-existing pin (`TestGlobalsAfterCommandWord/read --help`: my standalone usage text no longer contained "Commands"); after composing `readUsageText` from `usageText`, the gate is clean: build and vet silent, `gofmt -l .` no output, every package `ok`/`[no test files]`.
- ran: `go run . read --help` -> Usage/Commands/Global flags plus the Read flags block and the mutual-exclusion sentence, all text.
