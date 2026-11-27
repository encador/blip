---
agent: writer
files:
  - internal/testutil/testutil.go
---

## Why

Review 0098 (task 1b of architect job 0091, M5 — doctor) recorded a
doc-comment defect in `internal/testutil/testutil.go` that rides no
later task: `ConfigBody`'s doc comment misplaces `botdetection`.

## Do

Comment-only fix to `ConfigBody`'s doc comment. Its last sentence
currently reads "… and per-engine extras (categories, tokens, paging,
safe_search, and limiter's botdetection)." That is untruthful:

- `botdetection` is a key of the **top-level `limiter` object** — the
  body renders `"limiter":{"enabled":…,"botdetection":true}`.
- Every engine entry carries exactly four extras:
  `categories`, `tokens`, `paging`, `safe_search`.

Rewrite the comment's last sentence so the two lists are truthful:
the limiter object carries `botdetection`; the per-engine extras are
the four. Keep the rest of the comment's content intact (the version
verbatim, limiter.enabled as the payload bool, public_instance, the
engine list `{name, enabled}` in the given order, and the
drop-by-not-decoding purpose).

Behaviour change: none. No code lines change — comment and
whitespace lines only. No test file is in scope; no new pins; every
existing pin stays green untouched.

## Read

- `internal/testutil/testutil.go` — `ConfigBody` (the doc to fix, and
  the body rendering that proves where `botdetection` sits).

## Done when

- The diff over `internal/testutil/testutil.go` is comment-only
  (whitespace and comment lines only).
- The project gate green:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.
- Tree clean apart from your log.

## Stop if

- You find the comment's other claims also untrue against the
  rendered body — stop and report rather than fixing beyond the
  named sentence.
