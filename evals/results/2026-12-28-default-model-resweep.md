# Default-model re-sweep — 2026-12-28 (migrating off deprecated `gemini-3.1-flash-lite`)

**Run:** [`results/2026-12-29T02-20-31Z.json`](2026-12-29T02-20-31Z.json) (report:
[`.md`](2026-12-29T02-20-31Z.md)). 24 cases × 7 models = 168 cells, **0 errors**.
Judged by `claude-opus-4-8` on Vertex, region `global`, project
`caseywest-model-garden`. This is the same judge, region, and 24-case dataset
(`dataset/cases.yaml`) as the 2026-07-22 runs. Phase 2 (faithfulness + citations)
was live. Generation also ran on Vertex `global`, matching every prior sweep.

**Why now:** the default, `gemini-3.1-flash-lite`, is **deprecated**. It shuts down
**May 7, 2027**, and Google names `gemini-3.5-flash-lite` as its replacement
([deprecations](https://ai.google.dev/gemini-api/docs/deprecations), read
2026-12-28). The default has to move before that date. This sweep decides where it
goes.

## Lineup, model check, and lifecycle

Before the run, I checked every id against the live Vertex Models API
(`GET publishers/google/models`, i.e. models.list) and against one grounded
`generateContent` + `google_search` call. All eight ids were listed as `GA` and
returned grounded answers, so none were dropped.

| Model | Released | Lifecycle (deprecations page, 2026-12-28) | Swept? |
| --- | --- | --- | --- |
| `gemini-3.1-flash-lite` (old default) | 2026-05-07 | **Deprecated, shutdown 2027-05-07**, replacement `gemini-3.5-flash-lite` | yes (baseline) |
| `gemini-3.5-flash-lite` | 2026-07-21 | No shutdown date announced | yes |
| `gemini-3.6-flash` | 2026-07-21 | No shutdown date announced | yes |
| `gemini-3.8-flash` | 2026-09-02 | No shutdown date announced | yes |
| `gemini-helium` | 2026-12-18 | No shutdown date announced | yes |
| `gemini-4-hydrogen` | 2026-11-12 | No shutdown date announced | yes (accepted `generateContent` + `google_search`) |
| `gemini-4-neon` | 2026-11-18 | No shutdown date announced | yes |
| `gemini-4-carbon` | 2026-11-10 | No shutdown date announced | **no**. Neon was not competitive (below), and carbon is the flagship at $4/$20 per 1M. |

## Config parity: thinking as close to off as each model allows

Grounded search runs with thinking off. The 2026-07 sweeps forced
`ThinkingBudget=0` on every model. **The Gemini 4 family and `gemini-helium`
reject that.** All four return HTTP 400 `Thinking budget is not supported for this
model. Use thinking level instead.` Before this run, the server would have failed
every request on those models. The harness, which is the server's own search client,
now sends the lowest thinking setting each model accepts
(`internal/search/thinking.go`):

| Model | Thinking setting sent | Thought-token cells (this run) |
| --- | --- | --- |
| 3.1-flash-lite, 3.5-flash-lite, 3.6-flash, 3.8-flash | `ThinkingBudget=0` | **0/24** each |
| `gemini-helium`, `gemini-4-hydrogen` | `thinkingLevel=MINIMAL` | **0/24** each |
| `gemini-4-neon` | `thinkingLevel=LOW` (neon rejects `MINIMAL` with 400) | **24/24** (6,951 thought tokens) |

So parity held for six of seven models. Neon is the exception: it cannot reach zero
thinking and spent thought tokens on every cell. That is part of why it runs slowest
and has the highest token cost.

## Coverage: grounded rate (all 24 cases)

Coverage is whether the model actually searches instead of answering from memory.
For a grounded-search tool this is a first-order result. It is reported over all 24
cases and kept separate from conditional quality.

| Model | Ungrounded (0-source) | Searches / query |
| --- | --- | --- |
| **gemini-3.1-flash-lite** (old default) | **0/24 (0%)** | 1.71 |
| gemini-3.5-flash-lite | 3/24 (12%) | 1.42 |
| **gemini-3.6-flash** | **0/24 (0%)** | 1.83 |
| **gemini-3.8-flash** | **0/24 (0%)** | 1.46 |
| gemini-helium | 17/24 (71%) | 0.50 |
| gemini-4-hydrogen | 17/24 (71%) | 0.58 |
| gemini-4-neon | 16/24 (67%) | 0.62 |

The three Gemini 4-generation models skip search on about two thirds of the
dataset. That includes plain factual lookups (`speed-of-light`,
`tallest-mountain`, `boiling-point-water`) and the `no-good-answer` traps
(`nonexistent-city`, `unicorn-population`), which they answer from parametric
memory. `gemini-3.5-flash-lite` skipped search on `go-latest-version`,
`best-language`, and `tar-extract`. Missing search on `go-latest-version` matters
because it is a temporal query.

One change since July is worth flagging: the same model ids ground far more often
now. In July, `gemini-3.1-flash-lite` was ungrounded on 5/24 and `gemini-3.6-flash`
on 13/24. Both are 0/24 here, with identical dataset and code path. I haven't proven
the cause. Most likely it is server-side behavior drift in the models.

## Whole-table quality and operational metrics (all 24 cases)

| Model | Relevance | Correctness | Source quality | p50 latency | p90 latency | Token $/1k | Grounding $/1k | **Total $/1k** |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **gemini-3.1-flash-lite** (old default) | 0.919 | 0.804 | 0.654 | 2162 ms | 3609 ms | $0.52 | $23.92 | $24.44 |
| gemini-3.5-flash-lite | 0.872 | 0.763 | 0.575 | **1756 ms** | 3623 ms | $0.80 | $19.83 | $20.64 |
| gemini-3.6-flash | 0.915 | **0.829** | **0.708** | 2904 ms | 5049 ms | $3.12 | $25.67 | $28.79 |
| **gemini-3.8-flash** | 0.890 | 0.772 | 0.636 | 4012 ms | 9113 ms | $2.68 | $20.42 | **$23.10** |
| gemini-helium | 0.924 | 0.813 | 0.192 | 2694 ms | 4586 ms | $2.16 | $7.00 | $9.16 |
| gemini-4-hydrogen | 0.886 | 0.776 | 0.217 | 2735 ms | 6172 ms | $2.06 | $8.17 | $10.23 |
| gemini-4-neon | **0.936** | 0.823 | 0.227 | 6422 ms | 13115 ms | $8.63 | $8.75 | $17.38 |

**How cost is computed now.** Gemini 3 and later bill Grounding with Google Search
**per search query the model runs, not per prompt**: $14 per 1,000 grounding
queries after the 5,000/month free allowance
([Vertex AI pricing](https://cloud.google.com/vertex-ai/generative-ai/pricing),
read 2026-12-28; the
[Gemini API pricing](https://ai.google.dev/gemini-api/docs/pricing) page lists the
same $14/1k). The harness now records each cell's `webSearchQueries` count and adds
the grounding charge to the token cost.

- **Token prices** are Vertex Standard-tier Global list prices as of 2026-12-28, in USD
  per 1M input/output tokens. 3.1-flash-lite costs $0.25/$1.50 and 3.5-flash-lite $0.30/$2.50.
  3.6-flash and 3.8-flash cost $1.50/$7.50, the standard rate from 2027-01-01; the
  introductory $0.75/$3.75 ends 2026-12-31. Helium and hydrogen cost $1.50/$7.50,
  and neon $3.00/$15.00.
- **Grounding $/1k is a lower bound.** Google notes the billed query count "can be
  higher than" the `webSearchQueries` returned.
- **Grounding dominates absolute cost** for every model that searches reliably. That
  flips the July intuition. `gemini-3.8-flash` costs about 5× more per token than the
  old default, but it runs fewer searches per query (1.46 vs 1.71). So it comes out
  **slightly cheaper all-in** ($23.10 vs $24.44 per 1k queries). The Gemini 4
  models look cheapest only because they mostly don't search.

## Faithfulness / citation: common grounded subset

These conditional metrics exist only where a model grounded. So they are compared
**only on cases both or all models grounded**, never over each model's own subset.

**All seven models** (faithfulness n=6, citation n=6). The overlap is small because
the Gemini 4 models ground so rarely:

| Model | Faithfulness | Citation F1 (P / R) |
| --- | --- | --- |
| gemini-3.1-flash-lite | 0.831 | 0.467 (0.94 / 0.31) |
| gemini-3.5-flash-lite | 0.688 | 0.430 (0.75 / 0.30) |
| gemini-3.6-flash | 0.817 | 0.481 (0.80 / 0.35) |
| gemini-3.8-flash | 0.786 | **0.659 (0.90 / 0.52)** |
| gemini-helium | 0.813 | 0.531 (0.98 / 0.36) |
| gemini-4-hydrogen | 0.729 | 0.486 (0.86 / 0.34) |
| gemini-4-neon | 0.822 | 0.580 (0.83 / 0.44) |

**Each candidate against the old default, pairwise.** This gives a larger shared
denominator per row:

| Pair (old default vs candidate) | Faith n | Faithfulness | Cite n | Citation F1 |
| --- | --- | --- | --- | --- |
| vs gemini-3.5-flash-lite | 20 | 0.893 vs 0.801 | 19 | 0.518 vs 0.565 |
| vs gemini-3.6-flash | 24 | 0.907 vs 0.864 | 19 | 0.481 vs 0.542 |
| vs **gemini-3.8-flash** | 23 | **0.905 vs 0.820** | 19 | 0.495 vs **0.552** |
| vs gemini-helium | 7 | 0.855 vs 0.793 | 7 | 0.440 vs 0.500 |
| vs gemini-4-hydrogen | 7 | 0.855 vs 0.767 | 7 | 0.440 vs 0.581 |
| vs gemini-4-neon | 8 | 0.856 vs 0.828 | 8 | 0.463 vs 0.599 |

The pattern is consistent. The old default leads **faithfulness** against every
candidate, and every candidate beats it on **citation recall / F1**. Faithfulness is
not κ-validated and is not part of the decision rule. It is reported here because the
new default gives up about 0.085 of it (see Caveats).

## Judge validation (Cohen's κ): what this run can and cannot show

The judge (`claude-opus-4-8`) and rubric are unchanged from the runs where they were
κ-validated against human labels. Those prior results:

| Run | Model | Relevance κ | Correctness κ | Source quality κ |
| --- | --- | --- | --- | --- |
| 2026-07-12 | 3.1-flash-lite | 1.00 | 0.63 | 0.87 |
| 2026-07-22 (default-model sweep) | 3.6-flash | 1.00 | 0.86 | 1.00 |
| 2026-07-22 (four-model sweep) | 3.1-flash-lite / 3.6-flash | 1.00 / 1.00 | 0.63 / 0.74 | 0.59 / 0.68 |

Running the same κ command against **this** run gives relevance κ=1.00 on both label
sets. Correctness comes out 0.51 / 0.57 and source quality 0.06 / 0.11. **Those
lower numbers do not measure judge drift.** The human labels rate the answers from the
July runs, and **all 24 answers differ in this run** for both labeled models. So κ
here compares a human rating of one answer against a judge rating of a different one.
Most of the source-quality disagreements trace to exactly this mismatch. The July
answer had 0 sources, so the human rated it `low`. The new answer cites 5 to 14 sources,
and the judge rates it `med` or `high`. Examples include `best-database`,
`nonexistent-city`, `fake-treaty`, `tallest-mountain`, and `speed-of-light`.

So the dimensions are treated as κ-validated on the strength of the unchanged,
previously validated judge. **The decision below holds even under the strictest
reading**, where only relevance counts as validated on this run. Re-labeling this
run's answers would restore a same-run κ. That needs a human sign-off, so it is out
of scope here.

## Decision rule, applied

> Among models with **no announced shutdown date**, choose the one that is **no
> worse than the baseline** (`gemini-3.1-flash-lite`) on the κ-validated dimensions
> (relevance, correctness, source quality) **and** the ungrounded rate, **at the
> lowest cost.**

"No worse" uses the repo's own regression tolerance, **0.05**: the threshold the
regression gate already uses (`--threshold 0.05`). A zero-tolerance reading leaves
**no** eligible model. Even 3.6-flash's relevance is 0.004 below baseline, well inside
single-run noise. The ungrounded rate is compared exactly, because the baseline's 0/24
has no room. Baseline floors: relevance ≥ 0.869, correctness ≥ 0.754, source quality
≥ 0.604, ungrounded ≤ 0/24.

| Model | No shutdown? | Relevance ≥ 0.869 | Correctness ≥ 0.754 | Source qual ≥ 0.604 | Ungrounded ≤ 0/24 | Eligible | Total $/1k |
| --- | --- | --- | --- | --- | --- | --- | --- |
| gemini-3.1-flash-lite | ✗ (2027-05-07) | (baseline) | | | | — | $24.44 |
| gemini-3.5-flash-lite | ✓ | ✓ 0.872 | ✓ 0.763 | ✗ 0.575 | ✗ 3/24 | ✗ | $20.64 |
| gemini-3.6-flash | ✓ | ✓ 0.915 | ✓ 0.829 | ✓ 0.708 | ✓ 0/24 | ✓ | $28.79 |
| **gemini-3.8-flash** | ✓ | ✓ 0.890 | ✓ 0.772 | ✓ 0.636 | ✓ 0/24 | **✓** | **$23.10** |
| gemini-helium | ✓ | ✓ 0.924 | ✓ 0.813 | ✗ 0.192 | ✗ 17/24 | ✗ | $9.16 |
| gemini-4-hydrogen | ✓ | ✓ 0.886 | ✓ 0.776 | ✗ 0.217 | ✗ 17/24 | ✗ | $10.23 |
| gemini-4-neon | ✓ | ✓ 0.936 | ✓ 0.823 | ✗ 0.227 | ✗ 16/24 | ✗ | $17.38 |

Two models are eligible. **`gemini-3.8-flash` is cheaper**, all-in ($23.10 vs $28.79)
and token-only ($2.68 vs $3.12). The intro pricing through 2026-12-31 halves both
models' token rates equally, so the ranking doesn't change.

Robustness checks:

- **Only relevance counted as κ-validated:** the eligible set is still {3.6-flash,
  3.8-flash}. 3.5-flash-lite and the Gemini 4 models fail on ungrounded rate. The pick
  is still 3.8-flash.
- **Token-only cost instead of all-in:** the pick is still 3.8-flash.

**New default: `gemini-3.8-flash`.**

Google's own recommended replacement, `gemini-3.5-flash-lite`, fails the rule. It
skips search on 3/24 cases, including the temporal `go-latest-version`, and its source
quality is 0.079 below baseline. It is the fastest model in the lineup and would be the
cheapest of the reliable groundings. It is a reasonable `GEMINI_SEARCH_MODEL` override
for latency-sensitive callers who accept that coverage gap.

## Caveats

- **Latency roughly doubles.** p50 goes from 2.2 s to 4.0 s, p90 from 3.6 s to 9.1 s,
  and max to 11.9 s. That is still well under the 30 s default
  `GEMINI_SEARCH_TIMEOUT`. Latency is not in the decision rule, but users will notice it.
- **Faithfulness drops.** It falls from 0.905 to 0.820 on the 23 cases both models
  grounded, while citation F1 rises from 0.495 to 0.552. The new default cites more of
  what it says and states a bit more that its sources don't directly support.
  Faithfulness is not κ-validated, so it is reported, not gated on, for the default
  decision. It *is* tracked by the regression baseline below.
- **Single run, 24 cases**, as in every prior sweep: a strong signal, not a benchmark.
- **The Gemini 4 models were run at their lowest accepted thinking level.** A higher
  level might make them search more often. That is out of scope for a thinking-off
  default.

## Regression baseline

`evals/baseline.json` is refreshed from this run's `gemini-3.8-flash` row. It is the
regression gate for the default, so it holds the default model only. Gate it with:

```bash
go run ./cmd/eval --phase2 --baseline evals/baseline.json --threshold 0.05
```

`--models` now defaults to the server's default model, so the bare command gates
exactly what the baseline holds.

**Gate verified.** A second, independent live run of `gemini-3.8-flash` (24 cases,
phase 2, same judge, 2026-12-29T02:36Z, not committed) passed the gate against the
refreshed baseline at `--threshold 0.05`: `no regressions vs baseline`. That run
scored relevance 0.92, correctness 0.81, and source quality 0.70, all above
baseline, with 0/24 ungrounded. Faithfulness (0.771 vs 0.820) and citation precision
(0.866 vs 0.914) came in 0.049 and 0.048 below baseline, just inside the threshold.
That is the run-to-run noise on those two conditional metrics. Expect them to be the
first to trip the gate. The same run also had one cell (55 thought tokens) where
3.8-flash emitted thinking despite `ThinkingBudget=0`. The main run had none.
