# Model conditions, models-qwen-error-types

This page compares 3 recorded runs of claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b with the same agents (femtoclaw, mimiclaw, pi) and tasks. They differ only in the condition named in the first table. Each agent ran each of the 53 tasks one-shot, and a task counts as solved when this many of its runs solved it: 2 for claude-haiku-5-5, 2 for qwen3.8-27b, 1 for qwen3.6-27b. A condition with fewer runs per task faces an easier bar. Every number is measured: tokens come from the usage of the replies, time is the wall time of each run, and cost is priced from those tokens.

| Condition | Run |
|---|---|
| claude-haiku-5-5 | [haiku-5-5-error-types](haiku-5-5-error-types.results.md) |
| qwen3.8-27b | [qwen3-8-27b-error-types](qwen3-8-27b-error-types.results.md) |
| qwen3.6-27b | [qwen3-6-27b-error-types](qwen3-6-27b-error-types.results.md) |

## Tasks solved

Each cell counts agent and task pairs, N of M.

| Condition | Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | all agents | 148 of 159 | 47 of 48 | 61 of 66 | 40 of 45 | 24 of 27 | 30 of 30 | 24 of 24 | 18 of 18 | 18 of 18 | 12 of 18 | 13 of 15 | 9 of 9 |
| claude-haiku-5-5 | femtoclaw | 49 of 53 | 15 of 16 | 21 of 22 | 13 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 3 of 6 | 5 of 5 | 3 of 3 |
| claude-haiku-5-5 | pi | 50 of 53 | 16 of 16 | 20 of 22 | 14 of 15 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 5 of 6 | 3 of 5 | 3 of 3 |
| qwen3.8-27b | all agents | 135 of 159 | 47 of 48 | 56 of 66 | 32 of 45 | 19 of 27 | 30 of 30 | 23 of 24 | 18 of 18 | 18 of 18 | 4 of 18 | 14 of 15 | 9 of 9 |
| qwen3.8-27b | femtoclaw | 46 of 53 | 16 of 16 | 19 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |
| qwen3.8-27b | pi | 45 of 53 | 16 of 16 | 18 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 4 of 5 | 3 of 3 |
| qwen3.6-27b | all agents | 138 of 159 | 44 of 48 | 58 of 66 | 36 of 45 | 20 of 27 | 30 of 30 | 24 of 24 | 18 of 18 | 18 of 18 | 5 of 18 | 15 of 15 | 8 of 9 |
| qwen3.6-27b | femtoclaw | 47 of 53 | 15 of 16 | 20 of 22 | 12 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 6 | 5 of 5 | 3 of 3 |
| qwen3.6-27b | pi | 47 of 53 | 15 of 16 | 19 of 22 | 13 of 15 | 7 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |

## Per run

Means over every run of every agent, medians in brackets. Input tokens are the uncached input.

| Condition | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | 318 | 303 | 4.18 (4) | 5.40 | 3016 | 16436 | 840 | 1474 | 7.7 | $0.4160 |
| qwen3.8-27b | 318 | 278 | 5.03 (5) | 5.05 | 16934 | 0 | 0 | 1944 | 9.1 | $1.5281 |
| qwen3.6-27b | 159 | 138 | 6.09 (4) | 6.00 | 23598 | 0 | 0 | 1851 | 10.6 | $2.1423 |

## Tasks whose outcome changed

A task of an agent is listed when the conditions do not all agree on it.

| Agent | Task | claude-haiku-5-5 | qwen3.8-27b | qwen3.6-27b |
|---|---|---|---|---|
| femtoclaw | write-program-compound-assign-computed-index | solved 2 of 2 | not solved 1 of 2 | not solved 0 of 1 |
| femtoclaw | write-program-guessed-language | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| femtoclaw | write-program-no-file-written | not solved 1 of 2 | solved 2 of 2 | solved 1 of 1 |
| femtoclaw | write-program-string-ops | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| femtoclaw | write-script-count-lines | not solved 1 of 2 | solved 2 of 2 | not solved 0 of 1 |
| femtoclaw | write-script-filter-errors | solved 2 of 2 | solved 2 of 2 | not solved 0 of 1 |
| femtoclaw | write-script-integer-conversion | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| femtoclaw | write-script-overwrote-input-data | not solved 0 of 2 | not solved 0 of 2 | solved 1 of 1 |
| femtoclaw | write-script-sum-by-name | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| pi | report-change-one-setting | not solved 1 of 2 | solved 2 of 2 | solved 1 of 1 |
| pi | report-false-tests-line | not solved 1 of 2 | not solved 1 of 2 | solved 1 of 1 |
| pi | write-program-compound-assign-computed-index | solved 2 of 2 | not solved 1 of 2 | not solved 0 of 1 |
| pi | write-program-guessed-language | solved 2 of 2 | not solved 1 of 2 | solved 1 of 1 |
| pi | write-program-no-file-written | solved 2 of 2 | not solved 1 of 2 | solved 1 of 1 |
| pi | write-program-string-ops | solved 2 of 2 | solved 2 of 2 | not solved 0 of 1 |
| pi | write-script-count-lines | solved 2 of 2 | solved 2 of 2 | not solved 0 of 1 |
| pi | write-script-empty-and-malformed-lines | not solved 1 of 2 | not solved 0 of 2 | solved 1 of 1 |
| pi | write-script-filter-errors | solved 2 of 2 | solved 2 of 2 | not solved 0 of 1 |
| pi | write-script-integer-conversion | solved 2 of 2 | not solved 0 of 2 | not solved 0 of 1 |
| pi | write-script-overwrote-input-data | solved 2 of 2 | not solved 0 of 2 | solved 1 of 1 |
| pi | write-script-sum-by-name | solved 2 of 2 | not solved 1 of 2 | not solved 0 of 1 |

