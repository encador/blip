---
status: done
---
## State
Base: 54076913d5a6cf1f0d905581fdfce727f7dbb764
Done: Ran a disposable managed instance through the helper. Checked `!ddg` and `!br` on `nerdctl` (stripped query, no unknown bangs, exit 3 with per-engine unresponsive classification), a repeated `!ddg` invocation, an unknown-bang contrast, and `doctor --probe --engines duckduckgo,brave` (exit 5, 2/2 rows enabled, 0 call-level problems). Helper cleanup verified.
Blocked: none

## Work
- Setup: wrote `/tmp/pi-tester-0359-zfzi3v4m/final.sh` and ran it via `/tmp/0355/with-disposable-candidate`; helper started a fresh isolated instance, exposed `ARTIFACT` and `TEST_URL`, and verified cleanup (`down` exit 0). All requests used only `$ARTIFACT --url "$TEST_URL"`.
- `!ddg nerdctl` twice and `!br nerdctl` once, 25 s timeout each: every call exited 3 with results=0; echoed query was `nerdctl`; `unknown_bangs` was empty; stderr had one unresponsive line naming the selected engine (`CAPTCHA` for duckduckgo, `too many requests` for brave). The repeat `!ddg` call matched the first.
- Unknown-bang contrast `!zzznosuchbang nerdctl`: exit 3; token remained in the echoed query; `unknown_bangs` listed it; stderr warned it was searched as text, distinct from the unresponsive lines.
- `doctor --probe --engines duckduckgo,brave`, 35 s: exit 5; rows=2, enabled=2, names=brave,duckduckgo, `problems=[]`, stderr empty. Both rows had `ok:false` with upstream health classifications.
- Script tally: 17 pass, 0 fail, 0 skip; internal elapsed 2 s (within the 120 s cap). Helper exit 0.

## Findings
- none

## Not tested
- Non-empty result attribution: both selected engines were unresponsive on every search (CAPTCHA / too many requests), so there was no result set to attribute. The exit-0-with-results path was not exercised.
- The full seven-engine default roster was not re-enumerated; only the required duckduckgo/brave rows were diagnosed.
