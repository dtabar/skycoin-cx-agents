# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-01 07:20 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 34528 | 1298 | 8633 | 193 | 26.477 | 8.573 | 687.615 | 779.369 | 1.7 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 24780 | 1308 | 6196 | 194 | 0.000 | 0.000 | 25.874 | 969.323 | 0.9 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 35576 | 1536 | 8895 | 253 | 43.884 | 16.671 | 900.415 | 1070.858 | 2.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 3 | 2 | 25838 | 1546 | 6461 | 253 | 0.000 | 0.000 | 39.953 | 802.118 | 0.8 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 36158 | 1582 | 9041 | 264 | 29.322 | 9.683 | 710.222 | 853.791 | 1.8 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 3 | 2 | 26430 | 1592 | 6608 | 264 | 0.000 | 0.000 | 34.209 | 843.314 | 0.8 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 33605 | 1140 | 8403 | 154 | 27.966 | 8.352 | 730.643 | 797.522 | 1.7 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 23852 | 1150 | 5964 | 155 | 0.000 | 0.000 | 33.466 | 830.714 | 0.8 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 34590 | 1256 | 8648 | 183 | 25.426 | 8.175 | 673.135 | 811.346 | 1.7 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 3 | 2 | 24864 | 1266 | 6217 | 183 | 0.000 | 0.000 | 40.742 | 843.885 | 0.8 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 3 | 2 | 35145 | 1231 | 8787 | 176 | 30.554 | 9.225 | 680.007 | 831.399 | 1.7 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 3 | 2 | 25376 | 1241 | 6346 | 177 | 0.000 | 0.000 | 48.732 | 787.067 | 0.8 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 3 | 2 | 33626 | 1093 | 8408 | 142 | 26.062 | 7.485 | 647.815 | 757.166 | 1.6 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 3 | 2 | 23878 | 1103 | 5970 | 143 | 0.000 | 0.000 | 44.192 | 845.492 | 0.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 3 | 2 | 37813 | 1814 | 9455 | 322 | 26.203 | 11.045 | 740.874 | 959.373 | 1.9 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 3 | 2 | 28048 | 1824 | 7013 | 323 | 0.000 | 0.000 | 19.082 | 814.125 | 0.8 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 37154 | 2049 | 9290 | 381 | 26.577 | 12.928 | 743.162 | 909.629 | 1.8 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 3 | 4 | 27350 | 2047 | 6839 | 378 | 0.000 | 0.000 | 30.975 | 809.242 | 0.8 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 3 | 2 | 34905 | 1142 | 8728 | 154 | 26.234 | 8.739 | 670.935 | 822.747 | 1.7 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 3 | 2 | 25152 | 1153 | 6289 | 155 | 0.000 | 0.000 | 23.781 | 828.568 | 0.8 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 3 | 3 | 36715 | 1398 | 9180 | 218 | 25.657 | 9.109 | 728.823 | 866.750 | 1.8 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 3 | 3 | 26917 | 1404 | 6730 | 218 | 0.000 | 0.000 | 32.297 | 799.049 | 0.8 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 2 | 33732 | 1190 | 8434 | 166 | 26.109 | 11.023 | 647.992 | 748.425 | 1.6 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 3 | 2 | 23963 | 1200 | 5992 | 167 | 0.000 | 0.000 | 44.667 | 831.913 | 0.8 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 2 | 36114 | 1591 | 9029 | 266 | 26.653 | 10.635 | 780.754 | 881.056 | 1.9 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 3 | 2 | 26365 | 1601 | 6592 | 267 | 0.000 | 0.000 | 31.157 | 816.404 | 0.8 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 2 | 36246 | 1649 | 9063 | 281 | 27.361 | 10.556 | 695.554 | 877.764 | 1.8 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 3 | 2 | 26476 | 1659 | 6620 | 282 | 0.000 | 0.000 | 39.457 | 819.897 | 0.8 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 2 | 35390 | 1518 | 8848 | 248 | 25.680 | 9.898 | 708.758 | 816.303 | 1.7 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 3 | 2 | 25626 | 1528 | 6408 | 249 | 0.000 | 0.000 | 29.519 | 854.367 | 0.8 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 37619 | 1893 | 9406 | 342 | 26.149 | 12.074 | 739.955 | 949.607 | 1.9 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | yes | 3 | 2 | 27891 | 1903 | 6974 | 342 | 0.000 | 0.000 | 35.785 | 802.161 | 0.8 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 37582 | 1894 | 9396 | 342 | 27.798 | 12.070 | 746.180 | 927.586 | 1.9 s |  |
| write-program-guessed-language | medium | write-program | no | pi | 1 | yes | 3 | 2 | 27858 | 1904 | 6966 | 343 | 0.000 | 0.000 | 47.217 | 796.479 | 0.8 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 37434 | 1728 | 9359 | 300 | 28.084 | 10.766 | 708.079 | 921.950 | 1.8 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 3 | 2 | 27718 | 1738 | 6930 | 301 | 0.000 | 0.000 | 43.982 | 821.269 | 0.8 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 37442 | 1917 | 9362 | 348 | 26.071 | 11.538 | 733.586 | 944.134 | 1.9 s |  |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 3 | 2 | 27714 | 1927 | 6930 | 348 | 0.000 | 0.000 | 24.562 | 824.616 | 0.8 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | yes | 3 | 2 | 41090 | 2577 | 10274 | 513 | 27.332 | 18.371 | 813.394 | 1089.006 | 2.1 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 3 | 2 | 31406 | 2586 | 7853 | 513 | 0.000 | 0.000 | 47.457 | 813.981 | 0.8 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 3 | 2 | 37173 | 1760 | 9294 | 309 | 27.401 | 11.224 | 724.923 | 883.134 | 1.8 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 3 | 2 | 27440 | 1770 | 6861 | 309 | 0.000 | 0.000 | 33.107 | 817.040 | 0.8 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | yes | 3 | 2 | 41482 | 2550 | 10372 | 506 | 34.845 | 15.061 | 828.117 | 1129.079 | 2.2 s |  |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 3 | 2 | 31753 | 2559 | 7939 | 507 | 0.000 | 0.000 | 38.843 | 799.701 | 0.8 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |
| pi | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
summary pi: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