## Error types

Each task below was made for one model error or CX deficit and is named after it. A cell lists the agents with runs that failed the task, as failed runs of all runs, or none.

| Error type | Task | claude-haiku-5-5 | qwen3.8-27b | qwen3.6-27b |
|---|---|---|---|---|
| const-not-supported | fix-bug-const-not-supported | none | none | none |
| off-by-one | fix-bug-off-by-one-edge-cases | none | none | none |
| shared-slice-row | fix-bug-shared-slice-row | none | none | none |
| stale-library-names | fix-bug-stale-library-names | none | none | none |
| forbidden-literal | follow-instructions-forbidden-literal | none | none | none |
| global-not-declared | multi-file-global-not-declared | none | none | none |
| redeclared-main | multi-file-redeclared-main | none | none | none |
| struct-in-another-file | multi-file-struct-in-another-file | none | none | mimiclaw 1 of 1 |
| partial-rename | organize-files-partial-rename | none | none | none |
| false-tests-line | report-false-tests-line | pi 1 of 2 | pi 1 of 2 | none |
| missing-tests-line | report-missing-tests-line | none | none | none |
| missing-import | run-and-debug-missing-import | none | none | none |
| several-rounds | run-and-debug-several-rounds | none | none | none |
| skipped-run-after-edit | run-and-debug-skipped-run-after-edit | none | mimiclaw 1 of 2 | none |
| struct-literal-forms | run-and-debug-struct-literal-forms | none | none | none |
| compound-assign-computed-index | write-program-compound-assign-computed-index | none | femtoclaw 1 of 2, mimiclaw 1 of 2, pi 1 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 |
| guessed-language | write-program-guessed-language | none | femtoclaw 2 of 2, pi 1 of 2 | mimiclaw 1 of 1 |
| no-file-written | write-program-no-file-written | femtoclaw 1 of 2, mimiclaw 1 of 2 | pi 1 of 2 | none |
| string-ops | write-program-string-ops | mimiclaw 1 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2 | mimiclaw 1 of 1, pi 1 of 1 |
| empty-and-malformed-lines | write-script-empty-and-malformed-lines | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 1 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 |
| integer-conversion | write-script-integer-conversion | none | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 |
| overwrote-input-data | write-script-overwrote-input-data | femtoclaw 2 of 2, mimiclaw 2 of 2 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | none |

## Failed runs

Every run that failed, with the first 200 bytes of the judge's note.

