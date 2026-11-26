---
agent: writer
files:
  - internal/search/instance.go
---

## Why

Review 0120's surviving finding (work/0120-preflight-entry-shape-fix-review.reviewer/log.md):
the `Preflight` doc's general sentence says "a 2xx body unusable as a search
response is KindUnreachable", but `search.Do` also rejects a body whose
top-level `rawEnvelope` decode fails (e.g. `unresponsive_engines` wrongly
shaped) — a rejection the preflight deliberately does not mirror. The contract
(DESIGN §8, DECISIONS ddd9c68) names the M2 `results`-key rules as the
preflight's scope, and that scope is already stated accurately in the same
comment's results step. Only the general sentence overstates.

## Do

Correct the general sentence of `Preflight`'s doc comment
(internal/search/instance.go, the "a transport error, a bad base URL or a 2xx
body unusable as a search response is KindUnreachable" sentence and, if needed
for coherence, the sentence that follows it) so it claims only the results-key
rules — not full-search-response equivalence with `search.Do`. In particular,
it must no longer imply that a 2xx body `search.Do` rejects via its
`rawEnvelope` decode (e.g. a wrongly shaped `unresponsive_engines`) fails the
preflight; the preflight mirrors only the results steps, and that narrower
claim must read as deliberate. The results step that follows in the comment
is accurate as written and should keep its meaning, whatever wording you
settle on.

Constraints:

- **Comment-only.** No code change of any kind; behaviour identical.
- No test edits, no other files. No new pins; all existing pins stay green
  untouched.
- Keep the comment in the file's existing comment idiom (plain sentences,
  design references inline); do not restructure the function.

## Read

- internal/search/instance.go — `Preflight`'s doc comment and body; the
  results step already in the comment.
- internal/search/search.go — `Do`'s `rawEnvelope` top-level decode, the
  results-key rules the preflight does mirror.
- work/0120-preflight-entry-shape-fix-review.reviewer/log.md — the finding.

## Done when

- The diff over internal/search/instance.go is comment-only.
- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  green, tree clean.
- The doc no longer claims search-response equivalence: a reader of the
  comment alone knows the preflight checks only the results-key rules, and
  that `search.Do`'s rawEnvelope rejections (e.g. wrongly shaped
  `unresponsive_engines`) are out of its scope on purpose.

## Stop if

- You find the results step's own claims inaccurate, or any code change
  seems needed — report it; do not code it.
