---
agent: runner
architect: 0221
task: 6
files:
  - work/
---

## Why

Search's taxonomy guesses causes it cannot know, and its total work is
unbounded — both measured against a mock instance (stress-test R7/R8;
verification run B, 2026-11-28, every number below from its
`/tmp/blip-test/agents/` scratch):

- a same-origin 302 (`Location: /search2?q=x`) answered exit 2
  `external_bang` — telling the agent its query was a bang when the
  instance is redirecting; a 403 asserted unconditional `settings.yml`
  advice; a 200 `{}` said `unreachable` — the instance answered in
  4 ms;
- `/search` and stdin are read whole with `io.ReadAll`: a 32 MiB body
  → 167–179 MiB peak RSS; 128 MiB of stdin → 421 MiB;
- the envelope is unbounded per-field: an 8 MiB `title`, `url` or
  `published` echoes to stdout whole (8 388 820 bytes measured); a
  780 KB `unresponsive_engines` array amplified to 1.9 MB out (stdout
  plus a stderr warning per entry);
- a `no_match` error echoes the whole query: a 1000-term query over a
  30-URL batch returned 239 822 bytes of error messages at
  `--max-chars 100`.

Phase 0 pinned the contract (DESIGN §6, revised 2026-11-28): the 8 MiB
response-body cap (`too_large`, 5); same-origin/relative 3xx →
`unexpected_redirect` (4); 2xx unusable body → `invalid_response` (5);
the 403 message conditional; `title` capped 500 with `truncated`
covering either field; result `url` over 4096 runes dropped before
slicing; `published` scalar-only, long strings → null; stderr
warnings 10 + a summary line; `--query -` stdin 64 KiB, `read -`
1 MiB; error echoes truncated at 200 runes. The `read -` stdin cap
lives here too (one pattern, the CLI files). This task makes the
code match it.

## Do

Run task 6 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 6: the contract


## Done when

- task 6's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
