---
status: done
---
## State
Done: `readView` trims every `--section` value once and `--for` once, both
refusals and both selections use the trimmed value; `TestReadSectionPaddedValueTrims`
and `TestReadForBlankRefused` are green, the full read suite and `go test ./...`
are green, and the gate (`go build ./... && go vet ./... && gofmt -l .`) is clean.
Blocked: -
## Work
- read: work/0089-trim-view-values.worker/job.md — the task.
- read: internal/cli/read.go — `readView` and `runRead`, plus the
  `readNamedURLs` trim idiom used as precedent; one file, named in `## Read`.
- read: internal/cli/read_test.go (lines 690–960) — the two frozen cases and
  their green siblings: `TestReadSectionEmptyValueRefused`,
  `TestReadForEmptyQueryRefused`, `TestReadSectionBlankAmongRepeats`,
  `TestReadExclusionWinsOverEmptyValue`, `TestReadSectionRefusalBeforeFetch`.
- changed: internal/cli/read.go — in `readView`, each `--section` value is
  `strings.TrimSpace`d into a fresh `trimmed` slice; the refusal test and the
  `read.View{Sections: …}` selection both read that slice, so a padded value
  selects its trimmed form and a blank one is still refused. `forQuery` is
  trimmed before its emptiness check and the `ViewFor` selection, so `--for`
  blanks are refused like `--for ""`. The exclusion branch stays first, both
  refusals stay before the fetch, and no other behaviour changed.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./internal/cli/ -count=1 -run TestRead -v`
  -> all 40 `TestRead*` cases PASS, including
  `TestReadSectionPaddedValueTrims` and `TestReadForBlankRefused`; build, vet
  and gofmt produced no output.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  -> every package `ok` (cli, config, egress, read, search, state), no build,
  vet or gofmt findings.
