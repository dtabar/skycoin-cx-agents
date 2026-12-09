# Agent harnesses on one model, run qwen3-8-27b-error-types

Model: qwen/qwen3.8-27b. Every agent ran each of the 53 tasks 2 times, one-shot, and a task counts as solved when 2 of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++p. All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens.

## Tasks solved

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 46 of 53 | 16 of 16 | 19 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |
| pi | 45 of 53 | 16 of 16 | 18 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 4 of 5 | 3 of 3 |

## Per run

Means over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.

| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 106 | 93 | 4.69 (5) | 4.75 | 18154 | 0 | 0 | 1974 | 11.1 (32.6) | $0.5255 |
| pi | 106 | 95 | 5.52 (5) | 5.44 | 15607 | 0 | 0 | 1949 | 7.4 (24.7) | $0.5042 |

## Charts

![Tasks solved by tier, qwen/qwen3.8-27b](qwen3-8-27b-error-types.agents-pass-rate-tier.png)

![Tasks solved by category, qwen/qwen3.8-27b](qwen3-8-27b-error-types.agents-pass-rate-category.png)

![Runs per task, qwen/qwen3.8-27b, part 1 of 5](qwen3-8-27b-error-types.agents-tasks-1.png)

![Runs per task, qwen/qwen3.8-27b, part 2 of 5](qwen3-8-27b-error-types.agents-tasks-2.png)

![Runs per task, qwen/qwen3.8-27b, part 3 of 5](qwen3-8-27b-error-types.agents-tasks-3.png)

![Runs per task, qwen/qwen3.8-27b, part 4 of 5](qwen3-8-27b-error-types.agents-tasks-4.png)

![Runs per task, qwen/qwen3.8-27b, part 5 of 5](qwen3-8-27b-error-types.agents-tasks-5.png)

![Model rounds per run, mean, qwen/qwen3.8-27b](qwen3-8-27b-error-types.agents-rounds.png)

![Tokens per run, mean, qwen/qwen3.8-27b](qwen3-8-27b-error-types.agents-tokens.png)

![Wall time per run, median, qwen/qwen3.8-27b](qwen3-8-27b-error-types.agents-time.png)

