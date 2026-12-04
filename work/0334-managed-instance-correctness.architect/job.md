---
agent: architect
milestone: M13
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
  - internal/instance/instance.go
  - internal/instance/instance_test.go
---

## Why

M13 only: close the three managed-instance issues in PLAN. A fresh CLI
at `5f0641d` confirmed them with an isolated nerdctl shim (short listed
id, full recorded id, actual owner/image/settings labels) and an HTTP
server on `127.0.0.1`.

- With matching published port and labels, a running record with
  `example.invalid`, HTTPS, or an added path/query/fragment printed
  that recorded URL after a successful HTTP loopback probe. A wrong port
  already returned exit 5 `state_mismatch` with no HTTP requests.
- On both healthy-existing and cold-start paths, the HTTP trace of
  `/healthz` → 302 `/landing` → 200 was exactly those two calls, then
  exit 0. A direct 204 would have been served on the next attempt in
  the transient fixture; the old CLI never requested it. A persistent
  redirect on cold start also exited 0 and recorded the instance.
- Identical embedded settings at 0600 stayed 0600 at shim `create`
  and after success in both cold start and recreate. Bytes and mtime
  stayed unchanged. A healthy idempotent `up` with those settings also
  left them alone, which is the required running-container behavior.

## Do

On approval, set M13 open in PLAN and remove only its three assigned
bullets from Open Issues. Before dispatch, update DESIGN §9's running
state comparison and readiness pins, and §9–10's settings provisioning
wording, to state the rules below; append their evidence and rationale
to DECISIONS. Preserve the doctor issue and leave its code alone.

### Task 1 — Verify the managed endpoint and provision a readable bind source

Writer: `internal/instance/instance.go`. Drafter:
`internal/instance/instance_test.go`. Extend the existing public
`instance.Up` tests with runtime.Fake, isolated state, and loopback HTTP.
No new dependency, runtime backend, state schema, flags, or help changes.

**Recorded URL.** For a recorded container that is running, require the
exact generated managed base URL `http://127.0.0.1:<published-port>`
with a valid port and no other components. This is the endpoint
readiness verifies and success returns. A noncanonical URL is an
owner-approved exit 5 `state_mismatch`, like a wrong port; report a
URL disagreement, with empty stdout. Do not probe either address, repair
state, touch settings, pull, or mutate the container on mismatch.
Keep the existing backend/owner/label gates. A stopped container with
no published port still recreates; stale state whose container is gone
still follows the existing absence/label rules.

**Readiness.** Existing and newly created containers are ready only on
a direct 2xx from `GET /healthz` on the canonical loopback address.
Do not follow redirects, even same-origin. A redirect is a failed
attempt, not a terminal error by itself. Keep the 1 s dial, 2 s attempt,
200 ms poll, 30 s ceiling, caller cancellation, pull-first recreate,
and existing failure codes and cleanup ordering. Do not persist state
or print a URL for a new container until the direct probe succeeds.

**Settings.** Guarantee mode 0644 on the bind source before `create`,
including when the embedded bytes already match. In the equal-bytes
case correct the mode without rewriting or replacing the file; mtime
and contents stay unchanged. Do not change the running idempotent
path; on recreate the old container must be stopped and removed before
any settings change. Preserve the existing rewrite behavior when bytes
differ, and map provisioning failure to exit 5 `settings_write`
without creating a container.

Cases (seed isolated state and matching owner/image/settings labels
unless a row varies one of them; keep existing failure and lifecycle
controls green):

| Fixture and action | Expected |
|---|---|
| Matching running record and direct 204; `up` | Exit 0, exactly the canonical URL and newline, one loopback `/healthz`, no runtime mutation or rewrite of state. With identical settings at 0600, bytes, mtime and mode stay untouched. |
| Running record at matching port with foreign host, HTTPS, or with path, query or fragment added to the canonical URL; `up` | Exit 5 `state_mismatch` for URL disagreement, empty stdout, zero HTTP requests, no runtime or settings mutation, same state bytes. Existing wrong-port and malformed-URL cases remain refusals. |
| Stopped recorded container, no published port, noncanonical URL; `up` with direct 204 on the new loopback port | Recreate in pull → stop → remove → create → start order, save and print the newly verified canonical URL. |
| First `/healthz` returns 302 with `Location: /landing`; remaining health requests return 204; `/landing` would return 200; `up` on an existing running container, and separately on cold start | Exactly two `GET /healthz` calls and zero `/landing` calls. Exit 0 with only the canonical URL line. No mutation on the existing path; cold start saves state only after the direct 204. |
| Cold start, `/healthz` always 302 to a 200 `/landing`; `up` | Zero landing requests despite retries. At caller deadline in public API tests, exit 4 `start_failed`, empty stdout, stop then remove the new container, no state record. Use an observable request and a bounded caller deadline, not private poll knobs. |
| Identical embedded settings with aged mtime and mode 0600; cold `up`, then independently an `up` that must recreate (stale settings label) | Both exit 0. At create and after success: 0644, same bytes, unchanged mtime. Recreate: pull first, old container stopped and removed before the mode changes. Identical settings already at 0644 stay unchanged; differing-byte and write-failure controls remain green. |

Task acceptance: the project gate and the built-CLI checks below. Assert
behavior through public results, state and file observations, HTTP
request traces, or the supplied backend, not by inspecting helpers.

## Read

DESIGN §9–10 and PLAN M13; the scoped instance code/tests. For shim
wire shape, see `internal/runtime/nerdctl.go` (read only).

## Done when

At task and milestone close run the project gate as written:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with no formatter hits.

Build a fresh non-race CLI and run the smoke below. Prerequisites:
Linux, Python 3 or an equivalent local shim/server, permission to
bind ephemeral IPv4 loopback, and a writable disposable directory.
Sandbox each scenario with disposable HOME, XDG state/config/runtime
directories, and a PATH containing only an executable nerdctl shim
(with an absolute interpreter). Unset the two SearXNG URL variables.
No real nerdctl, registry, SearXNG or public network. The shim supplies
short-id list and inspect replies and simulates pull/create/start/stop/rm
without starting anything; for cold start it reports the prebound
server port on inspect. Use a synthetic image ref in `--image` and
record operation names and bind-source mode at the relevant calls, not
container secret environment values.

1. Seed a healthy running record with the canonical URL and identical
   settings at 0600, then test healthy `up` and (in fresh state) the
   same-port foreign-host record. Verify the corresponding URL,
   state/settings and request assertions above.
2. Run the redirect-then-204 fixture for both the existing and cold
   paths; assert the exact request trace and URL. In a separate cold
   case, use the persistent redirect fixture through the production
   readiness ceiling with a watchdog (up to 50 s, allowing cleanup);
   verify exit 4 `start_failed`, stop then remove, no record or URL,
   and no landing request.
3. Seed equal 0600 settings and old mtime; verify both cold start and
   stale-label recreate, observing mode at shim create and at stop/rm
   in recreate. Confirm file bytes and mtime unchanged and the success
   URL is exactly the server base.

Record the result, stop all servers, remove scratch, and close M13
only after the independent architect gate and smoke pass.

## Stop if

A case requires changing the runtime wire, doctor, state schema,
readiness bounds, or another part of the contract outside the scoped
files. Report the measured blocker; do not silently weaken the cases
or substitute a live container for the isolated smoke.
