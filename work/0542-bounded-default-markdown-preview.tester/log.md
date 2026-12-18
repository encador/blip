---
status: done
---
## State
Base: d825669b9947d25d86383777d79c6a3c4d172581
Done: Ran one bounded harness with all four default single-URL reads against the verified artifact (SHA-256 0a399fd32b9c3e27231e42ed49376bae275fd3dbdd77539c66b8ef7951bb37cd); all expected outcomes observed and all fixture servers shut down.
Blocked: none
## Work
- Preconditions: artifact hash matched `0a399fd32b9c3e27231e42ed49376bae275fd3dbdd77539c66b8ef7951bb37cd`; fresh scratch `/tmp/pi-tester-0542-zquuxwxn`; harness `/tmp/pi-tester-0542-zquuxwxn/harness.py`; isolated `HOME` under scratch, proxy env cleared, `--no-proxy --allow-private`; sync/threaded loopback HTTP fixtures on fresh ephemeral ports 40717 (source 1) and 39959 (source 2), each ready-checked and shut down before/after its pair.
- Outer run: `timeout --foreground 90s python3 /tmp/pi-tester-0542-zquuxwxn/harness.py` -> exit 0, elapsed 0.2s, harness stderr empty.
- Call 1: `timeout --foreground 5s /home/pi.guest/dev/blip/bin/blip read --no-proxy --allow-private --max-chars 10 http://127.0.0.1:40717/` -> exit 0, stderr empty, stdout exactly one JSON array element; content `# A\ntext\n\n… 1 sections omitted (8 chars)\n`, `full_chars=18`, `chars=41` (equals emitted runes incl. marker), `truncated=true`; first section kept, second omitted with section marker.
- Call 2: `timeout --foreground 5s /home/pi.guest/dev/blip/bin/blip read --no-proxy --allow-private --max-chars 18 http://127.0.0.1:40717/` -> exit 0, stderr empty, one JSON array element; content exactly `# A\ntext\n# B\nmore\n`, `full_chars=18`, `chars=18`, `truncated=false`.
- Call 3: `timeout --foreground 5s /home/pi.guest/dev/blip/bin/blip read --no-proxy --allow-private --max-chars 27 http://127.0.0.1:39959/` -> exit 0, stderr empty, one JSON array element; content exactly `# A\n\n\nseam text\n\n# B\n\nmore\n` (no marker), `full_chars=33`, `chars=27`, `truncated=true`.
- Call 4: `timeout --foreground 5s /home/pi.guest/dev/blip/bin/blip read --no-proxy --allow-private --max-chars 33 http://127.0.0.1:39959/` -> exit 0, stderr empty, one JSON array element; content exactly original 33-rune source `\n\n# A\n\n\nseam text\n\n\n\n# B\n\nmore\n\n\n`, `full_chars=33`, `chars=33`, `truncated=false`.
## Findings
- none
## Not tested
- Out-of-scope views/features (`--section`, outline, links, HTML, help/guide, failures, multi-URL) were not exercised per job.
