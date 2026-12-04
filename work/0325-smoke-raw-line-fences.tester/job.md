---
agent: tester
runner: 0315
files: []
---

## Why

Public contract: `read` treats a Markdown fence as 0–3 ASCII spaces (no tab) followed by 3+ identical backticks or tildes; only backtick openers reject backticks in info strings. A closer uses the same mark and at least the opening run, same indentation rule, and only trailing spaces/tabs. A single ending CR does not count for classification. Within a fence apparent headings stay content; `--for` sees code tokens even in call-like syntax and packs the block atomically, but ignores ordinary inline link targets. A recognized fence unable to fit drops as a whole; a retained indented non-fence marker keeps indentation, even under a rune cut. Unrelated output formatting and cap cascade should stay stable. JSON arrays report outline IDs and `--for` passage entries, `chars` measures content, and no matching passage is exit 3 `no_match`.

## Do

Black-box exercise the named artifact only; do not inspect source, diffs or other records. Serve disposable HTTP 200 fixtures at `127.0.0.1`, `Content-Type: text/markdown`, `text/plain`, or `text/html` as appropriate. Invoke `blip read --allow-private` with decoded JSON and exit/stderr checks, timeout 5 s per call, total 60 s runtime for probes, no public sites or other services. Explore beyond one replay: useful cases include varying non-closer forms (short mark run, other mark, tab/four spaces, non-space suffix), legal 0–3 indent, after-closer ordinary targets, sniff with a bare CRLF heading, caps around a four-space marker and true atomic fence, and legacy HTML-rendered table/fence control if appropriate. Check retained bytes around delimiter lines, not uniform normalization of all CRLF. No extra behavior expected for generic cuts of non-indented inline spans. Write only your repository log; scratch setup disposable.


## Read

- Artifact at `da23cdf37bbfe24b668e616617ddc4c1d150133c`: /tmp/0315/blip
- Scratch: `/tmp/pi-tester-0325-uwyzqdg_`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
