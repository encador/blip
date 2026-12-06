---
agent: reviewer
files: []
---

## Why

This is a YAML-only managed settings change plus the existing test fixture/allow-list update. Exact stock keep-list: `google cse`, `google cse images`, `github`, `stackoverflow`, `mdn`, `duckduckgo`, `brave`. Keep only the two explicit `disabled: false` overrides for `duckduckgo` (stock `!ddg`, pinned source confirms `https://html.duckduckgo.com/html/`) and `brave` web. Other engines inherit stock. `google cse images` is the only image engine. No changes to other settings, runtime, dependencies, networking, image, CLI or tests beyond the existing fixture and allow-list assertion; preserve depth, mode, digest, provisioning and recreation guards. Provider success for DuckDuckGo and Brave is observational only.

Measured: fixture is byte-identical to expected candidate YAML. Against old YAML, twelve top-level instance cases fail for changed bytes, digest or keep-list; all seven other test packages pass. Frozen fixture YAML overlay passes the complete instance suite. Independently ran candidate project gate: all green, no formatter hits. Live matrix is a separate runner check, not an assumed fact.

## Do

Review `7041f1e97236f22f06bfd837602f12aa94284b94..54076913d5a6cf1f0d905581fdfce727f7dbb764` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0358-6az4agmk/diff.patch` - patch
- `internal/instance/settings.yml` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
