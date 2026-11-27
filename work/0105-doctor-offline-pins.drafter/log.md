---
status: done
---
## State
Base: d78993fda61686c78808f5426808951d8aa43fa2
Done: five adjudicated cases (review 0104 cases 1-4) appended to internal/cli/doctor_test.go; freeze report measured per case against the current code.
Blocked: -
## Work
- read: work/0105-doctor-offline-pins.drafter/job.md
- read: work/0104-doctor-offline-review.reviewer/log.md
- read: internal/cli/doctor_test.go
- read: internal/cli/doctor.go
- read: work/0091-m5-doctor.architect/job.md
- read: internal/cli/config_test.go (isolateConfigEnv)
- read: internal/testutil/testutil.go (Start, Request, respondPath)
- read: internal/cli/cli_test.go (runCLI, decodeErr)
- read: internal/cli/cli.go (exit constants, checkURLFlag, usableHTTPURL, Run's doctor branch)
- grep: checkURLFlag/usableHTTPURL in internal/cli, config.Resolve in internal/config/config.go
- changed: internal/cli/doctor_test.go - appended the five pins after the job-0102 section, each transcribing its case line; no existing test or helper touched.
- ran: gofmt -l internal/cli/doctor_test.go -> empty
- ran: go build ./... && go vet ./... -> clean
- ran: go test ./internal/cli/ -count=1 -run TestDoctor -v -> cases 1,3,4,5 PASS; case 2 FAIL at the reachable assertion (line quoted below).
- ran: fixture lint through the real pipeline (built binary /tmp/0105/bin/blip + a recording python fake, isolated XDG_STATE_HOME) for all five fixtures; measured facts per fixture below.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, gofmt empty, every package green except the intended new case 2 in internal/cli.

## Fixture lint (real pipeline: built binary + recording fake, isolated XDG_STATE_HOME)

- fixture 1 (state file `garbage`, `doctor --url http://127.0.0.1:18778`):
  measured exit 5; `{"ok":false,"url":"http://127.0.0.1:18778","source":"flag","reachable":true,"instance":null,"problems":[{"code":"state.invalid",...}]}`;
  stderr empty; 1 request, `/healthz`. Matches the case line (reachable:true, one /healthz).
- fixture 2 (state url `"not a url"`, `doctor --url <fake>`):
  measured exit 5; `{"ok":false,"url":"http://127.0.0.1:18777","source":"flag","reachable":false,"instance":null,"problems":[{"code":"state.invalid",...}]}`;
  stderr empty; 0 requests. The pin wants `reachable:true` and one `/healthz` — measured contradiction is exactly the defect finding 2 names; fixture reaches the dial gate (`stateURLUnusable`), so the case is satisfiable once fixed.
- fixture 3 (`BLIP_SEARXNG_URL=<fake>`, no state file, `doctor --url ""`):
  measured exit 2; stdout empty; stderr `{"error":{"code":"invalid_flag","message":"invalid --url \"\": want an http or https URL"}}`; 0 requests. Matches.
- fixture 4 (`doctor --probe --engines ""`, nothing configured):
  measured exit 2; stdout empty; stderr `{"error":{"code":"invalid_flag","message":"invalid --engines: no engine names given"}}`; 0 requests. Matches (argument validation before the probe stub; the stub body is not pinned).
- fixture 5 (`BLIP_SEARXNG_URL=garbage`, no state file, `doctor`):
  measured exit 4; `{"ok":false,"url":"garbage","source":"env","reachable":false,"instance":null,"problems":[]}`; stderr empty. Matches.

## Freeze report (go test ./... -count=1 against the current code)

- Case 1 `TestDoctorMalformedStateWithHealthyFlagURL` — PASS (green lock): exit 5, one `state.invalid`, url the flag value, source "flag", reachable true, instance null, stderr empty, one request to /healthz.
- Case 2 `TestDoctorStateNotAURLWithHealthyFlagURL` — FAIL (intended; names the fix job). Failure line:
  `doctor_test.go:556: reachable = false, want true (the usable flag base is dialled; the state problem rides the payload)`
  The request-count assertion (exactly one, /healthz) sits behind it and would also fail today: the measured binary records zero requests.
- Case 3 `TestDoctorEmptyFlagURLDoesNotFallThroughToEnv` — PASS (green lock): exit 2, `invalid_flag`, stdout empty, zero requests.
- Case 4 `TestDoctorProbeEnginesEmpty` — PASS (green lock): exit 2, `invalid_flag`, stdout empty, zero requests.
- Case 5 `TestDoctorUnusableEnvURL` — PASS (green lock): exit 4, single-line payload `ok:false`, url "garbage", source "env", reachable false, `problems:[]`, instance null, stderr empty.
- Everything outside the new case 2 is green: build, vet, gofmt empty; config/egress/read/search/state packages ok.
