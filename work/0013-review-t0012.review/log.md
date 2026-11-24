---
status: done
---
## State
Range: 49d95df..d2615a6
Blocked: -
## Work
- read: /tmp/0012/diff.patch
- read: internal/egress/egress_test.go
- read: internal/egress/egress.go
## Findings
- internal/egress/egress.go:26 - labels are split on ASCII "." only, but IDNA also maps U+3002/U+FF0E/U+FF61 to ".". A host like "a_b。bücher.example" stays one label, the fallback keeps it unmapped, and it does not match rule "a_b.bücher.example" (fails closed; contradicts the per-label claim in the comment, not a bypass).
## Uncovered
- Rule "a_b.xn--bcher-kva.example" vs request "A_B.BÜCHER.EXAMPLE": expect match (invalid label lowercased, valid label punycode-compared); tests only cover the unicode-rule/punycode-request direction.
- Rule "a_b.example" vs request "A_B.example.": expect match (trailing dot stripped before split); no test combines a trailing dot with an invalid label.
- Rule "Ｂ_x.example" (fullwidth B, invalid label) vs request "b_x.example": code gives no match (fallback is ToLower only); expect no match per "compared as written", untested boundary of the fallback.
- Rule "Bü_x.example" vs request "bü_x.example": expect match (non-ASCII invalid label through the fallback); untested.
- Rule "bücher.example" vs request "bücher。example" (ideographic full stop, no invalid label): expect match via per-label mapping of the dot; untested separator form.
