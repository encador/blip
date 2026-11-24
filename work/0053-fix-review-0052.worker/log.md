---
status: done
---
## State
Done: six of the seven pinned cases are green (`TestExtractIDCollisionSuffixing`,
`TestExtractHeadingTitlesParseCorrectly`, `TestExtractCJKSlug`,
`TestExtractHeadinglessOversizePage`, `TestExtractEmptyMetaContentIgnored`,
`TestExtractNeedsJSPlainTextThreshold`), as are `TestExtractCharsetDefaultUTF8`,
all ten original cases, `go build ./...`, `go vet ./...` and `gofmt -l .`.
`TestExtractOversizeFirstSectionMarker` cannot pass: its fixture is
unconstructible as frozen, because go-readability deletes the first heading
(the full evidence is under `Blocked:`).

Blocked: `internal/read/extract_test.go:330` `TestExtractOversizeFirstSectionMarker`
uses `<title>Big</title>` (`extract_test.go:335`) together with
`<h2>Big</h2>` (`extract_test.go:337`). Go-readability removes an h1/h2 whose
text is >75% similar to the article title (`parser.go:819`, `headerDuplicatesTitle`
at `parser.go:2419` in `codeberg.org/readeck/go-readability/v2@v2.1.3`), so the
extracted markdown contains only `## Tail`; the article has **one** section, not
two. The case then requires two things the extraction cannot supply:
`strings.Contains(doc.Content, "1 sections omitted (")` (`extract_test.go:351`)
and `len(doc.Outline) == 2` (`extract_test.go:354`). Measured with the exact
frozen fixture through `read.Extract` (`/tmp/0053/scratch`, module
`github.com/encador/blip/scratch` with a `replace` to this tree):

    title="Big"   truncated=true outline=1 marker=false end1=true
      {ID:tail Level:2 Title:Tail Chars:30}
    title="Other" truncated=true outline=2 marker=true  end1=true
      {ID:big  Level:2 Title:Big  Chars:24913}
      {ID:tail Level:2 Title:Tail Chars:30}

With any title that does not collide with the first heading, the fixture passes
all four assertions under the assembler rule this job specifies. Question for
the architect: change the fixture's `<title>Big</title>` (e.g. to `<title>Mix</title>`)
or its first heading (e.g. `<h2>Huge</h2>`) so the two differ, or decide that
headings readability treats as title duplicates must be retained. I did not
take the second path: the job makes the section's own markdown heading line the
single source of section titles, and a DOM-side heading that readability already
stripped has no markdown chunk, so no rule in the job covers re-adding it.

## Work
- read: work/0053-fix-review-0052.worker/job.md (the task)
- read: internal/read/slug.go, internal/read/extract.go (the code the findings name)
- read: internal/read/extract_test.go (the seven pinned cases and the green neighbours)
- read: internal/read/model.go (to confirm the failure-code set is only
  `needs_js`/`empty`; no shape change was needed, so it is unchanged)
- read: work/0052-review-t0051.review/log.md (the findings, with line numbers)
- read: internal/read/fetch.go (`grep FinalURL`) - beyond `## Read`: to confirm
  the fetch layer always populates `FinalURL` and already strips userinfo
  (`finalURLName`, covered by `TestFetchFinalURLStripsUserinfo`), so the new base
  URL never regresses to an empty/hostile base in the real path.
- read: module sources of `codeberg.org/readeck/go-readability/v2@v2.1.3`
  (`parser.go`, `utils.go`) and `github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2`
  (`converter/url.go`, `convert.go`, `converter/escape.go`,
  `plugin/commonmark/commonmark.go`) - beyond `## Read`: required to answer the
  two questions the job puts by rule (relative-href handling, and why the
  frozen `C#` title assertion sees a markdown escape) and to diagnose the
  blocked case.
- changed: internal/read/slug.go - `idSink` now tracks assigned ids as a set and
  takes the smallest unused `-N` suffix, so a slug that hits an id already
  assigned (natural or generated) never repeats (`Service`, `Service 2`,
  `Service` -> `service`, `service-2`, `service-3`).
- changed: internal/read/slug.go - `slugify` uses `unicode.IsLetter`/`IsDigit`
  (the custom `isLetter`/`isDigit` helpers are gone), so CJK/Arabic/Hebrew
  letters and non-ASCII digits survive as letters (`日本語-見出し`).
