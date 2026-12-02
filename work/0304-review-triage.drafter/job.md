---
agent: drafter
files:
  - internal/cli/search_test.go
  - internal/cli/read_test.go
---

## Why

The review of the help-text fix (job 0303) filed two in-scope defects the
current cases miss or mis-pin; this job corrects the two tests so the writer's
next fix is red today.

## Do

Two corrections in the named test files - no source changes, no other tests
touched. Current state: the 0302 writer fix is in, so both tests are green;
after these corrections they must be red for the intended reasons.

1. `TestSearchHelpExampleBangsAreKeptEngines` (internal/cli/search_test.go):
   the hand-invented `bangEngines` map maps `so` to stackoverflow - measured
   false. The stock SearXNG engine shortcuts were measured from the upstream
   master searx/settings.yml (github.com/searxng/searxng) and are:
   gh->github, st->stackoverflow, su->superuser, ubuntu->askubuntu,
   mdn->mdn, br->brave, pe->pexels, wci->wikicommons.images, goc->google cse;
   mankier has no shortcut. Replace the map with these measured spellings
   (drop `so`, add `st`), and correct the comments that recommend the
   `:de !so` form: `!so` does not resolve on the managed instance, the
   example must use a real shortcut (e.g. `:de !st`). Keep the assertion
   structure as-is. After the edit the live example `!so` fails the case.
2. `TestReadHelpExitFiveNamesItsDesignCauses` (internal/cli/read_test.go):
   add a fourth cause - a non-2xx final status (`http_error`) - to the
   required markers (e.g. "http_error" plus "non-2xx" or "status"). DESIGN
   SS7's taxonomy pins http_error as a read exit-5 cause (cli/read.go maps
   CodeHTTPError to exit 5); the review found the current line omits it.
   Extend the case's comment to record the finding. Relax nothing else: the
   existing redirect/unsupported/PDF/too_large markers stay. After the edit
   the line's missing http_error fails the case.

Verify exactly these two tests are red for the intended reason and the rest of
internal/cli is green; build/vet/gofmt clean. Commit with subject
`0304 review-triage: <what>` and body `Log: work/0304-review-triage.drafter/log.md`.

## Read

- work/0303-help-truth-review.reviewer/log.md - the findings being triaged
- internal/cli/search_test.go - the bangEngines map and comments (~:1545-1580)
- internal/cli/read_test.go - the exit-5 case (~:2015-2075)
- DESIGN.md SS7 failure-taxonomy table (the http_error row)

## Done when

- exactly the two corrected tests are red for the intended reason, suite
  otherwise green
- tests committed on task/0300-help-truths

## Stop if

- the measured shortcut map contradicts the repo's embedded settings.yml -
  report, never adjust silently
