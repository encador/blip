---
status: done
---
## State
Range: 8167e707a4f87fd2a6397af47c340cc9dfe65b4d..2b4156faa69b82bc44a664a597e64b97c1216d12
Blocked: - (no shell: acceptance not run by me; status taken from writer log 0100, see Work)
## Work
- read: work/0101-m5-doctor-configbody-doc.reviewer/job.md, work/0101-m5-doctor-configbody-doc.reviewer/log.md, /tmp/0101/diff.patch
- read: internal/testutil/testutil.go lines 1-60 (jsonstr: json.Marshal, so version round-trips verbatim) and 200-290 (Engine, ConfigBody doc 223-229, body 230-254, RespondConfig)
- read: work/0100-m5-doctor-configbody-doc.writer/log.md
- read: internal/search/search_test.go lines 850-990 (ConfigBody-driven pin TestConfig*, and the hand-written usability cases)
- grep: `func jsonstr|botdetection|ConfigBody` over internal/ - only to locate jsonstr and the ConfigBody call sites; no background search
- patch shape: one hunk @@ -224,9 +224,9 @@; three `//` doc lines removed, three `//` doc lines added; no code, blank or whitespace-only line touched. Comment-only: yes.
- rendered body checked against each doc claim (ConfigBody with limiter=L, publicInstance=P, engines E): `{"version":<json.Marshal(version)>,"limiter":{"enabled":L,"botdetection":true},"public_instance":P,"brand":{...},"default_locale":"en","search":{"safe_search":0},"engines":[{"name":N,"enabled":B,"categories":["general"],"tokens":[],"paging":true,"safe_search":0},...]}`.
  - "version verbatim": true (json.Marshal round-trips).
  - "limiter object, enabled field is the payload bool": true.
  - "botdetection on the limiter object": true (literal key in limiter, not top-level, not per-engine).
  - "public_instance": true.
  - "engine list, each entry {name, enabled} in the given order": true.
  - "top-level extras (brand, default_locale, search)": true; exactly these three extras at top level.
  - "per-engine extras (categories, tokens, paging, safe_search)": true; exactly these four in every entry, and botdetection is absent from engine entries.
- acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` not run (no shell). Writer log 0100 records it green (gofmt -l empty, cli/config/egress/read/search/state ok). Since the patch touches comments only, no pin in internal/search/search_test.go can move.
## Findings
- none
## Uncovered
- RespondConfig("v", false, false, engines) with the ConfigBody limiter/public_instance both false: input all-false bools, action search.Config against it, expected cfg.Limiter == false and cfg.PublicInstance == false. The only ConfigBody-driven pin uses true/true, so the false decode of limiter.enabled and public_instance is never exercised.
- RespondConfig("v", true, true, nil) (zero engines): ConfigBody renders `"engines":[]`; action search.Config, expected no error and len(cfg.Engines) == 0. The ConfigBody-driven pin uses three engines, and the hand-written empty-array case does not go through ConfigBody.
- RespondConfig("v", true, true, []Engine{{Name: `q"<x>`, Enabled: true}}): jsonstr escapes the name; action search.Config, expected cfg.Engines[0].Name == `q"<x>` verbatim and Enabled true. No pin uses a name needing JSON escapes.
