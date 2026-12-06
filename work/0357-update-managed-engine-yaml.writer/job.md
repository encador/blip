---
agent: writer
files:
  - internal/instance/settings.yml
---

## Why

Ship M15 managed defaults without changing the runtime/CLI, upstream access or unrelated settings. Provider success is not an enablement rule for DuckDuckGo and Brave.

## Do

Make the scoped embedded `settings.yml` exactly DESIGN §10's YAML: seven `keep_only` names (google cse, google cse images, github, stackoverflow, mdn, duckduckgo, brave), with only duckduckgo and brave explicitly overridden `disabled: false`, other engines inheriting stock. Keep DuckDuckGo stock HTML (`!ddg`); no custom endpoint, image or web variant. google cse images is the sole image engine; brave is the web engine. Remove the old engine-selection comment, preserve all other lines. No runtime work, test edits, commits or branch operations.

## Read

- `DESIGN.md` §10, `internal/instance/settings.yml` and `internal/instance/instance_test.go` (`testEmbeddedSettings`, `TestEmbeddedSettingsKeepOnly`, `TestUpColdStart`, `TestUpSettingsLabelMismatchRecreates`, compare/mode and idempotence tests).

## Done when

`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` passes with no formatter hits. Runner owns the real managed acceptance matrix.

## Stop if

Any change outside the embedded settings is necessary.
