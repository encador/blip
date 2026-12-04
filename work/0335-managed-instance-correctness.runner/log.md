---
status: done
---
## State
Base: 1e6641daacbb3f6ea96e5ea0e2d887f1e510ef67
Task: 0334 task 1
Done: delivered M13 task 1. Project gate and all seven isolated built-CLI checks passed; branch-only commits, scope clean.
Blocked: -
## Work
- read: work/0335-managed-instance-correctness.runner/{job,log}.md, work/0334-managed-instance-correctness.architect/job.md (full Task 1), /home/pi.guest/.pi/agent/skills/jobs/SKILL.md, DESIGN.md §9–10, PLAN.md M13, internal/instance/instance.go, internal/instance/instance_test.go (helpers and changed cases), internal/runtime/nerdctl.go, internal/testutil/testutil.go (request trace shape).
- dispatch: 0336 drafter at d961173 on task/0335-managed-instance-correctness -> branch/HEAD unchanged, scoped test and job records only; read work/0336-pin-managed-instance.drafter/{job,log}.md.
- freeze: build/vet/format clean and verbose full suite on old source: 10 intended red (5 URL returns exit 0, 3 follow landing, 2 create at 0600), three new greens and all existing checks pass.
- commit: 2bda9f1 0335 managed-instance-correctness: freeze managed up regressions
- dispatch: 0337 drafter at 2bda9f1 -> branch/HEAD unchanged; scoped test and job records only. Scaffold Base was stamped before initial freeze commit; actual dispatch base is 2bda9f1.
- read: work/0337-tighten-managed-freeze.drafter/{job,log}.md, tightened instance test block, internal/egress/egress.go (client construction).
- freeze: reran build/vet/gofmt and verbose full tests; same 10 intended red, three greens and all controls pass.
- commit: bb4b970 0335 managed-instance-correctness: tighten observable freeze assertions
- dispatch: 0338 writer at bb4b970 -> branch/HEAD unchanged; scoped source and job records only. Read work/0338-enforce-managed-up.writer/{job,log}.md and inspected scoped diff.
- candidate gate: independently ran `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`; no formatter/vet output, all packages pass (instance 17.440 s).
- commit: 817f3a0 0335 managed-instance-correctness: verify managed endpoints and provision settings mode
- dispatch: 0339 reviewer at 817f3a0 -> unchanged branch/HEAD and reviewer records only. Read work/0339-review-managed-up.reviewer/{job,log}.md; independently checked `git grep -n portOfURL` (no source refs), full build and tests. Reviewed context guard in internal/instance/instance_test.go.
- commit: 5d01824 0335 managed-instance-correctness: record candidate review and triage
- dispatch: 0340 drafter at 5d01824 -> unchanged branch/HEAD and scoped test/records only. Read work/0340-pin-managed-up-review.drafter/{job,log}.md and review pin assertions.
- review-pin freeze: reran full gate; only sticky red (actual 01644 at bind, expected 0644); localhost, running port 0/70000, cold 70000 cleanup, canceled running redirect, unreadable 0000 (current UID has no override), and old controls pass. No vet/formatter hits.
- commit: ee14a43 0335 managed-instance-correctness: pin managed up review boundaries
- dispatch: 0341 writer at ee14a43 -> unchanged branch/HEAD and scoped source/records only. Read work/0341-clear-settings-special-bits.writer/{job,log}.md, inspected one-hunk diff. Independent full gate passes (instance 18.474 s), no formatter/vet output.
- commit: d8ab2f6 0335 managed-instance-correctness: normalize special settings mode bits
- dispatch: 0342 reviewer at d8ab2f6 -> unchanged branch/HEAD, reviewer records only; read work/0342-review-exact-settings-mode.reviewer/{job,log}.md. No findings.
- commit: 0793544 0335 managed-instance-correctness: close exact-mode review
- dispatch: 0343 tester at 0793544 -> unchanged branch/HEAD with only tester records; artifact/fixture hashes unchanged; read work/0343-smoke-managed-up.tester/{job,log}.md and inspected /tmp/0335/smoke-0343.py setup/fixture assertions. Tester observed 97/97 checks green, but runner did not count that run as exact acceptance: healthy used 200, foreign host was localhost, and cold shim starts the server during create rather than using an independently prebound server.
- commit: 4181d2c 0335 managed-instance-correctness: record CLI exploration and tighten smoke fixtures
- dispatch: 0344 tester at 4181d2c -> unchanged branch/HEAD and tester records only; read work/0344-exact-managed-up-smoke.tester/{job,log}.md, inspected /tmp/0335/smoke-0344.py and its delta. Built `go build -o /tmp/0335/blip .` from clean 0793544 (verified `vcs.modified=false`, non-race, Linux/arm64; SHA-256 5f3420ee2ac2eee18cf5191a404118540b729155b74f9e8177c0a4f8cab897fb).
- runner smoke: `SMOKE_ROOT=/tmp/0335/runner-isolated /usr/bin/python3 /tmp/0335/smoke-0344.py 1 2 3 4 5 6 7` -> 111/111 checks green; also independently reran foreign-host refusal with a live same-port 204 listener (not merely an unused port): exit 5 state_mismatch naming example.invalid, empty stdout, only ps/inspect, no request, unchanged state/settings.
- smoke recipe (scratch disposable): build from clean candidate; copy embedded settings data as seed; per scenario use fresh HOME and XDG state/config/runtime, clear inherited environment, PATH solely an absolute-interpreter Python nerdctl shim. Use synthetic `blip-smoke/searxng:0344` and actual UID/image/SHA-256 labels; shim ps returns short ID, seeded state full ID; inspect Docker-shaped port `8080/tcp` string points to the fixture's independently prebound IPv4 loopback port, not the requested create port. Log only redacted runtime operations and bind-source observations; trace GET path/status and state existence before response. Set old mtimes with `os.utime` and compare bytes, mode, mtime and inode using file snapshots. Fixture protocol and per-scenario data are also recorded in 0343/0344 job and log.
- smoke observations: healthy unchanged 0600 and exactly one GET /healthz 204; foreign refusal above; existing/cold transient traces exactly [GET /healthz 302, GET /healthz 204], zero landing, no mutation existing, cold state absent at both probes and saved after success; cold persistent 147 health probes over 29.25 s, no landing, exit 4 start_failed, empty stdout, stop then rm, no record before 50 s watchdog; cold and stale-label recreate equal aged 0600 retained bytes/mtime/inode with exact 0644 at create and after, recreate pull/stop/rm before create with 0600 observed at stop/rm, successful URL lines exactly canonical in all success cases.
- final project gate: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` passed; no formatter/vet output; instance 18.520 s. No smoke servers left; removed /tmp/0335 and job-generated review/tester scratch. Git diff from dispatch scoped to instance source/test and runner/worker records; architect job/log, plan/design/decisions and integration untouched.
- commit: this delivery record (`0335 managed-instance-correctness: deliver M13 task 1`).
## Decisions
- Smoke fixture correction, not product behavior: retain the artifact, use direct 204, a same-port example.invalid record and a server prebound before CLI launch, then rerun independently.
- Fixed in scope: Linux special bits were masked off in equal-byte fast path; 0340 sticky pin proved the defect and 0341 applies a full permission/special-bit mask. Closed with evidence: setuid/setgid and sticky recreate compositions share this mask, chmod and separately pinned recreate ordering; differing-byte rewrite already unconditionally chmods and is pinned at a non-0644 seed. No separate claims of testing each composition.
- Closed with evidence: running invalid/missing port must refuse; contract exempts only stopped containers. Running zero/70000 and cold 70000 cleanup pass public Fake pins; grep finds no remaining portOfURL use in source and full gate passes.
- Closed with evidence: running persistent redirect uses the existing recreate path after waiting; with a context-honoring canceled Pull the result is pull_failed, not start_failed. This, localhost, and inaccessible settings pass as public pins. Nonblocking extra-attempt stat capture avoids hanging on a behavioral regression. No full race test claimed.
- Freeze review: tighten public assertions before writer (URL diagnostic, no pull, exact method/trace, identity of settings/state, caller deadline); same baseline and cases.
