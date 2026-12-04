---
status: done
---
## State
Base: 4181d2c5e06f9dd3b13aa25e39174eda11de1ef2
Done: Corrected seven-scenario smoke run against `/tmp/0335/blip` (sha256 `5f3420ee...cab897fb`, verified). All 111 checks passed in one invocation (~32 s). Compulsory corrections applied: s1 direct 204; s2 `example.invalid` at the container port with no listener/starter server; s4/s5/s6/s7 servers bound ephemeral 127.0.0.1 ports before the CLI and inspect reported those prebound ports. Also ran an extra cold-then-warm repeat invocation (passed). Servers stopped, no leftover processes.
Blocked: -
## Work
- Artifact: `/tmp/0335/blip`, sha256 `5f3420ee2ac2eee18cf5191a404118540b729155b74f9e8177c0a4f8cab897fb` (matches job).
- Fixture: `/tmp/0335/smoke-0344.py`, sha256 `5aafdb244678e577bda90e7db2143f7ff93e43cfbfe4189a74bcb2b2ab512cb5`; scratch `/tmp/pi-tester-0344-nvnt08g9` (run log `full.log`, per-scenario logs `s1.log`-`s7.log`).
- Command: `/usr/bin/python3 /tmp/0335/smoke-0344.py 1 2 3 4 5 6 7` -> exit 0, 32.16 s wall. Summary: s1 11/11, s2 8/8, s3 8/8, s4 24/24, s5 13/13, s6 18/18, s7 29/29; `ALL CHECKS PASSED`.
- s1: one `GET /healthz` answered 204 directly; state present; settings 0600 bytes/mode/mtime/inode unchanged; only `ps`, `inspect` ops.
- s2: state URL `http://example.invalid:<container port>`, no fixture server started; exit 5 `state_mismatch`, stdout empty, only `ps`+`inspect`, zero requests, state/settings unchanged.
- s3: existing container, exactly two `GET /healthz` (302 then direct 204), `/landing` never requested, no mutation, exit 0.
- s4 cold: server prebound at `127.0.0.1:43923` before CLI; inspect reported 43923 while create requested `-p 127.0.0.1:40425:8080`; exactly two probes (302 then 204) with Host `127.0.0.1:43923`, state absent at both, state saved afterwards as canonical/prebound URL; settings 0644 at create; exit 0.
- s5 cold persistent: exit 4 `start_failed` after 29.18 s / 147 probes against the prebound port; all probes 302, `/landing` never requested, no state record; ops pull < create < start < stop < rm; 50 s watchdog not hit.
- s6 cold direct 204: one probe (Host = prebound port), cold state absent; aged 0600 settings became exactly 0644 with bytes/mtime/inode unchanged; create bind source mode 0644; exit 0.
- s7 stale-label recreate: new server prebound; one direct 204 probe; old full ID stopped+removed while settings still 0600, then create at 0644; state saved with new canonical URL/full ID; exit 0.
- Extra (non-gate) warm repeat: `/tmp/pi-tester-0344-nvnt08g9/repeat_check.py` -> second `up` after a cold success took the warm path (`ps`, `inspect`), one direct 204 on the same URL, state unchanged; exit 0.
- Cleanup: `ps` shows no `server_main.py` or artifact processes; sampled fixture ports have no listeners.
## Findings
- none
## Not tested
- none
