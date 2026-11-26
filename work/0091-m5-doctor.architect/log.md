---
status: done
---
## State
Base: fc83c3f1fd29c89e637c5f5709b97557fe92182a
Milestones: M1–M5 done; M6 (instance up|down) remaining
Done: all of it — phase 0 (42105ff); task 1 + 1b (0092–0099); comment fix (0100/0101); task 2 (0102–0108); dial-gate pin (9fccb08); task 3 (0109–0114); preflight strictness (0115–0120); preflight doc scope (0121/0122); closing run + live smoke
Remaining: -
Tree: clean
Blocked: -
## Work
- commit: da61807 job and log opened (Base fc83c3f)
- commit: 42105ff phase 0 — DESIGN §8 pins (findings-payload, ok/exit order, problem registry, probe semantics, set selection, budgets), three DECISIONS entries, PLAN M5 row restated; baseline gate green
- dispatch: task 1 runner from 42105ff — drafter 0092 (ceb4fc0 + a5001a8), writer 0093 (c2d35a4 + 22b7cce), review 0094, pins 0095 (cbd2298); 17 pins green, gate green, scope exact
- audit: task 1 accepted — implementation read against the pins; drafter log spot-checked, every fact measured, value-stub lint fails all 13
- triage 0094 escalations: probe body usability kept request-level (the preflight owns it); config 2xx shapeless body accepted as a defect; comment corrections to ride the fix
- commit: ddd9c68 usability rules pinned — DESIGN §8 + DECISIONS entry
- dispatch: task 1b from ddd9c68 — drafter 0096 (cda94f5), writer 0097 (573f91d), review 0098 + pins 0099 (5d3b7a0); 21 pins green; audit green, the engines raw-key probe verified against the resultsValue precedent
- dispatch: comment-only ConfigBody doc fix — writer 0100 (2b4156f), review 0101 (3c972f7, comment-only verified, no findings)
- dispatch: task 2 (doctor offline) from 8167e70 — drafter 0102 (4aaa097 + fa06820 pin correction), writer 0103 (90152f4), task 2 implementation (b2ee703), review 0104, pins 0105 (ca45d86/3d12e11), fix 0106 (b265dc9), review 0107 + exit-order pin 0108 (5453dd1/8c9bc94); 25 pins green
- audit: task 2 accepted — the dial/exit composition verified case by case; E1 dial-gate adopted (the runner's adjudication beat my task line's literal reading, measured producing a false unreachable), E2 endorsed, E3 carried to task 3
- commit: 9fccb08 dial-gate rule pinned — DESIGN §8 + DECISIONS entry
- dispatch: task 3 (--probe) — drafter 0109 (d2d0db3), writer 0110 (34cb7b8), review 0111 + pins 0112 (4eda705), fix 0113 (e0b626a), review 0114 clean (75b0bff); 18 frozen + 2 review pins
- audit: task 3 accepted — probe flow read against every pin; the field-order escalation resolved per DESIGN (my dispatch line was the error, the shipped struct matches §8's output line)
- dispatch: preflight strictness fix — pin 0115 (c48458a), guard 0116 (bd2e96c), review 0117 deepened it to search.Do's own []rawResult decode, pins 0118 + fix 0119 (f7d9bbe/1577c30), review 0120 clean (aff609c); 49 doctor pins
- dispatch: comment-only Preflight doc scope fix — writer 0121 (907d767), review 0122 (de6dda1, comment-only, no findings)
- ran: closing run go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 → fully green, 49 doctor pins included, tree clean
- ran: live smoke — nerdctl ad-hoc container, image docker.io/searxng/searxng:latest (2026.11.12-de722ab1b), 127.0.0.1:18141, settings per DESIGN §10 pruned to five engines; the image refuses the stock secret_key at startup (SEARXNG_SECRET at create required, re-confirming §10 empirically); doctor → exit 0 single-line payload, source flag, reachable true, instance null, no probe keys, stderr empty; doctor --probe → exit 5 with engines in /config order, verbatim unresponsive reasons (duckduckgo CAPTCHA, google access denied, bing HTTP connection error), wikipedia ok:true results:0 (the 0-is-data pin live), version/limiter(enabled bool)/public_instance populated, the engines request param selecting exactly one engine per probe (engine-specific failures are the evidence); --engines google,bing → disabled engines probed by name, enabled:false entries, /config order; --all-engines → all five with the instance's own Suspended: state after the first round; no live exit-0 probe exists on this IP (its engines are blocked) — that composition is pinned by the 49 unit cases; container removed, scratch gone
## Decisions
- T1-D1: probe ok stays request-level even on a shapeless 2xx body — the composed flow's preflight (a Do-shaped call with M2's usability rules) aborts before any probe, so the hole is unreachable in doctor itself; per-engine body checking would re-ask the ground-truth question the pin exists to avoid (review 0094, escalation 1; ddd9c68)
- T1-D2: review 0094's config finding accepted — a 2xx `{}` decoded as a clean bill; /config now requires `engines` as a non-null array (the probe candidates, M2 results-key precedent), scalars decode as found (escalation 2; ddd9c68)
- T1-D3: the runner's two discards endorsed — finding 4 (Respond shadowing) matches the frozen last-writer-wins wording with no frozen case ordering them, and the reviewer's shapeless-probe-uncovered case is the T1-D1 pin restated
- T1b-D1: review 0098's discarded 302-composition case endorsed (the status gate fires before body handling, already pinned for Config); the ConfigBody comment defect got its own job — a future drafter trusting that extras list would mis-build fixtures
- T2-D1: E1 adopted — the dial answers the resolved base, state url usability is a finding; the runner's adjudication beat my task line's literal reading (measured: false unreachable for a healthy instance), pinned in DESIGN §8 so M6 never re-litigates it (9fccb08)
- T2-D2: E2 endorsed — the M1 pin's subject was URL precedence, its stub-era exit-2 text superseded by the frozen case; the in-place correction (fa06820) preserves intent
- T2-D3: E3 carried into task 3's dispatch — doctorUsage keeps its Commands section (TestStubCommandURLPrecedence asserts the text)
- T3-D1: field-order discrepancy resolved per DESIGN — the output line is the contract (engines after problems); my task-3 dispatch line was wrong, the runner read DESIGN over my line, correctly
- T3-D2: preflight strictness accepted as a contract-compliance gap (ddd9c68's line names M2's rules, which include the results unmarshal) — fixed, with review 0117 correctly deepening the first guard to search.Do's own []rawResult decode
- T3-D3: zero-candidate preflight endorsed — DESIGN §8's unconditional order is the contract, the preflight runs with zero engines
- T3-D4: the drafter's read-only git log excursion noted, self-disclosed, no state changed — no action
- CLOSE: the smoke validated the wire assumptions the fake could not — /config's real field names (limiter an object, confirmed again live), the engines param's per-engine selection, verbatim unresponsive reasons, and the current image's SEARXNG_SECRET requirement at create (§10 pinned before, measured again now); M6's `instance up` will meet that requirement via the pinned env-var-at-create flow
