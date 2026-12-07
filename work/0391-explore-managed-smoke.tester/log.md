---
status: done
---
## State
Base: 1ffca378a58a154c292924e9646fbd08e9ddb3e3
Done: Exercised the helper end to end with a fake rootless runtime: baseline run, shim allow/deny matrix (ps/images/inspect/start/pull/create, options and aliases), BLIP_SMOKE_READ_ONLY, BLIP_SMOKE_DENY_PULL, runtime/network/scope override attempts, argument syntax and timeout range, scenario exit-status preservation, scenario timeout, single and repeated SIGINT/SIGTERM, signal-escalation for a signal-ignoring scenario, setup failure with no runtime dir, cleanup with container IDs, and cleanup failure. Two contract gaps/ambiguities recorded; remaining gaps listed under Not tested.
Blocked: -
## Work
Setup (all under scratch `/tmp/pi-tester-0391-9g8v_bk6`):
- Live stdlib-Go Unix listener on `$XDG_RUNTIME_DIR/containerd/containerd.sock`; `$XDG_RUNTIME_DIR/containerd-rootless/child_pid` = PID of a live `sleep 100000`.
- PATH fakes: `nsenter` consumed `--target PID --user --net` and returned stable `ns-<pid>` for `readlink`, delegated `ip` and scratch `rm`; `ip` returned JSON route/link arrays; `nerdctl` logged full argv, handled `namespace ls -q/create/remove`, `ps -aq`, `image/volume prune` locally and echoed other allowed calls. `FAKE_*` switches injected delays, namespace-removal failure and container IDs.
- Each run: `env -i HOME=... PATH=$S/fakeenv/bin:/usr/bin:/bin TMPDIR=$S/tmp XDG_RUNTIME_DIR=$S/xdg FAKE_LOG=... timeout --foreground 40 /tmp/0386/managed-smoke ...`. Logs in `$S/logs/`.

