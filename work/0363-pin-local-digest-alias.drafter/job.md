---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Real nerdctl 2.4.2 reports `image not available` for `create --pull never repo@digest` after pulling latest only, even when image inspect on `repo@digest` succeeds. Explicit `nerdctl tag repo:latest repo@digest` registers a locally usable alias; create then succeeds even after retagging latest. Docker-shape container `.Image` remained unchanged on retag. The pin must be verified against the original digest and happen before destruction, only on create/recreate.

## Do

Correct the 0362 PATH fixture to require exact local `tag <selected :latest> <repo@digest>` and native validation of that digest alias before default create. Model the later mutable lookup returning C separately from the alias lookup (which returns B); do not require `tag` for healthy reuse or explicit refs. Pin a refresh where alias registration fails and one where verification finds a wrong digest, each exit 4 `pull_failed`, healthy old instance and files unchanged. New checks red on the base for missing eligible default machinery; existing freeze classifications unchanged. Keep edits in scope and minimal, test through Up, no commit.

## Read

- `internal/instance/instance_test.go` M16 fixture and cases, task 1 relevant parts in `work/0360-latest-searxng-image.architect/job.md`.

## Done when

Focused freeze has intended reds; formatting clean. Report exact argv/fixture and new failures.

## Stop if

A case cannot be expressed at the boundary without weakening the contract.
