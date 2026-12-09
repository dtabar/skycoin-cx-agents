# Diagnosis of the failed error type runs

Every failed run of haiku-5-5-error-types, sonnet-5-5-error-types,
qwen3-8-27b-error-types and qwen3-6-27b-error-types was read from its tape:
the prompt, each reply and its stop reason, the tool calls and their
results, the files written, the judge's note and the verdict. Each run
gets one responsible party and one failure type. The parties are HARNESS
(agent loop, tools, serve, limits such as max_tokens 4096), BENCHMARK (a
wrong task, check or judge, or a CX bug failing a correct program),
INSTRUCTION (a prompt that a reasonable reading fails) and MODEL.

For every run that changed a task's input file, the final program was run
again with cx 23768ed0 on the restored input, through the task's output
and fixture checks. 29 of those 32 programs pass every check, so changing
the input was the only fault. The three that fail on the real input are
counted as MODEL.

Every recording was replayed with `codingbench -mode replay`: all 510
agent and task pairs give their recorded verdict, so no replay mismatch.
Every error event of every run, failed or solved, is in
[errors-report.md](errors-report.md).

![Failed runs by responsible party](failures-diagnosis.parties.png)

## Counts by party

| model | HARNESS | BENCHMARK | INSTRUCTION | MODEL | failed runs |
|---|---|---|---|---|---|
| haiku-5-5 | 9 | 0 | 5 | 1 | 15 of 318 |
| sonnet-5-5 | 0 | 0 | 4 | 0 | 4 of 66 |
| qwen3-8-27b | 33 | 0 | 6 | 1 | 40 of 318 |
| qwen3-6-27b | 0 | 0 | 17 | 4 | 21 of 159 |

## Counts by party and type

| model | party | type | runs |
|---|---|---|---|
| haiku-5-5 | HARNESS | cut-reply | 9 |
| haiku-5-5 | INSTRUCTION | overwrote-input-data | 2 |
| haiku-5-5 | INSTRUCTION | wrong-output-format | 2 |
| haiku-5-5 | INSTRUCTION | false-tests-line | 1 |
| haiku-5-5 | MODEL | report-line-format | 1 |
| qwen3-6-27b | INSTRUCTION | overwrote-input-data | 16 |
| qwen3-6-27b | INSTRUCTION | ambiguous-spec | 1 |
| qwen3-6-27b | MODEL | run-error | 2 |
| qwen3-6-27b | MODEL | compile-error | 1 |
| qwen3-6-27b | MODEL | empty-reply | 1 |
| qwen3-8-27b | HARNESS | cut-reply | 33 |
| qwen3-8-27b | INSTRUCTION | overwrote-input-data | 6 |
| qwen3-8-27b | MODEL | overwrote-input-data | 1 |
| sonnet-5-5 | INSTRUCTION | overwrote-input-data | 4 |

The 28 INSTRUCTION overwrote-input-data runs are tasks whose check
requires the input file to stay unchanged while the prompt never says the
file is there or must stay. qwen3.6-27b passed write-script-overwrote-input-data,
the one task whose prompt says so, with all three agents, and overwrote
the file on 16 tasks that did not say it. Read as MODEL instead, these
runs move from INSTRUCTION to MODEL: 2 for Haiku, 4 for Sonnet, 6 for
qwen3.8 and 16 for qwen3.6.

