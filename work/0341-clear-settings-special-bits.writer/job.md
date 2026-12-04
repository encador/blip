---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

The exact bind-source mode contract is 0644. Runner gate at the frozen pin failed only on `TestUpSettingsEqualBytesMode/sticky_special_bit_cleared`: same bytes at 01644 reach create at 01644 because `.Perm()` drops special bits.

## Do

In `flow.enforceSettingsMode` in `internal/instance/instance.go`, account for setuid/setgid/sticky when deciding whether to skip chmod. Preserve inode/bytes/mtime, skip chmod for mode already 0644, preserve error mapping and all prior ordering. Keep the change local; leave tests and all other code untouched. Do not commit.

## Read

`internal/instance/instance.go`, `internal/instance/instance_test.go` (`TestUpSettingsEqualBytesMode`).

## Done when

Sticky regression passes and `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` is green with no formatter hits. Record evidence.

## Stop if

The exact-mode pin cannot be satisfied within the scoped file.
