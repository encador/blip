---
status: done
---
## State
Base: 098a53ff05ed3afa719352ba5c18702a96ff5b91
Done: Corrected the CLI identity fixture so the preflight (no engines key) gets
  results [] and no failures while every per-engine reply still carries results
  [] with A unresponsive. Rewrote the five-row test to compare the decoded
  path/query trace whole and each emitted engines[] row by decoded raw map, with
  enabled/ok/results/error required as emitted false/zero/null; removed the
  built-string self-checks and duplicated per-value checks. Fixed the search
  two-engine comment that implied the long name and "brave" collide at 500
  runes. Re-measured every fixture through the real pipeline. At base the seven
  pins fail only on identity loss and every other test passes; in a scratch copy
  with Task 1's behaviour simulated all seven pass and the full suite is green.
  Only the two allowlisted test files plus this log changed; no commits.
Blocked: -
## Work
- read: work/0348-tighten-doctor-identity-freeze.drafter/job.md and log.md
- read: work/0345-doctor-probe-identity.architect/job.md (Task 1 case list)
- read: work/0347-pin-doctor-probe-identity.drafter/log.md and
  work/0346-doctor-probe-identity.runner/log.md
- read: internal/search/search_test.go (2164 lines), internal/cli/doctor_test.go
  (1922 lines)
- read: internal/search/instance.go (Config cap, Probe exact match),
  internal/cli/doctor.go (selection, request construction, echo)
- read: internal/testutil/testutil.go (ConfigBody, SearchBody, Respond paths)
- read: internal/cli/cli_test.go:1-60 (runCLI, decodeErr),
  internal/cli/config_test.go:1-40 (isolateConfigEnv)
- changed: internal/cli/doctor_test.go - split the identity fake's /search
  answer on the engines key (preflight: results [] no failures; per-engine:
  results [] with A/501-rune reason), and replaced the test body's
  constructed-string self-checks, repeated value checks and verbose dumping with
  a whole decoded trace comparison plus a full raw-map row comparison. Exact
  case values (exit codes, probe order, full engine values, 500-rune display
  prefix, 500-rune failed reason, explicit nulls, false, zeros) are unchanged.
- changed: internal/search/search_test.go - corrected
  TestConfigTwoEnginesKeepFullNames' comment: the 501-rune name is over the
  display cap and "brave" is a non-colliding control.
- changed: this log only. Scratch lint/fix files live under /tmp/0346/0348.
- ran: fixture lint (scratch copy, real pipeline) -> CLI fixture: prefix 500
  runes/1000 bytes, A and B 501 runes/1001 bytes sharing the prefix, reason 501
  runes/1503 bytes; /healthz 204; /config 200, 2386 bytes, 2 engines: [0] 501
  runes enabled=true, [1] 501 runes enabled=false; preflight /search 200, 148
  bytes, results 0, no unresponsive entry; per-engine /search for A and B 200,
  2659 bytes, results 0, one unresponsive entry naming A (501 runes) with the
  501-rune reason; pipeline Config at base returns 2 engines each 500 runes
  (identity lost), Preflight nil, Probe(A) ok=false results=0 error=500 runes,
  Probe(B) ok=true results=0 error 0 runes.
- ran: fixture lint for the search fixtures through the real pipeline ->
  at-cap /config 8388608 bytes with an 8388319-rune name, Config base returns
  500 runes; ordered /config 890 bytes with engines[0].name 501 runes
  enabled=true and engines[1] {"brave", false}, Config base returns 500 runes.
- ran: `go test ./internal/cli -run TestDoctorProbeEngineIdentity -v` -> RED
  on identity alone: default exit 0 (want 5), all engines 0 (want 5), named full
  A 2 (want 5), all + named full B 2 (want 0), named prefix 0 (want 2).
- ran: `go test ./internal/search -run
  'TestConfigEngineNameAtCapKeepsFullName|TestConfigTwoEnginesKeepFullNames' -v`
  -> RED: 500 runes returned for the 8388319-rune and 501-rune names.
- ran: repo gate `go build ./... && go vet ./... && gofmt -l . && go test ./...
  -count=1` -> build/vet clean, gofmt empty, tests fail only the five CLI
  subtests and the two search pins; config, egress, instance, read, runtime,
  state all ok.
- ran: scratch copy with Task 1 simulated (Config keeps full /config names,
  doctor caps only the emitted name) -> all seven pins PASS and the full suite is
  green; scratch edits were not applied to the repo.
- ran: `diff -u` against backups and `find -newermt` -> only
  internal/cli/doctor_test.go and internal/search/search_test.go changed before
  this log; no implementation file changed.
- ran: one read-only `git log --oneline -3` at the start (no status/diff/add/
  commit/checkout/stash; no working-tree or index command) -> 098a53f at HEAD.
## Cases and measured baselines (base 098a53f)

1. search: 8 MiB at-cap /config, one 8388319-rune name. RED - Config returns the
   first 500 runes. Fixture: body exactly 8388608 bytes, name 8388319 runes.
2. search: 890-byte /config, 501-rune enabled name then disabled "brave". RED -
   engines[0].name is 500 runes; want the full 501-rune name with enabled=true
   and brave/false unchanged in body order.
3. CLI default: RED - exit 0, one healthy row, probe sent engines=prefix (500
   runes). Want exit 5, preflight then full A, one enabled failed row with the
   500-rune name and reason.
4. CLI --all-engines: RED - exit 0, two healthy rows, two prefix probes. Want
   exit 5, full A then full B, A enabled/failed, B disabled/healthy with an
   explicit JSON null error, identical 500-rune display names.
5. CLI --engines full A: RED - exit 2 (full A is not the capped key). Want exit
   5, preflight then exactly full A, the same failed row as default.
6. CLI --all-engines --engines full B: RED - exit 2. Want exit 0, exactly full
   B, one disabled healthy row with an explicit JSON null error.
7. CLI --engines prefix: RED - exit 0, both candidates probed. Want exit 2,
   empty stdout, one invalid_flag stderr object naming the prefix, and only
   /healthz and /config recorded.
