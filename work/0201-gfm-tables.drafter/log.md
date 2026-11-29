---
status: done
---
## State
Base: dc12761d33a6e9e0bb8035bd665fe2723821f11f
Done: five cases written in `internal/read/extract_test.go`, each pinned from a measured run; freeze reported (1,2,3,5 red for their intended reasons, 4 green, rest of the package and every other package green, build/vet/gofmt clean)
Blocked: -
## Work
- read: `work/0201-gfm-tables.drafter/job.md`, `work/0201-gfm-tables.drafter/log.md`
- read: `internal/read/extract_test.go` (idiom, `pageResult`, `forView`, existing --for and content pins), `internal/read/extract.go` (`buildExtraction`, `articleMarkdown`, thresholds), `internal/read/rank.go` (`passageRunes` 900, `packParagraphs`, `splitParagraphs`), `internal/read/views.go` (`ExtractView`, `forPayload`)
- read: `work/0173-m8-defects.architect/job.md` (task 4 section, the contract), `DESIGN.md` (grep "table": §7 extraction notes line 284), `DECISIONS.md` (2026-11-27 rows, row 41 the table decision), `go.mod`, `AGENTS.md`
- read: module sources to measure rather than assume: `go-readability/v2@v2.1.3/parser.go` (scoring, `markDataTables`, sibling append), `html-to-markdown/v2@v2.5.2/plugin/table/{table,1_select,2_collect,3_render}.go`, `html-to-markdown/v2@v2.5.2/convert.go`, `converter/{converter,plugin}.go`
- changed: `internal/read/extract_test.go` - appended the 0201 block: five fixtures (`tableLayoutPage`, `tableLongRowsPage`, `tableDataPage`, `tableProsePage`, `tablePipePage`), four helpers (`tableContentLines`, `tableContentLine`, `isTableDelimiterRow`, `unescapedPipes`), and the five cases; no source file touched
- ran: scratch measurement through the real pipeline (temporary test funcs in the same file, removed before the draft landed):
  - `read.Extract` today, layout fixture -> `chars=492`, 4 lines, table one 264-rune line `"Invoice 1001settled on the first working day of the monththe annual support contract in full Invoice 1002..."`, no pipe, no `<table`
  - `read.Extract` today, longRows fixture -> `chars=1600`, table one 1399-rune line
  - `forView` today, longRows + `widget` -> 3 passages of 1411, 89, 119 runes (the whole table is one 1411-rune passage, over the 900 cap)
  - `read.Extract` today, data fixture -> `chars=348`, table one 145-rune line `"LanguageParadigmReleased Gocompiled and concurrent2009..."`, no delimiter row
  - `read.Extract` today, prose fixture -> `chars=249`, exactly the pinned string
  - `read.Extract` today, pipe fixture -> `chars=330`, table one 126-rune line `"form rawchoose alpha | betathe raw bar sits in the cell text form entitychoose gamma | deltathe entity decodes to the same bar"`
  - post-fix shape measured by running the same readability article through the stock converter with `base` + `commonmark` + `table` at `CellPaddingBehaviorMinimal` (the writer's specified registration; `html2md.ConvertNode` cannot take plugins per call, so the writer must build that converter):
    - layout -> 547 runes, 5 table lines, rows `| Invoice 1001 | settled on the first working day of the month | the annual support contract in full |` etc.
    - longRows -> 1705 runes, 10 table lines (empty header, delimiter `|---|---|---|`, eight 184-rune rows); row packing simulation -> 2 passages of 884 and 817 runes, all eight rows whole
    - data -> 412 runes, 6 table lines: `| Language | Paradigm | Released |`, `|---|---|---|`, four body rows
    - prose -> byte-identical to today (249 runes)
    - pipe -> 377 runes, 4 table lines, each bar escaped: `| form raw | choose alpha \| beta | the raw bar sits in the cell text |`, `| form entity | choose gamma \| delta | the entity decodes to the same bar |`
- ran: fixture-lint traps measured, not assumed:
  - page-title trap: a heading similar to the title is lost (`<h2>Queue</h2>` under title "Ticket Queue Shapes" vanished; `<h2>Build</h2>` under "Build Notes" vanished). Fixtures renamed: heading `Entries` under "Ticket Queue Shapes", `Build` under "Release Notes".
  - table trap: readability renames `<table>` to `<div>` when the table is only a sibling of the top candidate - measured at four short comma-less rows the article keeps the rows but loses the table element, so the plugin can never fire. The longRows fixture gives its cells commas so readability keeps `<table>` (measured: table preserved, heading and prose kept); this is recorded on the fixture.
  - empty header row: the stock plugin promotes nothing for a `<th>`-less table, it emits an empty header row plus the delimiter row (measured `|  |  |  |` / `|---|---|---|`), so case 1 asserts four-or-more table lines and per-row lines rather than a row count.
- ran: `go test ./internal/read/ -run 'TestExtractTable' -v` -> five cases, the four freeze pins red for their intended reason and the regression guard green:
  - `TestExtractTableMultiline` FAIL: "carries 0 GFM table lines, want one per row plus the delimiter row: today the layout table collapses to one line"
  - `TestExtractTableForRowsChunked` FAIL: "passage 0 is 1411 runes, want it packed under the 900-rune passage cap: today the whole table is one split unit"
  - `TestExtractTableGFM` FAIL: "carries 0 GFM table lines, want the stock six: header row, delimiter row and four body rows"
  - `TestExtractTableNoTableProseUnchanged` PASS (the 249-rune pinned prose-and-code content is unchanged)
  - `TestExtractTableEscapedPipeRow` FAIL: "carries 0 GFM table lines, want the stock four: empty header row, delimiter row and the two rows"
- ran: `go test ./internal/read/ -count=1 -v -run '^Test'` -> 191 pass, the same 4 fail; no other failure in the package
- ran: `go build ./... && go vet ./... && gofmt -l .` -> build ok, vet ok, no gofmt hit
- ran: `go test ./... -count=1` -> `internal/cli`, `config`, `egress`, `instance`, `runtime`, `search`, `state` ok; `internal/read` FAIL on exactly the four intended freeze cases
- ran: no git command of any kind
