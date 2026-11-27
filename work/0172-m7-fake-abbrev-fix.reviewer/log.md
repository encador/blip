---
status: done
---
## State
Range: 4069b8a63c4b66f59689243f5a0962301ff76863..69ee0fb61c6b538d9add0a3dd1a60c5075e4d43f
Blocked: -
## Work
- read: /tmp/0172/diff.patch
- read: internal/runtime/fake.go
- read: internal/instance/instance_test.go (lines 1-1443 and 2170-2590; TestDownSweepsLabelledShortListedID at 2254)
- read: work/0172-m7-fake-abbrev-fix.reviewer/job.md
## Findings
- internal/runtime/fake.go:339 - Remove (also Stop at 318, Start at 294) now resolves stale ids through the forward prefix arm: with Create x10 (fake-1..fake-10), Remove("fake-1") succeeds, then a second Remove("fake-1") finds fake-10 as the unique match (resolvePrefix 196) and deletes it with nil error; the Remove doc (328-332) promises an unknown id wraps NotFound. Inspect already had this read-side; the patch carries it into mutations.
- internal/runtime/fake.go:196 - the reverse arm `HasPrefix(id, stored)` lets an over-long id resolve to a shorter stored id: with an unlabelled "fake-1" live and a stale record "fake-10", Stop("fake-10") and Remove("fake-10") stop and remove "fake-1" (no NotFound). The comments at 151-152 and 181-182 attribute the reverse rule to nerdctl; neither the patch nor the named tests measure that, so the widened destructive reach rests on an unverified claim.
## Uncovered
- Seed "leftover" and "leftover-2", both running and labelled; Stop("leftover") -> exact key wins: "leftover" stops, "leftover-2" stays Running, call log "stop:leftover".
- Seed "seeded-1" and "seeded-2", both running; Remove("seeded") -> NotFound (ambiguous), both still listed by ListByLabel, call log "remove:seeded".
- Seed testFullID stopped and labelled with port published; Start(testFullID[:12]) -> nil; Inspect(testFullID) shows Running; call log "start:<12-char id>". No named test starts a container by its short id.
- Seed "seeded-1" running; Stop("") and Remove("") -> NotFound, container still running and listed (empty-id guard at resolvePrefix 191, exercised on mutations).
