# Agent harnesses on one model, run qwen3-6-27b-error-types

Model: qwen/qwen3.6-27b. Every agent ran each of the 53 tasks 1 times, one-shot, and a task counts as solved when 1 of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++p. All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens.

## Tasks solved

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 47 of 53 | 15 of 16 | 20 of 22 | 12 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 6 | 5 of 5 | 3 of 3 |
| pi | 47 of 53 | 15 of 16 | 19 of 22 | 13 of 15 | 7 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |

## Per run

Means over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.

| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 53 | 47 | 5.36 (4) | 5.38 | 21454 | 0 | 0 | 1643 | 10.7 (36.8) | $0.6425 |
| pi | 53 | 47 | 7.75 (4) | 7.53 | 30903 | 0 | 0 | 2351 | 11.5 (44.1) | $0.9228 |

## Charts

![Tasks solved by tier, qwen/qwen3.6-27b](qwen3-6-27b-error-types.agents-pass-rate-tier.png)

![Tasks solved by category, qwen/qwen3.6-27b](qwen3-6-27b-error-types.agents-pass-rate-category.png)

![Runs per task, qwen/qwen3.6-27b, part 1 of 5](qwen3-6-27b-error-types.agents-tasks-1.png)

![Runs per task, qwen/qwen3.6-27b, part 2 of 5](qwen3-6-27b-error-types.agents-tasks-2.png)

![Runs per task, qwen/qwen3.6-27b, part 3 of 5](qwen3-6-27b-error-types.agents-tasks-3.png)

![Runs per task, qwen/qwen3.6-27b, part 4 of 5](qwen3-6-27b-error-types.agents-tasks-4.png)

![Runs per task, qwen/qwen3.6-27b, part 5 of 5](qwen3-6-27b-error-types.agents-tasks-5.png)

![Model rounds per run, mean, qwen/qwen3.6-27b](qwen3-6-27b-error-types.agents-rounds.png)

![Tokens per run, mean, qwen/qwen3.6-27b](qwen3-6-27b-error-types.agents-tokens.png)

![Wall time per run, median, qwen/qwen3.6-27b](qwen3-6-27b-error-types.agents-time.png)

