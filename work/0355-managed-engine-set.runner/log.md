---
status: done
---
## State
Base: 6a175eb5309c5077f9fe3ebc4cd5f705af267c25
Task: 0354 task 1
Done: Delivered; frozen pins, scoped YAML, review triage, independent project gate, required live lifecycle/engine matrix, and disposable CLI exploration are complete.
Blocked: -
## Work
- read: `work/0355-managed-engine-set.runner/{job,log}.md`, `work/0354-managed-engine-set.architect/job.md` (task 1 in full), `DESIGN.md` §8–10, `PLAN.md` M15, `DECISIONS.md` M8, `internal/instance/{settings.yml,instance.go,instance_test.go}`, `internal/runtime/nerdctl.go`, `internal/cli/search_test.go` (help bang coverage), jobs and web skills, `work/0356-freeze-managed-engine-set.drafter/job.md`.
- dispatch: 0356 drafter from `task/0355-managed-engine-set` at `7041f1e`; verified unchanged branch/HEAD and only scoped test/records before reading worker log. Reviewed test diff; raw fixture equals DESIGN §10 YAML byte-for-byte.
- freeze: exact project gate with JSON test reporting: build/vet/format green; 12 intended top-level reds in `internal/instance` only (keep-list, provisioning labels/bytes, or consequent recreation due to changed digest); seven other test packages green. With only the frozen YAML in a scratch Go overlay, all `internal/instance` tests passed, including five depth guards.
- read: 0356 worker log, 0357 writer job; pinned `searx/engines/duckduckgo.py` at `a7163d091` confirms `https://html.duckduckgo.com/html/`.
- commit: `ce8bf7d` freeze seven-engine provisioning pins.
- dispatch: 0357 writer from same branch at `ce8bf7d`; only runner log and dispatch records dirty.
- 0357 writer returned done; verified same branch/HEAD and allowed changes before reading worker log. Reviewed YAML-only diff and independently ran exact project gate clean (no formatter hits; instance 18.580 s).
- commit: `5407691` ship seven enabled managed engines.
- read: 0357 writer log and 0358 reviewer job.
- dispatch: 0358 reviewer from same branch at `5407691`; only runner log and dispatch records dirty.
- 0358 reviewer returned done; checked same branch/HEAD and scoped paths before reading log. No defects; see triage below. `settingsBytes` directly embeds `settings.yml`; no production Go references to the six removed names. Effective merge and true upgrade checked live.
- commit: `af15aad` record scoped review.
- live inputs: baseline built from `git archive e416ac42d184a8c51d9f2908ff47b1d02ccb4d0c`; candidate built from `5407691`. Pinned ref `docker.io/searxng/searxng:2026.11.23-a7163d091`, repo digest `sha256:a7fc607aa6723f5a8982105bcc5ffba4d1b9fc7c6922a31a88d6e4cba49ef12a`, image ID `sha256:99f68128b7e0795bfa0a27b5ef86a0a224c18db5c39964f794e4a48c946f5478`.
- live method: confirmed rootless nerdctl; used a new empty containerd namespace via a PATH wrapper, fresh XDG state/config/lock and temp dirs, unset both URL env vars. Within that isolation ran baseline `instance up`, checked `/healthz`, then candidate `instance up` twice. Compared mounted file with each revision and its SHA-256 label; checked lifecycle IDs via state and namespaced runtime listing. Requested `/config` and redirected no requests; for each `q` below used `GET /search` with `format=json` and URL-encoded `engines=<exact name>` and verified attribution/unresponsive entries. Passed explicit loopback `--url` to both probes and all searches. Bounded `up` to 95 s, `down` to 35 s, HTTP to 20 s, named probe to 25 s, full to 45 s, CLI searches to 25 s. No image, access-control or network configuration changes; no existing user container/state touched.
- live lifecycle: baseline `up` exit 0, `/healthz` HTTP 200, ID prefix `f6ff0852e4f4`, file/label SHA-256 `bbe56c0830120f55e540b8d775fe10004a60b95105b839e2588040b0d7536aa1`. Candidate `up` exit 0, logged settings-digest mismatch, replaced baseline, sole container ID prefix `fa2489174838`, mounted mode 0644 and file/label SHA-256 `728be88dbeb336419b563d85b6f3b5f2fa441e55d2260bc33aaaf8c2ebf587e2`. Second candidate `up` exit 0, same ID and URL. `/config` HTTP 200, exactly `brave`, `duckduckgo`, `github`, `google cse`, `google cse images`, `mdn`, `stackoverflow`, all enabled. Only `google cse images` in images; stock DDG shortcut `ddg`, Brave web shortcut `br`.
- live real queries (all HTTP 200, usable JSON; results = selected-engine attribution counts):
  - `google cse` / `nerdctl rootless`: 20/20, no unresponsive entry.
  - `google cse images` / `red panda`: 20/20, no unresponsive entry.
  - `github` / `nerdctl`: 30/30, no unresponsive entry.
  - `stackoverflow` / `python string formatting`: 10/10, no unresponsive entry.
  - `mdn` / `Array.prototype.map`: 10/10, no unresponsive entry.
  - `duckduckgo` / `nerdctl rootless`: 0/0, `CAPTCHA`.
  - `brave` / `nerdctl rootless`: 20/20, no unresponsive entry.
