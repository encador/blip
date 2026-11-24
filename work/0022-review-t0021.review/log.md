---
status: done
---
## State
Range: not stated in job (job names only the patch at /tmp/0021/diff.patch)
Blocked: -
## Work
- read: work/0022-review-t0021.review/job.md
- read: /tmp/0021/diff.patch
- read: internal/search/search_test.go
- read: internal/search/search.go
- read: internal/search/sanitise.go
## Findings
- internal/search/search.go:177 - `json.NewDecoder(...).Decode` became `json.Unmarshal(body, ...)` and resultsValue (search.go:222) also uses strict Unmarshal, so a 2xx body with non-whitespace bytes after the first JSON value (e.g. `{"query":"x","results":[]}junk`) now returns KindUnreachable; the old Decoder returned success. Error-kind change, pinned by no case, against "nothing else changed".
- internal/search/search.go:181 - `"results":[null]` passes usableResults, and json.Unmarshal into []rawResult accepts a null element as a zero value, so Do returns success with one blank Result. Requirement 2 says a wrongly shaped value is KindUnreachable; no case pins `[null]`.
- internal/search/sanitise.go:27 - `[0-?]*[ -/]*(?:[@-~]|[\s\S]*)`: a digit after an intermediate byte is not a final byte, so `"a\x1b[1 2mred"` yields `"a"` (tail eats `2mred`). A VT parser ends the sequence at `m` and keeps `red`. Holds only if "a terminated sequence strips exactly itself" covers malformed CSI; contested reading, not settled by the patch.
- internal/search/sanitise.go:27 - the `[\s\S]*` tail also consumes a following ESC: `"a\x1b[31\x1b[0mred"` yields `"a"`, so the second, terminated sequence and its text are lost. Requirement 1 literally says the unterminated CSI consumes the rest, so this is for the architect to judge against real terminal semantics, not a clear break.
## Uncovered
- Input `"fl&#27;[31&#233;"` and `"fl&#x1b;[31"`: ESC produced by entity decode reaches the CSI alternative; expected `"fl"`. No case pins an entity-encoded introducer.
- Input `{"query":"x","results":[{"title":"t","score":"high"}]}`: element field of wrong type fails the second Unmarshal; expected KindUnreachable. Unpinned.
- Input content `"fl\u009b31mé après"`: terminated C1 CSI followed by multibyte text; expected `"flé après"`. Pinned C1 cases have only ASCII after the terminator.
- Server declares `Content-Length: 100`, sends 20 bytes, closes: io.ReadAll fails; expected KindUnreachable. No case covers a short or failing body read (the read-once restructure).
- Input `{"query":"x","\u0072esults":[]}`: decoded key is the literal `results`, and the patch returns success. Requirement 2 does not settle escaped spelling; no case pins either way.
