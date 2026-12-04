---
status: done
---
## State
Base: 46182d26e1d24f60bc4a1771d85179cfedaeb379
Task: 0287 task 1
Done: delivered — the composed help surface is green on the project gate
  and the closing seven-spelling sweep
Blocked: -
## Work
- read: work/0287-agent-help.architect/job.md, work/0288-help-surface.runner/job.md,
  internal/cli/{cli,search,read,doctor,instance}.go, the five internal/cli
  test files' help/version pins, work/0290/.0293 logs
- dispatch: 0289 drafter -> cases 1-11 written, 13 red for their intended
  reasons, six contradicting pins corrected in place, log done
- commit: 9f8d120 0288 help-surface: freeze the composed help cases
- dispatch: 0290 writer -> internal/cli/help.go + routing + flagset changes,
  gate green, one deviation recorded below
- commit: 19b8300 0288 help-surface: the composed help surface
- dispatch: 0291 reviewer -> one failing case (instance pre-word bad --url
  hides up/down --help), five uncovered spellings
- dispatch: 0292 drafter -> four pins (one red pair, three green locks)
- commit: d9512ab 0288 help-surface: pin the review's uncovered corners
- dispatch: 0293 writer -> cli.go pre-parse validation deferred behind the
  command's flagset parse; gate green
- commit: 62ee58a 0288 help-surface: help wins over a bad pre-word --url in
  the instance branch
- ran: the closing sweep (binary, isolated env): all seven --help spellings
  exit 0, --url garbage does not hide help at any level, bare blip /
  blip help / blip frobnicate carry the blip --help hint, subcommand
  --version exit 2 invalid_flag, top-level --version unchanged, each
  section byte-contained in the complete document; project gate green
## Decisions
- six frozen pins (read --help global fallback, doctor --version exit 0,
  read --url=garbage --version exit 0, doctor --help "Commands", instance
  --help "Commands", down --help --image prohibition) contradict the composed
  surface; corrected in place per the architect's stop-if, each with a comment
- the header (task 1) carries the old Commands: index and a global-flags
  block marking --version top-level-only, so the top-level "Commands"
  pins stay green
- sections move as they stand minus the per-section --version flag lines
  and minus doctor's Commands block; --url/--help stay listed per section
  (task 2 folds the one-place-per-fact rule)
- 0290 writer deviation accepted: `instance --help up` (help flag before a
  known word) prints the complete document, because the live uncorrected pin
  TestInstanceSubcommandWithGlobalsBeforeWord/"help before up" demands
  "Commands"; no frozen case covers the spelling, both contracts hold
- 0291 triage: finding 1 (instance pre-word bad --url hides help) confirmed
  by measurement and fixed (0293); `search --help --version` -> exit 2
  invalid_flag accepted as the uniform parse-error-beats-help rule and pinned
  as one representative, `instance down --image x --help` discarded as a pure
  composition of it; bare `blip --url garbage` is M1's pinned order (bad url
  before missing command), already correct; the two uncovered-but-correct
  spellings (up post-word bad --url, frobnicate post-word --url --help) pinned
- 0293 side effect recorded: a last-wins probe (`instance --url garbage up
  --url http://ok.example`) reached the real nerdctl runtime and pulled the
  searxng image into the machine's store before failing at create; no blip
  container or state remained. The last-wins behaviour itself matches
  search's pinned rule (TestStubCommandURLPrecedence)
- 0291 could not run the gate (no shell); the runner ran it - green at every
  commit
