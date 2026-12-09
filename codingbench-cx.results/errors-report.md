# Error events in the error type runs

This lists every error event in all 861 runs of haiku-5-5-error-types (318),
sonnet-5-5-error-types (66), qwen3-8-27b-error-types (318) and
qwen3-6-27b-error-types (159), failed or solved. The events come from the
tapes (requests, replies, tool results), pi's JSON output, and the judge's
notes. Which failed runs each event decided is in
[failures-diagnosis.md](failures-diagnosis.md).

![Error events by type](errors-report.events.png)

## By type and model

Each cell is events / runs with the event / those runs that still solved.

| category | type | haiku-5-5 | sonnet-5-5 | qwen3-8-27b | qwen3-6-27b |
|---|---|---|---|---|---|
| cx | cx-compile-error | 130 / 32 / 29 | 27 / 9 / 9 | 102 / 42 / 36 | 79 / 31 / 18 |
| cx | cx-compile-error-in-check | 38 / 15 / 15 | 4 / 2 / 2 | 7 / 3 / 2 | 2 / 2 / 2 |
| cx | cx-runtime-error | 1 / 1 / 0 | 4 / 4 / 4 | 2 / 2 / 1 | 2 / 2 / 1 |
| harness | agent-exit-status-1 | 5 / 5 / 0 | 3 / 3 / 3 | 33 / 33 / 6 | 12 / 12 / 3 |
| output-limit | cut-reply-empty | 2 / 2 / 0 | 0 / 0 / 0 | 37 / 37 / 3 | 0 / 0 / 0 |
| output-limit | cut-reply-partial | 7 / 7 / 0 | 0 / 0 / 0 | 3 / 3 / 3 | 0 / 0 / 0 |
| provider | empty-reply | 0 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 3 / 3 / 0 |
| provider | http-502 | 0 / 0 / 0 | 0 / 0 / 0 | 1 / 1 / 0 | 0 / 0 / 0 |
| tool | check-reports-fail | 79 / 68 / 66 | 26 / 21 / 17 | 13 / 11 / 6 | 25 / 13 / 6 |
| tool | file-tool-error | 6 / 5 / 5 | 0 / 0 / 0 | 9 / 7 / 7 | 3 / 3 / 3 |
| tool | malformed-tool-call | 43 / 33 / 31 | 3 / 3 / 3 | 0 / 0 / 0 | 0 / 0 / 0 |
| tool | pi-parallel-tool-race | 14 / 14 / 14 | 5 / 3 / 3 | 0 / 0 / 0 | 0 / 0 / 0 |
| tool | run_cx-non-cx-file | 2 / 2 / 1 | 0 / 0 / 0 | 1 / 1 / 0 | 0 / 0 / 0 |
| tool | unavailable-tool | 3 / 3 / 0 | 0 / 0 / 0 | 0 / 0 / 0 | 1 / 1 / 1 |

## By type and harness

Events, all four models together.

| category | type | femtoclaw | mimiclaw | pi |
|---|---|---|---|---|
| cx | cx-compile-error | 64 | 85 | 189 |
| cx | cx-compile-error-in-check | 3 | 3 | 45 |
| cx | cx-runtime-error | 1 | 3 | 5 |
| harness | agent-exit-status-1 | 25 | 28 | 0 |
| output-limit | cut-reply-empty | 15 | 11 | 13 |
| output-limit | cut-reply-partial | 4 | 4 | 2 |
| provider | empty-reply | 0 | 1 | 2 |
| provider | http-502 | 0 | 1 | 0 |
| tool | check-reports-fail | 12 | 17 | 114 |
| tool | file-tool-error | 8 | 3 | 7 |
| tool | malformed-tool-call | 0 | 0 | 46 |
| tool | pi-parallel-tool-race | 0 | 0 | 19 |
| tool | run_cx-non-cx-file | 0 | 1 | 2 |
| tool | unavailable-tool | 2 | 2 | 0 |

## What each type is, with an example

| type | what it is | example |
|---|---|---|
| provider http-502 | a reply with a 5xx status | qwen3.8 mimiclaw write-script-count-lines run 1, "Upstream error from Reka: Something wrong happened during your request! Please retry", from OpenRouter, not retried, and the port stopped |
| provider empty-reply | stop end_turn with no text and no tool call | qwen3.6 mimiclaw write-program-hello, 63 output tokens, nothing visible |
| output-limit cut-reply-empty | stop max_tokens with no text and no tool call | 37 qwen3.8 replies, each billed 4096 output tokens with content null |
| output-limit cut-reply-partial | stop max_tokens inside a tool call or text | Haiku femtoclaw write-script-overwrote-input-data, write_file with only its path |
| harness agent-exit-status-1 | the port gave up, after a failed or cut reply or at its 10 tool iteration limit | 53 port runs; 12 of them still solved, since the limit can come after the work is done |
| tool malformed-tool-call | the tool's argument check refused the call | Haiku on pi sent `edit` with `edits` as a string, 46 times; it retried correctly each time |
| tool pi-parallel-tool-race | pi ran run_cx before a write in the same reply had landed | Haiku pi write-program-primes-below-30, "Error: /spiffs/primes.cx does not exist" right after "Successfully wrote" |
| tool file-tool-error | a file tool returned an error | "edit_file: Error: old_string not found", "path must start with /spiffs/" |
| tool unavailable-tool | the ports list web_search, which the host build lacks | "Error: tool 'web_search' is not available in the host build" |
| tool run_cx-non-cx-file | run_cx given a data file as a source | "inventory.csv:1:1 no package clause" |
| tool check-reports-fail | check ran and a check failed; the normal feedback of the tool, not a fault | 143 events |
| cx | compile and runtime errors in the agents' programs, by message below | |

