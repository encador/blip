---
status: done
---
## State
Base: 53061641d616f4a32bc453a9655e2aa9ec319f9f
Task: 0173 task 7
Done: delivered — Fake pins green (44abe1e, dda659f), embedded settings pruned to the measured set (ee0a0fa), live acceptance green on the recreated instance
Blocked: -
## Work
- read: work/0216-engine-pruning.runner/job.md, work/0173-m8-defects.architect/job.md, DESIGN.md (§8, §9), DECISIONS.md 2026-11-27 rows, internal/instance/settings.yml, internal/instance/instance.go, internal/instance/instance_test.go, internal/cli/doctor.go, internal/search/bangs.go
- live: `instance up` (state from earlier run reused, container created at http://127.0.0.1:43265, image 2026.11.23-a7163d091)
- live: per-engine probes via the instance (`/search?q=<real query>&format=json&engines=<name>`) — green: google cse 20 results, google cse images 20, github 30, stackoverflow 10, superuser 10, askubuntu 10, mdn 10, mankier 7–20, brave.images 115–200, pexels 20, wikicommons.images 10; red: duckduckgo (unresponsive, CAPTCHA class), duckduckgo images (unresponsive), unsplash (unresponsive), piratebay (unresponsive), wikipedia 0–1 results (host reaches en.wikipedia.org fine; the container's egress gets HTTP 403 — so !wp does not survive), wikidata 0, pypi 0 on `requests`, hoogle 0, bandcamp 0, bing images flaky (35 results one query, unresponsive the next — dropped)
- live: `doctor --probe --engines <candidate set>` → 4.4 s wall, all ok
- live: scratch nerdctl container with the candidate keep_only settings (read-write bind, SEARXNG_SECRET env like blip's `up`): first boot failed — `brave.images` needs the `brave` engine's network (upstream `KeyError: 'brave'`); `brave` added to keep_only (stays disabled, defines the network) → boots, /config lists 12 engines, 11 enabled
- live: scratch `doctor --probe` (default set = enabled) → all ok; wall 8.1 s cold (one transient pexels timeout), then 3× all-ok at 2.7 s warm
- live: scratch search smokes — `nerdctl rootless` → 10 results, engines {google cse}; `!gh nerdctl` → 10 results, engines {github}
- live: scratch /config limiter disabled, public_instance false, formats json — the object-form `use_default_settings` merges the other sections unchanged
- cleaned up the scratch container (blip-prune-check removed); the blip instance at http://127.0.0.1:43265 stays up for the post-writer acceptance
- frozen bytes: /tmp/0216/final-settings.yml (keep_only: google cse, google cse images, github, stackoverflow, superuser, askubuntu, mdn, mankier, brave, brave.images, pexels, wikicommons.images)
- dispatch: 0217 (drafter) -> testEmbeddedSettings carries the frozen bytes + TestEmbeddedSettingsKeepOnly; doctor/search Fake gaps measured (none needed); frozen red verified by runner (one cause, 10 failures in internal/instance) and committed 44abe1e
- dispatch: 0218 (writer) -> internal/instance/settings.yml replaced with the frozen bytes (sha256 bbe56c08…6aa1), tree exactly as named; gate re-run green by runner; committed ee0a0fa
- live acceptance: `instance up` recreated via the settings-sha256 label mismatch (new container http://127.0.0.1:40721); /config lists 12 engines, 11 enabled exactly the green set; `doctor --probe` 8.6 s cold / 5.0 s warm, all ok; `search "nerdctl rootless"` → 10 results via google cse; `search "!gh nerdctl"` → 10 results via github; `!wp` degrades to the unknown-bang warning as designed
- dispatch: 0219 (reviewer) -> 2 findings
- dispatch: 0220 (drafter) -> depth-exact keep_only pin, gate green; committed dda659f
- commit: 44abe1e frozen Fake cases for the measured keep_only set
- commit: ee0a0fa embedded settings prune to the measured working set
- commit: dda659f keep_only pin is depth-exact (reviewer finding 1 pinned)
- the blip instance is LEFT RUNNING at http://127.0.0.1:40721 (container blip-searxng-501) — the architect's closing corpus run can use it as-is; `instance down` brings it down
- probe wall time over the pruned set (the §8 budget record): 8.6 s cold, 5.0 s warm, ≤ 25 s with margin
## Decisions
- green = doctor ok on the probe AND the engine answers a real query; wikipedia/wikidata are `ok:true` but answer nothing from this machine, so they are dead weight and dropped (the contract's `!wp` survives only when it probes green — it does not)
- `brave` is kept in the list though disabled by default: it defines the network `brave.images` needs — measured upstream KeyError without it
- bing images dropped: green on one query, unresponsive the next — a flaky engine would break the `every probed engine ok` budget
- gentoo (5 results, green) dropped: not one of the contract's categories (general-web, bangs, image, code) and marginal value; the set stays 11 enabled engines
- pexels stays: the one doctor failure was a transient (3 consecutive 20-result greens at 0.45 s after), not an answering failure
- reviewer finding 1 (testKeepOnlyEntries indentation-blind) pinned: depth-exact parser, five wrong-depth variants rejected (dda659f)
- reviewer finding 2 ("no literal digest pin") discarded: the pairing it asks for — stale label plus differing disk bytes → recreate writing the embedded bytes with the new label — is already pinned by TestUpSettingsLabelMismatchRecreates, and the label digest is computed from the test bytes copy that four `bytes.Equal` sites pin against the real embedded bytes
- `--all-engines` after pruning probes the full /config list, which keep_only itself shrinks to 12 (11 enabled + disabled brave) — inherent to the mechanism, the existing Fake cases 5/6/7/9 still pin the behaviour
- the general-web category keeps exactly one answering engine, google cse — the only measured-green general engine; no stop-if condition (a green general engine exists)

