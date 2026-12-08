---
agent: reviewer
files: []
---

## Why

The tooling-only change replaces the old wrapper and isolated live helper with exactly three public Task v3 workflows. `build` executes `go build -o bin/blip .` from a tree without `bin/`; only root `/bin/` is ignored. `test` runs `go test ./... -count=1`. `check` runs build-all, vet, `gofmt -l .`, then the same tests; it stops on first failure, fails on any vet/formatter output on either stream even at exit zero, preserves diagnostics (including newline-only), and never formats in place. Tasks require no daemon. No product Go code/tests or historical records may change. Docs must retain the literal gate and vulnerability-scan guidance, describe approved direct `./bin/blip instance up/down` after `task build`, warn of existing instance teardown in normal rootless nerdctl/Blip state, and not prescribe isolation, shims, CNI setup or rootful fallback.

Measured at this head: literal gate passed silently for vet/formatter; real Task v3.55.0 passed 15 PATH-controlled rows covering exact argv/order, stage failures, silence on nonzero vet/formatter, and exit-zero stdout/stderr including newline-only for both stages. The Task interpreter alone dropped a newline in the first draft, so the candidate uses inline POSIX `sh` for those two stages; the frozen diagnostics passed. Fresh archived tree listed only build/check/test, built a runnable version with no `bin/`, matched root-only ignores, and ran both real test/check without changing the non-bin tree. Current-user rootless live start with default ref returned canonical URL, one running ID and loopback 200 health/config with all seven expected engines; repeat up kept URL and full ID; down left neither a labelled container nor active state. No repeat live execution is authorized for this review.

## Do

Review `e9130fbb940555f68149bfcdeb83a18362d2a0a0..b6c1c920bfa5f7d0782a53aa92a0dfe97e399cfd` against the settled rules in this job.

Focus on the Taskfile, ignore and docs plus whether the obsolete paths were fully deleted; the bulk deletion is not new behavior to audit. No tracked test additions. Do not modify files outside your log.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0394-vhqm1gdf/diff.patch` - patch
- `Taskfile.yml` - source at review head
- `.gitignore` - source at review head
- `AGENTS.md` - source at review head
- `scripts/check` - deleted at review head; use the patch
- `cmd/managed-smoke/main_linux.go` - deleted at review head; use the patch
- `cmd/managed-smoke/main_linux_test.go` - deleted at review head; use the patch


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
