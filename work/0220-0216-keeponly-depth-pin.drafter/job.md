---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

The reviewer of the pruning patch (work/0219-0216-pruning-review.reviewer,
finding 1) found `testKeepOnlyEntries` (internal/instance/instance_test.go,
~line 1241) indentation-blind: it matches `keep_only:` and `- ` lines on
trimmed text, so `TestEmbeddedSettingsKeepOnly` would pass a settings file
whose `keep_only:` sits at the wrong depth (top level, or directly under
`use_default_settings:` with no `engines:` level) — a file SearXNG would
silently ignore, loading every engine again.

## Do

Pin the reviewer's case: strengthen `TestEmbeddedSettingsKeepOnly` /
`testKeepOnlyEntries` so the keep_only block is asserted at its exact
nesting — `use_default_settings:` as a top-level mapping key, an
`engines:` line indented under it, `keep_only:` indented under that
(exact indentation of the frozen bytes: two spaces for `engines:`,
four for `keep_only:`), and each entry line indented one level under
`keep_only:` (six spaces, `- name`). A file with the list at any
other depth must fail the test. Then verify against the real
embedded `settingsBytes` (the frozen pruned file in
internal/instance/settings.yml) — the strengthened case must be
green, and a quick simulated wrong-depth variant must fail (run the
simulation in a throwaway copy or by hand-editing the constant
temporarily; never leave the tree dirty).

The full suite must stay green:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

## Read

- internal/instance/instance_test.go — testKeepOnlyEntries,
  TestEmbeddedSettingsKeepOnly
- internal/instance/settings.yml — the frozen bytes the assertion
  must accept
- work/0219-0216-pruning-review.reviewer/log.md — the finding

## Done when

- the strengthened assertion is green on the real bytes and rejects
  the wrong-depth variants
- the full gate is green, recorded in your log

## Stop if

- the real embedded bytes do not satisfy the exact-nesting assertion
  (report the measurement; do not relax it silently)
