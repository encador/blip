# blip — decision log

Append-only; an entry is never rewritten or deleted. Every `DESIGN.md` edit
carries an entry here.

| date | decision | why | evidence |
|---|---|---|---|
| 2026-11-23 | stderr errors are single-line `{"error":{"code","message"}}` in JSON mode, plain text in human mode; codes `unknown_command`, `invalid_flag`, `no_url`; mode decided by stdout | machine-readable errors with a closed code registry; decided in M1 task 1 | internal/cli/cli_test.go (TestUnknownCommand…, TestHumanModeForCharDevice) |
| 2026-11-23 | a passed `--url` must be a usable http(s) URL with a non-empty host (`Hostname()`); empty/hostless/port-only → exit 2 `invalid_flag`, never a fall-through to env/state | a silent destination change is the one behaviour blip must not have; probe-confirmed the fall-through existed after the first implementation | internal/cli/config_test.go (TestEmptyURLFlagIsInvalidFlag, TestPortOnlyURLFlagIsInvalidFlag) |
| 2026-11-23 | malformed/unreadable `instance.json` is ignored for resolution (exit-4 hint stands); `doctor` surfaces state inconsistencies | resolution is a pure lookup; a broken state file must not invent a new error class before M5 can report it | internal/config/config_test.go (TestMalformedStateIgnored), internal/cli/config_test.go |
| 2026-11-23 | egress host matching normalises per label (IDNA both directions, case-insensitive); a label `idna` rejects is compared as written, lowercased — no IDNA mapping in the fallback | keeps unicode↔punycode equivalence for mixed hosts while refusing everything unmatched; fallback never widens the rule | internal/egress/egress_test.go (TestMixedIDNAEquivalence, TestFallbackDoesNotMapFullwidthForms) |