- changed: internal/read/slug.go - `atxHeading` strips a closing `#` run only
  when a space/tab precedes it, and `unescapeMarkdown` undoes CommonMark
  backslash escapes in the heading text. The unescape is not optional: the
  converter renders the `C#` heading as `## C\#` (smart escaping,
  `converter/escape.go`; the package's own `plugin/commonmark/commonmark.go:199-202`
  notes `#` must be escaped at the end of heading content), so after the
  closing-sequence fix the title would read back as `C\#` and fail the frozen
  `Title == "C#"` assertion. Titles therefore come from the markdown line
  alone; `headingTexts` and `splitSections`' `htmlTitles` parameter were removed
  (no other callers), so the two-source alignment cliff cannot recur.
- changed: internal/read/slug.go - `assemble` now: returns a headingless body
  whole/unmarked/not truncated (`len(sections) == 0`); when the preamble plus the
  first section exceed the cap it keeps that first section whole and counts the
  rest in the marker; and it appends no marker when nothing was dropped
  (`kept >= len(sections)`, which covers the single-oversize-section page).
- changed: internal/read/extract.go - `readPageMeta` treats an empty (or
  whitespace) `content` attribute as absent and leaves `published`/`modified`
  nil so a later non-empty tag can still win.
- changed: internal/read/extract.go - `plainBody` measures extracted prose:
  blank lines and fence lines dropped, heading marks stripped, inline link/image
  targets dropped (`stripLinkTargets`), remaining markdown punctuation removed,
  lines joined. The threshold no longer counts URLs or syntax, so the link-heavy
  script page classifies `needs_js`: its markdown measures 888 runes (over the
  500 threshold, so the old raw-markdown measure accepted it) while its prose
  measures 300 runes (`12 x "link words in a row here."`), and that case is
  green.
- changed: internal/read/extract.go - `extractionFailure` classifies a parse or
  conversion failure by script presence (`<script src>` -> `needs_js`, else
  `empty`), replacing the two unconditional `empty` returns. Fixed by rule; no
  fixture exists, and `html.Parse`/`html2md` errors are not constructible from a
  body in this test harness.
- changed: internal/read/extract.go - the readability base URL is now
  `baseURL(fr.FinalURL)` with `u.User = nil`, not the named `rawURL`. Fixed by
  rule; no fixture exists.
- ran: `go build ./...` -> ok
- ran: `go vet ./...` -> ok
- ran: `gofmt -l .` -> empty output
- ran: `go test ./internal/read/ -count=1 -v` -> 39 pass, 1 fail:
  `--- FAIL: TestExtractOversizeFirstSectionMarker`, failing at
  `extract_test.go:351` (no marker; content is preamble + `## Tail`) and, once
  that is passed, at `extract_test.go:354` (outline 1, not 2) - the fixture
  problem under `Blocked:`.
- ran: `go test ./... -count=1` -> `internal/cli`, `internal/config`,
  `internal/egress`, `internal/search`, `internal/state` ok; `internal/read`
  FAIL with only `TestExtractOversizeFirstSectionMarker`.
- ran: scratch probe `/tmp/0053/scratch` (`GOFLAGS=-mod=mod GOPROXY=off go run .`)
  -> the title-collision table quoted under `Blocked:`, plus the href probe
  quoted below.

## Relative hrefs (the job asks this in the log)

The **markdown converter renders hrefs verbatim**: `defaultAssembleAbsoluteURL`
resolves a relative href only when a `domain` was supplied
(`converter/url.go:70`, via `converter.WithDomain`), and `articleMarkdown` passes
no options. The **base still matters**, because readability itself rewrites the
DOM before conversion: `postProcessContent` calls `fixRelativeURIs`
(`parser.go:135-137`), which resolves every href/src against `ps.documentURI`
(`parser.go:249`, `toAbsoluteURI` at `utils.go:63-106`). So M3 markdown does
change when `FinalURL` differs from the named URL. Probe (named URL
`http://user:pw@old.example.org/a/page`, `FinalURL` `http://new.example.org/b/page`):

    [relpath](http://new.example.org/z) and [relquery](http://new.example.org/b/sub/q?b=2&a=1) and [abs](https://example.com/abs)

Before this change the same page resolved against the raw named URL, i.e.
`http://user:pw@old.example.org/z`: credentials would have reached M3 link
targets. With `FinalURL == ""` the base is an empty URL and readability leaves
hrefs relative (`[relpath](/z)`); the fetch layer always sets `FinalURL`, so that
is a defensive corner, not a behaviour change in the real path.