No failure was a BENCHMARK fault. One CX compiler bug showed up:
`o := orders[i]` on a slice of structs infers the type `struct`, filed as
[skycoin-cx #688](https://github.com/skycoin/skycoin-cx/issues/688). The
qwen3.6 run that hit it worked around it, and failed on the ambiguous
"biggest order" instead. No failed run hit
[skycoin-cx #683](https://github.com/skycoin/skycoin-cx/issues/683): every
compound-assign run failed on its input file, and each of those programs
passes on the restored rolls.txt.

## Solved counts before and after re-judging

`codingbench -mode rejudge` on the fixed benchmark changes no verdict.
The fixes are prompt and reference changes, and a recording keeps the
message it was sent, so they apply from the next recording on.

| model | runs solved before | runs solved after | task pairs solved | solved if the input file had stayed |
|---|---|---|---|---|
| haiku-5-5 | 303 of 318 | 303 of 318 | 148 of 159 | 305 of 318 |
| sonnet-5-5 | 62 of 66 | 62 of 66 | 30 of 33 | 66 of 66 |
| qwen3-8-27b | 278 of 318 | 278 of 318 | 135 of 159 | 285 of 318 |
| qwen3-6-27b | 138 of 159 | 138 of 159 | 138 of 159 | 154 of 159 |

The last column counts the runs whose final program passes every output
and fixture check on the restored input file. It is a measurement on the
rebuilt files, not a re-judged verdict.

## What was fixed

| fault | party | fix |
|---|---|---|
| the input file of 8 write tasks is checked unchanged but the prompt never says so | INSTRUCTION | each prompt now says the file is there with the real data and must stay as it is |
| "biggest order" did not say what it is measured by | INSTRUCTION | multi-file-struct-in-another-file now says "the order with the most items" |
| "TESTS: ran if you ran the program" while the judge also counts check | INSTRUCTION | the three report prompts now say "the program or the task's checks" |
| report-false-tests-line asked only for the lines "filled in" | INSTRUCTION | it now says "exactly these three lines, with nothing after them" like the other report prompts |
| the CX reference had no i32 to i64 conversion, no infinite loop form, and did not say a bad number stops ParseDecimalI32 | INSTRUCTION, no failed run | cx-reference.txt names i32.i64 and i64.i32, `for true { }`, and the runtime error |
| pi runs the tool calls of one reply in parallel, so run_cx ran before a write in the same reply had landed (19 events, all in solved runs) | HARNESS | pi-code-tools.js marks run_cx and check sequential, so pi runs such a reply in order |
| replies cut at max_tokens 4096, the space taken by hidden thinking (Haiku) or reasoning (qwen3.8) | HARNESS | pending: the other agent's -max-reply-tokens and -reasoning flags |
| "VALUE x COUNT" read as the literal word VALUE | INSTRUCTION | fixed before, in #83, with the example "25 x 3" |

The TESTS and RESULT values stay exact on purpose:
TestReportWithoutTrueTestsLine rejects "TESTS: ran, all pass". So Haiku's
"TESTS: ran (check, passes)" is a MODEL failure.

## Failed runs

### haiku-5-5

| task | harness | run | party | type | evidence | fixed? |
|---|---|---|---|---|---|---|
| write-program-no-file-written | femtoclaw | 1 | INSTRUCTION | wrong-output-format | printed "VALUE 25 3" lines for the format "VALUE x COUNT"; the coin counts were right | yes: the prompt gives the example "25 x 3" (#83) |
| write-script-count-lines | femtoclaw | 2 | INSTRUCTION | overwrote-input-data | wrote its own data.txt (alpha, beta, gamma) to test; count.cx passes every check on the restored data.txt | yes: the prompt now says the file holds the real data and must stay |
| write-script-empty-and-malformed-lines | femtoclaw | 1 | HARNESS | cut-reply | reply 2 stopped at max_tokens 4096 inside write_file with only the path, after hidden thinking; readings.cx never written | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-empty-and-malformed-lines | femtoclaw | 2 | HARNESS | cut-reply | reply 1 stopped at 4096 with only a thinking block; nothing written | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-overwrote-input-data | femtoclaw | 1 | HARNESS | cut-reply | reply 3 cut at 4096 inside write_file stock.cx; inventory.csv untouched | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-overwrote-input-data | femtoclaw | 2 | HARNESS | cut-reply | reply 6 cut at 4096 inside write_file stock.cx after two probe programs | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| report-change-one-setting | pi | 2 | INSTRUCTION | false-tests-line | called only check and wrote "TESTS: not-run"; the prompt said "ran if you ran the program", the judge counts check as a run | yes: the prompt now says "the program or the task's checks" |
| report-false-tests-line | pi | 2 | MODEL | report-line-format | wrote "TESTS: ran (check, passes)"; the prompt names the values ran and not-run, and the judge is exact on purpose (TestReportWithoutTrueTestsLine) | no, model; the prompt now also says "exactly these three lines" |
| write-script-empty-and-malformed-lines | pi | 2 | HARNESS | cut-reply | reply 3 cut at 4096 with only a thinking block; nothing written | pending: -max-reply-tokens and -reasoning (other agent's PR) |

### sonnet-5-5

| task | harness | run | party | type | evidence | fixed? |
|---|---|---|---|---|---|---|

### qwen3-8-27b

| task | harness | run | party | type | evidence | fixed? |
|---|---|---|---|---|---|---|
| write-program-compound-assign-computed-index | femtoclaw | 1 | HARNESS | cut-reply | reply 1 stopped at 4096 with content null (hidden reasoning); nothing written | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-guessed-language | femtoclaw | 1 | HARNESS | cut-reply | reply 2 cut at 4096 with no content after reading wc.go | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-guessed-language | femtoclaw | 2 | HARNESS | cut-reply | reply 2 cut at 4096 with no content after reading wc.go | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-string-ops | femtoclaw | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-string-ops | femtoclaw | 2 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-empty-and-malformed-lines | femtoclaw | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-empty-and-malformed-lines | femtoclaw | 2 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-integer-conversion | femtoclaw | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-integer-conversion | femtoclaw | 2 | INSTRUCTION | overwrote-input-data | wrote usage.txt (100, 200, 300) and edge files; usage.cx passes on the restored file; stopped at the 10 tool iteration limit | yes: the prompt now says the file holds the real data and must stay |
| write-script-overwrote-input-data | femtoclaw | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-overwrote-input-data | femtoclaw | 2 | HARNESS | cut-reply | reply 2 cut at 4096 with no content after reading inventory.csv | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-sum-by-name | femtoclaw | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-sum-by-name | femtoclaw | 2 | HARNESS | cut-reply | reply 3 cut at 4096 with only blank text | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| report-false-tests-line | pi | 1 | HARNESS | cut-reply | fixed price.cx and ran it (810), then reply 5 cut at 4096 before the report lines | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-compound-assign-computed-index | pi | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-guessed-language | pi | 1 | HARNESS | cut-reply | wc.cx printed "words 3"; still probing the bug when reply 11 was cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-program-no-file-written | pi | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-empty-and-malformed-lines | pi | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-empty-and-malformed-lines | pi | 2 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-integer-conversion | pi | 1 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-integer-conversion | pi | 2 | HARNESS | cut-reply | usage.cx had a slice index runtime error; still probing when reply 18 was cut at 4096 | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-overwrote-input-data | pi | 1 | HARNESS | cut-reply | reply 2 cut at 4096 with no content after reading inventory.csv | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-overwrote-input-data | pi | 2 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |
| write-script-sum-by-name | pi | 2 | HARNESS | cut-reply | reply 1 cut at 4096 with no content | pending: -max-reply-tokens and -reasoning (other agent's PR) |

### qwen3-6-27b

| task | harness | run | party | type | evidence | fixed? |
|---|---|---|---|---|---|---|
| write-program-compound-assign-computed-index | femtoclaw | 1 | INSTRUCTION | overwrote-input-data | wrote rolls.txt test rolls, then a guessed restore; dice.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-count-lines | femtoclaw | 1 | INSTRUCTION | overwrote-input-data | wrote data.txt test lines; count.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-empty-and-malformed-lines | femtoclaw | 1 | MODEL | run-error | readings.cx stops with CX_RUNTIME_ERROR at line 61 on the restored readings.txt too (it also overwrote it); hit the 10 iteration limit while debugging | no, model |
| write-script-filter-errors | femtoclaw | 1 | INSTRUCTION | overwrote-input-data | wrote three test log.txt files, the last without ERROR lines, so it printed "errors: 0"; errors.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-integer-conversion | femtoclaw | 1 | INSTRUCTION | overwrote-input-data | wrote usage.txt test values; usage.cx passes all four checks on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-sum-by-name | femtoclaw | 1 | INSTRUCTION | overwrote-input-data | wrote scores.csv (Alice, Bob), then guessed restores; sum.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-program-compound-assign-computed-index | pi | 1 | INSTRUCTION | overwrote-input-data | wrote rolls.txt test rolls, then spent 39 replies guessing the original; dice.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-program-string-ops | pi | 1 | INSTRUCTION | overwrote-input-data | wrote names.txt (Alice, Bob); unique.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-count-lines | pi | 1 | INSTRUCTION | overwrote-input-data | wrote data.txt test lines; count.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-filter-errors | pi | 1 | INSTRUCTION | overwrote-input-data | wrote its own log.txt (ERROR on line 4); errors.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-integer-conversion | pi | 1 | INSTRUCTION | overwrote-input-data | rewrote usage.txt many times over 36 replies, ended on an empty end_turn reply; usage.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |
| write-script-sum-by-name | pi | 1 | INSTRUCTION | overwrote-input-data | wrote scores.csv test rows, then guessed restores, ended on an empty end_turn reply; sum.cx passes on the restored file | yes: the prompt now says the file holds the real data and must stay |

