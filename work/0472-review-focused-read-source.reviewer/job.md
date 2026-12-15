---
agent: reviewer
files: []
---

## Why

Source-only implementation after separately reviewed CLI/extract freezes.
Runner `task check` green: build, silent vet/formatter, uncached tests in
read, cli, egress, search. Diff check clean. Both exact frozen suites
unchanged (old source had 22 CLI and 35 extraction reds). Runtime smoke
will be run on the reviewed artifact separately.

Remove `--for`/ViewFor/ForQuery/ranking/no_match with no compatibility path;
normal unknown flag exit 2 and no network, including `--for=query`. Read
help text appears verbatim in composed help and must describe selected
keys and budget. Only three views are exclusive, false booleans select
nothing, sections repeat/match ID first then exact title and use doc order,
dedup, all-or-nothing missing errors. Existing metadata/failure/routing and
stream/exit semantics stay. Success keys exactly common metadata plus
default content/chars, outline outline, section sections/content/chars, or
links links. Selected arrays are `[]` when empty, no inapplicable keys.
Existing 20000 default/0 alias and per-URL rune budget. Default spends all
on old body cascade; section metadata prefix draws first with old entry
weights, entries paired with remaining chunks including first cut chunk;
keep body markers before section-entry omission marker and count rune chars
including markers outside cap. Outline/link prefixes use whole entries,
no marker prose, truncated iff cap cut/omitted data; first link too heavy
means `[]`, never clip or skip; rune weight is text plus URL. Keep extraction
filters, default/section headings/fences, and the moved `firstLine` behavior.
No Task 2 changes, no redesign of fetch or redirects.

## Do

Review `4c205554bcde11a5996ff67868e5db0e096ca245..dab996b4e5b8794cae02d5b76ce3f2802d4a8468` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0472-8jh_jsu3/diff.patch` - patch
- `internal/cli/help.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/read/extract.go` - source at review head
- `internal/read/model.go` - source at review head
- `internal/read/rank.go` - deleted at review head; use the patch
- `internal/read/slug.go` - source at review head
- `internal/read/views.go` - source at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/read/extract_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
