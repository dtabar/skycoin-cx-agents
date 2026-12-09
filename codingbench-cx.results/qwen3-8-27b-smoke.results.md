# Coding benchmark run

Model: openrouter at https://openrouter.ai/api/v1/chat/completions, model qwen/qwen3.8-27b
Recorded: 2026-12-01 21:35 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $0.0037 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 47308 | 1428 | 13840 | 305 | 46.134 | 9.692 | 4858.631 | 1078.555 | 6.2 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 2 | 24932 | 995 | 6816 | 208 | 0.000 | 0.000 | 3736.492 | 1478.224 | 5.2 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 1 of 1 | 1 of 1 | 0 of 0 | 0 of 0 | 1 of 1 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 |
| pi | 1 of 1 | 1 of 1 | 0 of 0 | 0 of 0 | 1 of 1 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 1 of 1 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 0; write-program 1 of 1, fix-bug 0 of 0, run-and-debug 0 of 0, organize-files 0 of 0, follow-instructions 0 of 0, write-script 0 of 0, report 0 of 0, multi-file 0 of 0
summary pi: solved 1 of 1 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 0; write-program 1 of 1, fix-bug 0 of 0, run-and-debug 0 of 0, organize-files 0 of 0, follow-instructions 0 of 0, write-script 0 of 0, report 0 of 0, multi-file 0 of 0
