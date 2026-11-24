---
status: done
---
## State
Base: b5656e39aa09ee696fb0f4fb22b2a05be20215ef
Dispatch: -
Milestones: M1 done, M2 done; contract change done; M3–M6 remaining
Done: DESIGN §3 edit + DECISIONS entry (3c2215b); tests rewritten (abb6341, stale pins corrected 5a416a9); task 1 (0033 blocked on my stale pins, 0034 accepted via review 0035, 0036 cleanup accepted via review 0037). Job closed.
Remaining: -
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §3/§6, internal/cli (cli.go, search.go, all three test files), PLAN.md rows, DECISIONS.md - measured the dual-mode cost (~110 impl lines, ~300 test lines incl. the pty harness) and confirmed the user's premise (agents always pipe)
- commit: 3c2215b DESIGN §3 edit + DECISIONS entry - JSON always, no TTY branch; the entry supersedes TTY language anywhere else in DESIGN (§7's human-mode line included; M3's job will carry the resolution)
- changed: internal/cli/cli_test.go (M1 char-device case flipped to the JSON error object - fails), internal/cli/search_test.go (pty harness and human-layout cases deleted; unresponsive-warnings pinned on piped stderr - fails; modeless char-device pins - green) - test commit frozen
- ran: go vet ./... && gofmt -l . && go test ./... -count=1 -> exactly the two intended failures, everything else green
- commit: abb6341 tests frozen to the new contract
- dispatch: 0033 json-always from d41d0ca - the tree was clean; checks clean on return; the mode removal was correct (both target cases green, the worker's baseline run proves the three reds came from the intended warning change) but three stale M2 stderr pins contradicted the new always-warn contract; blocked, attempt kept (2259da6) and reverted (39956f8)
- changed: internal/cli/search_test.go - the three stale pins corrected to expect both warning lines (5a416a9); all five contract cases then fail against the reverted tree for the intended reason
- dispatch: 0034 json-always-retry from 37df291 - the tree was clean; checks clean on return; acceptance (build/vet/gofmt/test) green, detectMode/modeHuman grep empty; commit 1fca73b
- dispatch: 0035 review-t0034 from 0dd7784 - patch at /tmp/0034/diff.patch (468 lines); tree held only its log; commit of its log at 38ed905's parent
- ran: probes of the finding (failAs text fallback read directly) and the uncovered messages - finding real but unreachable; the three exact-message pins discarded as over-pinning (codes, status and the search.formats hint are the contract-relevant parts, already pinned); empty-entry skip pinned green (38ed905)
- dispatch: 0036 fix-review-0035 from 44e55ed - no-behaviour fix (unreachable branch); acceptance command green, grep empty; commit a29bf3a
- dispatch: 0037 review-t0036 from 4f4e4bb - 16-line patch; findings describe the unreachable branch's internals (fixed text is what job 0036 pinned; the %q invariant is enforced by the ASCII error-code constants, every reachable error path pinned) - discarded, triage clean
- ran: closing run go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> green
- ran: live terminal check per ## Done when - podman demo (blip-close, 127.0.0.1:8888), pty probe execing /tmp/blip with the pty as stdout: the terminal received the identical single-line JSON envelope as a pipe (CRLF is the terminal's own translation), exit 0, the unresponsive warning as text on stderr; container removed
- commit: closing commit (this log status: done)
## Decisions
- D1: per user decision 2026-11-24, payloads are JSON always (single line), errors are the JSON object always, warnings stay text lines; --help/--version/--urls/instance up's URL line stay always-text. The piped contract is byte-identical to today; only the TTY branch is deleted. Alternatives considered and rejected by the user: pretty JSON on TTY, keeping dual mode.
- D2: 0033's block was mine again, the same class as 0023: the test commit rewrote the cases for the new contract but missed that three M2 pins (TestSearchPipedJSON, TestSearchURLsMode/piped, TestSearchUnknownBangsWarnOnStderr) assert bang-warning-only stderr under a fixture that carries an unresponsive entry - contradicting the always-warn case in the same freeze. Corrected in 5a416a9; the worker's baseline run (mode removal breaks nothing, the reds come from the intended warning change) made the retry a re-dispatch of the same instructions, not a re-design.
- D3: review 0035 triage - the failAs text fallback is a literal contract miss (my own job text said the text branch is gone) but unreachable, so no case can pin it: fix-forward 0036 with the command as acceptance. The three exact-message uncovered items discarded as over-pinning (the contract-relevant parts - codes, status, the search.formats hint - are pinned); the empty-entry warning skip pinned green.
- D4: review 0037 triage - clean. Both findings describe the unreachable branch's internals: the fixed fallback text is what job 0036 pinned, and the %q-JSON invariant is enforced by the error-code constants being plain ASCII (every reachable error path is pinned by a frozen case). Discarded; the task and the job are accepted.
