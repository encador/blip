---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Candidate review found no defects, but a few in-scope behavioral gaps. Add representative pins, all expected green now; use existing tests and fixture idioms, no new harness or production changes.

## Do

1. Pin stale recorded ID + canceled caller while a backend returns nil from Pull: exit 4 pull_failed, empty stdout, zero create/start attempts, stale state deleted. This represents both cold pull cancellation and its stale composition. Extend an existing cold/stale row if practical.
2. Parameterize existing `TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef` (or minimal reuse of its fixture) to exercise an explicit immutable digest and dated ref through Detect/real nerdctl argv, not just Fake: one exact pull, same selected create ref/label/state, no extra image ops or M16 flags. Preserve default retry pin.
3. On the already-pinned settings-mismatch successful replacement, a healthy repeat must use same URL/ID, exact file content/metadata, only reads and no pull. Use this representative replace/reuse composition once.
4. Strengthen existing adopt refusal and state-mismatch cases to log/assert no pull even if it would succeed; URL rejection may already pin no pull, do not duplicate. Preserve refusal no probe/write where pinned. Only `internal/instance/instance_test.go` allowed.

## Read

Existing instance tests and their helpers, `work/0382-review-pull-on-create.reviewer/log.md` uncovered cases. Exact candidate gate already green.

## Done when

Named cases and exact gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` all green; log exact assertions/names/results. No commit.

## Stop if

An expected green pin fails; report observed behavior and keep the scoped pin for runner verification.
