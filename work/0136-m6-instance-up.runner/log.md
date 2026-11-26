---
status: done
---
## State
Base: 7da86fa0e19d6bc2533c49d3db7a395823eac788
Task: 0123 task 3
Done: delivered — `instance.Up` (lock, embedded settings, §9 decision
table, cold start, readiness poll), `state.Save`, `Fake.Publish`; 40+
instance cases and 4 `state.Save` cases green, whole-tree gate green
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`),
M1–M5 pins untouched, tree clean.
Blocked: -
## Work
- read: job.md; architect 0123 task 3; DESIGN §9–§12; DECISIONS
  2026-11-24/26; internal/{state,cli,runtime,egress,testutil}; the
  frozen suite, instance.go, fake.go as they landed
- dispatch: 0137 drafter -> frozen suite (27 instance cases, 4
  state.Save cases), red on the absent surface
- commit: 71b12e4 frozen test suite
- dispatch: 0138 writer -> instance.go, settings.yml (DESIGN §10
  verbatim, 428 bytes, byte-diffed against DESIGN), state.Save,
  Fake.Publish, gofrs/flock v0.13.2; gate green
- commit: 2d82f48 instance up implementation
- dispatch: 0139 reviewer (full range) -> 8 findings, 5 uncovered
- commit: 5291cca triage pins (4 red + settings_write coverage green)
- dispatch: 0141 writer -> the four fixes; gate green
- commit: 794c215 review fixes
- dispatch: 0142 writer -> healthz attempt budget 2 s (review finding 6)
- commit: c5c6562 attempt budget
- dispatch: 0143 reviewer (fix round) -> 6 findings, 5 uncovered
- dispatch: 0144 drafter -> 3 pins (1 red, 1 coverage green, 1
  sharpened in place — my clause was satisfied by a pre-failure
  notice line); + 2c re-dispatch after the drafter's fixture-artefact
  block (see Decisions)
- commit: 656cf46 fix-round pins
- dispatch: 0145 writer -> stop-before-remove on started-container
  paths, leftover naming, attempt clamp; gate green
- commit: 8a6ccd7 fix round 2
- dispatch: 0146 reviewer (round 2) -> 2 findings, 5 uncovered
- dispatch: 0147 drafter -> 3 pins (2 red, 1 coverage green)
- commit: 937e639 round-2 pins
- dispatch: 0148 writer -> start-failure cleanup, truthful leftover;
  gate green
- commit: 7162eac fix round 3
- dispatch: 0149 reviewer (round 3) -> no findings, 5 uncovered
  compositions; one representative pinned (drafter dispatch without a
  job scaffold — my process slip, content measured and accepted)
- commit: 9a24bd0 round-3 coverage pin, green
## Decisions
- Fake needs a `Publish(port int)` hook (next zero-HostPort Create
  publishes that port, one-shot) so the tests can wire testutil's
  healthz to the port the flow will poll — the contract's "test
  listens on 127.0.0.1:0, hands the port to the Fake" has no other
  mechanism; writer scope extended to internal/runtime/fake.go for
  exactly that addition.
- Case 9's "no `start` call ever recorded" is unsatisfiable (the
  cold-start sequence itself starts the fresh container); corrected
  in place pre-writer to the pin's subject — the recorded container
  is never started, exactly one start of the fresh one. Architect
  intent (single-run, no restart) preserved.
- state.Save failure after a successful readiness maps to exit 5
  `settings_write`-class state-home write refusal (the registry is
  closed; the message names instance.json); the container is
  stopped and removed so "a failed up leaves no container" holds
  there too.
- state url port compared only for a running container — a real
  daemon reports no HostPort for a stopped container, so the
  pre-Running comparison turned §9's recreate case into exit 5.
- readiness cleanup is best-effort on `context.WithoutCancel`: the
  reported failure (start_failed/runtime_error) wins, the remove is
  attempted even when the stop fails, and a failed cleanup names the
  leftover on stderr after the error object.
- Per-attempt healthz budget 2 s, ceiling stays the loop deadline
  (each attempt clamped to the remaining ceiling): a healthz slower
  than 2 s per answer is a failed instance by any reading of §9's
  readiness pins; a 30 s wall-clock ceiling test would double the
  suite for a constant, so the ctx-honouring cases carry the pin.
- Discarded findings: Fake.Publish staying armed after a failed
  create (no real input double-creates after a failed create; the
  flow exits); hand-edited settings.yml under a healthy container
  (DESIGN §10 writes only on create — the idempotent case already
  pins settings untouched); WithoutCancel cleanup hanging on a wedged
  daemon (every engine op hangs then; §9 pins no engine-op
  timeouts); the reviewer's 426-byte count was my typo — the file is
  byte-identical to DESIGN §10 (428 bytes, sha pinned).
- Review 0144 pin 2c: "no labelled container" under injected
  NotFound stop/remove is a fixture artefact (the Fake injects before
  mutating); the pin's subject is already-gone tolerance and silence,
  so the sweep clause was dropped, not the Fake changed.
- Review 0149's five uncovered cases are permutations of the pinned
  {stop,remove}×{success,NotFound,error} cleanup matrix across two
  failure sites; one representative (inspect-failure leftover
  naming) was pinned green, the rest recorded and closed.
