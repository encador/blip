---
status: done
---
## State
Base: f67095bb5cd19e0cd0b780e97d20fb43e5ae645a
Done: Timed loopback smoke suite (3 attempts, 3 counted; final complete 32/32 harness checks) covering fixture startup/readiness, raw Markdown exact/preview/whitespace, section dedup/order/caps, Unicode HTML render/markers/exact rerun, outline/links absence, single/mixed/all-failed streams, and read-help/skill-show doc checks.
Blocked: -
## Work
- Artifact verified in harness: /home/pi.guest/dev/blip/bin/blip SHA-256 0a399fd32b9c3e27231e42ed49376bae275fd3dbdd77539c66b8ef7951bb37cd.
- Harness: /tmp/pi-tester-0541-9_02wu0r/harness.py; loopback fixture 127.0.0.1:39431 (ephemeral), isolated HOME/XDG under scratch, proxy env cleared, fresh readiness 1.6ms, `--no-proxy --allow-private` on all fixture reads, server shutdown ok, no leftover processes. Scratch evidence: /tmp/pi-tester-0541-9_02wu0r/evidence (prior attempts in evidence_attempt1/2).
- Outer command (same for all 3 attempts): `timeout --foreground 90s python3 /tmp/pi-tester-0541-9_02wu0r/harness.py`.
  - Attempt 1: exit 0, 641ms; harness flag-discovery bug left cap flag undetected (incomplete).
  - Attempt 2: exit 0, 685ms; 31/32 checks; invalid whitespace-only fixture returned documented exit 3 `{"error":{"code":"empty","message":"nothing extractable on the page"}}` (fixture corrected, not an artifact discrepancy).
  - Attempt 3 (final complete): exit 0, 679ms; 32/32 checks passed; 26 CLI calls, max 3.15ms each, all via `timeout --foreground 5s`, none timed out.
- Raw Markdown: default exact pass-through len 185/185, chars=full_chars=185, truncated=false, stdout one-element array exit 0 stderr empty; `--max-chars 185` rerun exact source 185 chars, truncated=false; section Alpha cap 50 content `## Alpha\n\nAlpha body line one 0541.\n\n… 26 chars omitted\n` chars=56 full_chars=61 truncated=true (marker retained); whitespace-prefix fixture cap 6 (first 6 runes whitespace-only) content `Whites\n\n… 23 chars omitted\n` chars=27 full_chars=38 truncated=true.
- Reverse+duplicate sections (`--section Beta --section Alpha --section Beta`): roomy cap 50000 content/doc order Alpha(9)<Beta(70), each body once, preamble/Gamma excluded, sections=2, chars=full_chars=95, stderr empty. Cap sweep [50000,95,60,50,40,30,24,12,6,3,2,1]: all exit 0 stderr empty, full_chars=95 throughout; metadata-empty (`sections:[]`) at caps 30,24,12,6,3,2,1; marker-only content at tiny caps (e.g. cap 1 `… 2 section entries omitted (24 chars)\n`, chars=39 truncated=true). Cap 95 also truncated with one section omitted (chars=94 full_chars=95).
- Unicode HTML: default render 257 runes with preamble, Alpha/Beta headings, Ω/中文/🚀/é, final LF; chars=full_chars=257; cap 40 preview `Preamble Ωμέγα 0541 — leading paragraph\n\n… 2 sections omitted (195 chars)\n… 18 chars omitted\n` chars=93 full_chars=257 truncated=true; cap 257 rerun matched full render exactly, truncated=false.
- Outline/links: exit 0 stderr empty, keys contain outline/links only; top-level chars and recursive full_chars absent.
- Streams/failures: single success exit 0 array[1] stderr len 0; single HTTP 404 exit 5 stdout len 0, stderr one JSON error 86B (`http_error`); mixed raw+404 exit 0 array[2] input order, inline error code/message matches single, stderr len 0; all-failed /fail-a,/fail-b exit 7 ordered array[2] inline errors matching single, stderr len 0; no full_chars on any failure.
- Docs captured: read --help 7205B rc0, skill show 3545B rc0. Both distinguish single/multiple streams, teach rerun at `--max-chars`=`full_chars` returns unchanged content, warn `--section` needs extra metadata budget (help: full_chars not whole section-view budget; skill: allow room above full_chars); neither recommends parsing single-failure stdout or treating full_chars as whole section budget. Observed CLI shapes match doc claims.
## Findings
- none
## Not tested
- none
