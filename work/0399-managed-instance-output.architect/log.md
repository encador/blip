---
status: done
---
## State
Base: 69dbd465423bc03cc4eb0c71720f6790b732bd4e
Integration: dev
Active: -
Done: 1 (lifecycle) by runner 0400; 2 (managed clients) by runner 0407; 3 (gate invocation) by runner 0410; verified M21 close on `d66add1`
Remaining: -
Blocked: -
## Work
- Approved job 0399 through `execute 399`.
- Opened M21 and froze the contract before dispatch.
- Dispatched task 1 to runner 0400.
- Audited and squashed task 1.
- Dispatched task 2 to runner 0407.
- Audited and squashed task 2.
- Dispatched task 3 to runner 0410.
- Audited and squashed task 3.
- Passed `task check` with silent vet and formatter on integration `d66add1`.
- Verified 18 built instance help spellings and exact instance/search/doctor section embedding under an empty runtime PATH.
- Repeated the direct normal-rootless scenario with `task build` and `./bin/blip` (SHA-256 `b2d0697be85bdfa805ae1d7d11db16fbeaafb90a9772c09c27faf4e83689584f`).
- Used the [Task 2 command sequence](../0407-validate-managed-clients.runner/log.md), with 450 s outer and 350 s scenario bounds and the prescribed per-command limits.
- Verified clean down, start and reuse at `44022aed04b8` / `127.0.0.1:40155`, ownership-checked stop, exit-5 refusal by up/search/doctor (including probe), and no replacement or file change.
- Verified scoped down, unchanged cached image digest `sha256:649ac027b32c7175cd21f7dfb52d2aac208a4366d8fdb5df9861320b8c377581`, and fresh start at `7fc79f6b5b61` / `127.0.0.1:38501` with healthz 200.
- Passed final same-binary teardown: both IDs and their two anonymous volumes each gone; all 153 unrelated volumes retained; state directory `53:249435` unchanged and empty; legacy runtime lock `63:93` unchanged.
- Removed architect verification scratch.
## Decisions
- Task 1 delivered: literal gate and isolated lifecycle, locking, cleanup and built help checks passed; actual runtime cleanup remains for Task 2.
- Task 2 delivered: literal gate, isolated request and help checks, and normal rootless lifecycle passed; both attributable volumes removed per container, 153 unrelated volumes and legacy lock retained; no follow-up routed.
- Task 3 delivered: only `AGENTS.md` changed outside records; original Taskfile and `task check` acceptance verified.
