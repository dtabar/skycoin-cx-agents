# Coding benchmark run

Model: openrouter at https://openrouter.ai/api/v1/chat/completions, model qwen/qwen3.8-27b
Recorded: 2026-12-01 22:50 UTC
Runs per task: 2, a task counts as solved when 2 of them solve it
Cost: $1.5346 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 6 | 61970 | 2122 | 18376 | 421 | 80.905 | 21.631 | 10850.802 | 1459.446 | 12.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 5 | 6 | 62064 | 2144 | 18676 | 473 | 63.557 | 19.346 | 5232.120 | 1365.401 | 6.9 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 6 | 45079 | 2015 | 12443 | 413 | 0.000 | 0.000 | 4114.295 | 1455.668 | 5.5 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 7 | 8 | 66650 | 3024 | 18155 | 591 | 0.000 | 0.000 | 3881.364 | 1313.530 | 5.1 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 62662 | 2299 | 18239 | 1021 | 50.255 | 17.906 | 9646.652 | 1383.187 | 11.3 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 2 | yes | 5 | 5 | 64111 | 2587 | 18642 | 973 | 57.628 | 16.113 | 10636.069 | 1440.120 | 12.5 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 6 | 5 | 57360 | 2644 | 15544 | 1246 | 0.000 | 0.000 | 23455.587 | 1255.807 | 24.7 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 2 | yes | 5 | 4 | 46475 | 2342 | 12689 | 960 | 0.000 | 0.000 | 20073.611 | 1670.318 | 21.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 60257 | 1815 | 18242 | 299 | 48.659 | 14.280 | 4889.104 | 1297.391 | 6.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 4 | 3 | 47325 | 1369 | 13857 | 233 | 50.451 | 11.127 | 6513.454 | 1055.584 | 7.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 24971 | 992 | 7030 | 4226 | 0.000 | 0.000 | 4557.842 | 1126.994 | 5.6 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34018 | 1451 | 9472 | 252 | 0.000 | 0.000 | 3269.096 | 1238.040 | 4.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 61731 | 1934 | 18810 | 437 | 55.946 | 14.995 | 4925.785 | 1344.383 | 6.6 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 5 | 4 | 61731 | 2072 | 18810 | 2569 | 54.184 | 15.835 | 7063.726 | 1299.499 | 8.6 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 35501 | 1845 | 9968 | 480 | 0.000 | 0.000 | 2484.885 | 1192.909 | 3.6 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 5 | 4 | 45599 | 2006 | 12692 | 438 | 0.000 | 0.000 | 7663.715 | 1123.936 | 8.7 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 64404 | 2660 | 19802 | 4872 | 57.560 | 17.545 | 11638.790 | 1416.402 | 13.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 2 | yes | 5 | 4 | 63513 | 2386 | 19489 | 2069 | 50.117 | 17.830 | 8040.825 | 1562.094 | 9.9 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 5 | 4 | 47778 | 2644 | 13657 | 1645 | 0.000 | 0.000 | 4446.248 | 1428.880 | 5.8 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 2 | yes | 4 | 3 | 37888 | 2189 | 10940 | 5735 | 0.000 | 0.000 | 7938.888 | 1281.638 | 9.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 61208 | 1930 | 18401 | 318 | 47.868 | 13.954 | 4593.773 | 1222.094 | 6.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 4 | 3 | 47798 | 1443 | 14459 | 226 | 42.314 | 14.446 | 4156.710 | 1053.053 | 5.5 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34332 | 1416 | 9305 | 235 | 0.000 | 0.000 | 3689.374 | 1102.045 | 4.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34424 | 1473 | 9607 | 256 | 0.000 | 0.000 | 2304.628 | 1262.155 | 3.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 5 | 4 | 65334 | 2997 | 19476 | 1053 | 54.205 | 18.376 | 11435.557 | 1431.681 | 13.1 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 2 | yes | 7 | 6 | 96681 | 3767 | 28744 | 1757 | 69.035 | 24.819 | 14231.184 | 2397.972 | 16.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 4 | 48353 | 2387 | 13716 | 585 | 0.000 | 0.000 | 5150.342 | 1372.999 | 6.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 2 | yes | 5 | 4 | 50355 | 2666 | 14675 | 772 | 0.000 | 0.000 | 9582.384 | 1246.996 | 10.8 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 4 | 49157 | 2176 | 14798 | 621 | 40.331 | 13.227 | 6073.361 | 1038.968 | 7.4 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 2 | yes | 5 | 6 | 63610 | 2483 | 18895 | 624 | 56.995 | 17.050 | 5345.310 | 1316.049 | 6.9 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 5 | 4 | 44431 | 2020 | 12342 | 466 | 0.000 | 0.000 | 2923.054 | 1240.237 | 4.1 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34768 | 1781 | 9710 | 459 | 0.000 | 0.000 | 2257.892 | 1194.763 | 3.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47866 | 1603 | 14528 | 344 | 41.565 | 16.165 | 4102.612 | 1305.513 | 5.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 4 | 3 | 47895 | 1578 | 14562 | 373 | 55.397 | 13.562 | 4907.946 | 1103.946 | 6.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34531 | 1506 | 9573 | 327 | 0.000 | 0.000 | 4695.862 | 1303.757 | 5.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34620 | 1589 | 9532 | 338 | 0.000 | 0.000 | 5932.726 | 1505.763 | 7.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 8 | 9 | 112698 | 3794 | 33011 | 1847 | 79.390 | 26.549 | 22343.111 | 2171.947 | 24.8 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 4 | 6 | 53247 | 3114 | 16197 | 1462 | 42.007 | 21.352 | 5167.804 | 1232.802 | 6.7 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 6 | 6 | 60948 | 3277 | 17129 | 1487 | 0.000 | 0.000 | 4425.258 | 1220.990 | 5.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 6 | 8 | 63350 | 3700 | 17834 | 1425 | 0.000 | 0.000 | 4954.361 | 1224.520 | 6.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 49874 | 2349 | 14816 | 2674 | 39.154 | 16.567 | 20881.825 | 1164.562 | 22.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | yes | 6 | 5 | 76587 | 2903 | 22561 | 2156 | 57.006 | 18.347 | 12483.264 | 1673.806 | 14.4 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 7 | 6 | 69532 | 3523 | 19142 | 1923 | 0.000 | 0.000 | 10478.445 | 1332.998 | 11.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | yes | 11 | 10 | 125875 | 6084 | 34357 | 3833 | 0.000 | 0.000 | 16186.136 | 1318.564 | 17.5 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35500 | 1175 | 10816 | 393 | 29.511 | 7.808 | 3136.148 | 908.818 | 4.3 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 4 | 3 | 48096 | 1419 | 14024 | 273 | 37.517 | 9.742 | 4274.212 | 985.190 | 5.5 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 5 | 4 | 44693 | 1608 | 12631 | 284 | 0.000 | 0.000 | 6753.066 | 1244.380 | 7.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 3 | 2 | 25418 | 1045 | 6947 | 205 | 0.000 | 0.000 | 1835.880 | 1172.133 | 3.0 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 4 | 49759 | 1604 | 15100 | 4484 | 37.692 | 11.726 | 7013.698 | 1026.277 | 8.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 4 | 4 | 49669 | 1905 | 14671 | 566 | 38.030 | 12.238 | 4876.233 | 1048.003 | 6.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 6 | 6 | 57721 | 2669 | 16294 | 674 | 0.000 | 0.000 | 6430.547 | 1331.991 | 7.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 5 | 5 | 46783 | 2133 | 13277 | 574 | 0.000 | 0.000 | 3216.139 | 1187.444 | 4.4 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 49590 | 2084 | 15212 | 1150 | 37.614 | 12.222 | 7390.698 | 1096.993 | 8.7 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 2 | yes | 6 | 5 | 78122 | 3335 | 23763 | 3243 | 63.944 | 26.808 | 10030.332 | 1752.802 | 12.1 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 9 | 8 | 94717 | 4662 | 25680 | 1756 | 0.000 | 0.000 | 23573.769 | 1401.033 | 24.9 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 2 | yes | 15 | 14 | 176651 | 6563 | 48415 | 4705 | 0.000 | 0.000 | 14726.052 | 1495.202 | 16.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 6 | 6 | 78533 | 3169 | 23496 | 2716 | 65.093 | 23.548 | 8255.160 | 1774.444 | 10.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 5 | 5 | 65013 | 3102 | 19456 | 1941 | 58.619 | 22.721 | 13561.192 | 1802.445 | 15.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 14 | 14 | 169191 | 7075 | 45343 | 4963 | 0.000 | 0.000 | 26900.781 | 1400.612 | 28.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | yes | 8 | 9 | 86626 | 4327 | 23302 | 1790 | 0.000 | 0.000 | 10327.971 | 1225.632 | 11.5 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35906 | 1791 | 10924 | 1285 | 31.332 | 10.810 | 7772.997 | 876.661 | 8.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 35902 | 1754 | 10855 | 1020 | 47.122 | 12.923 | 8146.073 | 956.903 | 9.4 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 25893 | 1494 | 7330 | 803 | 0.000 | 0.000 | 2415.047 | 1160.903 | 3.5 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | yes | 4 | 3 | 35292 | 1676 | 9954 | 1106 | 0.000 | 0.000 | 3380.288 | 1739.532 | 5.1 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 5 | 6 | 65194 | 2831 | 19355 | 1044 | 70.394 | 24.840 | 6201.730 | 1950.567 | 8.5 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 2 | yes | 7 | 7 | 93746 | 3454 | 27763 | 6323 | 101.070 | 29.570 | 14926.910 | 1899.694 | 17.2 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 6 | 7 | 59990 | 3615 | 16352 | 1424 | 0.000 | 0.000 | 4020.393 | 1219.547 | 5.2 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 2 | yes | 10 | 11 | 112497 | 5442 | 29307 | 1692 | 0.000 | 0.000 | 18058.488 | 2074.255 | 20.0 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 5 | 4 | 61793 | 2274 | 18709 | 650 | 105.453 | 28.210 | 6134.706 | 2169.691 | 9.1 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 2 | yes | 5 | 4 | 61555 | 2017 | 18012 | 665 | 115.608 | 20.618 | 10568.864 | 1782.463 | 12.7 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 5 | 4 | 44951 | 1927 | 12255 | 608 | 0.000 | 0.000 | 4993.013 | 1369.425 | 6.3 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 2 | yes | 5 | 4 | 44698 | 1963 | 12243 | 551 | 0.000 | 0.000 | 5066.876 | 1412.150 | 6.4 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 10 | 12 | 171219 | 7707 | 49488 | 6874 | 154.032 | 102.281 | 40367.459 | 12082.354 | 53.1 s | the agent ended with exit status 1. |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 2 | yes | 7 | 9 | 104228 | 4858 | 30059 | 2254 | 241.968 | 84.179 | 18273.920 | 2495.525 | 21.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 9 | 10 | 114507 | 6025 | 31577 | 2636 | 0.000 | 0.000 | 16221.342 | 1844.874 | 18.0 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 2 | yes | 8 | 9 | 99466 | 5230 | 26996 | 2079 | 0.000 | 0.000 | 11613.580 | 1254.792 | 12.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 5 | 5 | 61374 | 1770 | 17861 | 648 | 51.335 | 15.685 | 10386.360 | 1323.491 | 12.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 5 | 5 | 61164 | 1767 | 17831 | 292 | 46.963 | 13.270 | 6019.366 | 1251.746 | 7.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 4 | 4 | 35082 | 1568 | 9787 | 308 | 0.000 | 0.000 | 1841.795 | 1362.378 | 3.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 4 | 4 | 35082 | 1546 | 9787 | 530 | 0.000 | 0.000 | 2885.089 | 1814.986 | 4.6 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 47638 | 1529 | 13858 | 299 | 45.693 | 13.325 | 6541.456 | 987.970 | 7.9 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 5 | 4 | 60163 | 1835 | 17488 | 317 | 48.884 | 13.041 | 4306.092 | 1234.553 | 5.8 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 4 | 3 | 34199 | 1400 | 9457 | 221 | 0.000 | 0.000 | 4091.030 | 1146.625 | 5.2 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 4 | 3 | 33973 | 1348 | 9224 | 247 | 0.000 | 0.000 | 4148.700 | 1773.007 | 5.9 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 6 | 62945 | 2543 | 18188 | 914 | 151.144 | 59.217 | 10389.499 | 2914.196 | 14.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 6 | 7 | 76198 | 2575 | 21998 | 920 | 73.262 | 21.333 | 10201.945 | 1769.452 | 12.3 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 5 | 6 | 46266 | 2104 | 12326 | 474 | 0.000 | 0.000 | 4458.505 | 1527.479 | 5.9 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 5 | 7 | 47046 | 2550 | 12861 | 542 | 0.000 | 0.000 | 2446.634 | 1475.641 | 3.9 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 8 | 11 | 113833 | 4069 | 33427 | 1113 | 86.720 | 43.174 | 15961.774 | 2911.023 | 19.2 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 2 | yes | 7 | 13 | 97585 | 4023 | 28788 | 1431 | 94.381 | 35.536 | 18755.400 | 2320.295 | 21.4 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 6 | 10 | 61824 | 3450 | 17351 | 940 | 0.000 | 0.000 | 3464.664 | 1294.098 | 4.7 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 2 | yes | 5 | 9 | 51594 | 3024 | 14554 | 823 | 0.000 | 0.000 | 2514.894 | 1348.960 | 3.8 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 49637 | 2078 | 15004 | 559 | 37.758 | 14.708 | 3461.367 | 1121.833 | 4.8 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 5 | 49459 | 2000 | 14557 | 569 | 38.368 | 14.419 | 5517.923 | 1097.799 | 6.9 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 6 | 8 | 58151 | 2819 | 16020 | 790 | 0.000 | 0.000 | 2943.076 | 1362.431 | 4.3 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 5 | 6 | 46515 | 2222 | 12588 | 564 | 0.000 | 0.000 | 6638.266 | 1197.791 | 7.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 5 | 8 | 68508 | 3021 | 19883 | 1345 | 48.575 | 24.284 | 13287.684 | 2175.702 | 15.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 6 | 8 | 82442 | 3409 | 23763 | 1314 | 90.009 | 30.086 | 16360.425 | 2847.795 | 19.7 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 7 | 10 | 79533 | 4262 | 21432 | 1586 | 0.000 | 0.000 | 10247.324 | 1247.618 | 11.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 5 | 8 | 52824 | 3147 | 14173 | 868 | 0.000 | 0.000 | 6430.564 | 1139.836 | 7.5 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 5 | 6 | 63755 | 2054 | 18975 | 367 | 50.157 | 17.081 | 3897.447 | 1380.225 | 5.5 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 6 | 7 | 77802 | 2196 | 22271 | 448 | 97.876 | 27.579 | 43745.807 | 1861.275 | 45.9 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 4 | 5 | 37361 | 1591 | 10006 | 316 | 0.000 | 0.000 | 3389.970 | 1174.217 | 4.5 s |  |
| report-change-one-setting | medium | report | no | pi | 2 | yes | 6 | 7 | 59306 | 2550 | 15658 | 520 | 0.000 | 0.000 | 4966.984 | 1644.049 | 6.6 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 5 | 4 | 63362 | 2125 | 19093 | 451 | 285.666 | 52.560 | 8778.097 | 4594.614 | 14.3 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 2 | yes | 4 | 3 | 49655 | 1612 | 15039 | 336 | 212.919 | 60.321 | 6225.442 | 6158.457 | 13.3 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | no | 5 | 4 | 46516 | 1692 | 12995 | 4369 | 0.000 | 0.000 | 7604.746 | 4006.424 | 11.6 s | not solved: the report: it does not end with the CHANGED, TESTS and RESULT lines |
| report-false-tests-line | medium | report | no | pi | 2 | yes | 5 | 4 | 45790 | 1665 | 12505 | 407 | 0.000 | 0.000 | 11431.507 | 1399.711 | 12.8 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 4 | 6 | 52535 | 2317 | 15137 | 621 | 38.309 | 16.293 | 6965.374 | 1157.779 | 8.4 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | yes | 5 | 7 | 66756 | 2418 | 19837 | 652 | 114.877 | 51.028 | 7279.160 | 3476.978 | 11.1 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 5 | 7 | 50377 | 2534 | 13767 | 568 | 0.000 | 0.000 | 2844.806 | 1883.494 | 4.7 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 5 | 7 | 50413 | 2370 | 13434 | 510 | 0.000 | 0.000 | 4879.930 | 1424.384 | 6.2 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 5 | 4 | 61429 | 1651 | 17843 | 289 | 68.605 | 19.029 | 6699.175 | 1584.498 | 8.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 5 | 4 | 61429 | 1665 | 17843 | 281 | 60.496 | 15.771 | 4542.177 | 1491.375 | 6.4 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 4 | 3 | 35206 | 1446 | 9752 | 220 | 0.000 | 0.000 | 3164.586 | 1363.466 | 4.5 s |  |
| report-fix-typo | easy | report | no | pi | 2 | yes | 5 | 4 | 44830 | 1714 | 12413 | 280 | 0.000 | 0.000 | 3183.513 | 1150.496 | 4.3 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 4 | 5 | 51901 | 1876 | 15543 | 510 | 49.735 | 16.144 | 5708.670 | 1207.872 | 7.4 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 2 | yes | 4 | 6 | 52674 | 1936 | 15379 | 674 | 38.884 | 14.223 | 11413.922 | 1128.922 | 12.8 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 5 | 8 | 52028 | 2948 | 14003 | 844 | 0.000 | 0.000 | 8685.215 | 1152.393 | 9.8 s |  |
| report-missing-tests-line | hard | report | no | pi | 2 | yes | 5 | 7 | 51001 | 2207 | 13763 | 540 | 0.000 | 0.000 | 5521.450 | 1207.618 | 6.7 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 5 | 7 | 70049 | 2995 | 21076 | 1479 | 61.864 | 24.229 | 20711.641 | 1576.445 | 22.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 5 | 7 | 70133 | 2787 | 20992 | 775 | 52.894 | 18.107 | 9632.742 | 1481.861 | 11.4 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 5 | 5 | 49816 | 2434 | 14185 | 984 | 0.000 | 0.000 | 13898.892 | 1281.755 | 15.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 4 | 5 | 41279 | 2548 | 11997 | 835 | 0.000 | 0.000 | 2814.442 | 1304.591 | 4.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 49435 | 1745 | 14731 | 456 | 39.504 | 15.142 | 3613.296 | 1072.949 | 4.9 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 4 | 4 | 49629 | 1827 | 14918 | 341 | 39.925 | 11.834 | 3323.947 | 1129.355 | 4.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 5 | 5 | 46395 | 2284 | 12455 | 524 | 0.000 | 0.000 | 5836.840 | 1826.983 | 7.6 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 5 | 5 | 46601 | 2077 | 12718 | 427 | 0.000 | 0.000 | 4388.919 | 1281.050 | 5.6 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 64495 | 2311 | 18893 | 846 | 65.411 | 18.990 | 10768.122 | 1729.521 | 12.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 4 | 4 | 50794 | 1867 | 15444 | 551 | 75.046 | 25.515 | 3808.195 | 1386.331 | 5.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 37191 | 1842 | 10246 | 654 | 0.000 | 0.000 | 5123.553 | 1381.670 | 6.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 5 | 5 | 49266 | 2143 | 13579 | 575 | 0.000 | 0.000 | 13502.499 | 1449.726 | 14.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 63646 | 2165 | 19201 | 494 | 57.979 | 17.007 | 4600.971 | 1498.007 | 6.4 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 5 | 5 | 64103 | 2341 | 18632 | 542 | 49.740 | 17.369 | 5858.817 | 1492.068 | 7.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 47843 | 2425 | 13265 | 609 | 0.000 | 0.000 | 3592.591 | 1411.232 | 4.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 4 | 4 | 37007 | 1798 | 10076 | 366 | 0.000 | 0.000 | 5040.692 | 1391.694 | 6.4 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50064 | 1771 | 15008 | 361 | 51.149 | 19.767 | 3883.055 | 1140.195 | 5.3 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 2 | yes | 5 | 5 | 63211 | 1953 | 18225 | 426 | 59.998 | 14.351 | 7414.340 | 2085.249 | 9.8 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 5 | 6 | 47949 | 2368 | 13244 | 447 | 0.000 | 0.000 | 6390.422 | 1203.006 | 7.5 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 2 | yes | 5 | 5 | 47509 | 2101 | 12981 | 424 | 0.000 | 0.000 | 2990.276 | 1221.046 | 4.2 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 5 | 5 | 66480 | 3086 | 20086 | 1401 | 52.897 | 20.971 | 8919.247 | 1407.684 | 10.6 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 2 | yes | 5 | 5 | 67203 | 3347 | 20252 | 1136 | 47.160 | 21.374 | 9365.946 | 1474.964 | 11.1 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 5 | 5 | 50392 | 2758 | 13876 | 882 | 0.000 | 0.000 | 14871.844 | 1169.716 | 16.0 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 2 | yes | 6 | 6 | 64246 | 3549 | 17673 | 1121 | 0.000 | 0.000 | 11940.622 | 1149.915 | 13.0 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 6 | 7 | 83904 | 3257 | 24903 | 9063 | 62.606 | 24.789 | 15734.460 | 2258.515 | 18.3 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 2 | yes | 10 | 15 | 162653 | 8092 | 46935 | 5767 | 98.140 | 54.417 | 37810.703 | 3097.268 | 41.3 s | the agent ended with exit status 1. |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 15 | 16 | 203193 | 8271 | 54233 | 6242 | 0.000 | 0.000 | 74292.449 | 1430.142 | 75.7 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 2 | yes | 8 | 8 | 86431 | 4362 | 23346 | 2718 | 0.000 | 0.000 | 17397.101 | 1365.130 | 18.7 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50742 | 2194 | 15454 | 1262 | 41.714 | 13.559 | 4348.873 | 1131.047 | 5.7 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 2 | yes | 6 | 6 | 77373 | 2611 | 23297 | 2574 | 59.006 | 18.074 | 8928.885 | 1937.722 | 11.1 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 47490 | 2360 | 13412 | 1711 | 0.000 | 0.000 | 5235.003 | 1509.240 | 6.7 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 2 | yes | 4 | 4 | 37356 | 1947 | 10546 | 1274 | 0.000 | 0.000 | 3683.266 | 1221.680 | 4.9 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | no | 1 | 0 | 11636 | 200 | 3573 | 4096 | 9.195 | 1.736 | 6197.431 | 287.632 | 6.7 s | the agent ended with exit status 1. not solved: dice.cx is missing |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 2 | yes | 6 | 5 | 78835 | 4022 | 23692 | 7363 | 65.610 | 31.561 | 14253.211 | 1695.294 | 16.3 s |  |
2: 2
3: 1
4: 0
5: 0
6: 3
most 6', want '1: 1
2: 1
3: 2
4: 0
5: 0
6: 3
most 6' |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | no | 1 | 0 | 8294 | 200 | 2286 | 4096 | 0.000 | 0.000 | 40443.250 | 1279.601 | 41.7 s | not solved: dice.cx is missing |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 2 | yes | 12 | 11 | 142857 | 7391 | 39665 | 9054 | 0.000 | 0.000 | 68885.558 | 1420.439 | 70.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 48632 | 1879 | 14330 | 1023 | 38.326 | 11.807 | 9366.881 | 1060.076 | 10.7 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | yes | 4 | 3 | 48608 | 1843 | 14899 | 703 | 44.490 | 13.640 | 4225.255 | 1131.604 | 5.6 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 5 | 4 | 44546 | 1966 | 12273 | 706 | 0.000 | 0.000 | 7075.516 | 1186.465 | 8.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | yes | 4 | 3 | 35351 | 1909 | 9973 | 855 | 0.000 | 0.000 | 2970.700 | 1131.500 | 4.0 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | no | 2 | 1 | 23834 | 503 | 7005 | 4143 | 19.522 | 3.751 | 31977.656 | 448.881 | 32.6 s | the agent ended with exit status 1. not solved: wc.cx is missing |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 2 | no | 2 | 2 | 24085 | 639 | 7335 | 4172 | 19.188 | 4.651 | 7114.585 | 447.738 | 7.8 s | the agent ended with exit status 1. not solved: wc.cx is missing |
| write-program-guessed-language | medium | write-program | no | pi | 1 | no | 11 | 11 | 141358 | 7607 | 37688 | 8306 | 0.000 | 0.000 | 16832.837 | 1249.064 | 18.0 s | not solved: cx wc.cx printed 'words 3
longest jumps over  the lazy dog', want 'words 9
longest quick' |
| write-program-guessed-language | medium | write-program | no | pi | 2 | yes | 10 | 10 | 123981 | 6493 | 33104 | 2190 | 0.000 | 0.000 | 13898.102 | 1353.401 | 15.2 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 3 | 2 | 35109 | 1194 | 10641 | 241 | 27.666 | 9.237 | 3119.261 | 746.708 | 4.1 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 3 | 2 | 35113 | 1198 | 10643 | 263 | 29.407 | 10.356 | 6805.037 | 826.691 | 7.9 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 4 | 3 | 34021 | 1414 | 9246 | 362 | 0.000 | 0.000 | 3023.320 | 1227.270 | 4.2 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 4 | 3 | 34027 | 1523 | 9213 | 307 | 0.000 | 0.000 | 8167.051 | 1202.413 | 9.3 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 52352 | 2812 | 15402 | 3062 | 39.405 | 17.472 | 20353.172 | 1238.859 | 21.8 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 2 | yes | 10 | 9 | 148588 | 5950 | 42939 | 4836 | 110.067 | 40.853 | 35575.389 | 3550.052 | 39.5 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 1 | no | 1 | 0 | 8489 | 200 | 2405 | 4096 | 0.000 | 0.000 | 5781.682 | 1330.853 | 7.1 s | not solved: change.cx is missing |
| write-program-no-file-written | medium | write-program | no | pi | 2 | yes | 7 | 6 | 76659 | 4129 | 20999 | 3541 | 0.000 | 0.000 | 32841.791 | 1425.893 | 34.2 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 49207 | 2133 | 14473 | 1863 | 45.758 | 17.167 | 24525.983 | 1267.046 | 26.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | yes | 3 | 2 | 36286 | 1694 | 10809 | 884 | 41.355 | 11.204 | 5727.956 | 924.675 | 6.9 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 2 | 26349 | 1746 | 8241 | 1204 | 0.000 | 0.000 | 3818.926 | 1317.248 | 5.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | yes | 4 | 3 | 36244 | 2280 | 10875 | 1207 | 0.000 | 0.000 | 6508.077 | 1171.362 | 7.6 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 4 | 3 | 50980 | 2323 | 15025 | 1649 | 39.141 | 14.709 | 14220.397 | 1104.929 | 15.5 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | yes | 4 | 3 | 50638 | 2206 | 14968 | 2508 | 38.005 | 13.928 | 12223.112 | 1081.710 | 13.5 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 7 | 6 | 75400 | 4104 | 20707 | 1727 | 0.000 | 0.000 | 13133.943 | 1206.790 | 14.3 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 2 | yes | 8 | 7 | 94799 | 4963 | 26694 | 2106 | 0.000 | 0.000 | 13528.178 | 1184.708 | 14.7 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 5 | 6 | 62932 | 2325 | 18411 | 636 | 47.337 | 15.444 | 9467.664 | 1256.377 | 11.0 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 49504 | 2009 | 14639 | 677 | 37.809 | 13.634 | 7026.007 | 1044.808 | 8.3 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 5 | 6 | 45867 | 2278 | 12632 | 598 | 0.000 | 0.000 | 5025.390 | 1191.877 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 6 | 8 | 58597 | 2908 | 16255 | 755 | 0.000 | 0.000 | 3304.325 | 1136.502 | 4.4 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | no | 1 | 0 | 11514 | 200 | 3392 | 4096 | 9.331 | 1.494 | 34710.886 | 249.088 | 35.1 s | the agent ended with exit status 1. not solved: unique.cx is missing |
| write-program-string-ops | medium | write-program | no | femtoclaw | 2 | no | 1 | 0 | 11514 | 200 | 3510 | 4096 | 9.091 | 1.474 | 20934.437 | 255.577 | 21.4 s | the agent ended with exit status 1. not solved: unique.cx is missing |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 5 | 4 | 46607 | 3487 | 12843 | 6041 | 0.000 | 0.000 | 10321.998 | 1127.210 | 11.4 s |  |
| write-program-string-ops | medium | write-program | no | pi | 2 | yes | 8 | 7 | 86206 | 5908 | 24159 | 6670 | 0.000 | 0.000 | 44650.824 | 1282.224 | 45.9 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 7 | 8 | 95945 | 4079 | 27919 | 3675 | 85.349 | 43.081 | 20979.476 | 2323.402 | 23.6 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | yes | 4 | 5 | 50565 | 2166 | 14580 | 1469 | 56.514 | 13.985 | 14839.650 | 1176.505 | 16.3 s |  |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 6 | 5 | 55778 | 2842 | 15176 | 2793 | 0.000 | 0.000 | 9992.235 | 1342.899 | 11.3 s |  |
| write-script-count-lines | easy | write-script | no | pi | 2 | yes | 6 | 5 | 55608 | 2904 | 14906 | 2096 | 0.000 | 0.000 | 10687.319 | 1301.737 | 11.9 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | no | 1 | 0 | 11796 | 200 | 3477 | 4096 | 9.427 | 1.508 | 34542.386 | 296.425 | 35.0 s | the agent ended with exit status 1. not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 2 | no | 1 | 0 | 11796 | 200 | 3465 | 4096 | 9.603 | 1.583 | 46210.275 | 257.708 | 46.7 s | the agent ended with exit status 1. not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | no | 1 | 0 | 8454 | 200 | 2399 | 4096 | 0.000 | 0.000 | 7748.329 | 1127.917 | 8.8 s | not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 2 | no | 1 | 0 | 8454 | 200 | 2333 | 4096 | 0.000 | 0.000 | 19138.830 | 1076.994 | 20.2 s | not solved: readings.cx is missing |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 8 | 7 | 108897 | 5300 | 31936 | 5740 | 75.770 | 30.789 | 16467.994 | 2674.466 | 19.5 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | yes | 10 | 11 | 143580 | 5010 | 41741 | 7616 | 112.341 | 43.443 | 23022.288 | 3331.295 | 26.7 s | the agent ended with exit status 1. |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 7 | 7 | 74964 | 4463 | 20501 | 7693 | 0.000 | 0.000 | 11799.971 | 1334.818 | 13.1 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 2 | yes | 3 | 4 | 29141 | 2656 | 7975 | 3058 | 0.000 | 0.000 | 5851.804 | 1419.111 | 7.2 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | no | 1 | 0 | 11667 | 200 | 3434 | 4096 | 12.945 | 1.560 | 47988.274 | 299.672 | 48.5 s | the agent ended with exit status 1. not solved: usage.cx is missing |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 2 | no | 10 | 12 | 149084 | 5114 | 44116 | 4949 | 128.431 | 50.430 | 17487.051 | 3885.772 | 21.8 s | the agent ended with exit status 1. not solved: cx usage.cx printed 'lines 3
sum 600
avg 200', want 'lines 3
sum 2035
avg 678' |
sum 600
avg 200', want 'lines 3
sum 2035
avg 678' |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | no | 1 | 0 | 8325 | 200 | 2302 | 4096 | 0.000 | 0.000 | 17715.769 | 2004.133 | 19.7 s | not solved: usage.cx is missing |
| write-script-integer-conversion | hard | write-script | no | pi | 2 | no | 18 | 17 | 258290 | 11347 | 70445 | 15026 | 0.000 | 0.000 | 31719.394 | 1876.538 | 33.5 s | not solved: cx usage.cx failed: exit status 9 |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | no | 1 | 0 | 11954 | 200 | 3506 | 4096 | 10.430 | 3.982 | 19711.936 | 423.938 | 20.5 s | the agent ended with exit status 1. not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 2 | no | 2 | 2 | 24433 | 598 | 7125 | 8017 | 33.829 | 9.121 | 43481.575 | 564.814 | 44.5 s | the agent ended with exit status 1. not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | no | 2 | 2 | 17702 | 563 | 4845 | 4167 | 0.000 | 0.000 | 27407.095 | 1185.589 | 28.5 s | not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | pi | 2 | no | 1 | 0 | 8612 | 200 | 2428 | 4096 | 0.000 | 0.000 | 13257.165 | 1337.204 | 14.5 s | not solved: stock.cx is missing |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | no | 1 | 0 | 11885 | 200 | 3473 | 4096 | 9.536 | 1.757 | 76263.976 | 296.857 | 76.8 s | the agent ended with exit status 1. not solved: sum.cx is missing |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | no | 3 | 3 | 37004 | 990 | 11146 | 7423 | 31.625 | 7.581 | 13059.068 | 1009.357 | 14.3 s | not solved: sum.cx is missing |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 6 | 5 | 60670 | 3639 | 16306 | 7274 | 0.000 | 0.000 | 77235.627 | 1245.494 | 78.4 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | no | 1 | 0 | 8543 | 200 | 2341 | 4096 | 0.000 | 0.000 | 21049.596 | 1074.514 | 22.1 s | not solved: sum.cx is missing |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 46 of 53 | 16 of 16 | 19 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 5 of 5 | 3 of 3 |
| pi | 45 of 53 | 16 of 16 | 18 of 22 | 11 of 15 | 6 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 2 of 6 | 4 of 5 | 3 of 3 |

Each task ran 2 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 46 of 53 tasks; easy 16 of 16, medium 19 of 22, hard 11 of 15; write-program 6 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 2 of 6, report 5 of 5, multi-file 3 of 3
summary pi: solved 45 of 53 tasks; easy 16 of 16, medium 18 of 22, hard 11 of 15; write-program 6 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 2 of 6, report 4 of 5, multi-file 3 of 3
