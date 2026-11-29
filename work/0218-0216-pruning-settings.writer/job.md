---
agent: writer
files:
  - internal/instance/settings.yml
---

## Why

Task 7 of work/0173-m8-defects.architect/job.md (D12/D13): the
embedded settings.yml prunes 80 stock engines to a measured working
set. The Fake cases are already frozen (commit 44abe1e,
`internal/instance/instance_test.go`): `testEmbeddedSettings` now
holds the pruned bytes and every digest/label/recreate pin fails only
because `internal/instance/settings.yml` is still the unpruned file.
The green list was measured live on this machine (2026-11-27) — 12
keep_only entries, 11 enabled (google cse, google cse images,
github, stackoverflow, superuser, askubuntu, mdn, mankier,
brave.images, pexels, wikicommons.images) plus `brave` kept disabled
because it defines the network `brave.images` needs (upstream
`KeyError: 'brave'` without it, measured on the pinned image).

## Do

Replace the bytes of `internal/instance/settings.yml` with
/tmp/0216/final-settings.yml — byte for byte, verbatim (917 bytes,
one trailing newline; note the comment lines and the keep_only block
come first, `use_default_settings` is now a mapping, the other
sections are unchanged). No other file. The sha256 of the frozen
bytes is bbe56c0830120f55e540b8d775fe10004a60b95105b839e2588040b0d7536aa1 —
verify `sha256sum internal/instance/settings.yml` matches it after
the write, then run the project gate:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
— every frozen case must go green; nothing else may change.

## Read

- /tmp/0216/final-settings.yml — the exact bytes to embed
- internal/instance/instance_test.go — the frozen pins
  (testEmbeddedSettings, TestEmbeddedSettingsKeepOnly)
- work/0173-m8-defects.architect/job.md task 7 — the contract
- AGENTS.md — the project gate

## Done when

- settings.yml is the frozen bytes (digest above), no other file
  touched
- the full project gate is green; the run recorded in your log

## Stop if

- the frozen bytes fail a pin for any reason other than the digest
  mismatch being closed
