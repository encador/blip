---
status: done
---
## State
Base: 302c29b
Dispatch: -
Milestones: M1 done; M2–M6 remaining
Done: task 1 (0002, commit b4f4107; review 0003 triaged, cases at 4940c92); task 2 (0004 + fix-forwards 0006/0008, commits 8d0a5c6/b59f898/64c09e4; reviews 0005/0007/0009 triaged, cases at 76e2329/e489bdf/2795d94 and the 0009 pins); task 3 (0010 + fix-forward 0012, commits 912494c/d2615a6; reviews 0011/0013 triaged, cases at 83d2124/febd198)
Remaining: -
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §2–§5, §11, §12; PLAN.md M1; main.go; go.mod; worker/reviewer role files
- ran: go get pflag/x/net probe in /tmp/depcheck -> both resolve via proxy.golang.org
- commit: 0001 job + log opened
- changed: internal/cli/cli_test.go, internal/cli/cli.go (stub), internal/build/build.go (stub) - task 1 cases frozen; all six fail against the stub for the intended reason (run shown above)
- changed: internal/build/build_test.go dropped from the job's test list - a dev-defaults pin would pass against the stub; the defaults are pinned by the exact-output --version case
- commit: task 1 tests frozen
- dispatch: 0002 cli-skeleton from fb7e958 (amended dispatch commit) - the tree was clean; tree/history checks clean on return; acceptance run by architect (build/vet/test/gofmt + smoke) -> green
- commit: b4f4107 task 1 implementation
- dispatch: 0003 review-t0002 from e4d2672 - patch at /tmp/0002/diff.patch (220 lines); tree held only its log (plus my own pre-dispatch log edit - my bookkeeping, not a review write); findings triaged below
- commit: da1ded8 task 2 tests frozen
- dispatch: 0004 config-precedence from b2a358f - the tree was clean; tree/history checks clean on return; acceptance (build/vet/test/gofmt + smoke) -> green; commit 8d0a5c6. Worker interpretation accepted: --url scheme validation is global (bad flag value = bad argument on every command); recorded here, not re-dispatched
- dispatch: 0005 review-t0004 from 41882db - patch at /tmp/0004/diff.patch (234 lines); tree clean on return
- ran: probes of both findings and all five uncovered cases -> finding 1 (--url=http:// passes validation) and finding 2 (--url= silently uses env) confirmed; doctor/read/state-dir/HOME-fallback behave as decided
- commit: pinned cases; TestURLFlagWithoutHostIsInvalidFlag and TestEmptyURLFlagIsInvalidFlag fail against 8d0a5c6 -> task 2 run not accepted on those two cases; fix-forward job 0006
- dispatch: 0006 fix-url-validation from 08d008b - the tree was clean; tree/history checks clean on return; acceptance (build/vet/test -count=1/gofmt + smoke incl. absent-flag path) -> green; commit b59f898
- dispatch: 0007 review-t0006 from 3204a53 - patch at /tmp/0006/diff.patch (39 lines); tree clean on return; finding 1 (port-only http://:8080 passes validation) confirmed by probe and pinned; finding 2 (deleted hasHTTPScheme may have callers) refuted - build clean, no references; four more cases pinned, three green on pin
- commit: e489bdf pinned cases; TestPortOnlyURLFlagIsInvalidFlag fails against b59f898 -> fix-forward 0008. Spec gap was the architect's: 0006 said 'host non-empty' without naming Hostname()
- dispatch: 0008 fix-port-only-url from bf12cc5 - the tree was clean; checks clean on return; acceptance (build/vet/test -count=1/gofmt + probe) -> green; commit 64c09e4
- dispatch: 0009 review-t0008 from f6b4e3c - patch at /tmp/0008/diff.patch (13 lines); no findings; all five uncovered probed correct; two new reject forms pinned green, env-set variant discarded (composition of two pinned cases), accept-side cases deferred to M2 (their only M1 observable is the transitional not_implemented; M2 gives them a durable form)
- commit: d27d9fe 0009 pins + task 2 accepted
- commit: 4550d52 task 3 tests frozen (all six fail against the stub panics; suite builds)
- dispatch: 0010 egress-client from 281bc87 - the tree was clean; tree/history checks clean on return; acceptance (build/vet/test -count=1/gofmt + linked-module closure check) -> green, closure is pflag/x-net/x-text as DESIGN §12 predicts; commit 912494c. Worker judgement call accepted: idna-unparseable hosts fall back to plain lowercasing
- dispatch: 0011 review-t0010 from 5d0e0f2 - patch at /tmp/0010/diff.patch (117 lines); tree clean on return; probes: finding 1 discarded (raw-spelling dial is the same destination and fails closed; unicode hosts fail DNS in every Go client), finding 2 confirmed (mixed IDNA equivalence broken, fails closed) and accepted as in-scope (the task said normalise both sides); four uncovered probed correct and pinned (redirect-hop backstop, trailing dot, empty rule, IPv6 literal)
- commit: 0b7cc66 + pins; TestMixedIDNAEquivalence fails against 912494c -> fix-forward 0012
- dispatch: 0012 per-label-idna from 49d95df - the tree was clean; checks clean on return; acceptance (build/vet/test -count=1/gofmt) -> green; commit d2615a6
- dispatch: 0013 review-t0012 from <next> - patch at /tmp/0012/diff.patch (32 lines)
- dispatch: 0013 review-t0012 from 9aba02d - patch at /tmp/0012/diff.patch (32 lines); tree clean on return; finding 1 (ideographic-dot separators) discarded - probe refuted it as stated (idna's ToASCII maps dot variants itself when no invalid label forces the fallback; the residual case needs both an invalid label and a non-ASCII dot, fails closed, and is undialable through Go's resolver anyway); four uncovered cases pinned green (reverse mixed, trailing+invalid, fullwidth refusal, unicode fallback)
- commit: febd198 0013 pins + task 3 accepted
- changed: DESIGN.md §3/§4 and DECISIONS.md - M1's contract clarifications recorded (error JSON shape + code registry, --url validation, malformed-state fall-through, per-label IDNA with as-written fallback)
## Decisions
- D1: three tasks — cli skeleton & build info, config precedence, egress client. Why: one decision boundary each (CLI surface, precedence semantics, network rule), and egress is independent of config so its cases cannot fail for config's reasons. Alternative: single task rejected — two unrelated failure classes in one dispatch.
- D2: 0002 worker + 0003 review — accepted. Evidence: b4f4107, all six frozen cases green on the architect's run. Finding 1 (`blip -h` exits 2 invalid_flag instead of help) confirmed by probe but discarded: neither DESIGN §3 nor the task names `-h`; the contract is `--help`. If an alias is wanted it is a contract change (DESIGN edit + DECISIONS entry) in a later job. Uncovered: 4 in-scope cases pinned as tests (help-before-version precedence, --url value error shape, --bogus error shape, global flag before command + bare `instance`), all green on probe and on the frozen run; the -h case discarded for the same reason as the finding.
- D3: 0004 worker + 0005 review — rejected on two cases, fixed forward as 0006. Evidence: 8d0a5c6; probes confirmed review findings 1 and 2 (--url=http:// and --url= accepted as flag source instead of exit 2). Findings 3 (env/state unvalidated) and 4 (unreadable state -> generic hint) discarded: both are decided M1 behaviour (env/state fail terminally at request time; state surfacing is M5 doctor's job). Uncovered: HOME fallback, bad-flag-beats-env, doctor-exits-4, directory-state pinned and green; read-does-not-resolve deferred to M3 — pinning not_implemented would freeze transitional surface. Decision: a flag that was passed, empty or host-less, is exit 2 invalid_flag (pflag Visit distinguishes present from unset); a silent destination change is the one behaviour blip must never have.
- D4: 0010 worker + 0011 review + 0012 fix + 0013 review — accepted. Evidence: 912494c, d2615a6; full suite green. Review 0011: finding 1 discarded (raw-spelling dial is the same destination, fails closed, unicode hosts fail DNS in every Go client); finding 2 accepted (whole-host fallback broke IDNA equivalence for mixed hosts) → per-label fix 0012. Review 0013: finding discarded (probe refuted as stated; residual is fails-closed and undialable), four boundary cases pinned green. Decision: three IDNA rounds (0010, 0012, plus 0013's discarded edge) is the limit — any further normalisation refinement is a contract change with a DECISIONS entry, not another quiet fix.
- D5: DESIGN.md §3/§4 amended at close with M1's decided contract details; four DECISIONS.md entries added. Why: M2+ tests against these shapes (error JSON, code registry, --url validation, state fall-through); leaving them only in the log would make the contract unenforceable. Alternative: leaving DESIGN silent — rejected.
- ran: closing run -> go build/vet/gofmt clean, go test ./... -count=1 all four packages ok; CLI acceptance: --version three lines, --help piped is text, search x unconfigured exits 4 with the no_url hint, env resolution reaches the stub
- commit: closing commit (PLAN.md M1 row done, this log status: done)
- commit: follow-up after the closing commit - the review 0013 pins were verified green but left out of the closing commit by mistake; committed immediately after, tree clean. Why here: the closing run's green result included those tests, so the suite's claim was honest, but the frozen-case commit must be in history.
