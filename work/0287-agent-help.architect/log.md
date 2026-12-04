---
status: done
---
## State
Base: 8fcd7eeb8f425231d77dda0d040c8ee5bc01a361 (dev)
Done: M10 closed — both tasks delivered and squashed (71de94e, 3f11082);
  my closing run green on every bar; the composed document read end to
  end and judged complete.
Remaining: —
Tree: dev, clean at the closing commit.
Blocked: —
## Work
- phase 0: DESIGN §3 (composed help block, --version top-level-only,
  unknown_command/usage hints), DECISIONS 2026-12-02, PLAN M10 row open;
  gate green; commit 46182d2.
- task 1: runner 0288 on task/0288-help-surface; drafter 0289, writer
  0290, reviewer 0291, drafter 0292, writer 0293; delivered; squashed
  as 71de94e; the instance --help up uniformity pin folded into task 2.
- task 2: runner 0294 on task/0294-help-content; drafter 0295, writer
  0296, reviewer 0297, drafter 0298; delivered; squashed as 3f11082.
- closing run: gate green; live binary sweep — all seven --help
  spellings exit 0, every section byte-embedded in the complete
  document, instance up/down/--help-up all the instance section, bad
  --url hides no help, read --version exit 2 invalid_flag, blip help /
  frobnicate carry the --help hint, bare blip the usage hint,
  --version unchanged; the composed document read end to end.
## Decisions
- task 1, outcome delivered: six contradicting frozen pins corrected in
  place — each a pin of the old surface the phase-0 contract supersedes;
  accepted. The parse-error-beats---help rule accepted as uniform. The
  0293 nerdctl image-pull side effect: recorded, no residue. My call:
  `blip instance --help up` prints the instance section (uniform
  routing), pinned into task 2 and corrected in place there.
- task 2, outcome delivered: the runner's two self-taken blocks (the
  unsatisfiable case-preserving-regexp harness fix; the two-line
  routing fix the contract's "unless a routing case demands it" named)
  accepted — both documented, both contract-grounded. The reviewer's
  exit-2-omission finding discarded on §5's per-command registry; its
  search-exit-5 finding accepted and fixed. Evidence: log 0294, the
  green fact sweep, my end-to-end read.
