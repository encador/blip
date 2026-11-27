---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0108 — pin the exit-4-wins-over-problems ordering (job 0091, task 2)

## Why

Review 0107 of the task 2 fix diff found no findings and four
uncovered cases. The runner's triage: one becomes a pin — the case
that covers DESIGN §8's exit ordering "4 unreachable wins over
problems", which no existing case exercises with a problem present.
The other three are pure compositions of already-pinned rules (the
env-healthy variants of the flag pins, and env-garbage plus a state
problem) and are not pinned; the reasons are on the record in the
dispatching commit.

## Do

Append **one** case to `internal/cli/doctor_test.go`, in the file's
existing idiom (local helpers `doctorRecord`, `writeDoctorState`,
`decodeDoctorRaw`, `decodeDoctorPayload`, `wantNullKey`,
`wantOneProblem`; the closed-port idiom from
`TestDoctorUnreachable/closed_server`):

- **state url `"not a url"` + `--url` closed port**: the five-key
  state record with url `"not a url"` in the isolated XDG dir, plus
  `doctor --url <closed port>` (a listener bound then closed) →
  **exit 4** (unreachable wins over problems, DESIGN §8), single-line
  payload on stdout with `ok:false`, `reachable:false`, `url` the
  flag value, `source:"flag"`, exactly one problem
  `{code:"state.invalid"}`, `instance:null`, stderr empty (no error
  object — the findings are the payload).

Expected to pass against the current code — a green lock; the freeze
report must quote the run proving it green, and the whole gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) must stay green.

## Read

- `work/0107-doctor-dial-fix-review.reviewer/log.md` — the review the
  case comes from.
- `internal/cli/doctor_test.go` — the file you append to: its
  helpers, the closed-port idiom, the job-0105 pins.
- `DESIGN.md` §8 — the exit order.

## Done when

- `internal/cli/doctor_test.go` carries the one case in the file's
  idiom, nothing else changed.
- The freeze report in your log quotes the green run plus the full
  gate.

## Stop if

- The case cannot be produced through the real pipeline → report it
  under Blocked; never relax or soften the assertion.
