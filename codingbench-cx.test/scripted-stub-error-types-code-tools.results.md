# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-01 07:23 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 50927 | 1808 | 12733 | 277 | 35.766 | 12.192 | 1021.452 | 1088.331 | 2.3 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 4 | 4 | 37716 | 1821 | 9430 | 278 | 0.000 | 0.000 | 41.866 | 1094.197 | 1.1 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 52519 | 2094 | 13131 | 349 | 36.884 | 13.731 | 1007.632 | 1164.327 | 2.4 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 4 | 4 | 39328 | 2107 | 9832 | 350 | 0.000 | 0.000 | 65.440 | 1082.324 | 1.1 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 53300 | 2121 | 13327 | 355 | 38.229 | 14.102 | 1083.319 | 1249.911 | 2.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 4 | 4 | 40129 | 2134 | 10034 | 356 | 0.000 | 0.000 | 46.400 | 1110.460 | 1.1 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 49603 | 1658 | 12402 | 240 | 36.457 | 10.766 | 970.395 | 1061.502 | 2.2 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 4 | 4 | 36382 | 1671 | 9097 | 241 | 0.000 | 0.000 | 51.068 | 1071.368 | 1.1 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 4 | 51532 | 2318 | 12885 | 404 | 37.729 | 14.150 | 1001.051 | 1172.724 | 2.4 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 4 | 4 | 38354 | 2331 | 9591 | 404 | 0.000 | 0.000 | 52.426 | 1099.357 | 1.1 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 4 | 4 | 52050 | 1890 | 13014 | 297 | 52.864 | 13.723 | 1028.720 | 1146.670 | 2.4 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 4 | 4 | 38805 | 1903 | 9703 | 298 | 0.000 | 0.000 | 51.079 | 1093.259 | 1.1 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 4 | 4 | 49687 | 1622 | 12423 | 230 | 36.895 | 11.015 | 965.772 | 1068.993 | 2.2 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 4 | 4 | 36476 | 1635 | 9121 | 231 | 0.000 | 0.000 | 40.936 | 1075.367 | 1.1 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 4 | 4 | 56124 | 2538 | 14032 | 459 | 34.854 | 15.279 | 1093.229 | 1337.530 | 2.6 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 4 | 4 | 42895 | 2551 | 10725 | 460 | 0.000 | 0.000 | 38.757 | 1077.830 | 1.1 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 6 | 55388 | 2727 | 13849 | 506 | 38.898 | 16.894 | 1097.336 | 1297.002 | 2.6 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 4 | 6 | 42109 | 2730 | 10528 | 504 | 0.000 | 0.000 | 38.834 | 1126.822 | 1.1 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 4 | 4 | 51265 | 1529 | 12818 | 207 | 40.264 | 11.610 | 1000.038 | 1153.624 | 2.4 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 4 | 4 | 38044 | 1542 | 9512 | 208 | 0.000 | 0.000 | 36.328 | 1142.115 | 1.1 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 5 | 54133 | 1807 | 13535 | 276 | 40.189 | 12.562 | 1076.647 | 1220.893 | 2.5 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 4 | 5 | 40856 | 1815 | 10215 | 276 | 0.000 | 0.000 | 44.172 | 1069.682 | 1.1 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49766 | 1658 | 12443 | 239 | 42.693 | 12.309 | 995.811 | 1093.206 | 2.3 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36521 | 1671 | 9132 | 240 | 0.000 | 0.000 | 39.363 | 1084.582 | 1.1 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 53303 | 2166 | 13327 | 366 | 35.640 | 14.279 | 1037.234 | 1185.354 | 2.4 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 4 | 4 | 40098 | 2179 | 10026 | 367 | 0.000 | 0.000 | 53.175 | 1125.580 | 1.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 53462 | 2164 | 13368 | 366 | 37.462 | 15.617 | 1027.464 | 1205.085 | 2.4 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 4 | 4 | 40223 | 2177 | 10057 | 367 | 0.000 | 0.000 | 42.318 | 1105.753 | 1.1 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 52248 | 2042 | 13063 | 335 | 38.300 | 13.192 | 1068.534 | 1161.367 | 2.4 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 39013 | 2055 | 9755 | 336 | 0.000 | 0.000 | 48.890 | 1135.614 | 1.1 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 55448 | 2424 | 13864 | 431 | 37.500 | 15.011 | 1102.267 | 1337.476 | 2.7 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | yes | 4 | 4 | 42277 | 2437 | 10570 | 432 | 0.000 | 0.000 | 40.478 | 1113.125 | 1.1 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 55436 | 2480 | 13860 | 445 | 52.460 | 19.920 | 2232.534 | 1424.293 | 3.9 s |  |
| write-program-guessed-language | medium | write-program | no | pi | 1 | yes | 4 | 4 | 42281 | 2493 | 10572 | 446 | 0.000 | 0.000 | 55.321 | 1099.185 | 1.1 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 55196 | 2348 | 13800 | 411 | 38.089 | 15.083 | 1091.243 | 1283.694 | 2.6 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 4 | 4 | 42038 | 2361 | 10510 | 412 | 0.000 | 0.000 | 54.736 | 1086.137 | 1.1 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 55219 | 2429 | 13806 | 432 | 45.624 | 15.534 | 1088.360 | 1281.268 | 2.6 s |  |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 4 | 4 | 42048 | 2442 | 10514 | 432 | 0.000 | 0.000 | 48.187 | 1105.106 | 1.1 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | yes | 4 | 4 | 60510 | 3094 | 15129 | 599 | 38.919 | 19.217 | 1203.977 | 1573.441 | 3.0 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 4 | 4 | 47427 | 3107 | 11858 | 600 | 0.000 | 0.000 | 46.814 | 1144.820 | 1.1 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 4 | 4 | 54758 | 2276 | 13691 | 394 | 38.771 | 15.460 | 1173.109 | 1428.371 | 2.8 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 4 | 4 | 41577 | 2289 | 10396 | 394 | 0.000 | 0.000 | 42.199 | 1079.058 | 1.1 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | yes | 4 | 4 | 61036 | 3073 | 15260 | 593 | 38.532 | 19.197 | 1194.354 | 1505.132 | 2.9 s |  |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 4 | 4 | 47863 | 3086 | 11968 | 594 | 0.000 | 0.000 | 43.554 | 1067.215 | 1.1 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |
| pi | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
summary pi: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
