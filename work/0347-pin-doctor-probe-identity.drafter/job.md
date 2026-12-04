---
agent: drafter
files:
  - internal/search/search_test.go
  - internal/cli/doctor_test.go
---

## Why

`search.Config` caps a decoded name before doctor can select/probe it. Freeze exact identity through selection, requests and matching, with the existing JSON display cap.

## Do

All seven cases start red for the identity loss. Revise the existing 8 MiB exactly-at-cap long-name Config case to expect the complete name, and the ordered 501-rune-name + disabled brave Config case to expect both exact names and enabled bits in body order. Preserve over-cap refusal, uncapped Probe matching, and error cap tests. Use existing fake and CLI harness.

CLI: prefix is 500 copies of é; A = prefix + A (enabled), B = prefix + B (disabled) in /config order. /healthz 204; preflight 200 results [] with no failures; every engine reply 200 results [] with unresponsive [[full A, 501 copies of 界]], including reply to B. Five table rows (all `doctor --probe`): default -> full A, exit 5; `--all-engines` -> full A then full B, exit 5; `--engines <A>` -> full A, exit 5; `--all-engines --engines <B>` -> full B, exit 0; `--engines <prefix>` -> exit 2 with empty stdout and one invalid_flag stderr JSON object naming the supplied prefix, only /healthz and /config.

For diagnoses assert exact trace: /healthz, /config, preflight with decoded q=blip-doctor and format=json and absent engines, then selected request(s) with same decoded q/format and one full engines value each. Assert payload ok, reachable, problems [], zero result counts, exact 500-rune name prefix in each row, enabled bits, A failed with exact 500-rune reason prefix, B healthy with explicit JSON null error, duplicate display names when both selected, and empty stderr. Keep existing short-name, trimming, and invalid-config controls. Measure the fixtures through the pipeline; report exact freeze names and observed reasons.

## Read

- `work/0345-doctor-probe-identity.architect/job.md` Task 1
- scoped tests and `internal/testutil/testutil.go`

## Done when

All seven pins compile and fail for their intended identity reasons; all other tests remain green. Only the two allowlisted tests and your log may change; no commit.

## Stop if

A case cannot run through the existing fixtures or requires changing the contract.