Observed:
- No runtime dir: exit 1, stderr `requires a running rootless nerdctl/containerd in XDG_RUNTIME_DIR`.
- Baseline `--timeout 10 -- /bin/echo hello`: exit 0, `hello` on stdout; setup creates namespace, cleanup calls `ps -aq`, volume/image prune, `namespace remove`, netns re-read, scratch `rm -rf`.
- Read-only: `BLIP_SMOKE_READ_ONLY=1 nerdctl ps`, `ps -a`, `inspect x` forwarded (rc 0); `images`, `start x`, `pull alpine` refused `denied <op>` rc 3. Values `0`/empty do not enable it.
- Deny-pull: `BLIP_SMOKE_DENY_PULL=1 nerdctl pull alpine` refused `denied pull` rc 3; `0`/empty forward; `ps` unaffected.
- Overrides: `create --net host`, `--network=host`, `--net=host`, `--runtime`/`--runtime=runc` (before or after image) and trailing `--namespace=other`, `--host`, `--data-root`, `--address` refused `explicit runtime/network overrides are not supported` rc 2; leading `--address`/`--namespace`/`-n` refused `unsupported nerdctl operation` rc 2.
- Local options forwarded: ps `-a/--all`, `-q/--quiet`, `--no-trunc`, `-f/--filter`, `--format`, `-n/--last`, `-s/--size`; images `-a`, `-q`, `--no-trunc`, `--digests`, `--format`; start `-a/--attach`, `-i/--interactive`, `-d/--detach`, `--detach=true`; inspect `-f/--format`, `--type`.
- `create alpine true` forwarded; `run`/`create --network none`/`run --net host` refused (unsupported or override).
- Arguments: no args, missing `--`, missing/`abc` timeout, 0, 901, -5, unknown flag all exit 2 with usage; `--timeout 1` and `900` quick runs exit 0 (also accepts `--timeout=5`; duplicate `--timeout 5 --timeout 6` accepted).
- Status: scenario `exit 42/1/3` produced helper exit 42/1/3; nonexistent command exit 1 with `scenario: fork/exec ... no such file or directory` and full cleanup.
- Timeout: `--timeout 3` with `sleep 30` exited 124, stderr `scenario timed out`, cleanup completed, no scratch left.
- Signals: SIGTERM during scenario -> exit 143, cleanup completed; SIGINT -> 130, cleanup completed. Double SIGTERM 1 s apart while cleanup was delayed 2 s per cleanup step -> exit 143 and cleanup still completed (scratch removed). Scenario ignoring TERM/INT -> helper exited 143 ~5 s after signal and cleaned up. No leftover `sleep`/helper/scratch processes observed.
- Default timeout: run without `--timeout` with an 8 s scenario completed exit 0 (default >8 s).
- Cleanup with fake `ps -aq` IDs `id1`,`id2`: called `rm -f -- id1` and `rm -f -- id2` before prune/namespace remove.
- Cleanup failure (namespace remove exit 1) after scenario exit 42: helper exit 1, stderr `cleanup namespace: exit status 1` and `cleanup incomplete; inspect /tmp/blip-smoke-...`; scratch retained as advertised.
- Environment cleaned up: socket server and child_pid sleep killed, `/tmp/blip-smoke-*` and fake namespace dirs removed; evidence retained in `$S/logs/`.
## Findings
- `BLIP_SMOKE_DENY_PULL` only gates the top-level `pull` command; pull-via-create is forwarded. Setup: helper scenario ran `env BLIP_SMOKE_DENY_PULL=1 nerdctl create --pull always alpine true` and `... --pull missing ...`, then `... nerdctl pull alpine`. Observed: `create --pull always` rc 0 and `create --pull missing` rc 0, fake nerdctl log shows `nerdctl ... create --pull always alpine true` / `... create --pull missing alpine true`; `pull` gave `managed-smoke: denied pull` rc 3. Expected source: job Why ("deny-pull rejects pull") and AGENTS.md ("inject a pull refusal"). Reproduced for both `--pull` values in one run; whether real nerdctl would contact a registry is unverified (no real daemon/registry permitted).
- Scope-override check is not uniform across short `-n` positions. Setup: `nerdctl ps -n other` vs `nerdctl images -n other` inside the helper. Observed: `ps -n other` forwarded (fake received `nerdctl --address ... --namespace blip-smoke-0d570a993d ... ps -n other`, rc 0), while `images -n other`, `start -n other`, `create -n other` were refused `explicit runtime/network overrides are not supported` rc 2. Reproduced (`ps -n other` twice across runs J and L). Unverified: `-n` is also the docker-compatible ps `--last` short option (shim likewise forwards `ps --last 2` and `ps -n 2`), so this may be intended; no real nerdctl was available to determine whether it is a namespace escape. Contract source: job Why ("explicit runtime/network overrides are refused").
- Aliased forms are refused as unsupported: `nerdctl container inspect foo` -> `managed-smoke: unsupported nerdctl operation` rc 2 (plain `inspect` allowed, rc 0), and `nerdctl image pull alpine` (with or without `BLIP_SMOKE_DENY_PULL=1`) -> unsupported rc 2. Reproduced in runs B and C. The stated contract only names top-level ps/inspect/pull, so this is a usability ambiguity rather than an escape (both aliases are refused, not forwarded).
## Not tested
- Default 240 s timeout value: only observed that an 8 s scenario completes without `--timeout`; waiting ~240 s is outside the 5-minute budget.
- Whether real nerdctl treats `ps -n` as namespace or `--last`, and whether `create --pull` fetches from a registry: no real nerdctl daemon/registry allowed.
- Bounded cleanup when the fake nerdctl teardown itself hangs (only namespace-removal failure and short delays exercised).
- Setup failure paths other than the missing-runtime-dir probe (bad child_pid, ip/route failures) and timeout firing while the scenario ignores TERM.
- Real CNI bridge/IPAM creation and cleanup (fake ip/nsenter only); real bridge deletion was never attempted by the helper with these fakes.
- Combined read-only + deny-pull on the same invocation, SIGHUP, and repeated signals after cleanup has succeeded.
