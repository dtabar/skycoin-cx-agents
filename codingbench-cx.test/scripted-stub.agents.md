# Agent harnesses on one model, run scripted-stub

Model: scripted-stub (harness check, scripted answers). Every agent ran each of the 31 tasks 1 times, one-shot, and a task counts as solved when 1 of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), the others are the CX agents run with ++task. This is a harness check with scripted answers, not a model result. Its token counts are the stub's estimates, ceil(bytes / 4), and it costs nothing. Rounds and time are measured.

## Tasks solved

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 | - |
| pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 | - |

## Per run

Means over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.

| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 | 31 | 2.74 (3) | 2.32 | 6768 | 0 | 0 | 185 | 1.3 (2.1) | $0.0000 |
| pi | 31 | 31 | 2.74 (3) | 2.32 | 4512 | 0 | 0 | 181 | 0.8 (1.2) | $0.0000 |

## Charts

![Tasks solved by tier, scripted-stub (harness check, scripted answers)](scripted-stub.agents-pass-rate-tier.png)

![Tasks solved by category, scripted-stub (harness check, scripted answers)](scripted-stub.agents-pass-rate-category.png)

![Runs per task, scripted-stub (harness check, scripted answers), part 1 of 2](scripted-stub.agents-tasks-1.png)

![Runs per task, scripted-stub (harness check, scripted answers), part 2 of 2](scripted-stub.agents-tasks-2.png)

![Model rounds per run, mean, scripted-stub (harness check, scripted answers)](scripted-stub.agents-rounds.png)

![Tokens per run, mean, scripted-stub (harness check, scripted answers)](scripted-stub.agents-tokens.png)

![Wall time per run, median, scripted-stub (harness check, scripted answers)](scripted-stub.agents-time.png)