## CX errors by message

Numbers and quoted names are folded, so `'count'` reads `'X'`.

| events | message |
|---|---|
| 64 | cannot assign value of type 'X' to identifier 'X' of type 'X' |
| 41 | operator 'X' expects N input/s, but N input arguments were provided |
| 38 | assignment mismatch: N variables but N value |
| 25 | syntax error: unexpected { |
| 22 | function 'X' expected input argument of type 'X'; 'X' was provided |
| 22 | built-in package string is used without importing it, add import "sys/string" |
| 21 | identifier 'X' does not exist |
| 19 | syntax error: unexpected (, expected . |
| 19 | operands are not of the same type: i32 != i64 |
| 12 | 'X' has no fields |
| 12 | syntax error: unexpected str, expected name |
| 11 | invalid argument types for 'X' operator |
| 8 | function 'X' not found in package 'X' |
| 7 | CX_RUNTIME_ERROR |
| 6 | syntax error: unexpected global |
| 6 | struct 'X' not found in package 'X' |
| 6 | str.print was renamed to string.PrintLine in language version N, import "sys/string" |
| 5 | syntax error: unexpected } |
| 5 | operands are not of the same type: ident != i64 |
| 4 | str == str is not allowed, use string.EqualityByByteValue or string.EqualityByHeapPointer |
| 4 | str != str is not allowed, use string.EqualityByByteValue or string.EqualityByHeapPointer |
| 4 | operator 'X' expects to return N output/s, but N receiving argument/s were provided |
| 3 | 'X' redeclared |
| 3 | syntax error: unexpected literal, expected } or comma |
| 3 | syntax error: unexpected const |

The `'X' has no fields` and `'ident' was provided` errors include the CX
bug filed as [skycoin-cx #688](https://github.com/skycoin/skycoin-cx/issues/688).
`unexpected (, expected .` is an `i64(n)` cast, and `unexpected {` a bare
`for {`, neither of which CX has. The CX reference now says so.

## Context and compaction

Largest prompt of a run, in tokens, counting cache reads and writes. pi
is told every model has a 200000 token window.

| model | harness | mean | largest |
|---|---|---|---|
| haiku-5-5 | femtoclaw | 5535 | 7007 |
| haiku-5-5 | pi | 5188 | 18558 |
| qwen3-6-27b | femtoclaw | 4254 | 8229 |
| qwen3-6-27b | pi | 3397 | 9227 |
| qwen3-8-27b | femtoclaw | 4036 | 6030 |
| qwen3-8-27b | pi | 3017 | 5582 |
| sonnet-5-5 | femtoclaw | 6180 | 9364 |
| sonnet-5-5 | pi | 4992 | 12069 |

No request was rejected for its length and no run came near a window:
the largest prompt is 18558 tokens. Nothing was compacted. pi writes
`compaction_start` to its JSON output, and none of the 309 pi runs has
one. femtoclaw and mimiclaw have no compaction. They keep at most 20
messages of earlier sessions, and every task starts a new session, so
that limit never cut history. No request held fewer messages than the
one before it.

## Retries

pi writes `auto_retry_start` when it retries a provider error, and none
of the 309 pi runs has one. femtoclaw and mimiclaw do not retry: a failed
reply ends the run, as the 502 did. serve does not retry either.

## What the tapes cannot show

| item | why |
|---|---|
| retries or provider fallbacks inside OpenRouter | serve keeps only the final translated reply |
| which OpenRouter provider served a reply | the reply's provider field is dropped in the translation; only the 502 named Reka in its message |
| the reasoning of a qwen reply | the translation keeps text and tool calls, so a reply that spent 4096 tokens on reasoning reads as content null |
| HTTP timeouts and connection resets | detectable when they reach an agent: serve answers them with a 502 and the error text. The only 5xx on any tape is the Reka 502, so none reached an agent. One OpenRouter recovered internally would not show |
| rate limits (429) | none on any tape; the same caveat on retries applies |
| tool and sandbox timeouts | detectable, and none happened: run_cx stops a program after its time limit or output cap with "cx ran longer than" or "cx printed more than", and no tape holds either |

Recording the provider, the reasoning tokens and any retry in serve is
pending. It changes backendstore, which the open reply limit work is
editing now, so it follows that work for future runs.
