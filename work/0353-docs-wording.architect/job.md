---
agent: architect
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
---

## Why

Review the top-level project docs for wording that can mislead a reader or send them to the wrong place. Keep wording that already works. This is one documentation-only job, not a new milestone or a change to the contract.

## Do

### Task 1 — Clarify the milestone map and the current contract (architect only)

Scope: `PLAN.md`, `DESIGN.md`, and one appended entry in `DECISIONS.md`. No runner, code, tests, CLI help, milestone status, or historical acceptance changes.

- `PLAN.md` intro: link to the full gate in `AGENTS.md` instead of listing only build and vet. Identify the completed milestone sections as historical records; use `DESIGN.md` for current behaviour. In M12, describe its original mismatches in the past tense. Leave the original cases and acceptance intact.
- `DESIGN.md` intro and §1: point deferred work to §13, not §11. In §3, remove the obsolete “and later” from the list of JSON commands. In §9, replace the garbled Docker/Podman aside with a plain account of M6 shipping those backends and M7 narrowing support to nerdctl; preserve the existing live-evidence reference.
- `DESIGN.md` §5: include exit 2 in the doctor and instance summaries. Use examples that do not treat a 403 as proof of an HTML-only instance or list the reserved `paywall` code as emitted. Preserve the exit values and meanings.
- `DESIGN.md` §§6 and 11: describe search redirects using the implemented hostname comparison, not “same-origin” (a port or scheme change is not a different hostname). For 3xx responses available to the classifier, a usable absolute HTTP(S) `Location` on another hostname is `external_bang`; other 3xx are `unexpected_redirect`. Neither is followed. Keep §11 pointing to the one rule in §6.
- `DESIGN.md` §7: make the JSON example an actual array. Clarify that `--max-chars` is per URL and shared by `content` and the view arrays, not a bound on the full JSON response. Omission markers remain outside it. Remove the misleading “whole returned payload” wording where repeated in this section. Distinguish the single-URL failure path (stderr JSON error, no stdout; exit 2/3/4/5 as applicable) from a multi-URL response (ordered array with per-URL errors).
- `DESIGN.md` §8: replace “offline” in the default-path description with “without engine probes” or equivalent; `/healthz` still makes a network request when there is a usable resolved endpoint. Distinguish diagnosis findings on stdout from argument errors and unconfigured `no_url` on stderr. Preserve the finding registry and precedence.
- `DECISIONS.md`: append a dated documentation clarification entry with the references below; no behavioural decision and no edits to prior entries.

## Read

- `AGENTS.md`, `PLAN.md`, `DESIGN.md`, and relevant entries in `DECISIONS.md` (M7, 2026-11-28 bounds/taxonomy, M12 and M14 context).
- `internal/cli/help.go`, `internal/cli/read.go`, `internal/read/views.go`, `internal/cli/doctor.go`, `internal/cli/instance.go`, `internal/cli/search.go`, and `internal/search/search.go` (`redirectError`). Use the existing CLI tests for single/multi read shape, search redirects, and doctor exits as evidence, not as files to change.

## Done when

The documentation diff is limited to the items above, changed section references resolve, the read example parses as a one-element JSON array, and the decision log diff is append-only. `git diff --check` is clean. Run the full project gate as written in `AGENTS.md`; require no vet or formatting diagnostics and passing tests. No runtime fixture or independent runner cycle is needed for this prose-only change.

## Stop if

An edit would require choosing new behaviour, resolving a code/contract discrepancy beyond the listed clarifications, or changing historical milestone acceptance. Leave that text unchanged and record the issue rather than expanding scope.
