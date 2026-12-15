---
status: done
---
## State
Range: f3e3928b0534f355958eec4c93e8f133a4ebd3ef..f21ebb792232a3b1ddded32518b243e01ee6d396
Blocked: -
## Work
- read: work/0468-review-read-cli-freeze.reviewer/job.md
- read: /tmp/pi-reviewer-0468-ikhfpuab/diff.patch (full, in slices)
- read: internal/cli/read_test.go (full)
- read: internal/cli/read.go
- read: internal/cli/help.go
- read: internal/read/views.go
- read: work/0468-review-read-cli-freeze.reviewer/log.md
## Findings
- none
## Uncovered
- material: two live readLinksUnicodePage URLs with --links --max-chars 61 --no-proxy --allow-private - both entries in order carry [Café 日本, Beta], truncated true and exact common+links keys; a budget shared or decremented across the batch would starve the second entry, breaking the per-URL rune cap.
- material: --outline=false --links --max-chars 61 on readLinksUnicodePage - expect the two-link prefix, truncated true, no outline key; a false flag that still charges outline weight into the cap cuts selected data with no key-set change.
- material: --links --max-chars 0 on readLinksUnicodePage and --section target --max-chars 0 on readHeadingHeavyPage - expect all three links / the whole 63-rune Target chunk with truncated false; only default and outline views pin the 0 to 20000 alias.
- optional: --links --max-chars 37 over readLinksUnicodePage plus a dead URL - exit 0, stderr empty, first entry [Café 日本] with truncated true and common+links keys, second entry {url,error,proxy_rotations} unreachable, composing a cap with unchanged batch/failure/stream semantics.
- optional: --links on a page reached through a same-site redirect with a relative href - expect the link url resolved against final_url, truncated false and exact common+links keys; no cap/redirect composition is pinned for the new links view.
