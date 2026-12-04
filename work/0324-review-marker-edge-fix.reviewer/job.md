---
agent: reviewer
files: []
---

## Why

Review the two-pin marker trim fix only. Fence recognition stays on raw lines: 0–3 ASCII spaces with no tab, 3+ same marks, no later backtick in backtick info only, same mark/adequate run/valid indent/only trailing spaces or tabs for closer, ignore one terminal CR for classification. Preserve raw delimiter bytes in retained fences, indentation on retained indented marker lines even when rune-cut, and ordinary first prose line trim when a later marker is present. No change to ATX, inline spans outside that correction, cap decisions unrelated to fences or GFM pipe-row treatment. Do not require normalization of valid CRLF closers. `markerShape` decides only whether left trim could change a delimiter-shaped prefix; only shared `fenceOpen`/`fenceClose` set fence state. Raw block length and cap rules otherwise unchanged.

Measured at prior head: ranked `    Keep this opening paragraph.\n    ` + three backticks + blank/tail incorrectly gained leading prose indent, while a four-space line-start triple-backtick inline span at cap 15 lost indent and emitted an apparent opener. Two pins capture those distinct cases and are now green along with prior fence/ATX/trim pins and the full format-gated project run. Use actionable findings confined to this fix and applicable settled rules.

## Do

Review `1c97b7fc70a45214064692240dbeaf4b521dbc27..cdc3a01e78b962f69003693587159ebf82e2b71c` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0324-bazlsw4k/diff.patch` - patch
- `internal/read/extract.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/read/rank.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
