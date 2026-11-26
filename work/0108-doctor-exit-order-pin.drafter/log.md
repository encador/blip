---
status: done
---
## State
Base: 5453dd12719ed6767549ade19517e719350009b4
Done: the one case (Pin 6, TestDoctorUnreachableWinsOverStateProblem) appended, green, gate green.
Blocked: -
## Work
- read: work/0108-doctor-exit-order-pin.drafter/job.md
- read: internal/cli/doctor_test.go (helpers, closed-port idiom, job-0105 pins)
- read: work/0107-doctor-dial-fix-review.reviewer/log.md (the uncovered case)
- read: DESIGN.md §8 (exit order: 4 unreachable wins over problems)
- read: internal/cli/doctor.go (resolution, state problem, exit switch)
- changed: internal/cli/doctor_test.go - appended Pin 6, TestDoctorUnreachableWinsOverStateProblem: state url "not a url" + --url <closed port> → exit 4, one state.invalid, reachable:false, url the flag value, source "flag", instance null, stderr empty. Nothing else in the file touched.
- ran: `gofmt -l internal/cli/doctor_test.go` -> no output; `go vet ./internal/cli/` -> no output
- ran: `go test ./internal/cli/ -run TestDoctorUnreachableWinsOverStateProblem -count=1 -v` -> PASS (0.00s)
- ran: fixture lint against the real binary (`go build -o /tmp/0108/bin/blip .`, isolated XDG_STATE_HOME with the five-key record url "not a url", `blip doctor --url http://127.0.0.1:37841` on a bound-then-closed port) -> exit=4; stdout single line `{"ok":false,"url":"http://127.0.0.1:37841","source":"flag","reachable":false,"instance":null,"problems":[{"code":"state.invalid","message":"state: /tmp/0108/xdg/blip/instance.json records a url that is not a usable http(s) URL: \"not a url\""}]}`; stderr 0 bytes. Every fact the case assumes measured: exit 4, ok false, url the flag value, source flag, reachable false, instance null, exactly one problem, code state.invalid, single line, empty stderr.
- ran: full gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> GATE_EXIT=0, all packages ok

## Freeze report

Green run of the appended case:

```
=== RUN   TestDoctorUnreachableWinsOverStateProblem
--- PASS: TestDoctorUnreachableWinsOverStateProblem (0.00s)
PASS
ok  	github.com/encador/blip/internal/cli	0.004s
```

Full acceptance gate (AGENTS.md, run as written):

```
$ go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
?   	github.com/encador/blip	[no test files]
?   	github.com/encador/blip/internal/build	[no test files]
ok  	github.com/encador/blip/internal/cli	0.042s
ok  	github.com/encador/blip/internal/config	0.002s
ok  	github.com/encador/blip/internal/egress	0.004s
ok  	github.com/encador/blip/internal/read	0.087s
ok  	github.com/encador/blip/internal/search	1.555s
ok  	github.com/encador/blip/internal/state	0.002s
?   	github.com/encador/blip/internal/testutil	[no test files]
GATE_EXIT=0
```

A green lock: no case in the suite fails, and the new case pins the
current code's DESIGN §8 ordering (dialled-but-unreachable → 4, with the
state.invalid problem still in the payload) rather than new behaviour.
