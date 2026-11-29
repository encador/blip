---
status: done
---
## State
Base: 393abc603b0965ba56934c8b799ba658c448d2ce
Task: 0163 task 1
Done: task 1 delivered — the M7 nerdctl-only reduction is green on the
  full project gate and the task's greps (non-test source under
  internal/ has no newEngineClient/PortBindings/dockerCandidates/
  podmanCandidates/DOCKER_HOST/podman.sock/--runtime; the frozen
  cases' own argv and env names are the pins). Review round 2's
  findings triaged to compositions/closed; one real finding was
  pinned and fixed. Tree clean, scratch removed.
Blocked: -
## Work
- read: 0164 job.md, 0163 architect job.md (task 1), AGENTS.md, jobs SKILL.md; internal/runtime/{runtime,fake,nerdctl}.go, internal/{instance/{instance,down}.go}, internal/cli/instance.go; grep surveys of Runtime/ShortIDs/Detect call sites and the acceptance greps
- dispatch: 0165 drafter (case freeze) -> frozen red exactly as contracted: runtime build-red on the missing parameterless Detect, instance red only on the Fake's default listing (case 5), cli red on cases 3+8; every affected fixture re-measured
- commit: 0384f6f freeze M7 cases red (parameterless Detect, --runtime refusal, default short-id wire)
- commit: 8ad81f0 delete docker_test.go, adjust nerdctl_test Detect call sites (0166 drafter: three call sites to `runtime.Detect()`, imageRef const moved out of the deleted docker_test.go)
- dispatch: 0166 drafter (nerdctl_test call sites) -> done, mechanical only, assertions untouched
- dispatch: 0167 writer (impl) -> green gate; flagged cli.go:139's stale --runtime comment and the grep-vs-fixture conflict for adjudication
- commit: bb2519f implement nerdctl-only reduction (parameterless Detect, flagless up/down, default short-id Fake)
- dispatch: 0168 writer (comment sweep: cli.go comment, dead exitUsage/codeInvalidFlag) -> green
- commit: fdfc3cc drop stale --runtime comment and dead usage constants
- dispatch: 0169 reviewer (026413b..fdfc3cc) -> one real finding (Fake Stop/Start/Remove exact-key vs the now-default 12-char listing swallows down's sweep as NotFound), two redundancy findings, four uncovered cases
- dispatch: 0170 drafter (down-sweep short-id pin) -> TestDownSweepsLabelledShortListedID frozen red with measured evidence (stop:3b8f0d2a4c6e NotFound swallowed, container survives, exit 0)
- commit: 4069b8a pin down sweep resolving the listed short id (red)
- dispatch: 0171 writer (Fake abbreviated-id resolution in start/stop/remove) -> green
- commit: 69ee0fb Fake resolves abbreviated ids in start/stop/remove
- dispatch: 0172 reviewer (fix-patch slice) -> two findings, four uncovered cases, all triaged closed (below)
- ran: final acceptance on the delivered tree: go build/vet/gofmt/test all green; the four machinery greps zero anywhere under internal/; non-test DOCKER_HOST/podman.sock/--runtime greps empty; scratch /tmp/0165,0169,0172 removed
## Decisions
- The jobs script forbids test files in a writer's scope, so the contract's "nerdctl_test.go for Detect call sites only" went to a scoped drafter job (0166) instead of the writer; pure mechanical adjustment, assertions untouched.
- docker_test.go could not be in the writer's files either (test file), so its deletion was a runner-side mechanical step folded into 8ad81f0; its only external, the imageRef const, moved to nerdctl_test.go (0166's only non-call-site change). nerdctl_test.go's header comment still reads `Detect(ctx, "nerdctl")` — comment-only, behaviour correct and pinned; recorded and closed, no dispatch.
- The acceptance greps read as sweeping non-test source: the same contract section mandates case 2 (planting DOCKER_HOST) and case 3 (passing `--runtime docker`), so the fixtures' own strings cannot be what the greps forbid. Measured: DOCKER_HOST appears only in runtime_test.go/cli/instance_test.go fixtures, --runtime only in cli/instance_test.go fixtures plus (before 0168) the cli.go comment — the one non-test hit, fixed in fdfc3cc. Likewise "only remaining docker strings in test data" means backend-name record fixtures: the other docker strings are the pinned image refs (docker.io/…, present since M1), case 3's own argv, and factual comments about nerdctl's docker-shape output or the removed backends.
- 0167's own open decisions kept: searxngPort/labelImage/enginePort moved from the deleted docker.go into runtime.go (nerdctl.go untouchable, values unchanged); ErrNoRuntime wording "runtime: no nerdctl in PATH (install nerdctl, or pass --url to use an existing instance)" — the cases pin errors.Is + nerdctl + --url and the absence of docker/podman.
- 0169 triage: the Fake Stop/Start/Remove exact-key finding was real (the down sweep passes the listed 12-char id; real nerdctl accepts abbreviations for every op) -> pinned (0170) and fixed (0171). The short-recorded-id down variant and the non-executable-nerdctl-on-PATH case are compositions of pinned rules (one representative pin per the rule; LookPath semantics is stdlib) -> no dispatch. The dropped listed-id precondition in the recreate test and the len(testFullID)!=64 "measurement" are redundancy: the listing wire is pinned by TestUpIdempotentShortListedID -> recorded and closed.
- 0172 triage: stale-id-resolves-to-another-container (fake-1 gone, fake-10 unique match) is real nerdctl's own unique-prefix-among-existing semantics -> not a defect. The reverse-arm destructive reach is unreachable from the blip flow (mutation ids come from ListByLabel or Inspect-resolved ids, never longer than the stored one) and the either-direction rule is the architect's own kept Inspect contract -> recorded and closed. The four uncovered cases are compositions of the pinned resolution rule (exact-wins, ambiguity NotFound, empty guard, forward resolution) with TestDownSweepsLabelledShortListedID as the representative -> no dispatch.
- 0168 deleted instance's now-dead exitUsage/codeInvalidFlag: §5's exit 2 invalid_flag lives at the CLI layer (pflag's refusal), nothing referenced the library copies.
