# blip — project instructions for agents

Go project. The acceptance gate, run as written, for every task and
every milestone close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

A task may extend it (a live smoke, a grep, an egress assertion); it
never replaces it. The tree is expected clean: `go vet` output, any
`gofmt -l` hit, or a failing package is a failed run.

Tests are behavioural contracts: table-driven, at package boundaries
(public API or CLI), never internal structure. New cases join the
existing test files' idioms rather than inventing new harnesses.
