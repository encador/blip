---
status: done
---
## State
Base: 6864f480fdfcaa46b856b0c1412e54944616f3de
Done: Exercised `blip doctor --probe` identity through an ephemeral loopback fixture: decoded punctuation/space/`+` names, exact-name matching versus shared prefixes, enabled-by-default and `--all-engines`, explicit selection (trimming, disabled engines, `--all-engines` override), unknown-name rejection ordering, offline no-probe isolation, probe ordering, 500-rune display/error cap on mixed-width Unicode and overlapping displays, and failure followed by recovery. 10 CLI invocations, all within the 5 s watchdog.
Blocked: -
## Work
Fixture: Python `ThreadingHTTPServer` on ephemeral `127.0.0.1`; `/healthz`, `/config` (5 engines: `alpha`, `alpha-extra`, `my/engine+a b`, `c++`, `disabled/engine` disabled), and `/search` returning usable 2xx JSON with configurable `unresponsive_engines`; fixture logged every raw request path. All runs used `env -i` with `HOME`/`XDG_*` under scratch, no `BLIP_SEARXNG_URL`/`SEARXNG_URL`, `--url http://127.0.0.1:$PORT`, and `timeout 5`.

- `doctor --probe --engines alpha`: exit 0; stdout one JSON line, stderr empty; trace order `/healthz`, `/config`, `/search?format=json&q=blip-doctor`, then `/search?engines=alpha&...`; engine `{enabled:true,ok:true,results:1,error:null}`.
- `doctor --probe` with a global unresponsive entry for `alpha`: exit 5; config-order output `alpha`, `alpha-extra`, `my/engine+a b`, `c++`; disabled engine omitted; `alpha` `ok:false` with the fixture reason, `alpha-extra` `ok:true` despite its response carrying unresponsive `alpha`; stderr empty. Traces encoded `my%2Fengine%2Ba+b` and `c%2B%2B`, decoded by the fixture to the exact names.
- `doctor --probe --all-engines --engines ' c++ , disabled/engine , alpha '`: exit 5; only those three were probed; whitespace trimmed; `disabled/engine` selected with `enabled:false` and reported `ok:false`; probe/output order was `alpha`, `c++`, `disabled/engine` (config order, not the CLI list order).
- `doctor --probe --engines 'alpha,nope'`: exit 2; stdout 0 bytes; stderr one JSON line `{"error":{"code":"invalid_flag","message":"invalid --engines: unknown engine \"nope\""}}`; trace stopped after `/healthz`, `/config` with no `/search`.
- `doctor` without `--probe`: exit 0; trace only `/healthz`; no `/config` or `/search`.
- `doctor --probe --all-engines` with `disabled/engine` unresponsive: exit 5; all five engines probed in config order including the disabled one; stderr empty.
- Long mixed-width Unicode: `A` = 500 runes (`é漢` repeated), `D` = 600 runes (`Ω` repeated), unresponsive reason 600 runes (`誤` repeated); `doctor --probe --engines "$A,$D"`: exit 5; trace decoded engine params exactly matched full `A` and full `D`; stdout names were 500 and 500 runes (D truncated), error was 500 runes, demonstrating rune rather than byte truncation; `A` `ok:true`, `D` `ok:false`; one stdout line; stderr empty.
- Failure then recovery: `doctor --probe --engines alpha` with `alpha` unresponsive gave exit 5 and `ok:false`, error non-null; after clearing the fixture condition the same command gave exit 0, `ok:true`, `error:null`; both had JSON stdout and empty stderr, with the same `/healthz`, `/config`, preflight, probe trace.
- Overlapping displays: `X` and `Y` each 501 runes (`漢` x500 plus `X`/`Y`); `doctor --probe --engines "$X,$Y"`: exit 5; traces decoded to the full distinct 501-rune X and Y; both stdout names rendered as the same 500-rune prefix; `X` `ok:false` with `badX`, `Y` `ok:true` with `error:null`.

## Findings
- Explicit selection order is not the CLI order. Repro: `doctor --probe --all-engines --engines ' c++ , disabled/engine , alpha '` against the fixture above. The job says explicit values use existing parsing and trimming, select exact names including disabled, and override `--all-engines`, but states an order only for the default/`/config` path ("preserving config order"). Observed stdout and probe order were `alpha`, `c++`, `disabled/engine` (config order), not `c++`, `disabled/engine`, `alpha`. Observed once; not re-run. Whether explicit-order preservation is required is left ambiguous by the contract.
- No discrepancy observed for sent-name identity, exact unresponsive matching, selection flags, unknown-name rejection, probe ordering, the 500-rune cap, overlapping displays, or exit/stream behavior.

## Not tested
- `/healthz` non-2xx/unreachable and malformed-`/config` paths: reachability and config-failure behavior were declared unchanged and no failure injection was run within the budget.
- Real SearXNG, container, and external network paths: excluded by the job; a disposable loopback fixture was used instead.
- Flag-dependency errors (`--engines` or `--all-engines` without `--probe`) were not exercised; the invocation budget went to identity, ordering, cap, and isolation cases.
