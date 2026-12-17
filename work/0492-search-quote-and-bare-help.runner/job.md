---
agent: runner
architect: 0491
task: 1
files:
  - work/
---

## Why

Job 0491 freezes two CLI improvements: reject literal ASCII double quotes
locally before proxy resolution, with trigger-specific errors and composed
help explaining both query restrictions; and route a zero-argument invocation
to the same help as `blip --help`. The owner reported challenges on fully
and partially quoted queries; acceptance verifies Blip's behavior offline
using a missing pool, not DuckDuckGo's response. Keep existing `site:`
recognition, input bounds, non-bare command errors, and search transport.

## Do

Run task 1 of `work/0491-reject-search-double-quotes.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0491-reject-search-double-quotes.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- each non-record change is attributed to a writer job or the allowed prose cleanup
- each retained writer return has its own completed review before advancing
- shipped runtime changes have independent tester evidence for the delivered candidate
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
