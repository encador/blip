---
status: done
---
## State
Done: `runRead`'s body is implemented in `internal/cli/read.go` and 11 of the 13 named cases are green; the other two fail on a conflict between the frozen CLI fixture and the frozen `internal/read` extraction, not on the CLI. `go build ./...`, `go vet ./...`, `gofmt -l .` clean; `go test ./... -count=1` green everywhere except `internal/cli`'s two cases below.

Blocked: `TestReadSingleSuccessArrayAlways` and `TestReadMultiMixedExit0` assert `content` contains `"## Service"`, but the fixture `readBodyPage` (`internal/cli/read_test.go:37-44`: `<title>Service Page</title>`, first heading `<h2>Service</h2>`) makes go-readability v2.1.3 drop that first heading as a title duplicate, before `internal/read.Extract` ever sees it. The frozen library cannot emit that heading for this fixture, and the CLI may only marshal `Extract`'s `Document` — so the two tests cannot pass without changing `internal/read` or the fixture/test. Question for the architect: which one moves?

Evidence for the conflict (not a CLI bug):
- `codeberg.org/readeck/go-readability/v2@v2.1.3` `parser.go:819-821` removes the first `h1`/`h2` for which `headerDuplicatesTitle` is true; `parser.go:2419-2425` defines that as `textSimilarity(articleTitle, heading) > 0.75`.
- `parser.go:696-717` token similarity: title `"Service Page"` → tokens {service, page}; heading `"Service"` → unique tokens outside the title = {} → distance 0 → similarity 1 → removed.
- A scratch copy of the tree (`/tmp/0059/repo`, debug test since deleted) confirmed directly: same body with `<title>Service Page</title>` yields content without `"## Service"` (`outline` has only `usage`); with `<title>Sample Page</title>` or `<title>Docs</title>` the same body keeps `"## Service"`. So the heading loss is purely the fixture title/first-heading pair.
- `internal/read/extract_test.go:20-34,78` keeps `"## Service"` only because its `simplePage` fixture title is `"Sample Page"` (no token overlap with `"Service"`), which is why the read suite is green.

Why I did not work around it: job 0059 says "Per URL: `Fetch` then `Extract`" and internal/read is frozen; injecting or re-deriving headings in the CLI would fake the document model (`internal/read/slug.go:69-72`: the outline "can never drift from the body it describes") and the job's `## Stop if` names exactly this case.

Everything else the job asked for is implemented and verified; the two failures are the only remaining red in the whole tree.

## Work
- read: `work/0059-read-cli.worker/job.md` — the task.
- read: `internal/cli/read.go` — the stub: flag parsing, `--help`/`--version`/`--url` order and dispatch signature preserved.
- read: `internal/cli/read_test.go` — all 13 cases, payload shapes and exit codes.
- read: `internal/read/fetch.go` — `NewFetcher`, `Fetch`, `FetchResult`, `Error`, code constants.
- read: `internal/read/extract.go` — `Extract`, `defaultMaxChars` (0 = 20000), needs_js/empty classification.
- read: `internal/read/model.go` — `Document` JSON tags (url, final_url, …, sections, links), `CodeNeedsJS`/`CodeEmpty`.
- read: `internal/cli/search.go` — `runSearch` shape: global-URL merge, `failAs`, single-line `json.Marshal` + `\n`.
- read: `internal/cli/cli.go` — `fail`/`failAs`/`errorBody`, exit constants, `checkURLFlag`, read dispatch comment.
- read: `internal/cli/cli_test.go`, `internal/cli/search_test.go` (grep + the pinned `read --help`/`--bogus`/`--url=garbage` cases at 510-545, 700-720), `internal/cli/config_test.go:190` — the M1 pins that must stay green.
- read: `internal/read/slug.go` — `splitSections`/`assemble`/`joinParts`, to prove the first heading is dropped before section assembly.
- read: `internal/read/extract_test.go:20-90` (beyond `## Read`) — to check why the read suite keeps `"## Service"`: its fixture title differs (`Sample Page`), so the library pin does not cover the CLI fixture's title pair. This is what forced the Blocked finding.
- read: `/home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability/v2@v2.1.3/parser.go` (beyond `## Read`) — `headerDuplicatesTitle`/`textSimilarity` at 696-717 and 819-821, 2419-2425, the mechanism that removes the heading.
- changed: `internal/cli/read.go` — replaced the stub body: URL collection (positional, or `-` → one URL per stdin line via `os.Stdin`, trimmed, blank lines skipped; `-`+positional, empty stdin, no URL → invalid_flag), `--max-chars` negative → invalid_flag (0 passes through to Extract's default), one `read.NewFetcher(*allowPrivate, urls...)` per invocation with its error → invalid_flag, `Fetch`→`Extract` per URL, single URL → one-element array on stdout or `failAs` stderr object with the read code/message, multi URL → one array in input order with `{url, error:{code, message}}` failure entries, exit `0`/`7`; new local exit constants 3/4/5/7 and a `readFailure` entry type, no `not_implemented` left in the read path; `cli.go` unchanged (no constant had to move).
- ran: `go build ./...` -> ok.
- ran: `go vet ./...` -> ok.
- ran: `gofmt -l .` -> empty.
- ran: `go test ./internal/cli/ -count=1 -run TestRead -v` -> 11 pass, 2 fail (`TestReadSingleSuccessArrayAlways`, `TestReadMultiMixedExit0`), both on `content` not containing `"## Service"`.
- ran: `go test ./... -count=1` -> `internal/config`, `internal/egress`, `internal/read`, `internal/search`, `internal/state` ok; `internal/cli` FAIL only on the same two cases. No earlier pin regressed.
- ran: scratch copy `/tmp/0059/repo` with a throwaway debug test (deleted after) -> `<title>Service Page</title>` loses `"## Service"`; `"Sample Page"`/`"Docs"` keep it, confirming the cause is the fixture's title/heading pair.
