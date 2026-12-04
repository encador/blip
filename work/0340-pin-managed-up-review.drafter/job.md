---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Review of the green managed-up candidate found its equal-bytes exact-mode comparison ignores Linux special bits, plus boundary gaps. Pin these in the existing M13 tests, table-driven where possible.

## Do

- Red: add an equal-byte 01644 fixture (os.ModeSticky|0644), explicitly chmod and stat to verify the special bit is present. At Create and after still same inode/bytes/mtime but mode exactly 0644 including special-bit mask; adapt test assertions as needed without altering old cases.
- Green: localhost instead of 127.0.0.1 (add URL table row). Running with published 0 or 70000 must refuse with URL disagreement, no HTTP/pull/mutation or file change. Cold with fake published 70000 must exit 4 start_failed, stop then remove, no URL/record.
- Green: one representative running persistent redirect under caller deadline. A local Fake wrapper's Pull should observe canceled context and return its error, so expect pull_failed and no stop/remove or file changes after repeated GET /healthz only. Preserve existing recreate semantics (do not assert cold-start error here).
- Green: equal bytes with unreadable mode 0000 on Linux under effective UID without read override, exit 5 settings_write before create and no pull/record; capability-aware skip if fixture is actually readable (or reuse existing failure table).
- Make the cold direct-response stat capture nonblocking on extra retries so that a regression fails instead of hanging the HTTP server. Tighten cold persistent deadline assertion with ctx.Err() if useful. Do not expand test scope elsewhere.

## Read

`internal/instance/instance_test.go`, `internal/instance/instance.go` for public lifecycle context, `internal/runtime/fake.go` if necessary.

## Done when

Current candidate green for all review pins except sticky mode, which must fail for the special bit (not test setup). Run focused tests and record results/names in log. No commit; /tmp/0335 for scratch.

## Stop if

A required boundary cannot be observed with public operations in the scoped test file.
