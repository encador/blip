---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0105 — pin review 0104's adjudicated cases (job 0091, task 2)

## Why

Review 0104 (`work/0104-doctor-offline-review.reviewer/log.md`) found
two findings and five uncovered cases against the task 2 diff
(commits fa06820..b2ee703). The runner's triage: finding 1 discarded
(`exitUpstream` is the M3 package-level const in
`internal/cli/search.go:25`, outside the reviewer's read set); finding
2 judged real and named a fix; four uncovered cases become pins (one
with the runner's corrected expected values), one discarded as a pure
composition. You transcribe the adjudicated list into
`internal/cli/doctor_test.go`, appending to the job-0102 section in
the file's own idioms (the local helpers are already there:
`doctorRecord`, `writeDoctorState`, `decodeDoctorRaw`,
`decodeDoctorPayload`, `wantNullKey`, `wantOneProblem`).

## Do

Append the following cases to `internal/cli/doctor_test.go`, in the
file's existing idiom. The expected values below are the runner's
adjudication of review 0104's cases — transcribe these, not the
reviewer's originals (one case's expected values were corrected, and
one case was discarded; the reasons are on the record in the commit
that dispatched you).

1. **malformed state + `--url` healthy fake** (review case 1, expected
   values corrected): a `garbage` state file in the isolated XDG dir,
   plus `doctor --url <fake>` with `RespondHealthz(200)` → exit 5,
   exactly one problem `{code:"state.invalid"}`, `url` the flag value,
   `source:"flag"`, **`reachable:true`** (the flag base is usable and
   is dialled — a non-url state problem does not suppress the
   diagnosis; the state problem rides the payload), `instance:null`,
   stderr empty, and the fake recorded exactly one request, to
   `/healthz`. Expected to pass against the current code — a green
   lock.
2. **state url `"not a url"` + `--url` healthy fake** (review finding
   2 as a pin): the five-key record with url `"not a url"`, plus
   `doctor --url <fake>` with `RespondHealthz(200)` → exit 5, exactly
   one problem `{code:"state.invalid"}`, `instance:null`,
   **`reachable:true`** and the fake recorded exactly one request to
   `/healthz` (the usable flag base is dialled; the state problem
   rides the payload). **This case is expected to FAIL against the
   current code**, which reports `reachable:false` and never dials —
   it names the fix job; transcribe it exactly, do not soften it.
3. **`doctor --url ""` with env naming a healthy fake** (review case
   2): `BLIP_SEARXNG_URL=<fake>`, `RespondHealthz(200)`, no state
   file, `doctor --url ""` → exit 2, `invalid_flag`, stdout empty (a
   passed empty `--url` is a bad value and must not fall through to
   env), and the fake recorded zero requests. Green lock.
4. **`doctor --probe --engines ""`** (review case 3's pinnable half):
   nothing else configured → exit 2, `invalid_flag`, stdout empty,
   zero requests — argument validation runs before the probe stub.
   Do **not** pin bare `--probe`'s stub body or message: it is
   transitional and task 3 replaces it wholesale (the task section
   freezes no case on it). Green lock.
5. **`BLIP_SEARXNG_URL=garbage`, no state file** (review case 4):
   `doctor` → exit 4, single-line payload on stdout with
   `ok:false`, `url:"garbage"`, `source:"env"`, `reachable:false`,
   `problems:[]`, `instance:null`, stderr empty (a resolved but
   unusable base is unreachable-class: the findings are the payload,
   never the stderr error object). Green lock.

Discarded (do not transcribe): review case 5 — a state file whose url
is `"http://"` is a pure composition of the already-pinned case-8 rule
(the usable-http(s) gate), and its proposed `url`/`source` assertions
would freeze what the case list deliberately left unpinned for
case 8.

**Freeze report.** After writing, run `go test ./internal/cli/
-count=1` and report, case by case: cases 1, 3, 4, 5 pass against the
current code (green locks), case 2 fails — its failure line must name
`reachable` or the request count, exactly the defect it pins. Then
`go build ./... && go vet ./... && gofmt -l .` and
`go test ./... -count=1`: everything outside the new case 2 green.

## Read

- `work/0104-doctor-offline-review.reviewer/log.md` — the review the
  cases come from.
- `internal/cli/doctor_test.go` — the file you append to: its helpers
  and idioms.
- `internal/cli/doctor.go` — the implementation under review, to
  confirm each case's fixture reaches the code path you expect.
- `work/0091-m5-doctor.architect/job.md` — the task 2 section.

## Done when

- `internal/cli/doctor_test.go` carries the five adjudicated cases in
  the file's idiom, nothing else changed.
- The freeze report is in your log, case by case, with the failing
  case 2's failure line quoted.
- The tree otherwise stays green: build, vet, gofmt empty,
  `go test ./... -count=1` green outside the new case 2.

## Stop if

- A case's fixture cannot reach the code path it names (measure by
  running it) → report it, do not relax or soften the assertion.
- The adjudicated list needs a decision this job does not cover →
  report it under Blocked; never invent contract.