- live doctor (all rows enabled, both calls reachable with `problems: []`): `doctor --probe --engines 'google cse,google cse images,github,stackoverflow,mdn'` exit 0 in 2.052 s; `doctor --probe` exit 5 in 1.876 s. Both had core rows `ok` with counts google cse 20, google cse images 20, github 0, stackoverflow 0, mdn 6; zero-result probes are not failed real queries. Full additionally reported duckduckgo failed (0, `CAPTCHA`) and brave failed (0, `Suspended: too many requests`). Brave's preceding real query succeeded; its probe failure does not imply broken enablement.
- live CLI: all exit 0, 10 results each and no unknown bangs: `nerdctl rootless` → google cse, `!gh nerdctl` → github, `!images red panda` → google cse images, `:de !st string formatting` → stackoverflow (echo `string formatting`, both tokens consumed). `instance down` exit 0, stdout empty, no state record and no scratch containers; scratch namespace removed (exit 0).
- read: 0358 reviewer log, 0359 tester job and live report under runner scratch.
- dispatch: 0359 tester on `task/0355-managed-engine-set` at `af15aad` (review-record-only commit atop `5407691` artifact); only its records and runner log dirty.
- 0359 tester returned done; verified unchanged branch/HEAD and scoped paths before reading tester log. Its separate disposable instance verified cleanup, 17 checks passed and none failed. `!ddg` and `!br` consumed the tokens without unknown-bang warnings despite returning exit 3 and reporting upstream trouble; the deliberate unknown bang did warn. Pair diagnostic exit 5 with both enabled and no problems. Nonempty attribution for these bangs untested in exploration; required raw Brave attribution was measured separately above.
- read: 0359 tester log.
- commit: `6378441` record disposable CLI exploration.
- close gate: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` passed, no formatter hits (instance suite 18.428 s). `git diff --check` clean; removing only identified scratch from this task.
## Decisions
- **closed with evidence:** Reviewer requested evidence for upgrading from a real previous digest rather than the unit test's all-zero mismatch. The required live upgrade used the actual previous bytes/hash and a healthy container and verified recreation, new bytes, mode and label. The frozen mismatch test guards the same unconditional digest inequality at the unit boundary.
- **closed with evidence:** No redundant stopped+old-digest+short-ID pin: `TestUpSettingsLabelMismatchRecreates` and `TestUpStoppedShortListedIDRecreateUsesFullID` already pin the composing behaviors; `flow.decide` uses the inspected container and checks digest mismatch before either running/stopped branch, and both mismatch/stopped reasons lead to the same `recreate` using the inspected ID. This exact stopped composition was not run live.
- **closed with evidence:** Effective YAML merge, stock DuckDuckGo selection, Brave web and sole image configuration verified by pinned source, scoped diff, and live `/config`. Neither observational provider's upstream failure changes enablement; no out-of-scope defect confirmed.
