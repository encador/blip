---
agent: runner
architect: 0299
task: 1
files:
  - work/
---

## Why

M10's post-close audit (job 0299) measured every claim in
`internal/cli/help.go` against the contract, the code and live
behavior, and found five false or missing statements — six text
lines. Search's exit-5 line names causes search cannot emit and
omits the ones it can; the `!!` sentence claims a client-side
refusal that does not exist (the request is made; the redirect is
what blip refuses to follow); read's exit-5 line names no causes and
`unsupported_type` appears nowhere; the merged instance section
implies `down` can exit 5 (DESIGN pins it 0/4) and scopes `--image`
to nobody; and the `:fr !wp` example teaches an engine dropped from
the embedded settings. This task corrects the lines and their pins —
every other 0288/0294 pin stays green byte-for-byte.


## Do

Run task 1 of `work/0299-help-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0299-help-truths.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
