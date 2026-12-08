---
agent: writer
mode: tests
files:
  - cmd/managed-smoke/main_linux_test.go
---

## Why
Freeze executable-boundary contract for the new Linux helper. Use only a controlled fake runtime and Go/shell (no Python or host services).

## Do
Pin all eight rows (including all signal/failure/exit variants) in task 1. Build the helper directly, use PATH fakes for nerdctl, nsenter and ip, and a Unix socket plus root-owned-by-current-user runtime fixture. Compatibility: preflight `nsenter --target PID --user --net readlink /proc/self/ns/net`, `... ip -j -4 route show table all`, host `ip -j -4 route show table all`, `... ip -j link show`; teardown uses `... ip -j -d link show`, `... ip link delete dev BRIDGE`, and `... rm -rf -- SCRATCH`. Runtime global arguments: address, namespace, data-root, cni-netconfpath then operation. Keep scratch/control distinct. Use synchronized listing/child markers, not sleeps for signal injection. For fixture-only measurement you may use the exact prototype in /tmp/0386/prototype as reference, but do not use Python in tests or run the Python prototype. The target Go build does not exist yet; red can be no buildable helper. Test artifacts under /tmp/0386, no source changes or commits. Bridge fixture can derive the name from scratch CNI config or proposed namespace. Do not use daemon, Docker Hub, or real namespace/bridge operations.

## Read
- work/0385-managed-smoke-cleanup.architect/job.md task 1
- /tmp/0386/prototype (reference only)

## Done when
Cases and expected outcomes match the contract, fixture validated independently where possible, red baseline and limitations reported.

## Stop if
Fixture needs wider access or cannot produce a case; report evidence.
