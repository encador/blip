---
status: done
---
## State
Range: b24d754..9787bdd
Blocked: -
## Work
- read: work/0062-review-t0061.review/job.md
- read: /tmp/0061/diff.patch
- read: internal/cli/read.go
- read: internal/cli/read_test.go
## Findings
- internal/cli/read.go:158 - the trimmed positional is not checked for emptiness here; `"   "` reaches read.NewFetcher as "", so the "trims to empty is invalid_flag" rule holds only if NewFetcher rejects "" (its body is not in the named files). If it does not, `read "  "` (alone or with a good URL) passes exit 2 and yields an error entry or exit 0 instead.
- internal/cli/read.go:145-149 - the "-" combination check runs on untrimmed args, while the trim at line 158 runs after it. A padded dash such as `" -"` skips the "invalid -" refusal and reaches NewFetcher as "-"; its refusal then depends on NewFetcher, not on this rule.
## Uncovered
- `read "   "` (single whitespace-only positional, no other args): expect exit 2, invalid_flag, empty stdout. Only empty stdin (TestReadEmptyStdinRefused) is pinned; the positional path is not.
- `read --allow-private "   " <good page>` (multi): expect exit 2, invalid_flag, empty stdout, no fetch of the good page. No test pins a blank positional in a multi call.
- `read --allow-private "  not a url  " <good page>`: expect exit 2, invalid_flag, empty stdout. Trimming must not rescue the malformed URL; TestReadMalformedInMultiFailsWholeCall covers only the unpadded form.
- `read --allow-private $'\t<page>\n'` (tab and newline padding): expect exit 0 and entry url and final_url equal to the bare page URL. TestReadPositionalURLTrimmed pins only space padding and checks only the url key.
- `read " - "` (single, padded dash): not the stdin path; it trims to "-" and must be refused as invalid_flag, exit 2. No test pins a padded dash.
