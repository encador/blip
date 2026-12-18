---
status: done
---
## State
Base: a2bd81421f48bb0db941930437f55b854ab7df82
Done: Verified artifact SHA-256; exercised offline loopback reads (single-URL only except mixed/all-failed controls): raw Markdown LF/CRLF and whitespace-only normalization preview, Unicode HTML preamble/multi-heading, small caps with markers, exact full_chars default reruns, section reverse+duplicate selection and marker-only no-metadata result, full_chars absence on outline/links/failures, single success/failure streams/exits (HTTP 500 exit 5), mixed/all-failed multi-URL exits/streams, and read --help / skill show documentation.
Blocked: -
## Work
- Identity: `sha256sum /home/pi.guest/dev/blip/bin/blip` = 9220947e3299740ad4a5b23ec6a5a0cf7ce70d436f48afcd4d52d08b5629f78b.
- Fixture: Python loopback HTTP server on ephemeral port in `/tmp/pi-tester-0540-raf4nn2p`; isolated HOME, cleared env, `--no-proxy --allow-private`; every CLI launch wrapped `timeout --foreground 5s`; server stopped and confirmed gone.
- Docs: `read --help` exit 0 (7205 bytes stdout, empty stderr); `skill show` exit 0 (3545 bytes stdout, empty stderr). Normalized text checked against all required claims: single success one-element stdout array, single failure empty stdout + JSON stderr + specific exit; multi ordered array inline errors, exit 0 any success / exit 7 all fail, no stderr; exact default rerun with `--max-chars` = `full_chars`; section metadata needs room above `full_chars`; marker-only section results are successes; no single-failure stdout parse or sizing a section view by `full_chars` alone.
- Raw Markdown `/md` (156 runes): full chars=156/full_chars=156; cap 120 dropped Beta/Gamma (`… 2 sections omitted (75 chars)` marker), chars=110=len(content), truncated=true; exact rerun cap 156 content byte-identical including trailing spaces/tabs, chars=156, truncated=false. Raw CRLF `/crlf` (78 runes): full and cap-78 exact rerun content identical including `\r\n` and trailing spaces.
- Whitespace-only preview `/mdws` (70 runes): cap 68 returned normalized body with trailing spaces trimmed (67 runes, no marker) yet truncated=true; cap 20 emitted 69 chars > cap 20 with omission markers.
- Unicode HTML `/html` (238 runes): full content 238 runes incl. preamble, `\n\n` separators and final LF; cap 80 emitted 110 chars > cap 80 including marker, chars=len(content), truncated=true; exact rerun cap 238 content identical, chars=full_chars=238, truncated=false.
- Sections reverse+duplicate (`--section "Section 三" --section "Section 一" --section "Section 二" --section "Section 一"`): cap 1000 returned deduplicated document order 一,二,三, no preamble, chars=full_chars=206, truncated=false; cap 1 returned marker-only `… 3 section entries omitted (63 chars)\n`, sections=[], chars=39, full_chars=206, truncated=true, exit 0, empty stderr, no preamble/unselected text.
- Outline and links: single successes exit 0, one-element stdout arrays, no `full_chars`, empty stderr.
- Single failure `/error` HTTP 500: exit 5, stdout empty, stderr single JSON line `{"error":{"code":"http_error","message":".../error: status 500"}}`, no `full_chars`.
- Mixed control `[/error, /md]`: exit 0, stdout ordered 2-element array (inline http_error then success with full_chars=156), empty stderr, no `full_chars` on failure. All-failed control `[/error, /missing]`: exit 7, stdout 2-element array with inline errors, empty stderr, no `full_chars`.
## Findings
- none
## Not tested
- none
