---
agent: reviewer
files: []
---

## Why

Task 7 of work/0173-m8-defects.architect/job.md (D12/D13): the
embedded settings.yml prunes 80 stock engines to a working set
measured green live on this machine (2026-11-27), and the Fake pins
carry the new bytes. Two commits: the frozen test cases first
(44abe1e), then the embedded bytes (ee0a0fa).

Measured library/output context the corner cases depend on (all
measured live against the pinned image 2026.11.23-a7163d091):
- `brave.images` needs the `brave` engine's network definition:
  without `brave` in keep_only the worker dies at boot with
  `KeyError: 'brave'` (searx/network/network.py initialize) — hence
  `brave` is in the list though disabled by default.
- The stock entrypoint rewrites `server.secret_key` only when
  creating settings from its template; blip's `up` passes a
  `SEARXNG_SECRET` env instead, so the pruned settings need no
  secret_key of their own.
- With `use_default_settings` as a mapping, the general/search/
  server/outgoing sections still merge over the defaults (verified
  live: formats json, limiter disabled, public_instance false).
- keep_only matches the stock settings' literal engine `name:`
  values (verified against the image's settings.yml: `google cse`,
  `google cse images`, `brave.images`, `wikicommons.images`, ...).
- `!gh` resolves through the github engine (measured: 10 results);
  `!wp` after pruning degrades to blip's unknown-bang warning — the
  designed behaviour, since wikipedia answers nothing from this
  machine's container egress (en.wikipedia.org 403).

## Do

Read the patch at `/tmp/0219/diff.patch` (range `53061641d616f4a32bc453a9655e2aa9ec319f9f..ee0a0fab2cd0c73f06858b58357a1177961b5ab8`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The frozen cases (contract, task 7 of the architect job):
1. Live: `doctor --probe` over the pruned set → wall ≤ 25 s, every
   probed engine ok. (Measured by the runner: 8.6 s, all 11 ok.)
2. Live: a general query and a `!`-bang query return results from
   the pruned set. (Measured: 10 via google cse, 10 via github.)
3. Fake: the embedded settings bytes carry the keep_only list; the
   settings-sha256 label pin matches the new bytes; the up decision
   table's recreate path is exercised (TestUpSettingsLabelMismatch-
   Recreates and the digest pins in instance_test.go).
4. Fake: `--all-engines` unchanged (probes the full /config list;
   existing doctor cases 5/6/7/9 pin this — after pruning /config
   itself lists only the 12 kept engines, which is inherent to
   keep_only and covered by the existing Fake cases).

## Read

- `/tmp/0219/diff.patch` - the patch under review
- `internal/instance/settings.yml` - changed by the patch
- `internal/instance/instance_test.go` - changed by the patch
- work/0173-m8-defects.architect/job.md - the contract (task 7)
- AGENTS.md - the project gate

## Done when

- every finding carries evidence; the acceptance verdict is stated

## Stop if

- the patch cannot be judged from the diff and the named files
