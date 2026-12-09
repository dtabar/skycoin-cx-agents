# Model conditions, models-qwen-reply-limit-error-types

This page compares 5 recorded runs of claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b with the same agents (femtoclaw, mimiclaw, pi) and tasks. They differ only in the condition named in the first table. Each agent ran each of the 52 tasks one-shot, and a task counts as solved when this many of its runs solved it: 2 for claude-haiku-5-5, 1 for qwen3.6-27b, 2 for qwen3.8-27b default, 1 for qwen3.8-27b reasoning off, 1 for qwen3.8-27b 16384 reply limit. A condition with fewer runs per task faces an easier bar. Every number is measured: tokens come from the usage of the replies, time is the wall time of each run, and cost is priced from those tokens.

| Condition | Run |
|---|---|
| claude-haiku-5-5 | [haiku-5-5-error-types](haiku-5-5-error-types.results.md) |
| qwen3.6-27b | [qwen3-6-27b-error-types](qwen3-6-27b-error-types.results.md) |
| qwen3.8-27b default | [qwen3-8-27b-error-types](qwen3-8-27b-error-types.results.md) |
| qwen3.8-27b reasoning off | [qwen3-8-27b-error-types-reasoning-off](qwen3-8-27b-error-types-reasoning-off.results.md) |
| qwen3.8-27b 16384 reply limit | [qwen3-8-27b-error-types-reply-16k](qwen3-8-27b-error-types-reply-16k.results.md) |

## Tasks solved

Each cell counts agent and task pairs, N of M.

| Condition | Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | all agents | 145 of 156 | 47 of 48 | 61 of 66 | 37 of 42 | 24 of 27 | 30 of 30 | 24 of 24 | 18 of 18 | 18 of 18 | 9 of 15 | 13 of 15 | 9 of 9 |
| claude-haiku-5-5 | femtoclaw | 48 of 52 | 15 of 16 | 21 of 22 | 12 of 14 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 5 | 5 of 5 | 3 of 3 |
| claude-haiku-5-5 | pi | 49 of 52 | 16 of 16 | 20 of 22 | 13 of 14 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 4 of 5 | 3 of 5 | 3 of 3 |
| qwen3.6-27b | all agents | 138 of 156 | 44 of 48 | 58 of 66 | 36 of 42 | 20 of 27 | 30 of 30 | 24 of 24 | 18 of 18 | 18 of 18 | 5 of 15 | 15 of 15 | 8 of 9 |
| qwen3.6-27b | femtoclaw | 47 of 52 | 15 of 16 | 20 of 22 | 12 of 14 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 5 | 5 of 5 | 3 of 3 |
| qwen3.6-27b | pi | 47 of 52 | 15 of 16 | 19 of 22 | 13 of 14 | 7 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 5 | 5 of 5 | 3 of 3 |
| qwen3.8-27b default | all agents | 135 of 156 | 47 of 48 | 56 of 66 | 32 of 42 | 19 of 27 | 30 of 30 | 23 of 24 | 18 of 18 | 18 of 18 | 4 of 15 | 14 of 15 | 9 of 9 |
| qwen3.8-27b default | femtoclaw | 46 of 52 | 16 of 16 | 19 of 22 | 11 of 14 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 5 | 5 of 5 | 3 of 3 |
| qwen3.8-27b default | pi | 45 of 52 | 16 of 16 | 18 of 22 | 11 of 14 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 5 | 4 of 5 | 3 of 3 |
| qwen3.8-27b reasoning off | all agents | 136 of 156 | 46 of 48 | 57 of 66 | 33 of 42 | 20 of 27 | 30 of 30 | 23 of 24 | 18 of 18 | 18 of 18 | 5 of 15 | 15 of 15 | 7 of 9 |
| qwen3.8-27b reasoning off | femtoclaw | 44 of 52 | 15 of 16 | 18 of 22 | 11 of 14 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 5 | 5 of 5 | 2 of 3 |
| qwen3.8-27b reasoning off | pi | 49 of 52 | 16 of 16 | 20 of 22 | 13 of 14 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 3 of 5 | 5 of 5 | 3 of 3 |
| qwen3.8-27b 16384 reply limit | all agents | 147 of 156 | 47 of 48 | 62 of 66 | 38 of 42 | 24 of 27 | 30 of 30 | 24 of 24 | 18 of 18 | 18 of 18 | 9 of 15 | 15 of 15 | 9 of 9 |
| qwen3.8-27b 16384 reply limit | femtoclaw | 47 of 52 | 15 of 16 | 20 of 22 | 12 of 14 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 5 | 5 of 5 | 3 of 3 |
| qwen3.8-27b 16384 reply limit | pi | 52 of 52 | 16 of 16 | 22 of 22 | 14 of 14 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 5 of 5 | 5 of 5 | 3 of 3 |

