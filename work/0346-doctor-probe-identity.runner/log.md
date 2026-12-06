---
status: done
---
## State
Base: ad6bf06f0bf3c28e897ded007311bb14987852df
Task: 0345 task 1
Done: Delivered 0345 Task 1 on `task/0346-doctor-probe-identity`. Seven frozen cases and the whitespace review pin green; final project gate and all five required fresh-CLI loopback cases green.
Blocked: -
## Work
- read: runner job/log, architect 0345 job (Task 1), `DESIGN.md` §8, `PLAN.md` M14, `internal/search/{instance.go,search_test.go}`, `internal/cli/{doctor.go,doctor_test.go}`, `internal/testutil/testutil.go`, jobs skill and 0347 job scaffold.
- preflight: clean `task/0346-doctor-probe-identity` at `8f693b6` (dispatch commit on stamped base); Python 3.15 and ephemeral IPv4 loopback bind verified.
- dispatch: 0347 drafter from `8f693b6` -> branch/HEAD unchanged, only allowed tests plus log changed; finished log and patch read.
- commit: `6c20be6` record initial test draft (sub-job records).
- draft gate: build/vet/format clean and `go test ./... -count=1 -json` only failed on the expected seven cases (CLI exits 0/0/2/2/0, Config names clipped to 500).
- commit: `098a53f` add seven red identity pins (initial draft).
- read: 0348 job scaffold.
- dispatch: 0348 drafter from `098a53f` -> verified branch/HEAD and scope unchanged except allowed tests/log; read finished log and patch. Re-ran freeze: clean build/vet/format, seven and only seven reds with original reasons (Config 500 vs 8,388,319 and 501; CLI 0/0/2/2/0 vs 5/5/5/0/2).
- commit: `b1e098c` freeze the corrected probe fixture and assertions.
- read: 0349 job scaffold.
- dispatch: 0349 writer from `b1e098c` -> verified branch/HEAD and scope before reading finished log; reviewed source diff. Ran project gate as written; all packages passed, no vet or gofmt output.
- commit: `4eec5e6` use full names for selection and probes.
- read: 0350 job scaffold.
- dispatch: 0350 reviewer from `4eec5e6`, scoped diff from `8f693b6` -> branch/HEAD and scope verified before reading finished log; zero findings, five suggested cases, two limits.
- commit: `d814c68` record candidate review.
- read: 0351 job scaffold.
- dispatch: 0351 drafter from `d814c68` -> branch/HEAD and scope verified before reading finished log; new whitespace pin inspected, full gate green again.
- commit: `6864f48` pin config whitespace versus flag trimming.
- built: `go build -o /tmp/0346/blip .` from `6864f48`; SHA-256 `6ce174a8930d0270734ecab0ef4d719ac0526f78af0278f639f86894f998e8d2`.
- read: 0352 job scaffold.
- dispatch: 0352 tester from `6864f48` -> unchanged branch/HEAD and only allowed records/log dirty before reading finished tester log. Same binary digest after run. Ten isolated invocations; additional punctuation, exact neighbour matching, mixed-width rune and cap-boundary, recovery, and no-probe traffic checks passed. No real services, and tester did not separately run non-2xx health/config or flag-dependency checks (existing unit/integration controls passed in gate).
- required runner smoke: built CLI above; Python 3 `HTTPServer(('127.0.0.1', 0), ...)` in a thread; trace parsed with `urlsplit`/`parse_qs(keep_blank_values=True)`. Config advertised `é`×500 + `A` (enabled) then `é`×500 + `B` (disabled); healthz 204; 200 JSON search always `results:[]`, preflight `unresponsive_engines:[]`, all engine replies `unresponsive_engines:[[full A, 界×501]]`. For each `doctor --probe --url <loopback>` invocation, temporary HOME and XDG state/config/runtime, remove both SearXNG URL variables, 5 s watchdog. Asserted complete decoded traces (q=blip-doctor/format=json on all search, engines absent on preflight), exact decoded payload and row fields apart from nonnegative latency, and exit/stream contract. Results: default 5/full A; all 5/full A then B; named A 5/full A; all + named B 0/full B; prefix 2/healthz+config only, stdout empty and one invalid_flag JSON stderr object naming prefix. Each diagnosis had no stderr, reachable true, problems [], zero results, 500-rune name(s); A failed with exact first 500 reason runes and B was healthy with null error. Server shut down and joined; env dirs were removed on exit.
- final gate: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` exit 0, no vet/gofmt output, all packages passed. Delivery commit records this log and 0352 job/log only; verified no other paths changed.
- cleanup: removed `/tmp/0346` including worker scratch, reviewer patch, transcripts and built artifact.
## Decisions
- **Closed with evidence (0352 tester):** observed selected rows/probes in `/config` order even when `--engines` arguments were in a different order. DESIGN §8 explicitly states probes are sequential in `/config` order and Task 1 keeps probe order unchanged. `doctorProbeSet` iterates `cfg.Engines`, only using the argument map for membership. Tester confirmed the specified behaviour; not a discrepancy and no fix needed.
- No confirmed actionable out-of-scope findings to hand off.
- **Closed with evidence (0350 review):** `rg -n '\bsearch\.Config\b|\bInstanceEngine\b' --glob '*.go'` found no production Config consumer besides doctor; runner read the pre-existing cases the reviewer skipped and the full gate exercised them. Both-enabled reversed failure and opposite-direction prefix-neighbour matching are redundant compositions: the five-row pin already covers exact-match failure and a prefix-sharing neighbour healthy while A is listed, both requests in body order, plus short-name controls exercise multiple enabled defaults. Exact duplicate advertised names are a composition of the list/order pins: Config appends each decoded row and `doctorProbeSet` uses its maps for membership, not to store or dedupe rows. No extra pins for those combinations. Do not claim at-cap URL transport coverage: Config's exactly-at-cap decode and CLI's full decoded query are pinned separately; an 8 MiB engine in one URI tests upstream HTTP request-line limits, not a new acceptance requirement or a changed client budget. Pin the whitespace-bearing candidate as the representative exact-identity/parsing composition (0351).
- **Fixed in scope:** Config retains identity and the CLI caps only its display field; no change to `Probe` matching or error echo, flags, order, or bounds. Candidate passed both Config pins and all five CLI pins.
- **Fixed in scope (freeze):** 0348 separates no-failure preflight from per-engine responses, corrects the non-colliding `brave` comment, and confirms explicit false/zero/null engine row fields. Reviewed decoded trace and row assertions against all seven cases before writer dispatch.
