# Coding benchmark run

Model: openrouter at https://openrouter.ai/api/v1/chat/completions, model qwen/qwen3.8-27b
Recorded: 2026-12-02 03:24 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $1.1295 from the usage of the replies
Stopped after write-script-overwrote-input-data pi run 1: the cost of $1.1295 passed -max-cost-usd 1.1

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 6 | 62098 | 2249 | 18584 | 477 | 212.946 | 59.812 | 11648.890 | 4424.543 | 17.4 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 6 | 7 | 55640 | 2348 | 14936 | 454 | 0.000 | 0.000 | 4064.888 | 5175.771 | 9.2 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 62806 | 2255 | 18802 | 571 | 83.650 | 23.539 | 5793.843 | 1502.667 | 7.8 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 6 | 5 | 57969 | 2778 | 15934 | 1004 | 0.000 | 0.000 | 7319.954 | 1427.184 | 8.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47331 | 1343 | 14272 | 231 | 59.038 | 17.661 | 3854.686 | 1866.261 | 6.0 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34018 | 1440 | 9487 | 237 | 0.000 | 0.000 | 4636.583 | 2772.316 | 7.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 48717 | 1619 | 14353 | 376 | 181.296 | 32.263 | 8716.160 | 4757.588 | 14.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 35186 | 1487 | 9888 | 279 | 0.000 | 0.000 | 5019.208 | 1691.028 | 6.7 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 50380 | 2487 | 15143 | 2748 | 59.962 | 23.205 | 23509.133 | 1435.615 | 25.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 6 | 5 | 60157 | 3174 | 17215 | 1553 | 0.000 | 0.000 | 7826.582 | 2200.871 | 10.0 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 48084 | 1544 | 14454 | 239 | 63.897 | 22.767 | 6169.467 | 2679.730 | 9.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 5 | 4 | 44112 | 1732 | 11906 | 286 | 0.000 | 0.000 | 3855.187 | 6583.910 | 10.4 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 5 | 5 | 66030 | 2681 | 20272 | 765 | 222.596 | 67.225 | 8238.325 | 4638.755 | 13.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 4 | 48272 | 2376 | 13569 | 625 | 0.000 | 0.000 | 5453.989 | 3144.478 | 8.6 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 61261 | 2111 | 18329 | 399 | 58.882 | 16.098 | 5470.699 | 1593.882 | 7.4 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34774 | 1700 | 9437 | 361 | 0.000 | 0.000 | 6082.543 | 1319.184 | 7.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47983 | 1668 | 14469 | 352 | 42.523 | 17.100 | 17101.538 | 1185.443 | 18.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34501 | 1501 | 9491 | 312 | 0.000 | 0.000 | 4093.424 | 2586.769 | 6.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 5 | 6 | 68383 | 3709 | 20130 | 1746 | 67.201 | 30.135 | 17839.515 | 1691.772 | 19.9 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 6 | 8 | 66498 | 3837 | 18904 | 1513 | 0.000 | 0.000 | 13064.452 | 1604.112 | 14.6 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 6 | 5 | 77839 | 3088 | 22941 | 2111 | 69.254 | 21.070 | 14819.843 | 1784.732 | 16.9 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 12 | 12 | 136870 | 6003 | 37189 | 4310 | 0.000 | 0.000 | 51366.289 | 2546.417 | 53.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 48360 | 1487 | 14644 | 296 | 51.583 | 22.157 | 4089.716 | 1236.029 | 5.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 4 | 3 | 34886 | 1418 | 9678 | 237 | 0.000 | 0.000 | 3941.609 | 1309.305 | 5.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 5 | 5 | 63445 | 2349 | 18618 | 785 | 68.981 | 20.361 | 13296.243 | 1766.447 | 15.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 5 | 5 | 46787 | 1972 | 12938 | 457 | 0.000 | 0.000 | 4764.552 | 1573.520 | 6.3 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 49567 | 2034 | 15135 | 2189 | 40.179 | 12.803 | 10151.791 | 1300.311 | 11.7 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 4 | 3 | 36279 | 1821 | 10243 | 1520 | 0.000 | 0.000 | 9706.129 | 1406.850 | 11.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 9 | 10 | 129201 | 4833 | 37813 | 1890 | 134.931 | 52.138 | 17774.898 | 4866.530 | 23.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 5 | 5 | 46792 | 2840 | 12668 | 2730 | 0.000 | 0.000 | 29877.837 | 1441.033 | 31.3 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35898 | 1523 | 10812 | 1408 | 40.475 | 10.272 | 11704.321 | 1149.314 | 13.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 25901 | 1430 | 7281 | 696 | 0.000 | 0.000 | 5839.793 | 1253.464 | 7.0 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 5 | 6 | 65796 | 3227 | 19117 | 1197 | 75.549 | 33.932 | 12349.435 | 2090.603 | 14.8 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 4 | 4 | 37179 | 2382 | 10310 | 901 | 0.000 | 0.000 | 8447.260 | 1355.386 | 9.7 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 5 | 4 | 61555 | 1941 | 18012 | 899 | 59.894 | 14.780 | 13973.463 | 1607.640 | 15.9 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 4 | 3 | 35200 | 1655 | 9846 | 526 | 0.000 | 0.000 | 6347.302 | 1614.298 | 7.9 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 10 | 11 | 170120 | 9404 | 49003 | 7487 | 144.524 | 68.403 | 60359.672 | 3939.280 | 64.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 10 | 11 | 134963 | 7624 | 37133 | 8227 | 0.000 | 0.000 | 22726.031 | 1851.516 | 24.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 5 | 5 | 61526 | 1835 | 18333 | 328 | 66.823 | 18.648 | 5295.728 | 1369.543 | 7.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 7 | 7 | 65852 | 2517 | 18362 | 758 | 0.000 | 0.000 | 10629.875 | 1481.577 | 12.1 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 3 | 47490 | 1362 | 13850 | 254 | 56.415 | 13.287 | 3711.653 | 1231.826 | 5.3 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 4 | 3 | 34189 | 1427 | 9260 | 287 | 0.000 | 0.000 | 4278.143 | 1288.861 | 5.5 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 6 | 49579 | 2053 | 14303 | 599 | 51.335 | 17.256 | 5350.848 | 1315.237 | 7.0 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 5 | 6 | 46404 | 2258 | 12333 | 450 | 0.000 | 0.000 | 5081.609 | 1443.456 | 6.5 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 9 | 66538 | 3291 | 19397 | 1100 | 50.585 | 26.869 | 26381.662 | 1939.098 | 28.6 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 6 | 10 | 61968 | 3146 | 16972 | 903 | 0.000 | 0.000 | 10226.547 | 1867.895 | 12.0 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 6 | 62758 | 2141 | 18282 | 700 | 68.899 | 21.028 | 6686.622 | 1777.974 | 8.8 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 4 | 5 | 36226 | 1961 | 10171 | 481 | 0.000 | 0.000 | 5999.279 | 1429.171 | 7.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 5 | 8 | 69024 | 3053 | 19943 | 1423 | 98.275 | 50.014 | 13638.197 | 2939.875 | 17.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 5 | 9 | 53487 | 3433 | 14862 | 1346 | 0.000 | 0.000 | 12383.870 | 2758.359 | 15.1 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 5 | 50780 | 1688 | 15169 | 304 | 79.048 | 24.613 | 5159.364 | 2100.479 | 7.7 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 6 | 7 | 57508 | 2126 | 15222 | 416 | 0.000 | 0.000 | 7580.726 | 2379.169 | 9.9 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 5 | 4 | 62999 | 2266 | 18864 | 550 | 83.958 | 32.540 | 7762.924 | 2375.045 | 10.6 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 6 | 5 | 57289 | 2263 | 15514 | 490 | 0.000 | 0.000 | 5880.262 | 2906.141 | 8.7 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 5 | 6 | 65911 | 2452 | 18995 | 613 | 51.543 | 20.341 | 6020.111 | 1512.175 | 7.8 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 5 | 7 | 50500 | 2410 | 13614 | 486 | 0.000 | 0.000 | 5857.561 | 1356.506 | 7.2 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 4 | 3 | 48501 | 1370 | 14137 | 263 | 62.496 | 13.014 | 4179.376 | 1457.421 | 6.0 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 5 | 4 | 44740 | 1775 | 12407 | 259 | 0.000 | 0.000 | 3506.767 | 1454.281 | 4.9 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 5 | 51909 | 2155 | 15117 | 572 | 60.782 | 19.471 | 6167.974 | 1586.060 | 8.0 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 6 | 9 | 64533 | 3104 | 17645 | 944 | 0.000 | 0.000 | 5001.348 | 1967.506 | 6.9 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 55216 | 3024 | 17084 | 1136 | 57.659 | 37.740 | 5306.407 | 1874.271 | 7.7 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 5 | 6 | 53151 | 2452 | 15232 | 629 | 0.000 | 0.000 | 5167.327 | 1715.155 | 6.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49597 | 1749 | 14757 | 359 | 40.869 | 16.285 | 5408.633 | 1649.744 | 7.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36230 | 1645 | 9946 | 300 | 0.000 | 0.000 | 3140.449 | 1833.635 | 4.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50787 | 1795 | 14915 | 619 | 46.441 | 24.399 | 8793.137 | 1293.532 | 10.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 48410 | 2107 | 13220 | 610 | 0.000 | 0.000 | 6107.106 | 1336.794 | 7.4 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 63682 | 2294 | 18572 | 461 | 60.468 | 36.647 | 13157.724 | 2375.734 | 15.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 47695 | 2054 | 12916 | 423 | 0.000 | 0.000 | 5462.325 | 1354.040 | 6.8 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 6 | 6 | 76531 | 2204 | 21965 | 431 | 68.590 | 17.921 | 7239.027 | 1943.974 | 9.5 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 5 | 5 | 46645 | 1849 | 12482 | 346 | 0.000 | 0.000 | 4090.953 | 3130.682 | 7.2 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 5 | 6 | 67612 | 3198 | 19907 | 898 | 133.108 | 49.538 | 9391.628 | 3146.984 | 13.1 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 6 | 6 | 64351 | 3565 | 18131 | 1421 | 0.000 | 0.000 | 5795.301 | 2734.456 | 8.5 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 10 | 14 | 154554 | 5937 | 44358 | 3535 | 463.774 | 182.063 | 48358.435 | 6439.455 | 56.2 s | the agent ended with exit status 1. |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 13 | 14 | 178799 | 7375 | 47403 | 5395 | 0.000 | 0.000 | 36771.734 | 2097.347 | 38.8 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 10 | 13 | 143046 | 5204 | 41467 | 2042 | 197.986 | 67.949 | 20629.099 | 5099.108 | 26.3 s | the agent ended with exit status 1. |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 6 | 6 | 60800 | 2898 | 16782 | 1268 | 0.000 | 0.000 | 10872.527 | 1759.677 | 12.6 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | no | 10 | 10 | 140595 | 4997 | 41775 | 4691 | 136.055 | 46.880 | 25126.460 | 3569.294 | 29.1 s | the agent ended with exit status 1. not solved: rolls.txt was changed |
2: 1
3: 3
4: 1
5: 1
6: 2
most 3', want '1: 1
2: 1
3: 2
4: 0
5: 0
6: 3
most 6' |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | yes | 15 | 14 | 175016 | 7012 | 47127 | 4916 | 0.000 | 0.000 | 90284.281 | 2054.353 | 92.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 48512 | 1871 | 14446 | 773 | 79.207 | 27.095 | 5779.564 | 2058.231 | 8.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 4 | 3 | 35381 | 1816 | 9733 | 1108 | 0.000 | 0.000 | 7036.478 | 1868.797 | 8.9 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | yes | 10 | 10 | 152045 | 8100 | 44744 | 7381 | 152.551 | 87.015 | 22674.693 | 4317.282 | 27.6 s |  |
| write-program-guessed-language | medium | write-program | no | pi | 1 | yes | 15 | 15 | 189830 | 7639 | 50154 | 7851 | 0.000 | 0.000 | 49436.241 | 2165.159 | 51.5 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 35023 | 1157 | 10287 | 308 | 29.243 | 7.527 | 4729.625 | 774.303 | 5.7 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 2 | 25034 | 1178 | 6966 | 200 | 0.000 | 0.000 | 2670.375 | 1164.034 | 3.8 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 6 | 5 | 84718 | 4453 | 24844 | 7384 | 64.757 | 33.738 | 55160.827 | 1852.758 | 57.3 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 3 | 2 | 28649 | 2439 | 8047 | 2384 | 0.000 | 0.000 | 11605.232 | 1187.412 | 12.7 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 49240 | 2156 | 14918 | 1347 | 41.735 | 16.647 | 8148.093 | 1232.972 | 9.6 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 4 | 3 | 35977 | 2052 | 9831 | 1094 | 0.000 | 0.000 | 8660.834 | 1226.211 | 9.8 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 51274 | 2689 | 15539 | 2290 | 49.993 | 23.510 | 11585.303 | 1392.243 | 13.2 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 4 | 3 | 38263 | 2649 | 10539 | 2291 | 0.000 | 0.000 | 23964.465 | 1183.068 | 25.1 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 5 | 6 | 62948 | 2423 | 18411 | 1034 | 50.605 | 19.281 | 12577.803 | 1375.957 | 14.2 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 4 | 5 | 36181 | 1964 | 9910 | 663 | 0.000 | 0.000 | 10042.323 | 1634.750 | 11.6 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 10 | 11 | 147411 | 5481 | 43353 | 3771 | 128.702 | 53.267 | 13629.215 | 3457.015 | 17.5 s | the agent ended with exit status 1. |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 4 | 5 | 39666 | 3235 | 10643 | 2663 | 0.000 | 0.000 | 16252.616 | 2246.836 | 18.4 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | no | 10 | 15 | 138741 | 4457 | 39621 | 7431 | 194.667 | 89.890 | 135482.807 | 3122.692 | 139.3 s | the agent ended with exit status 1. not solved: data.txt was changed |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 9 | 8 | 90750 | 4021 | 23854 | 2829 | 0.000 | 0.000 | 18487.784 | 2873.667 | 21.3 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | no | 3 | 3 | 36615 | 888 | 10664 | 19795 | 43.443 | 7.246 | 186504.842 | 713.394 | 187.6 s | the agent ended with exit status 1. not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 46 | 47 | 1325776 | 33138 | 366184 | 36477 | 0.000 | 0.000 | 278243.677 | 2392.019 | 280.6 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | no | 10 | 13 | 152042 | 8728 | 42281 | 25479 | 118.923 | 55.820 | 203977.700 | 3170.845 | 207.6 s | not solved: log.txt was changed |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 13 | 12 | 162856 | 8196 | 42712 | 6507 | 0.000 | 0.000 | 39954.487 | 1496.010 | 41.4 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 7 | 9 | 100945 | 4363 | 29828 | 5955 | 76.684 | 31.147 | 73329.706 | 2299.628 | 75.9 s |  |
sum 22
avg 7', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 28 | 29 | 453797 | 14909 | 118420 | 10927 | 0.000 | 0.000 | 186739.765 | 1831.562 | 188.5 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | no | 10 | 12 | 157478 | 7614 | 46098 | 25560 | 120.440 | 52.002 | 95443.407 | 3183.794 | 99.2 s | the agent ended with exit status 1. not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 15 | 16 | 238903 | 12087 | 64722 | 14081 | 0.000 | 0.000 | 123793.565 | 1899.736 | 125.6 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 47 of 52 | 15 of 16 | 20 of 22 | 12 of 14 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 1 of 5 | 5 of 5 | 3 of 3 |
| pi | 52 of 52 | 16 of 16 | 22 of 22 | 14 of 14 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 5 of 5 | 5 of 5 | 3 of 3 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 47 of 52 tasks; easy 15 of 16, medium 20 of 22, hard 12 of 14; write-program 8 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 1 of 5, report 5 of 5, multi-file 3 of 3
summary pi: solved 52 of 52 tasks; easy 16 of 16, medium 22 of 22, hard 14 of 14; write-program 9 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 5 of 5, report 5 of 5, multi-file 3 of 3
