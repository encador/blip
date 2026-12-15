---
status: done
---
## State
Base: 4c205554bcde11a5996ff67868e5db0e096ca245
Done: Implemented focused read views, removed ranking and --for, updated read help and JSON data-key presence; `task check` is green with only allowlisted sources and this log changed.
Blocked: -
## Work
- read: work/0471-implement-focused-read-views.writer/job.md
- read: work/0465-read-views-and-redirects.architect/job.md
- read: work/0471-implement-focused-read-views.writer/log.md
- read: internal/read/model.go
- read: internal/read/views.go
- read: internal/read/rank.go
- read: internal/read/slug.go
- read: internal/read/extract.go
- read: internal/cli/read.go
- read: internal/cli/help.go
- read: internal/cli/read_test.go
- read: internal/read/extract_test.go
- read: internal/cli/cli_test.go - beyond the named frozen tests, to verify composed-help verbatim and shared help facts
- read: go.mod, Taskfile.yml - to confirm toolchain version and the `task check` stages
- changed: internal/read/model.go - added optional embedded content/chars data, `omitzero` array selection, and removed `CodeNoMatch`
- changed: internal/read/views.go - removed `ViewFor`/`--for` ranking and outline competition; default uses full body budget, outline/links are whole-prefix array-only views, section draws selected metadata then paired body chunks with body markers before metadata markers
- changed: internal/read/rank.go - deleted ranking/passage-only code including BM25 and `--for` chunking
- changed: internal/read/slug.go - moved `firstLine` intact for `splitHeadingLine` and removed stale passage/`--for` comments
- changed: internal/read/extract.go - updated default budget documentation and reduced `document` to the common metadata shell
- changed: internal/cli/read.go - removed `--for`/`ForQuery`/`no_match`, kept the three-view exclusion and exit mapping
- changed: internal/cli/help.go - removed ranking/`--for` help, documented the three view selections, exact data keys, array/absence rules, rune budget/prefix rules, truncation and chars; left redirect text untouched
- ran: `go test ./internal/read ./internal/cli -count=1` -> ok both packages
- ran: `task check` -> build, vet, gofmt and uncached tests green
