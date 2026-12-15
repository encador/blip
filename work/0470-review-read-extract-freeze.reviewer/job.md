---
agent: reviewer
files: []
---

## Why

Tests-only extraction freeze, no implementation. Runner measured `go test
./internal/read -count=1 -json`: 35 failing functions (42 fail events),
276 passing test/subtest events, gofmt/diff check clean. All reds are
explained by old cap charges, key presence, array marker prose or link
clipping. No compile or unrelated failures. Old pipeline measured section
fixture outline weight 132 (excluded from new section cap), asyncio 2052
(22052 old / 20000 new gives 5 kept, 55 omitted), farm 62786 (62787 old / 1
new emits section marker only; 63286 old / 500 new keeps S1..S7), and no
heading weights on the representative links cap fixture. Calibrations
using old cap plus actual outline weight isolate the same cascade.

Settled rules: default full rune budget to existing Markdown/body cascade,
no outline cost; outline only longest whole-entry prefix, entry weight
id/title runes plus chars/level digits; links only longest whole-entry
prefix, weight label+URL runes, never clip or skip. No marker prose for
outline/links. Section lookup retains ID-first, exact-title, document order,
dedup and all-or-nothing missing handling. Selected metadata prefix draws
first with unchanged weights; entries paired with surviving chunks; old
cascade gets rest. Preserve caps around joins, heading and fence atomicity,
and body/section omission markers outside budget, counted by chars. Exact
JSON data keys: default content/chars, outline outline, section sections/
content/chars, links links. Selected arrays `[]` if empty, never null.
Truncated iff selected data cut or omitted. Retire ranking-only cases;
preserve independent outline/model, default, section, links, table, raw
Markdown, fence and cap assertions from mixed cases. No production changes.

The single-file patch is ~225 KB. Review in logical slices (wire shape and
array budgets; default/section caps and fixtures; rank removal, inherited
mixed coverage and unaffected preservation). Use diff offsets or
function-context summaries to navigate; don't assume a truncated tool
read is complete. Log any limits. Supporting CLI tests provide full
per-view key-set assertions and loopback boundary cases.

## Do

Review `03f73fa1627e06bb21362b32e38c1552c8d9d5ee..bec3b864e8171acc83ba938705c8a3898fa44ac7` against the settled rules in this job.

Acceptance (context only): `go test ./internal/read -count=1 (expected Task 1 reds at freeze)`


## Read

- `/tmp/pi-reviewer-0470-ypvnwe_s/diff.patch` - patch
- `internal/read/extract_test.go` - source at review head
- `internal/read/extract.go` - source at review head
- `internal/read/model.go` - source at review head
- `internal/read/views.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
