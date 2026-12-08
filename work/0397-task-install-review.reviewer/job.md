---
agent: reviewer
files: []
---

## Why

This is only an opt-in dev-VM Task workflow. Build exactly once using the existing
`build` task; then use the successful, nonempty native Go 1.27.3 `go env GOBIN`
result as-is. Build or query errors must precede teardown and copy. Teardown
must be exactly `instance down` with the selected destination's old executable
when present, otherwise with `./bin/blip`; never select from PATH or restart.
Preserve teardown diagnostics and warn on stderr before proceeding to a copy
that can still succeed. Copy the exact artifact with executable permissions to
the exact destination, create parents, and emit the full success line only
when copied. Docs must explain the PATH caveat, normal nerdctl, best-effort
warning and no restart. Existing workflows must remain unchanged.

Measurements on the committed candidate: literal Go gate clean; Task lists all
four workflows. Real Task and Go built and installed byte-identical 0755 files
under scratch default/custom GOPATH, saved GOBIN, and exported GOBIN overriding
the saved setting (settings with spaces). A PATH decoy was untouched. With no
old CLI or state record, inert nerdctl logged only labelled list, stop, remove.
Old recorders verified exactly one `instance down` after candidate build and
before replacement, including a failure that preserved stderr and warned.
Build error, failed/empty resolution, and real permission-denied copy each
failed without an emitted success line; prior binaries were preserved. Task's
normal stderr recipe echo is not an emitted success line. No host CLI, real
Go settings writes or real instance are permitted. Review only; no running
`task install` in the checkout or touching host state.

## Do

Review `44e32b6b30afd71d1a09261d8fdf0515eb40fa04..0e58033149597cb87d757c728dcb1596aca23e5a` against the settled rules in this job.

Acceptance (context only): `Literal Go gate is green; all 10 approved disposable Task/Go cases passed.`


## Read

- `/tmp/pi-reviewer-0397-akgx71r1/diff.patch` - patch
- `Taskfile.yml` - source at review head
- `AGENTS.md` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
