# Agent harnesses on one model, run haiku-5-5-error-types

Model: claude-haiku-5-5. Every agent ran each of the 53 tasks 2 times, one-shot, and a task counts as solved when 2 of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++p. All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens.

## Tasks solved

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 49 of 53 | 15 of 16 | 21 of 22 | 13 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 3 of 6 | 5 of 5 | 3 of 3 |
| pi | 50 of 53 | 16 of 16 | 20 of 22 | 14 of 15 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 5 of 6 | 3 of 5 | 3 of 3 |

## Per run

Means over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.

| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 106 | 100 | 3.34 (3) | 4.36 | 4543 | 12685 | 36 | 1395 | 7.6 (16.0) | $0.1360 |
| pi | 106 | 103 | 5.91 (5) | 7.49 | 14 | 25904 | 2454 | 1653 | 8.3 (22.2) | $0.1477 |

## Charts

![Tasks solved by tier, claude-haiku-5-5](haiku-5-5-error-types.agents-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5](haiku-5-5-error-types.agents-pass-rate-category.png)

![Runs per task, claude-haiku-5-5, part 1 of 5](haiku-5-5-error-types.agents-tasks-1.png)

![Runs per task, claude-haiku-5-5, part 2 of 5](haiku-5-5-error-types.agents-tasks-2.png)

![Runs per task, claude-haiku-5-5, part 3 of 5](haiku-5-5-error-types.agents-tasks-3.png)

![Runs per task, claude-haiku-5-5, part 4 of 5](haiku-5-5-error-types.agents-tasks-4.png)

![Runs per task, claude-haiku-5-5, part 5 of 5](haiku-5-5-error-types.agents-tasks-5.png)

![Model rounds per run, mean, claude-haiku-5-5](haiku-5-5-error-types.agents-rounds.png)

![Tokens per run, mean, claude-haiku-5-5](haiku-5-5-error-types.agents-tokens.png)

![Wall time per run, median, claude-haiku-5-5](haiku-5-5-error-types.agents-time.png)

