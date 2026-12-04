---
status: done
---
## State
Base: 8f693b626733e7450e9ea13030886c4d15c896b1
Done: all seven pins drafted: two revised search.Config cases and one five-row
  CLI `doctor --probe` table. Files compile (go vet clean), gofmt clean, and the
  full gate leaves only those seven pins red, each for identity loss; every other
  package and test stays green.
Blocked: -
## Work
- read: work/0347-pin-doctor-probe-identity.drafter/job.md
- read: work/0345-doctor-probe-identity.architect/job.md (Task 1 case list)
- read: work/0347-pin-doctor-probe-identity.drafter/log.md (the stamped stub)
- read: internal/search/search_test.go (whole file, 2160 lines at base)
- read: internal/cli/doctor_test.go (whole file, 1639 lines at base)
- read: internal/testutil/testutil.go (ConfigBody/SearchBody/Engine facts)
- read: internal/search/instance.go (Config caps InstanceEngine.Name at 500 runes; Probe matches exactly)
- read: internal/cli/doctor.go (selection, request construction, echo)
- read: internal/cli/cli_test.go:1-60 (runCLI, decodeErr); internal/cli/config_test.go:1-40
  (isolateConfigEnv); internal/cli/search_test.go:1-40 (isolate)
- changed: internal/search/search_test.go — revised the two superseded Config
  cases in place: TestConfigEngineNameCappedAtFiveHundredRunes ->
  TestConfigEngineNameAtCapKeepsFullName (8 MiB at-cap /config, complete 8 MiB
  name, enabled bit) and TestConfigTwoEnginesWithOverCapName ->
  TestConfigTwoEnginesKeepFullNames (501-rune enabled name + disabled brave,
  both exact names and enabled bits in body order). Over-cap refusal, uncapped
  Probe matching and both error-cap pins untouched.
- changed: internal/cli/doctor_test.go — appended the M14 identity fixture and
  TestDoctorProbeEngineIdentity: one five-row table (all `doctor --probe`:
  default, --all-engines, --engines full A, --all-engines --engines full B,
  --engines prefix). Diagnose rows compare the exact trace, preflight/probe
  decoded q+format, one full engines value each, and the payload (ok, reachable,
  problems [], results 0, exact 500-rune display names, enabled bits, A failed
  with the exact 500-rune reason prefix, B healthy with explicit JSON null
  error, duplicate display names when both selected, empty stderr). The prefix
  row pins exit 2, empty stdout, one invalid_flag JSON object naming the prefix,
  and only /healthz + /config.
- changed: this log only.
- ran: fixture lint through the real pipeline in a scratch copy of the tree
  (/tmp/0346/0347/blip, nothing written outside /tmp): a lint test measured
  fixture /config = 2386 bytes, 2 engines, [0] = 501 runes enabled=true,
  [1] = 501 runes enabled=false, shared 500-rune prefix = true; fixture /search
  = 2659 bytes, query "blip-doctor", results 0, one unresponsive entry
  [A 501 runes, reason 501 runes]; prefix 500 runes/1000 bytes; A and B 501
  runes; reason 501 runes. Through the real pipeline: healthz true (204),
  preflight error nil, Config engines[0]/[1] = 500 runes each (capped, identity
  lost), Probe(full A) ok=false results=0 error=500 runes/1500 bytes, all 界,
  Probe(full B) ok=true results=0 error="".
- ran: scratch search lint -> fixture 1 /config exactly 8388608 bytes with an
  8388319-rune name, Config measured 500 runes; fixture 2 /config 890 bytes,
  raw engines[0].name 501 runes enabled=true, engines[1] "brave" enabled=false,
  Config measured 500 runes.
- ran: scratch CLI lint, measured baseline rows (today's identity loss):
  default exit 0 (want 5), all engines exit 0 (want 5), named full A exit 2
  (want 5), all+named full B exit 2 (want 0), named prefix exit 0 with two
  prefix probes (want 2).
- ran: scratch copy with a simulated Task 1 fix (Config keeps the full name;
  doctor caps only the emitted name) -> all seven pins PASS, and
  `go test ./...` in that copy is fully green. The simulated fix lives only in
  /tmp; the repo implementation is untouched.
- ran: scratch copy reverted to the base implementation -> exactly the seven
  new/revised pins fail (5 CLI subtests + 2 search tests), all other packages
  and tests ok.
- ran: repo gate `go build ./... && go vet ./... && gofmt -l .` -> BUILD_OK,
  VET_OK, gofmt empty.
- ran: repo `go test ./... -count=1` -> FAIL only internal/cli
  (TestDoctorProbeEngineIdentity, all five subtests) and internal/search
  (TestConfigEngineNameAtCapKeepsFullName, TestConfigTwoEnginesKeepFullNames);
  config, egress, instance, read, runtime, state all ok.
- ran: `go test ./internal/search -run 'TestConfigEngineNameAtCapKeepsFullName|TestConfigTwoEnginesKeepFullNames' -v`
  -> red: name returned as 500 runes, want complete 8388319 (resp. 501) runes.
- ran: `go test ./internal/cli -run TestDoctorProbeEngineIdentity` -> red on
  exit code per row (0/0/2/2/0 vs want 5/5/5/0/2), which is the identity loss
  as measured above.
## Cases and measured baselines (base 8f693b6)

1. search: 8 MiB at-cap /config, one 8388319-rune name. RED — Config returns
   the first 500 runes ("engine-nnnn…"). Fixture facts measured: body exactly
   8388608 bytes, name 8388319 runes, enabled true.
2. search: 890-byte /config, 501-rune enabled name then disabled "brave". RED —
   engines[0].name 500 runes; want the full 501-rune name with enabled=true and
   brave/false in body order.
3. CLI default: RED — exit 0, one ok row named with the prefix; the probe sent
   engines=500 runes. Want exit 5, probe engines = full A (501 runes), row
   ok=false with the 500-rune 界 reason.
4. CLI --all-engines: RED — exit 0, two healthy prefix rows, two prefix probes.
   Want exit 5, probes full A then full B, A failed, B healthy with null error,
   identical 500-rune display names.
5. CLI --engines full A: RED — exit 2 "unknown engine" (full A is not the
   capped key). Want exit 5 with exactly one probe of full A.
6. CLI --all-engines --engines full B: RED — exit 2. Want exit 0, one probe of
   full B, one disabled healthy row with explicit JSON null error.
7. CLI --engines prefix: RED — exit 0, both candidates probed (prefix matches
   both capped names, and B is healthy). Want exit 2, empty stdout, one
   invalid_flag object naming the prefix, only /healthz and /config recorded.
