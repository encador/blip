---
status: done
---
## State
Base: fdfc3cc3c49a4d2c8ca3d235b3ee40b534d47099
Done: the one pin added: TestDownSweepsLabelledShortListedID (no state file,
  labelled running testFullID) — red for the intended reason, other 44
  package tests green, gofmt/vet/build clean.
Blocked: -
## Work
- read: work/0170-m7-down-sweep-short-pin.drafter/job.md
- read: work/0170-m7-down-sweep-short-pin.drafter/log.md
- read: work/0169-m7-nerdctl-only.reviewer/log.md (finding and measured
  evidence for the uncovered down case)
- read: internal/instance/down.go (full: run's sweep at :128, stopAndRemoveBestEffort
  at :73 swallowing NotFound and printing the passed id)
- read: internal/runtime/fake.go (full: ListByLabel/listedID 12-char answer,
  Inspect's resolvePrefix, Stop :306 / Start :286 / Remove :322 exact-key only)
- read: internal/instance/instance_test.go lines 1-301 (constants, testFullID,
  env helpers, testSeedBlip/testBlipLabels/testWriteState, testNoLabelled,
  testCallLog/testIndexOf/testCountOp), 335-405, 700-760 and 1090-1210 (the
  short-listed-id idioms in the up tests), 2150-2617 (the down tests and the
  testRunDown/testWantDownFailure/testWantPlainMutationLine/testStopSeconds
  helpers)
- grep: internal/instance/instance_test.go for testFullID/func TestDown and the
  helper names; call-site check only, no other file opened
## Measurement (fixture lint, real pipeline: Fake + Down)
- ran: `go test ./internal/instance/ -run TestDownSweepsLabelledShortListedID
  -v -count=1` with a temporary t.Logf dump ->
  `calls=[list list stop:3b8f0d2a4c6e remove:3b8f0d2a4c6e] stderr="" listed-after=[3b8f0d2a4c6e]`
  (exit 0: the code check passed). So today the sweep hands Stop/Remove the
  listed 12-char id, both answer NotFound, down swallows it, no mutation line
  is printed and the container is still listed — exactly the expected red.
  The diagnostic Logf and its temporary testListed helper were removed again.
- The seed's own facts measured in the test before the flow runs: testFullID is
  64 chars; ListByLabel answers exactly one id, testFullID[:12]; Inspect of the
  full id answers Running with ID == testFullID.
## Changed
- internal/instance/instance_test.go - added TestDownSweepsLabelledShortListedID
  after TestDownSweepsLeftoverContainers: seeds a labelled running testFullID,
  no state record, runs Down on the Fake and pins exit 0, empty stdout, a
  stop:<12-char listed id> before remove:<same id> with 5 s, one plain-text
  "stopped container <listed id>" and "removed container <listed id>" line, no
  JSON on stderr, Inspect(testFullID) answering NotFound afterwards and no
  labelled container left. It also measures the fixture facts (id length, the
  list's 12-char answer, the seed running) before running the flow. No other
  file changed; nothing committed.
## Why the line names the 12-char id, not the full id
down.go prints the id the mutation carried, and the flow carries the id the
label list answered — the 12-char prefix. The fix the job describes lives in
the Fake (resolving abbreviations for every operation, like nerdctl and like
Inspect today), so the flow still passes the listed id and the lines still name
it. The job's case line allows this ("whatever the Fake's calls actually
record — measure first"); the measured call log above shows stop/remove carry
testFullID[:12]. Pinning the full id in the stderr line would require a down.go
wording change, which is outside this job's one file and is not in the contract.
## Result
- go build ./... -> clean; go vet ./... -> clean; gofmt -l . -> no hit.
- go test ./... -count=1: every package ok except internal/instance, where the
  only failure is TestDownSweepsLabelledShortListedID
  (`stderr "" does not carry "stopped container 3b8f0d2a4c6e"`) — the intended
  red. internal/instance: 44 top-level PASS, 1 FAIL, 0 SKIP; the red is the
  new pin and no existing pin moved.
