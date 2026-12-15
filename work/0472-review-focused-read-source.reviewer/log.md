---
status: done
---
## State
Range: 4c205554bcde11a5996ff67868e5db0e096ca245..dab996b4e5b8794cae02d5b76ce3f2802d4a8468
Blocked: -
## Work
- read: work/0472-review-focused-read-source.reviewer/job.md, /tmp/pi-reviewer-0472-8jh_jsu3/diff.patch
- read: internal/cli/help.go, internal/cli/read.go, internal/cli/cli.go, internal/cli/search.go, internal/cli/cli_test.go
- read: internal/read/extract.go, internal/read/model.go, internal/read/slug.go, internal/read/views.go
- read: internal/cli/read_test.go, internal/read/extract_test.go (frozen suites), go.mod
- grep: internal/ for removed identifiers, view markers, and Document field uses
## Findings
- none
## Uncovered
- material: `read --section service --section setup --max-chars 20` on readSectionSelectPage — the cap fits only the first metadata entry (17 runes) and no chunk, so both `… 1 sections omitted (90 chars)` and `… 1 section entries omitted (13 chars)` fire; expect the body marker first, `sections: []`, `chars` = runes of the whole content including markers, `truncated: true`. A reversal, a lost marker, or charging the markers to the cap breaks "body markers before section-entry omission marker" and "chars including markers outside cap"; no frozen case composes the two markers.
- material: `read --links --max-chars 37` with readLinksUnicodePage then readLinksPage as two URLs — expect entry 0 `links: [Café 日本]` with `truncated: true`, entry 1 its own full single link with `truncated: false`, each bounded by an independent 37-rune cap. A shared-budget regression would starve the second entry and break the per-URL budget; every named cap test uses one URL.
- material: `read --outline --max-chars 1 --proxy <one SOCKS endpoint> <page>` — expect `outline: []`, `truncated: true`, `proxy_url` and `proxy_rotations` present, and no `content`, `chars`, `sections` or `links` keys. No named test composes a view with proxy routing, so a leak of an unselected key or a missing `proxy_url` on array-only entries would escape the exact-key-set and routing checks.
- optional: `read --help --for=query` — the retired flag beside help should still exit 2, `invalid_flag` naming `--for`, empty stdout and no fetch (parse failure precedes the help exit); the `--for` pins only cover it with a URL and a counting server.
- optional: `read --section service --section setup --section service-2 --max-chars 65` on readSectionSelectPage — a cap retaining three metadata entries and cutting within the first chunk: expect `sections` paired only with the emitted cut chunk, the trailing whole chunks counted in the body marker, `chars` including markers, `truncated: true`; the "cut within keeps entry paired" pin uses a single selected section.
