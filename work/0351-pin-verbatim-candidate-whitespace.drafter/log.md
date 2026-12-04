---
status: done
---
## State
Base: d814c6897b9e46fa70bfd017b7034ba557d3ef62
Done: added TestDoctorProbeVerbatimWhitespaceEngineName (two table rows) to internal/cli/doctor_test.go; every fixture fact measured through the real pipeline; both rows green; full acceptance gate clean
Blocked: -
## Work
- read: work/0351-pin-verbatim-candidate-whitespace.drafter/job.md
- read: work/0351-pin-verbatim-candidate-whitespace.drafter/log.md
- read: internal/cli/doctor.go (context only: runDoctor probe flow, doctorProbeSet trimming, engine identity vs display cap)
- read: internal/cli/doctor_test.go (harness: isolateConfigEnv, runCLI, decodeErr, testutil fake usage, doctor probe cases, wantDoctorTrace/wantDoctorIdentityRows/wantDoctorProbeRecorded idioms)
- read: internal/cli/cli_test.go (runCLI, decodeErr)
- read: internal/cli/config_test.go (isolateConfigEnv)
- read: internal/testutil/testutil.go (ConfigBody, SearchBody, RespondHealthz/RespondConfig/RespondSearch, request recording)
- read: internal/search/instance.go (Config decode, Probe request construction and unresponsive match, Preflight)
- changed: internal/cli/doctor_test.go - appended Job 0351 comment, doctorSpacedEngineName const, and TestDoctorProbeVerbatimWhitespaceEngineName: two rows (default --probe exit 0 with verbatim ` A` request after preflight and unchanged emitted name; named --engines " A" exit 2 invalid_flag, empty stdout, no /search), reusing existing harness and trace/row helpers; no unrelated test touched
- ran: go build -o /tmp/0346/0351/blip . -> built
- ran: /tmp/0346/0351/fake.py (204 /healthz, /config one enabled engine " A" with version 2026.11.5/limiter true/public false, /search results []) + blip doctor --probe --url -> exit 0, payload ok:true reachable:true version 2026.11.5 engines[0] name " A" enabled:true ok:true results:0 error:null; requests /healthz, /config, /search?format=json&q=blip-doctor, /search?engines=+A&format=json&q=blip-doctor
- ran: blip doctor --probe --engines " A" --url -> exit 2, stdout empty, stderr {"error":{"code":"invalid_flag","message":"invalid --engines: unknown engine \"A\""}}, requests /healthz, /config only (no /search)
- ran: gofmt -l internal/cli/doctor_test.go -> no output
- ran: go vet ./internal/cli/ -> clean
- ran: go test ./internal/cli/ -run TestDoctorProbeVerbatimWhitespaceEngineName -count=1 -v -> PASS both rows (measured baseline: green, as the job expected)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean; all packages ok (cli 0.210s, instance 18.463s, search 2.554s, rest ok)
