---
agent: drafter
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

Freeze the public behavior of one raw-line fence rule. New behavior is red on base except the unfenced negative control.

## Do

Measure literal fixtures through the public pipeline before pinning; use existing table/fixture idioms, no source edits. Add default/outline and cap pins to `internal/read/extract_test.go`; add CLI `--for` exit/result pins to `internal/cli/read_test.go`. Split subtests so each baseline can be verified independently. Cases:
1. `text/markdown`, LF and CRLF (in CRLF only, `~~~~` has a trailing tab before CR): lines `## Opening`, blank, `~~~ demo ` + backtick-delimited `sample`, `## Not a section`, blank, `slot[key](fencedtoken)`, `~~~~`, blank, `## Closing`, blank, `Last thing.`, final newline. Default and outline IDs opening/closing only, default retains hidden heading in block; CLI query `fencedtoken` gets block intact in one passage. Do not require normalization of whole CRLF body. Baseline wrong outline (invented `not-a-section`, lost `closing`) and CLI exit 3 `no_match`.
2. `text/plain`, exact LF fixture through `~~~~\n` only. Default/outline only `opening`; CLI query as above returns fenced passage. Base sniffs it but invents second heading and CLI no_match.
3. `text/markdown`, headingless: four backticks + `go`, next line `prefix ` repeated 180 times, then four backticks + ` not a closer`, blank, `slot[key](fencedtoken)`, closer five backticks, final LF. CLI query exit 0, one passage with complete block (including internal blank and both delimiter lines), despite 900-char target. Baseline exit 3 no_match. Separate unfenced paragraph `slot[key](fencedtoken)` is green exit 3 `no_match`.
4. `text/markdown`, first line four spaces (variant leading tab) + three backticks, blank, `Keep this opening paragraph.`, blank, `Tail text ` repeated 30 times, final LF. Default cap 50 keeps literal indented line and opening paragraph, omits tail with one-paragraph marker, empty outline and truncated:true. Base drops prose, marker only. Keep existing atomic real-fence pins unchanged. Assert semantics/contract, not an unspec'd whitespace normalization.

## Read

- `internal/read/extract_test.go`, `internal/cli/read_test.go`: public fixture idioms.
- `work/0308-read-bounds-and-fences.architect/job.md` Task 2: contract details.

## Done when

Record frozen names, measured baseline by subtest (red only for intended mismatch, unfenced green), and commands. Use `/tmp/0315/` if needed. Do not commit.

## Stop if

A literal fixture cannot reach the required behavior or an existing assertion would need rewriting.
