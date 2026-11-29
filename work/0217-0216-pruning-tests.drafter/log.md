---
status: done
---
## State
Base: 7c45ee83fc8ac463f58bcdc1d17f4c9741762a06
Done: `testEmbeddedSettings` frozen to /tmp/0216/final-settings.yml verbatim
(same raw-literal style; the interior backticks around `brave` in the
comment force one `"..."` concatenation inside the raw string), so every
pin that reads it — the settings file `up` writes, the
`com.blip.settings-sha256` label, Case 7's recreate path, Case 10's
compare table, the rewrite-mode pin — now carries the new bytes and the
new digest. Added `TestEmbeddedSettingsKeepOnly` (12 engine names under
`keep_only`, `use_default_settings: true` gone) with a plain
line-based `keep_only` extractor, no YAML dependency. doctor_test.go and
search_test.go untouched (reasons below).
Blocked: -
## Work
- read: work/0217-0216-pruning-tests.drafter/job.md
- read: /tmp/0216/final-settings.yml
- read: internal/instance/settings.yml
- read: internal/instance/instance_test.go (top helpers through Case 11,
  Case 10 table, Case 7, Pin 3 rewrite; test list)
- read: internal/cli/doctor_test.go (header, probe fixtures, Cases 1–10)
- read: work/0173-m8-defects.architect/job.md (task 7)
- read: AGENTS.md (project + ~/.pi/agent)
- changed: internal/instance/instance_test.go - `testEmbeddedSettings`
  replaced with the frozen 917 bytes verbatim (doc comment restated to
  the pruned working set, D12/D13) and `TestEmbeddedSettingsKeepOnly` +
  `testKeepOnlyEntries` added after Case 10 (task 7 case 3: keep_only
  list of 12 names, no bare `use_default_settings: true`).
- not changed: internal/cli/doctor_test.go - task 7 case 4 asks for
  `--all-engines` over the full /config list unchanged; measured no gap:
  Case 5 (TestDoctorProbeDisabledEngineNotProbed) + Case 1
  (TestDoctorProbeHealthy) already pin the default probe set as exactly
  the enabled engines of /config in /config order, and Case 6
  (TestDoctorProbeAllEngines) pins all three, disabled included. Ran
  `go test ./internal/cli/ -run TestDoctorProbe -v`: every case PASS.
- not changed: internal/search/search_test.go - nothing honestly
  pinnable: keep_only is consumed server-side by SearXNG's settings file;
  the search client surface (Do, Probe, Config, Healthz) does not change,
  and the job leaves the pruned-set search smoke to the runner's live
  pass.
- ran: `go test ./... -count=1` before the edit -> all packages ok
  (instance 14.1s), baseline green.
- ran: sha256sum on /tmp/0216/final-settings.yml
  (bbe56c0830120f55e540b8d775fe10004a60b95105b839e2588040b0d7536aa1,
  917 bytes) and internal/instance/settings.yml
  (0af3d58394e35f439f530e6aea953a75d1fade513693b8817ccbc7cad892c83e,
  428 bytes) -> fixture digest differs from the still-embedded digest, as
  the frozen case expects.
- ran: /tmp/0217-0216-pruning-tests.drafter/lint.go over both files ->
  frozen: bytes=917 bare_true=false keep_only=true entries=12
  ["google cse" "google cse images" "github" "stackoverflow" "superuser"
  "askubuntu" "mdn" "mankier" "brave" "brave.images" "pexels"
  "wikicommons.images"]; current embedded: bytes=428 bare_true=true
  keep_only=false entries=0. The new case's two facts are real in the
  fixture and absent from the current embedded bytes (intended reason).
- ran: /tmp/0217-0216-pruning-tests.drafter/extr.go (go/ast evaluation of
  the actual `testEmbeddedSettings` expression in the edited test file) ->
  test literal bytes=917 sha256=bbe56c08…6aa1, frozen file bytes=917
  sha256=bbe56c08…6aa1, verbatim=true, so the var is the frozen bytes
  byte-for-byte (including the two comment backticks).
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no gofmt
  hit.
- ran: `go test ./... -count=1` after the edit -> only
  internal/instance fails, 10 failures, all from the one intended cause
  (embedded settings.yml still the unpruned 428 bytes):
  TestUpColdStart (label pin: 0af3d583… vs bbe56c08…),
  TestUpSettingsLabelMismatchRecreates (settings bytes + recreated label),
  TestUpSettingsCompare/equal_bytes_are_left_alone and
  /differing_bytes_are_overwritten (bytes), TestUpSettingsModeOnRewrite
  (bytes), TestEmbeddedSettingsKeepOnly (bare `use_default_settings:
  true` present, no keep_only), and TestUpIdempotent,
  TestUpIdempotentShortListedID, TestUpIdempotentShortRecordedID (seeded
  with the new digest, so `up` recreates; the fresh container's healthz
  never answers -> exit 4 start_failed after the 30 s poll — same cause).
  Everything else green: cli, config, egress, read, runtime, search,
  state all ok.
- ran: fixture-lint simulation in /tmp/0217-0216-pruning-tests.drafter/sim
  (copy of the tree with internal/instance/settings.yml replaced by the
  frozen bytes) -> `go test ./internal/instance/ -count=1` ok, 14.1 s,
  zero failures: with the frozen bytes embedded, every changed pin and
  the new case pass, so the red above is exactly the writer's missing
  keep_only.
