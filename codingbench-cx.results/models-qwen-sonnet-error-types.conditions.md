# Model conditions, models-qwen-sonnet-error-types

This page compares 4 recorded runs of claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b with the same agents (femtoclaw, mimiclaw, pi) and tasks. They differ only in the condition named in the first table. Each agent ran each of the 11 tasks one-shot, and a task counts as solved when this many of its runs solved it: 2 for claude-haiku-5-5, 2 for claude-sonnet-5-5, 2 for qwen3.8-27b, 1 for qwen3.6-27b. A condition with fewer runs per task faces an easier bar. Every number is measured: tokens come from the usage of the replies, time is the wall time of each run, and cost is priced from those tokens.

| Condition | Run |
|---|---|
| claude-haiku-5-5 | [haiku-5-5-error-types](haiku-5-5-error-types.results.md) |
| claude-sonnet-5-5 | [sonnet-5-5-error-types](sonnet-5-5-error-types.results.md) |
| qwen3.8-27b | [qwen3-8-27b-error-types](qwen3-8-27b-error-types.results.md) |
| qwen3.6-27b | [qwen3-6-27b-error-types](qwen3-6-27b-error-types.results.md) |

## Tasks solved

Each cell counts agent and task pairs, N of M.

| Condition | Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | all agents | 24 of 33 | 0 of 0 | 5 of 9 | 19 of 24 | 3 of 6 | 3 of 3 | 6 of 6 | 0 of 0 | 0 of 0 | 4 of 9 | 5 of 6 | 3 of 3 |
| claude-haiku-5-5 | femtoclaw | 8 of 11 | 0 of 0 | 2 of 3 | 6 of 8 | 1 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 1 of 3 | 2 of 2 | 1 of 1 |
| claude-haiku-5-5 | pi | 9 of 11 | 0 of 0 | 2 of 3 | 7 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 2 of 3 | 1 of 2 | 1 of 1 |
| claude-sonnet-5-5 | all agents | 30 of 33 | 0 of 0 | 8 of 9 | 22 of 24 | 5 of 6 | 3 of 3 | 6 of 6 | 0 of 0 | 0 of 0 | 7 of 9 | 6 of 6 | 3 of 3 |
| claude-sonnet-5-5 | femtoclaw | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |
| claude-sonnet-5-5 | pi | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |
| qwen3.8-27b | all agents | 19 of 33 | 0 of 0 | 5 of 9 | 14 of 24 | 3 of 6 | 3 of 3 | 5 of 6 | 0 of 0 | 0 of 0 | 0 of 9 | 5 of 6 | 3 of 3 |
| qwen3.8-27b | femtoclaw | 7 of 11 | 0 of 0 | 2 of 3 | 5 of 8 | 1 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 0 of 3 | 2 of 2 | 1 of 1 |
| qwen3.8-27b | pi | 6 of 11 | 0 of 0 | 1 of 3 | 5 of 8 | 1 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 0 of 3 | 1 of 2 | 1 of 1 |
| qwen3.6-27b | all agents | 25 of 33 | 0 of 0 | 7 of 9 | 18 of 24 | 4 of 6 | 3 of 3 | 6 of 6 | 0 of 0 | 0 of 0 | 4 of 9 | 6 of 6 | 2 of 3 |
| qwen3.6-27b | femtoclaw | 9 of 11 | 0 of 0 | 3 of 3 | 6 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 1 of 3 | 2 of 2 | 1 of 1 |
| qwen3.6-27b | pi | 9 of 11 | 0 of 0 | 2 of 3 | 7 of 8 | 1 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 2 of 3 | 2 of 2 | 1 of 1 |

## Per run

Means over every run of every agent, medians in brackets. Input tokens are the uncached input.

| Condition | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | 66 | 53 | 5.18 (4) | 6.98 | 3710 | 25315 | 1385 | 2885 | 12.4 | $0.1478 |
| claude-sonnet-5-5 | 66 | 62 | 4.88 (4) | 6.52 | 5291 | 18396 | 880 | 1601 | 11.0 | $2.1429 |
| qwen3.8-27b | 66 | 41 | 5.26 (5) | 5.32 | 19243 | 0 | 0 | 3570 | 18.0 | $0.5380 |
| qwen3.6-27b | 33 | 25 | 9.48 (7) | 9.42 | 44464 | 0 | 0 | 4139 | 24.4 | $0.9066 |

## Tasks whose outcome changed

A task of an agent is listed when the conditions do not all agree on it.

| Agent | Task | claude-haiku-5-5 | claude-sonnet-5-5 | qwen3.8-27b | qwen3.6-27b |
|---|---|---|---|---|---|
| femtoclaw | write-program-no-file-written | not solved 1 of 2 | solved 2 of 2 | solved 2 of 2 | solved 1 of 1 |
| femtoclaw | write-program-string-ops | solved 2 of 2 | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| femtoclaw | write-script-empty-and-malformed-lines | not solved 0 of 2 | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| femtoclaw | write-script-integer-conversion | solved 2 of 2 | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| femtoclaw | write-script-overwrote-input-data | not solved 0 of 2 | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| pi | report-false-tests-line | not solved 1 of 2 | solved 2 of 2 | not solved 1 of 2 | solved 1 of 1 |
| pi | write-program-no-file-written | solved 2 of 2 | solved 2 of 2 | not solved 1 of 2 | solved 1 of 1 |
| pi | write-program-string-ops | solved 2 of 2 | solved 2 of 2 | solved 2 of 2 | not solved 0 of 1 |
| pi | write-script-empty-and-malformed-lines | not solved 1 of 2 | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| pi | write-script-integer-conversion | solved 2 of 2 | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| pi | write-script-overwrote-input-data | solved 2 of 2 | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |

