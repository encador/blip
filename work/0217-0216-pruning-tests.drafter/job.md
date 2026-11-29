---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/cli/doctor_test.go
  - internal/search/search_test.go
---

## Why

Task 7 of work/0173-m8-defects.architect/job.md (D12/D13): the
embedded settings.yml prunes to a measured working set with
`use_default_settings: {engines: {keep_only: [...]}}`. The green list
is frozen from live measurement on this machine (2026-11-27): 12
entries, 11 of them enabled — google cse, google cse images, github,
stackoverflow, superuser, askubuntu, mdn, mankier, brave.images,
pexels, wikicommons.images — plus `brave` kept disabled because it
defines the network `brave.images` needs (upstream `KeyError: 'brave'`
without it, measured). Everything else is pruned: duckduckgo is
unresponsive (CAPTCHA class), wikipedia/wikidata answer nothing from
the container (en.wikipedia.org 403s the container's egress), bing
images is flaky, and the rest answer nothing.

The exact final settings.yml bytes are frozen at
/tmp/0216/final-settings.yml — copy them verbatim; they are what the
writer will embed.

## Do

Freeze the Fake cases (they must fail for the intended reason now —
the embedded settings still lack keep_only — and everything else
stays green):

1. `internal/instance/instance_test.go`: `testEmbeddedSettings`
   becomes the frozen bytes from /tmp/0216/final-settings.yml
   verbatim (same style as today: a raw byte literal, one trailing
   newline, no leading blank line). Every existing pin that compares
   against it — the settings file `up` writes, the
   `com.blip.settings-sha256` label, the label-mismatch recreate
   case (Case 7, the `up` decision table's recreate path) — then
   carries the new bytes and the new digest. Additionally add one
   explicit case asserting the embedded bytes carry the keep_only
   list (all 12 engine names present, `use_default_settings` no
   longer the bare `true`) — measure what is honest to assert
   against the real embedded `settingsBytes` (a plain
   `bytes.Contains`/ Fields check is fine; no YAML dependency).
2. `internal/cli/doctor_test.go`: case 4 of the contract —
   `--all-engines` probes the full /config list unchanged. Existing
   cases 6/7/9 already cover this shape; verify by running them; add
   nothing unless a gap is measured (e.g. if no existing case pins
   that the default probe set is the enabled engines of /config —
   the set that shrinks with the enabled set — add it only if
   missing).
3. `internal/search/search_test.go`: in scope only if a Fake case is
   needed there; the live smoke (general query and `!gh` bang over
   the pruned set) is the runner's, not a Fake case. If nothing is
   honestly pinnable there, do not touch the file and say so in your
   log.

Do not touch non-test files. Run the full suite before and after; the
new/changed cases must fail for exactly the intended reason (the
embedded bytes do not yet carry keep_only), everything else green.

## Read

- /tmp/0216/final-settings.yml — the frozen bytes, verbatim
- internal/instance/instance_test.go — testEmbeddedSettings, the
  sha256 label pins, Case 7 (the recreate path)
- internal/cli/doctor_test.go — the probe-set cases
- work/0173-m8-defects.architect/job.md task 7 — the contract
- AGENTS.md — the project gate and the fixture traps

## Done when

- the new/changed cases are in, failing for the intended reason,
  everything else green
- `go test ./... -count=1` recorded in your log with the failing
  case names

## Stop if

- a case cannot be produced through the real pipeline
