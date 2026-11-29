---
status: done
---
## State
Range: 10c3c6ec9cc92efdfb43eee9182d8674d06144e7..d347e70f48692de11e5a5351ecf9797db49cc0e3
Verdict: fix (narrow: traversal order in unwrapHeadingWrappers; no finding shows a pinned fixture changing)
Blocked: reviewer has no shell, so the acceptance gate (build, vet, gofmt, test) was not run by me; its result is unverified. DESIGN.md and DECISIONS.md were not opened (addendum boundary); the contract clauses used are the job's restatement plus the code's own comments.
## Work
- read: /tmp/0195/diff.patch
- read: work/0195-t0192-d3-unwrap.reviewer/job.md
- read: internal/read/extract.go (full)
- read: internal/read/extract_test.go (lines 1-1306 and 4195-4534: the TestExtractHeadingWrapperUnwrap fixtures and pins)
- grep: internal/read for the heading-wrapper names and markdown-heading (locates the frozen cases)
## Findings
- internal/read/extract.go:169 - visit judges each child before recursing into it, so a wrapper whose only non-matching child is another wrapper is judged false; after the inner splice the outer holds exactly one h2 plus a, and is never re-judged. Input: `<article><div><div class="markdown-heading"><h2>Setup</h2><a href="#setup"><svg/></a></div></div><p>...</p></article>`. The comment at extract.go:141-143 says readability's cleanConditionally drops a div whose only text is a heading, so the outer div is the loss the transform exists to prevent. Not measured. Fix: visit children first, then judge (post-order), or iterate to fixpoint.
- internal/read/extract.go:163-169 - the spliced h-tags and a's are never visited: visit(c) runs on the emptied wrapper and the moved children are not in the kids snapshot, so their subtrees are skipped. The comment at 163-166 ("recursion below is a no-op") holds for the wrapper only. Input: `<div><h2>Outer</h2><a href="#outer"><div><h3>Inner</h3></div></a></div>`; the inner div is never unwrapped. Same post-order fix. Narrow reach.
- internal/read/extract.go:94-95 - the comment says a matching wrapper cannot carry title, meta or script. False premise: an a child accepts any content, so `<a href="#x"><script src="/x.js"></script></a>` inside a matching wrapper carries a script. Behaviour is unaffected: readPageMeta walks the whole tree and the splice keeps preorder, so the conclusion holds for the wrong reason. Comment defect only.
- internal/read/extract.go:190 - a textless permalink a is hoisted into article. The bareHeadingAnchor comment in extract_test.go (~4217) says such an anchor renders as an empty link in content, so each GitHub heading would gain an empty `[](#slug)` in content. No pinned case checks githubWrapper's content for it. Whether the contract wants this is not settled by the job restatement or the code; it needs the DESIGN §7 clause on anchor output.
## Uncovered
- Nested wrapper: article holds `<div><div class="markdown-heading"><h2>Setup</h2><a href="#setup"><svg/></a></div></div>` plus a 500-char paragraph. Expected under the fixpoint reading: outline has id setup, level 2, and content has "## Setup". No test nests a wrapper.
- Comment between heading and anchor: `<div><!-- permalink --><h2>Setup</h2>` then `<a href="#setup"></a>`. Expected: unwrapped, outline id setup, level 2. The comment-ignored reading is untested.
- Direct non-whitespace text child: `<div>Intro<h2>Setup</h2></div>` plus prose. Expected: the div is kept and content still carries "Intro". The text rule is untested.
- Section, no anchor: `<section><h2>Setup</h2></section>` plus prose. Expected: unwrapped, outline id setup, level 2. Only div with an anchor is pinned.
- proseChildGuard pin strength: a div with h2 plus a link-dense ul (ten short anchors) must match the guard-present output, and a mutant ignoring non-heading element children must produce different output. Not shown from source; measure before pinning, since the prose-child div's output may not change when the guard is removed.
