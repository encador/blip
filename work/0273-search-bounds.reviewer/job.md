---
agent: reviewer
files: []
---

## Why

Task 6 of architect job 0221 (search bounds and an honest taxonomy,
R7/R8/F9) as implemented by writer 0272. The contract is DESIGN §6
(revised 2026-11-28) and the frozen suite in the three test files. Two
scope notes for your judgment:

- `internal/read/views.go` is in the writer's `files:` beyond the
  architect's original four-file list — the runner's decision: the
  no_match query echo is built there, and the 200-rune echo truncation
  belongs at its source. Judge that change too.
- `internal/search/instance.go` (the doctor/preflight/probe path) is
  task 7's scope and deliberately untouched: its 2xx-body
  `KindUnreachable` answers stand there by contract.

One measured fact a corner may need: a response header absent vs
present-but-empty is distinguishable (`Header.Values` returns nil vs
`[""]`; `Get` returns `""` for both) — measured by writer run 1.

## Do

Read the patch at `/tmp/0273/diff.patch` (range `25f79d1ba15c3186e62550dcc13e7233422f950d..d75b48cc4066fb622ef8980f7933cd8c7a469a0f`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Points worth your attention (findings need evidence; these are only
where to look):

- The redirect classification compares hostnames, not origins: a
  Location on the same host but a different port classifies
  `unexpected_redirect`, not `external_bang`. Is that within the
  contract's "absolute foreign Location" wording? Compose a case only
  if a real input reaches it and the behaviour is wrong.
- The body cap reads cap+1 bytes through a LimitReader; check nothing
  else buffers the body whole.
- The `default:` arm of failSearch still says unreachable for an
  unknown kind — acceptable or a latent guess?
- The echo truncation lives in internal/read (views.go) while the
  contract sentence is in §6 — check no other caller-input echo in the
  touched files is unbounded.
- `published` scalar filter: `int`/`int64` arms are dead under
  encoding/json — harmless or worth noting?

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0273/diff.patch` - the patch under review
- `work/0221-m9-bounded-truths.architect/job.md` - task 6, the contract
- DESIGN §5–§7
- `internal/search/search.go` - changed by the patch
- `internal/search/sanitise.go` - changed by the patch
- `internal/cli/search.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- `internal/read/views.go` - changed by the patch
- internal/search/search_test.go,internal/cli/search_test.go,internal/cli/read_test.go - the contract


## Done when

- Every case in the frozen suite judged; findings with evidence;
  uncovered cases composed only where a real input reaches them.

## Stop if

- The patch contradicts the contract in a way a fix within the writer's
  five-file scope cannot repair.