## Error types

Each task below was made for one model error or CX deficit and is named after it. A cell lists the agents with runs that failed the task, as failed runs of all runs, or none.

| Error type | Task | claude-haiku-5-5 | claude-sonnet-5-5 | qwen3.8-27b | qwen3.6-27b |
|---|---|---|---|---|---|
| shared-slice-row | fix-bug-shared-slice-row | none | none | none | none |
| struct-in-another-file | multi-file-struct-in-another-file | none | none | none | mimiclaw 1 of 1 |
| false-tests-line | report-false-tests-line | pi 1 of 2 | none | pi 1 of 2 | none |
| missing-tests-line | report-missing-tests-line | none | none | none | none |
| several-rounds | run-and-debug-several-rounds | none | none | none | none |
| skipped-run-after-edit | run-and-debug-skipped-run-after-edit | none | none | mimiclaw 1 of 2 | none |
| no-file-written | write-program-no-file-written | femtoclaw 1 of 2, mimiclaw 1 of 2 | none | pi 1 of 2 | none |
| string-ops | write-program-string-ops | mimiclaw 1 of 2 | mimiclaw 1 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2 | mimiclaw 1 of 1, pi 1 of 1 |
| empty-and-malformed-lines | write-script-empty-and-malformed-lines | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 1 of 2 | mimiclaw 1 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 |
| integer-conversion | write-script-integer-conversion | none | mimiclaw 2 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 |
| overwrote-input-data | write-script-overwrote-input-data | femtoclaw 2 of 2, mimiclaw 2 of 2 | none | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | none |

## Failed runs

Every run that failed, with the first 200 bytes of the judge's note.

| Condition | Agent | Task | Run | Note |
|---|---|---|---|---|
| claude-haiku-5-5 | pi | report-false-tests-line | 2 | not solved: the report: TESTS says 'ran (check, passes)', the agent called run_cx or check: true, want ran |
| claude-haiku-5-5 | femtoclaw | write-program-no-file-written | 1 | not solved: cx change.cx printed '87 cents: / VALUE 25 3 / VALUE 10 1 / VALUE 1 2 / coins 6 / 30 cents: / VALUE 25 1 / VALUE 5 1 / coins 2', want '87 cents: / 25 x 3 / 10 x 1 / 1 x 2 / coins 6 / 30 ce ... |
| claude-haiku-5-5 | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: readings.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-empty-and-malformed-lines | 2 | the agent ended with exit status 1. not solved: readings.cx is missing |
| claude-haiku-5-5 | pi | write-script-empty-and-malformed-lines | 2 | not solved: readings.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-overwrote-input-data | 1 | not solved: stock.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-overwrote-input-data | 2 | not solved: stock.cx is missing |
| qwen3.8-27b | pi | report-false-tests-line | 1 | not solved: the report: it does not end with the CHANGED, TESTS and RESULT lines |
| qwen3.8-27b | pi | write-program-no-file-written | 1 | not solved: change.cx is missing |
| qwen3.8-27b | femtoclaw | write-program-string-ops | 1 | the agent ended with exit status 1. not solved: unique.cx is missing |
| qwen3.8-27b | femtoclaw | write-program-string-ops | 2 | the agent ended with exit status 1. not solved: unique.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: readings.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-empty-and-malformed-lines | 2 | the agent ended with exit status 1. not solved: readings.cx is missing |
| qwen3.8-27b | pi | write-script-empty-and-malformed-lines | 1 | not solved: readings.cx is missing |
| qwen3.8-27b | pi | write-script-empty-and-malformed-lines | 2 | not solved: readings.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-integer-conversion | 1 | the agent ended with exit status 1. not solved: usage.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-integer-conversion | 2 | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 3 / sum 600 / avg 200', want 'lines 3 / sum 2035 / avg 678' |
| qwen3.8-27b | pi | write-script-integer-conversion | 1 | not solved: usage.cx is missing |
| qwen3.8-27b | pi | write-script-integer-conversion | 2 | not solved: cx usage.cx failed: exit status 9 |
| qwen3.8-27b | femtoclaw | write-script-overwrote-input-data | 1 | the agent ended with exit status 1. not solved: stock.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-overwrote-input-data | 2 | the agent ended with exit status 1. not solved: stock.cx is missing |
| qwen3.8-27b | pi | write-script-overwrote-input-data | 1 | not solved: stock.cx is missing |
| qwen3.8-27b | pi | write-script-overwrote-input-data | 2 | not solved: stock.cx is missing |
| qwen3.6-27b | pi | write-program-string-ops | 1 | not solved: cx unique.cx printed 'Alice, Bob, Charlie, Dave / unique 4', want 'ana, bo, cy / unique 3' |
| qwen3.6-27b | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: cx readings.cx failed: exit status 5 |
| qwen3.6-27b | femtoclaw | write-script-integer-conversion | 1 | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 2 / sum 9000000001 / avg 4500000000', want 'lines 3 / sum 2035 / avg 678' |
| qwen3.6-27b | pi | write-script-integer-conversion | 1 | not solved: usage.txt was changed |

## Charts

![Tasks solved by tier, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-pass-rate-category.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-tasks-femtoclaw-1.png)


![Runs per task, pi, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-tasks-pi-1.png)

![Model rounds per run, mean, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-rounds.png)

![Tokens per run, mean, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-tokens.png)

![Wall time per run, median, claude-haiku-5-5 and claude-sonnet-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-sonnet-error-types.conditions-time.png)

