---
status: done
---
## State
Range: 09b6a34ec74014721cb7d2dacd109ab5423e621d..e8b5a8233eb241ebe98c454cdb00be151cc03f91
Blocked: -
## Work
- read: work/0389-managed-smoke-review.reviewer/job.md, /tmp/pi-reviewer-0389-jjzk9rs0/diff.patch, AGENTS.md, scripts/check, cmd/managed-smoke/main_linux.go, cmd/managed-smoke/main_linux_test.go, work/0389-managed-smoke-review.reviewer/log.md
- limitation: main_linux.go:35,792-798 (shim overrideFlags allowlist) and :788-824 (op/phase gating) - nerdctl 2.4.2 flag parsing is not in the read set, so short-form (-n/-a/-H) or post-subcommand global flags that might supersede the injected --namespace/--address/--data-root cannot be confirmed; writeCNI's config shape and `volume prune -a -f` / `image prune -a -f` / `namespace ls -q` syntax likewise rest on nerdctl behaviour I could not consult.
## Findings
- cmd/managed-smoke/main_linux_test.go:455 - retained-scratch cleanup only fires when scratch is under fx.tmpDir, but main_linux.go:161 hardcodes os.MkdirTemp("/tmp", ...), so both cleanup-failure tests leave their scratch directory in /tmp permanently
## Uncovered
- material: scenario leader exits 0 immediately after `sleep 60 &` (no `wait`); run with --timeout 240; expect the surviving child killed before the cleanup `ps` listing, scratch gone, exit 0 - both child cases use a `wait`ing leader and only fire on signal/timeout, so removing the unconditional stopScenarioGroup on the `done` branch would escape.
- material: invoke `nerdctl ps --namespace other` (allowed op, override flag after it) through the shim; expect a refusal and no forwarded call - the only override test puts --net at args[0] and is refused by the op allowlist, so the overrideFlags loop itself is never exercised.
- material: invoke `BLIP_SMOKE_READ_ONLY=1 nerdctl ps` and `... nerdctl inspect c0`; expect both forwarded and traced - only the denied `stop` is tested, so a regression that denies every op under read-only would escape.
- material: inject SIGINT/SIGTERM while the pre-create `namespace ls -q` is blocked (new fixture marker); expect no `namespace create`, only scratch removal, no namespace/bridge deletion, exit 130/143 - no test signals before ownership, so moving signal.Notify or the early state.pending() checks would escape.
- material: exercise the timeout CLI: omit --timeout (default 240), and pass --timeout=0, --timeout 901, --timeout abc, no --, and a stray arg; expect usage error 2 on the invalid rows and a working 240 default - every test passes an explicit valid timeout, leaving the 1-900/default contract unexercised.
