---
status: done
---
## State
Base: c28c634c656840b2fd49a2a0ae2a22921c00cecd
Done: all five files carry the task-2 fact pins, one row per fact; the suite
measured at freeze: every row runs, 22 pin cases red for their intended reason
(21 new rows + the corrected `instance --help up` routing pin), 5 rows green
because task 1's moved texts already carry those facts (search usage, search
flags, doctor diagnosis, doctor exit codes, instance --image), everything else
in the tree green.
Blocked: -
## Work
- read: work/0295-help-content-facts.drafter/job.md
- read: work/0295-help-content-facts.drafter/log.md
- read: work/0287-agent-help.architect/job.md (the task 2 contract in full)
- read: work/0294-help-content.runner/job.md
- read: internal/cli/help.go (current header + five sections, the only texts)
- read: internal/cli/cli_test.go (harness: runCLI/runHelp/wantSectionUsage, task-1 cases)
- read: internal/cli/search_test.go (help idioms + the existing `instance --help up` pin at line ~981)
- read: internal/cli/read_test.go, internal/cli/doctor_test.go, internal/cli/instance_test.go (help cases and imports)
- read: DESIGN.md §3/§5/§6 excerpts (help-surface block, exit-code table, search)
- read: go.mod, main.go listing
- changed: internal/cli/cli_test.go - added the shared helpFactCase harness
  (marker/wantAny/regexp/absent/exit-code rows, header scope, flag-listing
  counter) and the six header facts + the composition rule pin
- changed: internal/cli/search_test.go - added the five search-section fact
  rows; corrected the existing `instance --help up` subtest from the interim
  complete-document pin to the instance-section pin (it lives in search_test.go,
  not instance_test.go as the job says - measured, one occurrence only)
- changed: internal/cli/read_test.go - added the seven read-section fact rows
- changed: internal/cli/doctor_test.go - added the three doctor-section fact rows
- changed: internal/cli/instance_test.go - added the four instance-section fact rows
- ran: go build -o /tmp/job0295/blip . -> built
- ran: binary sweep of the eight spellings (--help, four command --help,
  instance up/down --help, instance --help up) -> exit 0, stderr 0 bytes,
  sizes 3327/994/738/625/383/383/383/3327; fixture lint: marker-presence
  script over those measured bytes matched each case's assumed facts (header
  cut at the search section = 584 bytes; doc flag listings --url 4, --help 4,
  --version 1; read's "repeatable" measured on --section's line, so the read
  usage row ties URL+repeat by regexp instead of a bare marker)
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (static gate)
- ran: go test ./... -count=1 -> internal/cli FAIL (new pins + corrected
  routing pin only), config/egress/instance/read/runtime/search/state ok
- measured red rows: cli_test 6 header (what-blip-is, bounding, stream,
  exit table, configuration, pointer) + composition (sections repeat --url);
  search query-syntax (unknown_bangs/external_bang), search bounding (head),
  search exit table; all 7 read rows; doctor findings payload; instance
  up-stdout, down best-effort, exit table; routing pin prints the complete
  document. Green at freeze: search usage, search flags, doctor diagnosis,
  doctor exit codes, instance --image - task 1's texts already carry them;
  pinned as regression rows, not invented failures.
