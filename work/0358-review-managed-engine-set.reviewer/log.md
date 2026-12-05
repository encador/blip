---
status: done
---
## State
Range: 7041f1e97236f22f06bfd837602f12aa94284b94..54076913d5a6cf1f0d905581fdfce727f7dbb764
Blocked: -
## Work
- read: work/0358-review-managed-engine-set.reviewer/job.md
- read: /tmp/pi-reviewer-0358-6az4agmk/diff.patch
- read: internal/instance/settings.yml (review head)
- read: internal/instance/instance_test.go (review head, lines 1-1460 of 4405; covers testEmbeddedSettings, TestUpColdStart, TestUpSettingsCompare, TestUpSettingsLabelMismatchRecreates, testKeepOnlyEntries and TestEmbeddedSettingsKeepOnly)
- limitation: the patch's only hunk is settings.yml (keep_only pruned to seven names, top-level engines block with duckduckgo and brave `disabled: false`, the old comment block removed). Checked against the fixture in instance_test.go: keep_only entries, the engines block, general, search, server and outgoing sections match byte for byte. The trailing newline and any non-visible bytes were not checked by me; the job states byte identity was measured.
- limitation: `settingsBytes` (the name TestEmbeddedSettingsKeepOnly reads) is declared outside the files I was given; I assumed it is the embedded settings.yml. Not verified.
- limitation: removal of superuser, askubuntu, mankier, brave.images, pexels and wikicommons.images. Any runtime or search-code consumer of those engine names is outside my read list, so their downstream effect is unjudged.
- limitation: how SearXNG merges keep_only with the top-level engines overrides is third-party behaviour not present in my read list. For the two kept overrides the order does not matter, because keep_only only disables names absent from its list, but I did not confirm this against SearXNG source.
- limitation: the live provider matrix (DuckDuckGo, Brave) is a runner check; no judgement made here.
## Findings
- none
## Uncovered
- Upgrade path: a healthy, running, state-recorded container labelled with the digest of the previous (pre-change) settings bytes, settings file on disk holding those old bytes. Up should recreate (stop, remove, create in that order), rewrite settings.yml to the new embedded bytes at 0644, and label the new container with the new digest. No named case seeds a real old digest; TestUpSettingsLabelMismatchRecreates uses a string of zeros.
- Stopped-container recreate with an old-settings digest and a short-listed recorded id: Up should stop and remove the full id from Inspect, never start the recorded container, and start exactly one fresh container labelled with the new digest. The named cases pin the stopped path only with the current digest.
