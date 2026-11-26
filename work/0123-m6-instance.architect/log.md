---
status: done
---
## State
Base: d0ea92943a5472b18ef8a6e39ee0b18d75e42a37
Done: all of it — phase 0 (3052158); task 1 runtime (973f97a); task 2 nerdctl (fcb02f9); task 3 instance up (9e9db9c) + adjudications folded (9451d3b); task 4 down + CLI (e6cbe63) + best-effort folded (0470fac); smoke defect pinned as task 5 and fixed (458237b); closing gate green; live smoke fully green — up, search with real results, doctor's five-key record, down clean, idempotent up re-proved against the defect's own live fixture
Remaining: -
Tree: clean
Blocked: -
## Work
- opened: job and log at status: working, Base d0ea929 (user approval)
- commit: 830ffe3 job and log opened
- commit: 3052158 phase 0 — DESIGN §9 error-code registry and pins, §3.1 version clause, three DECISIONS entries; gate green
- dispatch: task 1 runner from 3052158 on task/0124-m6-runtime — drafter 0125 (27d0249, incl. a fall-through follow-up pin), writer 0126 (3905069), review 0127 (8715958), fix 0128 (61b334c), log done f757ae9; 28 frozen cases + the two Fake fidelity fixes
- audit: task 1 accepted — commits read against the log one for one, surface matches the §9 pin exactly, the nerdctl stub seam confirmed in runtime.go; task 2's writer scope corrected to include it
- commit: 973f97a task 1 squashed onto dev — internal/runtime (Backend, Detect chain, docker/podman Engine API client, Fake); branch deleted
- dispatch: task 2 runner from 973f97a on task/0129-m6-nerdctl — drafter 0130 (945d5e3), writer 0131 (b851ff5), review 0132 + pins 0133 (acb9b55/725d52a), fix 0134 (19fcf75), fix-review 0135 (3777ad3, no findings); 12 cases / 44 subtests green, both NotFound phrases measured read-only against real nerdctl 2.4.2
- audit: task 2 accepted — commits read against the log; the port-ownership adjudication (backend allocates on HostPort 0, honours nonzero) is within the shared surface and task 3 passes nonzero per §9; the bind:-marker discard was measured real-input-unreachable
- commit: fcb02f9 task 2 squashed onto dev — nerdctl CLI backend; branch deleted (first squash message mistyped the runner id, amended)
- dispatch: task 3 runner from 973f97a on task/0136-m6-instance-up — drafter 0137 (71b12e4), writer 0138 (2d82f48), three review/fix rounds (0139–0149: 5291cca, 794c215, c5c6562, 656cf46, 8a6ccd7, 937e639, 7162eac, 9a24bd0), log done 1829170; 43 instance + state.Save cases green, gofrs/flock v0.13.2 landed
- audit: task 3 accepted — commits read against the log; the Fake.Publish scope extension is the contract's own wiring mechanism, case 9's in-place correction preserved the single-run intent; three adjudications change the contract's letter and are folded before task 4
- commit: 9e9db9c task 3 squashed onto dev — internal/instance up + state.Save; branch deleted
- commit: 9451d3b task-3 adjudications folded — settings_write covers instance.json, port comparison running-only, best-effort cleanup names its leftover
- dispatch: task 4 runner from 9451d3b on task/0150-m6-down-cli — drafter 0151 (5043861, the stub-era case in search_test.go joined the scope), writer 0152 (a532e6b), review 0153 + pins 0154 + fix 0155 (be5dedd/1ac34ea: down best-effort), fix-review 0156 clean + pins 0157 (94b4774); log done 03ba3d1
- audit: task 4 accepted — commits read against the log; the cli.InstanceBackend seam and the search_test.go scope extension are the contract's own wiring; finding 0153-1 (sweep aborting on first failure) folded into DESIGN §9 as the best-effort clause
- commit: e6cbe63 task 4 squashed onto dev — instance down + the real CLI branch; branch deleted
- commit: 0470fac down best-effort clause folded — DESIGN §9 + DECISIONS entry
- ran: closing gate — build/vet/gofmt/test all green (instance 14.1 s, the flock/readiness pins)
- ran: live smoke (nerdctl, real XDG): up → exit 0 in 9.3 s, pull of the pinned dated tag on stderr, URL line only on stdout; search → exit 0 with real results (the github nerdctl repo first, duckduckgo CAPTCHA warning on stderr); doctor via flag and via state → exit 0, five-key record echoed verbatim; down → exit 0 in 0.26 s, container removed, state deleted, labelled sweep clean, settings.yml left (blip's own file); second up → cold start as it must be after down (new port, 2 s, no pull)
- found: the idempotent `up` (third run, state + healthy container) → exit 5 state_mismatch — the recorded container listed under its 12-char ps short id vs the state's full 64-char id, comparison exact in decide's labelled loop; docker lists full ids and the Fake modelled docker, so the pins could not see it; defect, task 5 pinned
- dispatch: task 5 runner from 0470fac on task/0158-m6-short-id-fix — drafter 0159 (6eb9fd6, short-id cases + the Fake's default-neutral ShortIDs mode), writer 0160 (3db947a, sameContainer prefix-equal), review 0161 no findings (9c32978 + the stopped-under-short-listing coverage pin 0162); log done 72526bd
- audit: task 5 accepted — the fix is the pinned shape alone; the drafter's fake.go extension was required to freeze red for the intended reason; the empty-id and blank-line discards are sound (nerdctl.go:49, daemon-guaranteed unique prefixes)
- commit: 458237b task 5 squashed onto dev; branch deleted
- ran: live re-smoke against the defect's own untouched fixture (state + healthy labelled container) — `up` → exit 0 in 50 ms, same port 33047, no mutation calls, stderr empty; the defect is closed live
- ran: final down → exit 0, stop/remove progress on stderr, zero blip containers left, state gone, settings.yml remains (blip's own file), sq untouched — machine as found
- ran: closing gate go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 → fully green, tree clean
- commit: closing — PLAN M6 row done, log status: done, scratch removed
## Decisions
- T1: the nerdctlBackend stub seam — task 2's writer scope widened to runtime.go before dispatch (the stub lived there, not in nerdctl.go)
- T3-D1: state.Save failure → settings_write accepted — one exit-5 class (state-home write refusal), the message names instance.json; no new code, folded into DESIGN §9 so the registry's letter matches its use
- T3-D2: port comparison running-only accepted and folded — measured against the real daemons' inspect shape; the pre-Running reading made §9's own recreate case unsatisfiable
- T3-D3: best-effort cleanup naming a leftover accepted and folded — the reported failure wins, the sweep is still attempted, a wedged cleanup must not mask the real error
- T4-D1: down best-effort accepted and folded (0470fac) — one backend hiccup never strands the record or a leftover behind it; no_runtime leaving the record stands per §9's own exit mapping
- T5-D1: the smoke's idempotence failure was a defect, not a gap — §9 answers the case (labels match + healthy → 0); the wire fact (nerdctl ps -q short ids) joined the Fake's modes so the pin class is reachable, prefix-equality is the docker CLI's own id semantics, and the kept live fixture closed the loop: fixed `up` → 0 in 50 ms
