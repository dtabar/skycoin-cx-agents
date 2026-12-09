# Feedback conditions, haiku-5-5-feedback

This page compares 4 recorded runs of claude-haiku-5-5 with the same agents (femtoclaw, mimiclaw, pi) and tasks. They differ only in the condition named in the first table. Each agent ran each of the 31 tasks the same number of times, one-shot, and a task counts as solved when 2 of its runs solved it. Every number is measured: tokens come from the usage of the replies, time is the wall time of each run, and cost is priced from those tokens.

| Condition | Run |
|---|---|
| old prompt | [haiku-5-5-oneshot](haiku-5-5-oneshot.results.md) |
| no feedback | [haiku-5-5-feedback-none](haiku-5-5-feedback-none.results.md) |
| run_cx | [haiku-5-5-feedback-run-cx](haiku-5-5-feedback-run-cx.results.md) |
| run_cx, check | [haiku-5-5-feedback-run-cx-check](haiku-5-5-feedback-run-cx-check.results.md) |

## Tasks solved

Each cell counts agent and task pairs, N of M.

| Condition | Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| old prompt | all agents | 66 of 93 | 27 of 36 | 27 of 36 | 12 of 21 | 6 of 15 | 18 of 18 | 12 of 12 | 15 of 15 | 6 of 15 | 0 of 9 | 9 of 9 |
| old prompt | femtoclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |
| old prompt | pi | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 | 0 of 3 | 3 of 3 |
| no feedback | all agents | 91 of 93 | 36 of 36 | 36 of 36 | 19 of 21 | 15 of 15 | 18 of 18 | 12 of 12 | 15 of 15 | 15 of 15 | 7 of 9 | 9 of 9 |
| no feedback | femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| no feedback | pi | 30 of 31 | 12 of 12 | 12 of 12 | 6 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 2 of 3 | 3 of 3 |
| run_cx | all agents | 91 of 93 | 36 of 36 | 36 of 36 | 19 of 21 | 15 of 15 | 18 of 18 | 12 of 12 | 15 of 15 | 15 of 15 | 7 of 9 | 9 of 9 |
| run_cx | femtoclaw | 30 of 31 | 12 of 12 | 12 of 12 | 6 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 2 of 3 | 3 of 3 |
| run_cx | pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| run_cx, check | all agents | 93 of 93 | 36 of 36 | 36 of 36 | 21 of 21 | 15 of 15 | 18 of 18 | 12 of 12 | 15 of 15 | 15 of 15 | 9 of 9 | 9 of 9 |
| run_cx, check | femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| run_cx, check | pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |

## Per run

Means over every run of every agent, medians in brackets. Input tokens are the uncached input.

| Condition | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| old prompt | 279 | 198 | 3.77 (3) | 4.22 | 1102 | 13183 | 1266 | 1050 | 6.8 | $0.2582 |
| no feedback | 279 | 272 | 2.96 (3) | 2.99 | 2196 | 9213 | 414 | 968 | 6.1 | $0.2365 |
| run_cx | 279 | 273 | 3.67 (3) | 4.54 | 2556 | 12877 | 573 | 1070 | 6.4 | $0.2765 |
| run_cx, check | 279 | 275 | 3.80 (3) | 4.76 | 2689 | 13631 | 535 | 969 | 6.6 | $0.2669 |

## Tasks whose outcome changed

A task of an agent is listed when the conditions do not all agree on it.

| Agent | Task | old prompt | no feedback | run_cx | run_cx, check |
|---|---|---|---|---|---|
| femtoclaw | follow-instructions-aligned-table | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 2 of 3 |
| femtoclaw | follow-instructions-report-from-spec | not solved 0 of 3 | solved 2 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | follow-instructions-squares-csv | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-program-fizzbuzz | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-program-primes-below-30 | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-program-sort-ints | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-script-count-lines | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-script-filter-errors | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| femtoclaw | write-script-sum-by-name | not solved 0 of 3 | solved 2 of 3 | not solved 1 of 3 | solved 3 of 3 |
| pi | follow-instructions-aligned-table | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | follow-instructions-report-from-spec | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | follow-instructions-squares-csv | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-program-fizzbuzz | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-program-primes-below-30 | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-program-sort-ints | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-script-count-lines | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-script-filter-errors | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 | solved 3 of 3 |
| pi | write-script-sum-by-name | not solved 0 of 3 | not solved 0 of 3 | solved 3 of 3 | solved 3 of 3 |

## Charts

![Tasks solved by tier, claude-haiku-5-5](haiku-5-5-feedback.conditions-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5](haiku-5-5-feedback.conditions-pass-rate-category.png)

![Runs per task, femtoclaw, claude-haiku-5-5, part 1 of 2](haiku-5-5-feedback.conditions-tasks-femtoclaw-1.png)

![Runs per task, femtoclaw, claude-haiku-5-5, part 2 of 2](haiku-5-5-feedback.conditions-tasks-femtoclaw-2.png)



![Runs per task, pi, claude-haiku-5-5, part 1 of 2](haiku-5-5-feedback.conditions-tasks-pi-1.png)

![Runs per task, pi, claude-haiku-5-5, part 2 of 2](haiku-5-5-feedback.conditions-tasks-pi-2.png)

![Model rounds per run, mean, claude-haiku-5-5](haiku-5-5-feedback.conditions-rounds.png)

![Tokens per run, mean, claude-haiku-5-5](haiku-5-5-feedback.conditions-tokens.png)

![Wall time per run, median, claude-haiku-5-5](haiku-5-5-feedback.conditions-time.png)

