---
status: done
---
## State
Range: c5dcbc2168b89d82dfa9d17d0bc7ceba5dc132a8..ef587f4aac8a155780eb5cfcdd7ff11ca4352f54
Blocked: acceptance not run (reviewer has no shell). Task-6 source (work/0173-m8-defects.architect/job.md, DESIGN §6, DECISIONS 2026-11-27) not opened: outside the reviewer's read set, so the contract was checked against the frozen cases in search_test.go only. Exit-3 half of the all-dropped case lives in the CLI, not in the patch or named files.
## Work
- read: work/0214-search-envelope-review.reviewer/job.md
- read: /tmp/0214/diff.patch
- read: internal/search/search.go
- read: internal/search/sanitise.go
- read: internal/search/search_test.go
- read: work/0214-search-envelope-review.reviewer/log.md
## Findings
- none
## Uncovered
- Default limit with a drop: 11 good results, one hostless shell first upstream, no Limit set. Expect 10 results, all good, in upstream order (drop precedes the default-10 cap). Frozen cases only exercise the pre-limit drop with explicit Limit 3.
- Authority with userinfo and empty host, `https://user:pw@/go/x`, among good results. Expect that result dropped and the rest kept. Shell list has no userinfo variant.
- Port-only authority, `http://:8080/x`, among good results. Expect dropped (Hostname is empty), rest kept.
- Unparseable url, e.g. `https://exa mple.com/x`, among good results. Expect only that result dropped, no unreachable error for the whole search (url.Parse error path is untested).
- Upstream result carrying `"score":"n/a"` (non-numeric) alongside good results. Expect the search to succeed with score absent from every result. Before the patch this decoded as a type error and became unreachable; no frozen case pins the new behaviour.