## Per run

Means over every run of every agent, medians in brackets. Input tokens are the uncached input.

| Condition | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median | Cost, all runs |
|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | 312 | 297 | 4.14 (4) | 5.35 | 2962 | 16210 | 818 | 1414 | 7.7 | $0.3955 |
| qwen3.6-27b | 156 | 138 | 5.94 (4) | 5.85 | 22753 | 0 | 0 | 1748 | 10.5 | $1.4326 |
| qwen3.8-27b default | 312 | 277 | 5.09 (5) | 5.12 | 17132 | 0 | 0 | 1881 | 9.1 | $1.4648 |
| qwen3.8-27b reasoning off | 156 | 136 | 9.08 (5) | 9.18 | 60669 | 0 | 0 | 1164 | 9.6 | $0.9238 |
| qwen3.8-27b 16384 reply limit | 156 | 147 | 6.15 (5) | 6.46 | 22824 | 0 | 0 | 2995 | 11.6 | $1.1295 |

## Tasks whose outcome changed

A task of an agent is listed when the conditions do not all agree on it.

| Agent | Task | claude-haiku-5-5 | qwen3.6-27b | qwen3.8-27b default | qwen3.8-27b reasoning off | qwen3.8-27b 16384 reply limit |
|---|---|---|---|---|---|---|
| femtoclaw | multi-file-struct-in-another-file | solved 2 of 2 | solved 1 of 1 | solved 2 of 2 | not solved 0 of 1 | solved 1 of 1 |
| femtoclaw | write-program-compound-assign-computed-index | solved 2 of 2 | not solved 0 of 1 | not solved 1 of 2 | not solved 0 of 1 | not solved 0 of 1 |
| femtoclaw | write-program-guessed-language | solved 2 of 2 | solved 1 of 1 | not solved 0 of 2 | not solved 0 of 1 | solved 1 of 1 |
| femtoclaw | write-program-no-file-written | not solved 1 of 2 | solved 1 of 1 | solved 2 of 2 | solved 1 of 1 | solved 1 of 1 |
| femtoclaw | write-program-string-ops | solved 2 of 2 | solved 1 of 1 | not solved 0 of 2 | not solved 0 of 1 | solved 1 of 1 |
| femtoclaw | write-script-count-lines | not solved 1 of 2 | not solved 0 of 1 | solved 2 of 2 | not solved 0 of 1 | not solved 0 of 1 |
| femtoclaw | write-script-empty-and-malformed-lines | not solved 0 of 2 | not solved 0 of 1 | not solved 0 of 2 | solved 1 of 1 | not solved 0 of 1 |
| femtoclaw | write-script-filter-errors | solved 2 of 2 | not solved 0 of 1 | solved 2 of 2 | not solved 0 of 1 | not solved 0 of 1 |
| femtoclaw | write-script-integer-conversion | solved 2 of 2 | not solved 0 of 1 | not solved 0 of 2 | not solved 0 of 1 | solved 1 of 1 |
| femtoclaw | write-script-overwrote-input-data | not solved 0 of 2 | solved 1 of 1 | not solved 0 of 2 | not solved 0 of 1 | not solved 0 of 1 |
| pi | report-change-one-setting | not solved 1 of 2 | solved 1 of 1 | solved 2 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | report-false-tests-line | not solved 1 of 2 | solved 1 of 1 | not solved 1 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-program-compound-assign-computed-index | solved 2 of 2 | not solved 0 of 1 | not solved 1 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-program-guessed-language | solved 2 of 2 | solved 1 of 1 | not solved 1 of 2 | not solved 0 of 1 | solved 1 of 1 |
| pi | write-program-no-file-written | solved 2 of 2 | solved 1 of 1 | not solved 1 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-program-string-ops | solved 2 of 2 | not solved 0 of 1 | solved 2 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-script-count-lines | solved 2 of 2 | not solved 0 of 1 | solved 2 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-script-empty-and-malformed-lines | not solved 1 of 2 | solved 1 of 1 | not solved 0 of 2 | solved 1 of 1 | solved 1 of 1 |
| pi | write-script-filter-errors | solved 2 of 2 | not solved 0 of 1 | solved 2 of 2 | not solved 0 of 1 | solved 1 of 1 |
| pi | write-script-integer-conversion | solved 2 of 2 | not solved 0 of 1 | not solved 0 of 2 | not solved 0 of 1 | solved 1 of 1 |
| pi | write-script-overwrote-input-data | solved 2 of 2 | solved 1 of 1 | not solved 0 of 2 | solved 1 of 1 | solved 1 of 1 |

