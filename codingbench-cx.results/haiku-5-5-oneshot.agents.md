# Agent harnesses on one model, run haiku-5-5-oneshot

Model: claude-haiku-5-5. Every agent ran each of the 31 tasks 3 times, one-shot, and a task counts as solved when 2 of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++p. All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens.

## Tasks solved

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |
| pi | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |

## Per run

Means over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.

| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 93 | 66 | 3.39 (3) | 3.44 | 1619 | 11760 | 37 | 1073 | 6.9 (13.9) | $0.0763 |
| pi | 93 | 66 | 4.53 (4) | 5.59 | 11 | 17803 | 3730 | 1060 | 6.1 (14.8) | $0.1093 |

## Charts

![Tasks solved by tier, claude-haiku-5-5](haiku-5-5-oneshot.agents-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5](haiku-5-5-oneshot.agents-pass-rate-category.png)

![Runs per task, claude-haiku-5-5, part 1 of 2](haiku-5-5-oneshot.agents-tasks-1.png)

![Runs per task, claude-haiku-5-5, part 2 of 2](haiku-5-5-oneshot.agents-tasks-2.png)

![Model rounds per run, mean, claude-haiku-5-5](haiku-5-5-oneshot.agents-rounds.png)

![Tokens per run, mean, claude-haiku-5-5](haiku-5-5-oneshot.agents-tokens.png)

![Wall time per run, median, claude-haiku-5-5](haiku-5-5-oneshot.agents-time.png)