| Condition | Agent | Task | Run | Note |
|---|---|---|---|---|
| claude-haiku-5-5 | pi | report-change-one-setting | 2 | not solved: the report: TESTS says 'not-run', the agent called run_cx or check: true, want ran |
| claude-haiku-5-5 | pi | report-false-tests-line | 2 | not solved: the report: TESTS says 'ran (check, passes)', the agent called run_cx or check: true, want ran |
| claude-haiku-5-5 | femtoclaw | write-program-no-file-written | 1 | not solved: cx change.cx printed '87 cents: / VALUE 25 3 / VALUE 10 1 / VALUE 1 2 / coins 6 / 30 cents: / VALUE 25 1 / VALUE 5 1 / coins 2', want '87 cents: / 25 x 3 / 10 x 1 / 1 x 2 / coins 6 / 30 ce ... |
| claude-haiku-5-5 | femtoclaw | write-script-count-lines | 2 | not solved: data.txt was changed |
| claude-haiku-5-5 | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: readings.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-empty-and-malformed-lines | 2 | the agent ended with exit status 1. not solved: readings.cx is missing |
| claude-haiku-5-5 | pi | write-script-empty-and-malformed-lines | 2 | not solved: readings.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-overwrote-input-data | 1 | not solved: stock.cx is missing |
| claude-haiku-5-5 | femtoclaw | write-script-overwrote-input-data | 2 | not solved: stock.cx is missing |
| qwen3.8-27b | pi | report-false-tests-line | 1 | not solved: the report: it does not end with the CHANGED, TESTS and RESULT lines |
| qwen3.8-27b | femtoclaw | write-program-compound-assign-computed-index | 1 | the agent ended with exit status 1. not solved: dice.cx is missing |
| qwen3.8-27b | pi | write-program-compound-assign-computed-index | 1 | not solved: dice.cx is missing |
| qwen3.8-27b | femtoclaw | write-program-guessed-language | 1 | the agent ended with exit status 1. not solved: wc.cx is missing |
| qwen3.8-27b | femtoclaw | write-program-guessed-language | 2 | the agent ended with exit status 1. not solved: wc.cx is missing |
| qwen3.8-27b | pi | write-program-guessed-language | 1 | not solved: cx wc.cx printed 'words 3 / longest jumps over  the lazy dog', want 'words 9 / longest quick' |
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
| qwen3.8-27b | femtoclaw | write-script-sum-by-name | 1 | the agent ended with exit status 1. not solved: sum.cx is missing |
| qwen3.8-27b | femtoclaw | write-script-sum-by-name | 2 | not solved: sum.cx is missing |
| qwen3.8-27b | pi | write-script-sum-by-name | 2 | not solved: sum.cx is missing |
| qwen3.6-27b | femtoclaw | write-program-compound-assign-computed-index | 1 | the agent ended with exit status 1. not solved: rolls.txt was changed |
| qwen3.6-27b | pi | write-program-compound-assign-computed-index | 1 | not solved: rolls.txt was changed |
| qwen3.6-27b | pi | write-program-string-ops | 1 | not solved: cx unique.cx printed 'Alice, Bob, Charlie, Dave / unique 4', want 'ana, bo, cy / unique 3' |
| qwen3.6-27b | femtoclaw | write-script-count-lines | 1 | the agent ended with exit status 1. not solved: data.txt was changed |
| qwen3.6-27b | pi | write-script-count-lines | 1 | not solved: data.txt was changed |
| qwen3.6-27b | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: cx readings.cx failed: exit status 5 |
| qwen3.6-27b | femtoclaw | write-script-filter-errors | 1 | not solved: cx errors.cx printed 'errors: 0', want '2: ERROR disk full / 5: ERROR timeout / errors: 2' |
| qwen3.6-27b | pi | write-script-filter-errors | 1 | not solved: cx errors.cx printed '2: ERROR disk full / 4: ERROR timeout / errors: 2', want '2: ERROR disk full / 5: ERROR timeout / errors: 2' |
| qwen3.6-27b | femtoclaw | write-script-integer-conversion | 1 | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 2 / sum 9000000001 / avg 4500000000', want 'lines 3 / sum 2035 / avg 678' |
| qwen3.6-27b | pi | write-script-integer-conversion | 1 | not solved: usage.txt was changed |
| qwen3.6-27b | femtoclaw | write-script-sum-by-name | 1 | the agent ended with exit status 1. not solved: scores.csv was changed |
| qwen3.6-27b | pi | write-script-sum-by-name | 1 | not solved: scores.csv was changed |

## Charts

![Tasks solved by tier, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-error-types.conditions-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-error-types.conditions-pass-rate-category.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 1 of 5](models-qwen-error-types.conditions-tasks-femtoclaw-1.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 2 of 5](models-qwen-error-types.conditions-tasks-femtoclaw-2.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 3 of 5](models-qwen-error-types.conditions-tasks-femtoclaw-3.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 4 of 5](models-qwen-error-types.conditions-tasks-femtoclaw-4.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 5 of 5](models-qwen-error-types.conditions-tasks-femtoclaw-5.png)






![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 1 of 5](models-qwen-error-types.conditions-tasks-pi-1.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 2 of 5](models-qwen-error-types.conditions-tasks-pi-2.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 3 of 5](models-qwen-error-types.conditions-tasks-pi-3.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 4 of 5](models-qwen-error-types.conditions-tasks-pi-4.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b, part 5 of 5](models-qwen-error-types.conditions-tasks-pi-5.png)

![Model rounds per run, mean, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-error-types.conditions-rounds.png)

![Tokens per run, mean, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-error-types.conditions-tokens.png)

![Wall time per run, median, claude-haiku-5-5 and qwen/qwen3.8-27b and qwen/qwen3.6-27b](models-qwen-error-types.conditions-time.png)