## Error types

Each task below was made for one model error or CX deficit and is named after it. A cell lists the agents with runs that failed the task, as failed runs of all runs, or none.

| Error type | Task | claude-haiku-5-5 | qwen3.6-27b | qwen3.8-27b default | qwen3.8-27b reasoning off | qwen3.8-27b 16384 reply limit |
|---|---|---|---|---|---|---|
| const-not-supported | fix-bug-const-not-supported | none | none | none | none | none |
| off-by-one | fix-bug-off-by-one-edge-cases | none | none | none | none | none |
| shared-slice-row | fix-bug-shared-slice-row | none | none | none | none | none |
| stale-library-names | fix-bug-stale-library-names | none | none | none | none | none |
| forbidden-literal | follow-instructions-forbidden-literal | none | none | none | none | none |
| global-not-declared | multi-file-global-not-declared | none | none | none | none | none |
| redeclared-main | multi-file-redeclared-main | none | none | none | none | none |
| struct-in-another-file | multi-file-struct-in-another-file | none | mimiclaw 1 of 1 | none | femtoclaw 1 of 1, mimiclaw 1 of 1 | none |
| partial-rename | organize-files-partial-rename | none | none | none | none | none |
| false-tests-line | report-false-tests-line | pi 1 of 2 | none | pi 1 of 2 | none | none |
| missing-tests-line | report-missing-tests-line | none | none | none | none | none |
| missing-import | run-and-debug-missing-import | none | none | none | none | none |
| several-rounds | run-and-debug-several-rounds | none | none | none | none | none |
| skipped-run-after-edit | run-and-debug-skipped-run-after-edit | none | none | mimiclaw 1 of 2 | mimiclaw 1 of 1 | none |
| struct-literal-forms | run-and-debug-struct-literal-forms | none | none | none | none | none |
| compound-assign-computed-index | write-program-compound-assign-computed-index | none | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 | femtoclaw 1 of 2, mimiclaw 1 of 2, pi 1 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 | femtoclaw 1 of 1, mimiclaw 1 of 1 |
| guessed-language | write-program-guessed-language | none | mimiclaw 1 of 1 | femtoclaw 2 of 2, pi 1 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 | mimiclaw 1 of 1 |
| no-file-written | write-program-no-file-written | femtoclaw 1 of 2, mimiclaw 1 of 2 | none | pi 1 of 2 | none | none |
| string-ops | write-program-string-ops | mimiclaw 1 of 2 | mimiclaw 1 of 1, pi 1 of 1 | femtoclaw 2 of 2, mimiclaw 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 | none |
| empty-and-malformed-lines | write-script-empty-and-malformed-lines | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 1 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | mimiclaw 1 of 1 | femtoclaw 1 of 1, mimiclaw 1 of 1 |
| integer-conversion | write-script-integer-conversion | none | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1, pi 1 of 1 | mimiclaw 1 of 1 |
| overwrote-input-data | write-script-overwrote-input-data | femtoclaw 2 of 2, mimiclaw 2 of 2 | none | femtoclaw 2 of 2, mimiclaw 2 of 2, pi 2 of 2 | femtoclaw 1 of 1, mimiclaw 1 of 1 | femtoclaw 1 of 1 |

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
| qwen3.8-27b default | pi | report-false-tests-line | 1 | not solved: the report: it does not end with the CHANGED, TESTS and RESULT lines |
| qwen3.8-27b default | femtoclaw | write-program-compound-assign-computed-index | 1 | the agent ended with exit status 1. not solved: dice.cx is missing |
| qwen3.8-27b default | pi | write-program-compound-assign-computed-index | 1 | not solved: dice.cx is missing |
| qwen3.8-27b default | femtoclaw | write-program-guessed-language | 1 | the agent ended with exit status 1. not solved: wc.cx is missing |
| qwen3.8-27b default | femtoclaw | write-program-guessed-language | 2 | the agent ended with exit status 1. not solved: wc.cx is missing |
| qwen3.8-27b default | pi | write-program-guessed-language | 1 | not solved: cx wc.cx printed 'words 3 / longest jumps over  the lazy dog', want 'words 9 / longest quick' |
| qwen3.8-27b default | pi | write-program-no-file-written | 1 | not solved: change.cx is missing |
| qwen3.8-27b default | femtoclaw | write-program-string-ops | 1 | the agent ended with exit status 1. not solved: unique.cx is missing |
| qwen3.8-27b default | femtoclaw | write-program-string-ops | 2 | the agent ended with exit status 1. not solved: unique.cx is missing |
| qwen3.8-27b default | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: readings.cx is missing |
| qwen3.8-27b default | femtoclaw | write-script-empty-and-malformed-lines | 2 | the agent ended with exit status 1. not solved: readings.cx is missing |
| qwen3.8-27b default | pi | write-script-empty-and-malformed-lines | 1 | not solved: readings.cx is missing |
| qwen3.8-27b default | pi | write-script-empty-and-malformed-lines | 2 | not solved: readings.cx is missing |
| qwen3.8-27b default | femtoclaw | write-script-integer-conversion | 1 | the agent ended with exit status 1. not solved: usage.cx is missing |
| qwen3.8-27b default | femtoclaw | write-script-integer-conversion | 2 | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 3 / sum 600 / avg 200', want 'lines 3 / sum 2035 / avg 678' |
| qwen3.8-27b default | pi | write-script-integer-conversion | 1 | not solved: usage.cx is missing |
| qwen3.8-27b default | pi | write-script-integer-conversion | 2 | not solved: cx usage.cx failed: exit status 9 |
| qwen3.8-27b default | femtoclaw | write-script-overwrote-input-data | 1 | the agent ended with exit status 1. not solved: stock.cx is missing |
| qwen3.8-27b default | femtoclaw | write-script-overwrote-input-data | 2 | the agent ended with exit status 1. not solved: stock.cx is missing |
| qwen3.8-27b default | pi | write-script-overwrote-input-data | 1 | not solved: stock.cx is missing |
| qwen3.8-27b default | pi | write-script-overwrote-input-data | 2 | not solved: stock.cx is missing |
| qwen3.8-27b reasoning off | femtoclaw | multi-file-struct-in-another-file | 1 | the agent ended with exit status 1. not solved: cx main.cx types.cx orders.cx report.cx printed '1: 900 / 2: 900 / 3: 500 / biggest order 2 with 5 items', want 'order 1: 900 / order 2: 900 / order 3:  ... |
| qwen3.8-27b reasoning off | femtoclaw | write-program-compound-assign-computed-index | 1 | the agent ended with exit status 1. not solved: cx dice.cx printed '1 1 / 2 1 / 3 2 / 4 0 / 5 0 / 6 3 / most 6', want '1: 1 / 2: 1 / 3: 2 / 4: 0 / 5: 0 / 6: 3 / most 6' |
| qwen3.8-27b reasoning off | femtoclaw | write-program-guessed-language | 1 | the agent ended with exit status 1. not solved: cx wc.cx printed 'words 6 / longest hello', want 'words 9 / longest quick' |
| qwen3.8-27b reasoning off | pi | write-program-guessed-language | 1 | not solved: cx wc.cx printed 'words 9 / longest jumps / over', want 'words 9 / longest quick' |
| qwen3.8-27b reasoning off | femtoclaw | write-program-string-ops | 1 | not solved: cx unique.cx printed 'Alice, Bob, Charlie / unique 3', want 'ana, bo, cy / unique 3' |
| qwen3.8-27b reasoning off | femtoclaw | write-script-count-lines | 1 | not solved: data.txt was changed |
| qwen3.8-27b reasoning off | femtoclaw | write-script-filter-errors | 1 | the agent ended with exit status 1. not solved: cx errors.cx printed '2: ERROR one / 4: ERROR two / 5: ERROR three / errors: 3', want '2: ERROR disk full / 5: ERROR timeout / errors: 2' |
| qwen3.8-27b reasoning off | pi | write-script-filter-errors | 1 | not solved: cx errors.cx printed '2: [ERROR] disk full / 5: [ERROR] timeout / errors: 2', want '2: ERROR disk full / 5: ERROR timeout / errors: 2' |
| qwen3.8-27b reasoning off | femtoclaw | write-script-integer-conversion | 1 | the agent ended with exit status 1. not solved: cx usage.cx failed: error: usage.cx:10:9 function 'int64' not found in package 'main' error: usage.cx:25:5 assignment mismatch: 2 variables but 1 value  ... |
| qwen3.8-27b reasoning off | pi | write-script-integer-conversion | 1 | not solved: cx usage.cx failed: error: usage.cx:43:32 syntax error: unexpected (, expected . |
| qwen3.8-27b reasoning off | femtoclaw | write-script-overwrote-input-data | 1 | the agent ended with exit status 1. not solved: cx stock.cx failed: error: stock.cx:72:23 syntax error: unexpected : |
| qwen3.8-27b 16384 reply limit | femtoclaw | write-program-compound-assign-computed-index | 1 | the agent ended with exit status 1. not solved: rolls.txt was changed |
| qwen3.8-27b 16384 reply limit | femtoclaw | write-script-count-lines | 1 | the agent ended with exit status 1. not solved: data.txt was changed |
| qwen3.8-27b 16384 reply limit | femtoclaw | write-script-empty-and-malformed-lines | 1 | the agent ended with exit status 1. not solved: readings.cx is missing |
| qwen3.8-27b 16384 reply limit | femtoclaw | write-script-filter-errors | 1 | not solved: log.txt was changed |
| qwen3.8-27b 16384 reply limit | femtoclaw | write-script-overwrote-input-data | 1 | the agent ended with exit status 1. not solved: stock.cx is missing |

## Charts

![Tasks solved by tier, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b](models-qwen-reply-limit-error-types.conditions-pass-rate-tier.png)

![Tasks solved by category, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b](models-qwen-reply-limit-error-types.conditions-pass-rate-category.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 1 of 5](models-qwen-reply-limit-error-types.conditions-tasks-femtoclaw-1.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 2 of 5](models-qwen-reply-limit-error-types.conditions-tasks-femtoclaw-2.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 3 of 5](models-qwen-reply-limit-error-types.conditions-tasks-femtoclaw-3.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 4 of 5](models-qwen-reply-limit-error-types.conditions-tasks-femtoclaw-4.png)

![Runs per task, femtoclaw, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 5 of 5](models-qwen-reply-limit-error-types.conditions-tasks-femtoclaw-5.png)






![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 1 of 5](models-qwen-reply-limit-error-types.conditions-tasks-pi-1.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 2 of 5](models-qwen-reply-limit-error-types.conditions-tasks-pi-2.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 3 of 5](models-qwen-reply-limit-error-types.conditions-tasks-pi-3.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 4 of 5](models-qwen-reply-limit-error-types.conditions-tasks-pi-4.png)

![Runs per task, pi, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b, part 5 of 5](models-qwen-reply-limit-error-types.conditions-tasks-pi-5.png)

![Model rounds per run, mean, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b](models-qwen-reply-limit-error-types.conditions-rounds.png)

![Tokens per run, mean, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b](models-qwen-reply-limit-error-types.conditions-tokens.png)

![Wall time per run, median, claude-haiku-5-5 and qwen/qwen3.6-27b and qwen/qwen3.8-27b](models-qwen-reply-limit-error-types.conditions-time.png)

