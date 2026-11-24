# 0018 — review of 0017 (M2 task 1 fix-forward)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0017 repaired three cases
pinned by review 0016 (the prior run 0015 is history — this patch is the
repair alone). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0017/diff.patch` (117 lines): a response-
usability change and a sanitiser change in `internal/search`. The
acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with the frozen cases in `internal/search/search_test.go` (18 cases:
11 original + 7 pinned by review 0016).

Check the patch against what the fix-forward job required:

1. A 200 body is a usable search response only when the upstream
   `results` key is present; `{}`, `null` and key-less objects are
   `KindUnreachable`; `"results": []` stays a successful empty search.
2. Tag stripping uses the `x/net/html` tokenizer (a bare `<` that does
   not start a tag stays visible text); a quoted `>` inside an attribute
   strips with the tag; entities are decoded exactly once, after tag
   stripping, so an escaped tag stays visible.
3. ANSI stripping covers U+009B-introduced C1 CSI sequences with their
   parameters and terminator.
4. Nothing else changed: the ten-plus previously green cases must be
   unaffected by this patch, and `internal/egress`, `internal/testutil`
   and all tests are untouched.

Report every finding with `file:line` and evidence from the patch, what
breaks and what would change. Then list `## Uncovered`: behaviours from
the three requirements above that no case in
`internal/search/search_test.go` pins. You do not rank, decide or edit;
the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0017/diff.patch` — the patch under review, all of it
- `internal/search/search_test.go` — the frozen acceptance, for
  cross-checking coverage
- `internal/search/sanitise.go`, `internal/search/search.go` — the
  touched source, for reading the patch in context

## Write

- your log at `work/0018-review-t0017.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each of the four requirements
  is either pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
