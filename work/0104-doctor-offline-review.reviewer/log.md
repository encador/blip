---
status: done
---
## State
Range: 90152f469ee4e2f66175cd007d3bf77267b4cca6..b2ee7039d35b36ba2c79d9ad8aef7e5004e7e487
Blocked: -
## Work
- read: work/0104-doctor-offline-review.reviewer/job.md
- read: work/0104-doctor-offline-review.reviewer/log.md
- read: /tmp/0104/diff.patch (doctor.go taken from the new-file hunk; cited lines are its new-file lines 1-191)
- read: internal/cli/doctor_test.go
- read: internal/cli/cli.go
- read: internal/cli/search_test.go (grep "doctor" with 12 lines of context; the two doctor pins and the idiom pins around them)
## Findings
- internal/cli/doctor.go:187 - `exitUpstream` is referenced but not defined in cli.go (read) or in the patch; the build holds only if another package file defines it, which the read set does not show. Not settled by the read set.
- internal/cli/doctor.go:148 - when the state url is unusable (`stateURLUnusable`), no dial happens even if a usable flag or env base resolved (`resolved && !stateURLUnusable && usableHTTPURL(base)`); the payload then reports `reachable:false` and exits 5 for a base never probed. Contract ambiguity: the brief says "the unusable state url never dialling", the patch forbids any dial in that state.
## Uncovered
- Malformed state file (`garbage`) plus `doctor --url <healthy fake>`: expect the patch's outcome exit 5, one state.invalid problem, `reachable:false`, `url` = fake, `source` "flag", zero fake requests. No test pins a flag/env URL alongside a state problem.
- `doctor --url ""` with `BLIP_SEARXNG_URL` naming a healthy fake and no state file: expect exit 2 invalid_flag, empty payload, zero fake requests (an empty passed --url must not fall through to env). Only `--url=garbage` is tested.
- `doctor --probe --url <fake>` (and `doctor --probe --engines ""`): expect exit 2 with not_implemented (resp. invalid_flag for the engines case), zero requests, no state read. No test runs `--probe` at all.
- `BLIP_SEARXNG_URL=garbage doctor` with no state file: the patch yields exit 4, payload `url:"garbage"`, `source:"env"`, `reachable:false`, `problems:[]`, empty stderr. No test covers a resolved but unusable env base; the consumer gets no diagnosis.
- State file `{"url":"http://", ...five keys}` with no flag or env: expect exit 5, one state.invalid problem, payload `url:"http://"`, `source:"state"`, zero requests. The tests cover only `"not a url"`, not the scheme-only/host-less url.
