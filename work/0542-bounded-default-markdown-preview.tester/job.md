---
agent: tester
runner: 0529
files: []
---

## Why

Only missing independent evidence: default raw Markdown small-cap drops a whole section, then exact rerun at the preview's full_chars restores the decoded source; and when normalized raw preview already fits, losing just blank lines must still set truncated. Do not exercise --section, outline, links, HTML, help/guide, failures or any multi-URL command; those are not part of this focused check. Verify the same exact build previously tested: SHA-256 `0a399fd32b9c3e27231e42ed49376bae275fd3dbdd77539c66b8ef7951bb37cd`, binary built from clean f67095bb5cd19e0cd0b780e97d20fb43e5ae645a; subsequent HEAD changes are job records only. No installed CLI or artifact rebuild.

## Do

Prepare a short independent Python (or equivalent) harness before executing. Run all four reads below in one harness run (including fresh loopback ephemeral-port fixture startup/readiness/shutdown) via `timeout --foreground 90s` with each CLI call wrapped by `timeout --foreground 5s`. Record exact commands, outer elapsed and exit, measured full_chars, chars, truncated, equality and streams. Isolated HOME, clear ambient proxy env, `--no-proxy --allow-private` for the loopback fixtures. Only loopback HTTP, no external traffic, no installed CLI, no source/diff/other jobs' logs or user state. Write only your log in the repo; use fresh listed scratch.

1. One endpoint serves the UTF-8 Markdown string `# A\ntext\n# B\nmore\n` (these escapes denote LF). `read --max-chars 10` with no view flags must succeed, keep the first section, omit the second with the section marker, set truncated true, report original rune count in full_chars, and count emitted marker in chars. Repeat the same default read with `--max-chars` set to the preview's full_chars; require exact source and truncated false.
2. Another endpoint serves `\n\n# A\n\n\nseam text\n\n\n\n# B\n\nmore\n\n\n`. At cap 27 the default preview should be `# A\n\n\nseam text\n\n# B\n\nmore\n`, no marker (both sections fit after normalization), truncated true, chars 27 and full_chars 33. Rerun at that full_chars for exact original 33 runes and truncated false.

All calls use only one URL and the default view. Check stderr empty and stdout exactly one JSON array element. Log discrepancies, and mark any omitted check untested. Do not run exploratory variants.


## Read

- Artifact at `f67095bb5cd19e0cd0b780e97d20fb43e5ae645a` (unchanged since that build): /home/pi.guest/dev/blip/bin/blip
- Scratch: `/tmp/pi-tester-0542-zquuxwxn`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
