---
status: done
---
## State
Range: 53061641d616f4a32bc453a9655e2aa9ec319f9f..ee0a0fab2cd0c73f06858b58357a1177961b5ab8
Blocked: -
## Work
- read: work/0219-0216-pruning-review.reviewer/job.md
- read: /tmp/0219/diff.patch
- read: internal/instance/settings.yml
- read: internal/instance/instance_test.go (lines 1-180; new hunk at 1228-1306 read via the patch)
- grep (hits only, not opened): internal/instance/instance_test.go and internal/instance/instance.go for settingsBytes, testEmbeddedSettings, sha256, settingsDigest, LabelMismatch
- acceptance gate: not run (reviewer has no shell); verdict below is by reading only
## Findings
- internal/instance/instance_test.go:1241 - testKeepOnlyEntries matches `keep_only:` and `- ` lines on trimmed text with no indentation check, so TestEmbeddedSettingsKeepOnly passes a settings file whose keep_only sits at the wrong depth (e.g. top level, or directly under use_default_settings without `engines:`), which SearXNG would ignore, loading all engines again.
- internal/instance/instance_test.go:173-176 - the contract names "the digest pins in instance_test.go"; the file has no literal digest. testSettingsSHA256() is computed from the test's own copy (line 86), so no fixed value pins the new bytes; drift is caught only by the bytes.Equal comparisons at 570, 998, 1217, 1699.
## Uncovered
- settings.yml with `keep_only:` at top level (or under `use_default_settings:` with no `engines:` level), action: run TestEmbeddedSettingsKeepOnly; expected: failure, since SearXNG would not apply the filter. The helper is indentation-blind, so this currently passes.
- up on an existing instance whose settings file on disk holds the pre-pruning bytes (`use_default_settings: true`) and whose label carries the old stock digest, action: up; expected: recreate with the pruned bytes written. Only the generic LabelMismatch case is read; this specific pairing was not.
