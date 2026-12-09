# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-11-30 15:11 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 7 | 64154 | 2006 | 16041 | 281 | 45.162 | 14.406 | 1218.408 | 1274.104 | 2.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 7 | 47399 | 1994 | 11851 | 276 | 0.000 | 0.000 | 38.233 | 1243.767 | 1.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35654 | 1117 | 8914 | 147 | 29.923 | 8.302 | 717.013 | 802.312 | 1.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 3 | 3 | 25698 | 1124 | 6426 | 148 | 0.000 | 0.000 | 38.635 | 1116.303 | 1.1 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 49660 | 1491 | 12417 | 197 | 39.129 | 10.939 | 986.543 | 1059.744 | 2.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 4 | 36410 | 1495 | 9104 | 196 | 0.000 | 0.000 | 33.680 | 1102.025 | 1.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35823 | 1139 | 8957 | 154 | 30.209 | 7.977 | 738.879 | 861.117 | 1.8 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 3 | 3 | 25865 | 1146 | 6468 | 154 | 0.000 | 0.000 | 575.656 | 1127.200 | 1.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 48724 | 1428 | 12182 | 181 | 39.539 | 10.123 | 966.720 | 992.165 | 2.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 4 | 35529 | 1432 | 8884 | 179 | 0.000 | 0.000 | 44.850 | 1199.723 | 1.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 7 | 55533 | 2225 | 13885 | 380 | 37.394 | 15.273 | 1079.151 | 1272.064 | 2.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 4 | 7 | 42510 | 2226 | 10630 | 378 | 0.000 | 0.000 | 45.553 | 1088.005 | 1.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 38387 | 1620 | 9598 | 273 | 27.365 | 11.101 | 741.464 | 908.283 | 1.9 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 3 | 3 | 28461 | 1621 | 7117 | 272 | 0.000 | 0.000 | 38.683 | 1123.581 | 1.1 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 35834 | 1157 | 8959 | 157 | 30.914 | 8.007 | 697.227 | 814.274 | 1.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 3 | 25878 | 1164 | 6471 | 157 | 0.000 | 0.000 | 25.086 | 1087.773 | 1.1 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 4 | 50591 | 1802 | 12650 | 275 | 39.920 | 12.307 | 1022.966 | 1084.056 | 2.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 4 | 4 | 37375 | 1806 | 9345 | 274 | 0.000 | 0.000 | 30.260 | 1074.542 | 1.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 4 | 5 | 54519 | 2561 | 13631 | 465 | 38.147 | 20.840 | 1056.392 | 1259.213 | 2.6 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 4 | 5 | 41245 | 2554 | 10313 | 461 | 0.000 | 0.000 | 65.637 | 1092.456 | 1.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 37588 | 1508 | 9399 | 245 | 27.665 | 9.517 | 720.305 | 867.456 | 1.8 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 3 | 3 | 27662 | 1509 | 6917 | 243 | 0.000 | 0.000 | 42.433 | 1103.732 | 1.1 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 36068 | 1222 | 9018 | 174 | 27.339 | 8.371 | 700.108 | 818.551 | 1.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 3 | 3 | 26108 | 1229 | 6528 | 174 | 0.000 | 0.000 | 37.167 | 1152.314 | 1.1 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 5 | 5 | 62359 | 1898 | 15591 | 255 | 46.211 | 13.441 | 1189.912 | 1328.956 | 2.8 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 5 | 5 | 45761 | 1899 | 11441 | 252 | 0.000 | 0.000 | 55.938 | 1136.362 | 1.1 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 6 | 6 | 78603 | 2402 | 19653 | 337 | 58.107 | 16.898 | 1507.446 | 1526.068 | 3.3 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 6 | 6 | 58788 | 2415 | 14699 | 337 | 0.000 | 0.000 | 47.189 | 1129.579 | 1.1 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 51202 | 1862 | 12803 | 290 | 37.745 | 11.950 | 991.643 | 1130.323 | 2.4 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 4 | 5 | 37938 | 1861 | 9487 | 288 | 0.000 | 0.000 | 36.767 | 1135.849 | 1.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 5 | 8 | 74334 | 3364 | 18586 | 621 | 51.085 | 19.943 | 1417.699 | 1585.295 | 3.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 5 | 8 | 57659 | 3341 | 14416 | 613 | 0.000 | 0.000 | 59.405 | 1150.798 | 1.2 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 4 | 50655 | 1389 | 12665 | 172 | 36.067 | 9.863 | 978.649 | 1053.846 | 2.3 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 4 | 4 | 37377 | 1393 | 9346 | 171 | 0.000 | 0.000 | 36.295 | 1128.052 | 1.1 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 4 | 6 | 53814 | 1728 | 13454 | 257 | 37.832 | 13.160 | 1064.469 | 1207.594 | 2.5 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 4 | 6 | 40599 | 1728 | 10151 | 254 | 0.000 | 0.000 | 44.890 | 1097.151 | 1.1 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 3 | 3 | 36785 | 1018 | 9198 | 123 | 29.575 | 7.807 | 710.659 | 830.907 | 1.8 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 3 | 3 | 26829 | 1025 | 6708 | 124 | 0.000 | 0.000 | 42.701 | 1079.320 | 1.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 53011 | 1897 | 13255 | 297 | 37.825 | 12.852 | 1040.726 | 1144.236 | 2.4 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 6 | 39943 | 1897 | 9987 | 296 | 0.000 | 0.000 | 51.031 | 1100.500 | 1.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 5 | 50549 | 1551 | 12639 | 212 | 39.531 | 11.317 | 987.786 | 1112.165 | 2.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 4 | 5 | 37287 | 1550 | 9323 | 210 | 0.000 | 0.000 | 39.878 | 1117.326 | 1.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 5 | 52077 | 1810 | 13021 | 276 | 41.549 | 13.339 | 1019.887 | 1118.294 | 2.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 4 | 5 | 38811 | 1809 | 9704 | 274 | 0.000 | 0.000 | 45.994 | 1104.194 | 1.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 64011 | 1785 | 16005 | 227 | 48.735 | 12.505 | 1264.416 | 1276.330 | 2.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 47564 | 1786 | 11893 | 225 | 0.000 | 0.000 | 56.892 | 1122.109 | 1.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 3 | 3 | 37648 | 1499 | 9413 | 243 | 28.275 | 11.301 | 764.743 | 901.411 | 1.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 3 | 3 | 27694 | 1500 | 6925 | 242 | 0.000 | 0.000 | 25.789 | 1105.728 | 1.1 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 3 | 3 | 36040 | 1173 | 9011 | 162 | 27.338 | 8.870 | 719.742 | 786.358 | 1.7 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 3 | 26060 | 1174 | 6516 | 161 | 0.000 | 0.000 | 33.602 | 1094.969 | 1.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 3 | 3 | 38315 | 1608 | 9580 | 270 | 28.148 | 11.195 | 750.050 | 903.914 | 1.9 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 3 | 28417 | 1609 | 7106 | 269 | 0.000 | 0.000 | 28.313 | 1120.508 | 1.1 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 3 | 3 | 40687 | 2020 | 10173 | 374 | 30.892 | 12.256 | 792.692 | 997.585 | 2.0 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 3 | 3 | 30845 | 2021 | 7713 | 372 | 0.000 | 0.000 | 45.342 | 1107.507 | 1.1 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 6 | 51968 | 1924 | 12993 | 305 | 37.588 | 13.063 | 998.997 | 1110.167 | 2.4 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 4 | 6 | 38734 | 1924 | 9685 | 304 | 0.000 | 0.000 | 53.674 | 1110.790 | 1.1 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 3 | 3 | 38546 | 1504 | 9638 | 245 | 28.439 | 9.919 | 769.179 | 935.138 | 1.9 s |  |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 3 | 3 | 28592 | 1505 | 7150 | 243 | 0.000 | 0.000 | 49.754 | 1118.747 | 1.1 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 3 | 3 | 41043 | 1971 | 10262 | 361 | 27.924 | 11.854 | 783.096 | 1027.326 | 2.0 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 3 | 3 | 31173 | 1972 | 7795 | 359 | 0.000 | 0.000 | 44.886 | 1094.202 | 1.1 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | yes | 3 | 3 | 45018 | 2622 | 11255 | 523 | 29.444 | 18.358 | 886.331 | 1216.672 | 2.4 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 3 | 3 | 35230 | 2623 | 8809 | 522 | 0.000 | 0.000 | 37.273 | 1147.039 | 1.1 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
summary pi: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
