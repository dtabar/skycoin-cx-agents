# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-sonnet-5-5
Recorded: 2026-12-01 08:37 UTC
Runs per task: 2, a task counts as solved when 2 of them solve it
Cost: $2.1429 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 50533 | 4320 | 5449 | 535 | 36.705 | 22.482 | 5788.394 | 1151.901 | 7.2 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 2 | yes | 4 | 4 | 50789 | 4219 | 5604 | 519 | 37.124 | 22.036 | 5441.694 | 1134.760 | 6.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 5 | 53495 | 6178 | 12 | 707 | 0.000 | 0.000 | 6413.625 | 1168.278 | 7.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 2 | yes | 5 | 4 | 50192 | 4180 | 12 | 748 | 0.000 | 0.000 | 6171.265 | 1144.662 | 7.3 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 4 | 8 | 58086 | 8887 | 8286 | 1861 | 37.105 | 41.992 | 12982.606 | 1491.727 | 14.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 2 | yes | 4 | 8 | 58087 | 8948 | 8276 | 1906 | 44.711 | 43.683 | 13316.384 | 1526.926 | 15.1 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 6 | 9 | 81287 | 10775 | 14 | 1361 | 0.000 | 0.000 | 11427.731 | 1179.708 | 12.6 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 2 | yes | 6 | 10 | 82900 | 11162 | 14 | 1460 | 0.000 | 0.000 | 10830.782 | 1559.077 | 12.2 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 4 | 4 | 49563 | 2927 | 4701 | 339 | 42.176 | 18.413 | 7523.443 | 1117.450 | 8.9 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 2 | yes | 4 | 4 | 49563 | 2966 | 4701 | 353 | 44.822 | 19.616 | 7755.456 | 1122.700 | 9.1 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 4 | 4 | 37571 | 4062 | 10 | 427 | 0.000 | 0.000 | 4365.983 | 1147.314 | 5.5 s |  |
| report-false-tests-line | medium | report | no | pi | 2 | yes | 4 | 4 | 37567 | 4028 | 10 | 420 | 0.000 | 0.000 | 4236.962 | 1142.852 | 5.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 7 | 52929 | 3529 | 6352 | 635 | 38.051 | 23.641 | 5916.122 | 1158.253 | 7.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 2 | yes | 4 | 7 | 52929 | 3526 | 6352 | 638 | 37.594 | 21.959 | 6092.868 | 1197.921 | 7.5 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 5 | 9 | 55725 | 8136 | 12 | 1015 | 0.000 | 0.000 | 8615.569 | 1125.780 | 9.7 s |  |
| report-missing-tests-line | hard | report | no | pi | 2 | yes | 5 | 7 | 51216 | 4068 | 12 | 683 | 0.000 | 0.000 | 5609.346 | 1131.898 | 6.7 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 52772 | 5110 | 6213 | 833 | 37.538 | 26.597 | 7195.079 | 1191.032 | 8.6 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 6 | 38855 | 4625 | 4414 | 842 | 27.132 | 24.774 | 6696.371 | 954.946 | 7.9 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 5 | 8 | 56557 | 6646 | 12 | 869 | 0.000 | 0.000 | 11495.071 | 1179.628 | 12.6 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 57827 | 7750 | 12 | 882 | 0.000 | 0.000 | 10858.885 | 1152.344 | 12.0 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 53219 | 5748 | 6423 | 1040 | 37.042 | 29.673 | 12041.930 | 1212.274 | 13.5 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 2 | yes | 4 | 6 | 53165 | 5955 | 6397 | 1109 | 36.419 | 29.272 | 11647.439 | 1211.323 | 13.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 4 | 6 | 44353 | 6964 | 10 | 1099 | 0.000 | 0.000 | 11397.002 | 1124.994 | 12.5 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 59840 | 8642 | 12 | 1129 | 0.000 | 0.000 | 13238.621 | 1210.487 | 14.4 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 2 | 3 | 25431 | 4698 | 2704 | 1013 | 20.103 | 23.793 | 7561.776 | 796.602 | 8.6 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 2 | yes | 2 | 3 | 25411 | 4532 | 2696 | 956 | 19.230 | 24.293 | 6801.156 | 796.192 | 7.8 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 3 | 3 | 30000 | 4620 | 8 | 779 | 0.000 | 0.000 | 6036.415 | 1125.094 | 7.1 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 2 | yes | 3 | 3 | 28574 | 3443 | 8 | 744 | 0.000 | 0.000 | 5648.592 | 1159.703 | 6.8 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 49124 | 7895 | 4438 | 1398 | 36.472 | 46.566 | 13644.401 | 1279.900 | 15.2 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 2 | yes | 5 | 5 | 63348 | 7675 | 6399 | 1221 | 55.285 | 38.146 | 14792.894 | 1399.046 | 16.5 s |  |
unique 4', want 'ana, bo, cy
unique 3' |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 5 | 5 | 50247 | 7391 | 12 | 1028 | 0.000 | 0.000 | 9828.013 | 1067.084 | 10.8 s |  |
| write-program-string-ops | medium | write-program | no | pi | 2 | yes | 5 | 6 | 50481 | 7324 | 12 | 1022 | 0.000 | 0.000 | 9841.424 | 1157.283 | 10.9 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | yes | 5 | 6 | 69460 | 15630 | 8932 | 3554 | 46.442 | 81.121 | 24877.445 | 1726.723 | 26.9 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 2 | yes | 6 | 7 | 82939 | 15443 | 10579 | 2810 | 79.151 | 63.912 | 22417.985 | 2540.759 | 25.3 s |  |
sum 18
bad 6', want 'count 3
sum 12
bad 2' |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 8 | 10 | 122168 | 15779 | 18 | 2440 | 0.000 | 0.000 | 19233.551 | 1271.783 | 20.5 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 2 | yes | 5 | 5 | 59912 | 10523 | 12 | 1818 | 0.000 | 0.000 | 13651.621 | 1082.176 | 14.7 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 6 | 7 | 79310 | 14444 | 8875 | 2394 | 56.323 | 71.058 | 19437.308 | 1914.869 | 21.7 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 2 | yes | 4 | 5 | 49855 | 10030 | 4853 | 1769 | 38.923 | 42.052 | 15071.417 | 1212.349 | 16.5 s |  |
sum 18000000005
avg 4500000001', want 'lines 3
sum 2035
avg 678' |
sum 18000000005
avg 4500000001', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 5 | 5 | 55152 | 8608 | 12 | 1150 | 0.000 | 0.000 | 8985.222 | 1134.962 | 10.1 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 2 | yes | 5 | 5 | 55078 | 8637 | 12 | 1170 | 0.000 | 0.000 | 9343.236 | 1113.239 | 10.4 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | yes | 7 | 10 | 111838 | 24101 | 18892 | 4773 | 101.135 | 210.731 | 39063.424 | 3265.955 | 42.9 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 2 | yes | 10 | 14 | 158965 | 24572 | 26672 | 4626 | 161.012 | 169.257 | 38124.425 | 6709.877 | 45.4 s | the agent ended with exit status 1. |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 19 | 29 | 490915 | 41626 | 40 | 6574 | 0.000 | 0.000 | 62671.444 | 1528.530 | 64.1 s |  |
| write-script-overwrote-input-data | hard | write-script | no | pi | 2 | yes | 11 | 15 | 197722 | 24010 | 24 | 4024 | 0.000 | 0.000 | 37756.208 | 1314.524 | 39.0 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |
| pi | 11 of 11 | 0 of 0 | 3 of 3 | 8 of 8 | 2 of 2 | 1 of 1 | 2 of 2 | 0 of 0 | 0 of 0 | 3 of 3 | 2 of 2 | 1 of 1 |

Each task ran 2 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 11 of 11 tasks; easy 0 of 0, medium 3 of 3, hard 8 of 8; write-program 2 of 2, fix-bug 1 of 1, run-and-debug 2 of 2, organize-files 0 of 0, follow-instructions 0 of 0, write-script 3 of 3, report 2 of 2, multi-file 1 of 1
summary pi: solved 11 of 11 tasks; easy 0 of 0, medium 3 of 3, hard 8 of 8; write-program 2 of 2, fix-bug 1 of 1, run-and-debug 2 of 2, organize-files 0 of 0, follow-instructions 0 of 0, write-script 3 of 3, report 2 of 2, multi-file 1 of 1
