---
agent: tester
runner: 0466
files: []
---

## Why

Independent runtime evidence for focused `read` views (M26 Task 1). The
artifact from 958061e (source reviewed at dab996b, only records changed
between them) has SHA256
`63685cc4b6cf8d3a6183cd28ebb7c9ca8cfc2552cd201aab75e47de570f4cb38`.
Verify identity. Success data keys are exactly default `content,chars`;
outline `outline`; section `sections,content,chars`; links `links`. Common
keys on a direct read: `url,final_url,title,published,modified,lang,
content_type,extraction,needs_js,truncated,proxy_rotations` (no proxy_url).
Selected empty arrays are `[]`. Each URL gets its own rune budget; never
clip/skip ahead on links. Outline/links have no marker prose; both use
truncated iff cap omitted selected data. Section metadata draws before
selected Markdown; default body gets the full cap. Ranking is removed.

## Do

Exercise only the artifact, no source, diffs, tests, or worker logs. Run
on a disposable HTTP fixture bound to 127.0.0.1 only, with fresh readiness
state per launch, synthetic documents, and request counts by path. Use
fresh scratch under `/tmp/0466/0473-tester` (the script's scratch is also
fresh). No live sites, external services or user proxy inputs; unset proxy
environment variables. All fetching commands explicitly include
`--allow-private --no-proxy`. Bound every CLI call by `timeout --foreground 5s`
and the controlled fixture/run by five minutes. Clean up the fixture.

- Build a heading-heavy HTML page with a short leading section, a later
  short target, and a retained main-content link. Measure a full outline
  first; pick a cap below its aggregate weight, enough for a leading body
  section, target metadata+body, and at least a whole link. Test all four
  views and report exact decoded key sets, representative values (including
  usable Markdown/whole link and section IDs) and truncation flags. Check
  false outline with links on the same heading-heavy page for equality to
  links alone, and `0` versus omitted cap for section and links.
- Test empty or exhausted arrays: headingless text/markdown outline or
  no-links control, outline and links at 1 rune with actual entries, and
  selected sections at 1 rune. Check `[]` rather than missing/null and true
  versus false omission as applicable. Include a capped two-success batch
  of identical heading-heavy documents at distinct paths to show a fresh
  budget per URL.
- Test ordered capped mixed success+HTTP failure, all-failed and single
  failure as time permits (mixed is required): decode exact success/failure
  key sets (`url,error,proxy_rotations` for a direct failed entry; error
  `code,message`), exit and stdout/stderr split. Test `--for query` and
  `--for=query` exit 2 `invalid_flag`, empty stdout and zero GETs.
- Record exact exits/streams, selected keys and representative values,
  relevant counts, and any omitted/blocked checks in the durable job log.
  Never install the artifact or change repository files other than your log.


## Read

- Artifact at `958061e92880b280ec3423b2257ce7417c81140a`: /tmp/0466/blip-candidate
- Scratch: `/tmp/pi-tester-0473-f7skpk1p`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
