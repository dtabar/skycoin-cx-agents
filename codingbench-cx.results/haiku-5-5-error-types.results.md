# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-12-01 08:16 UTC
Runs per task: 2, a task counts as solved when 2 of them solve it
Cost: $0.4160 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 48915 | 4530 | 4699 | 677 | 38.788 | 26.011 | 6407.889 | 1092.601 | 7.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 6 | 48826 | 4457 | 4671 | 657 | 41.788 | 30.613 | 5709.250 | 1081.135 | 7.1 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 8 | 11 | 102270 | 12437 | 18 | 1161 | 0.000 | 0.000 | 7443.961 | 1329.190 | 8.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 9 | 13 | 118020 | 14998 | 20 | 1886 | 0.000 | 0.000 | 10841.752 | 1590.001 | 12.4 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 36528 | 7872 | 3422 | 1171 | 36.454 | 36.124 | 7543.333 | 1010.927 | 8.8 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | femtoclaw | 2 | yes | 4 | 4 | 49362 | 10489 | 4715 | 1521 | 45.168 | 43.737 | 11267.835 | 1292.685 | 12.8 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 1 | yes | 5 | 5 | 57491 | 8633 | 12 | 990 | 0.000 | 0.000 | 5833.262 | 1272.469 | 7.0 s |  |
| fix-bug-const-not-supported | easy | fix-bug | no | pi | 2 | yes | 4 | 4 | 42080 | 6682 | 10 | 872 | 0.000 | 0.000 | 5124.656 | 1378.223 | 6.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35155 | 2149 | 2856 | 245 | 33.342 | 16.052 | 3738.573 | 934.030 | 4.9 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35155 | 2145 | 2856 | 240 | 38.108 | 13.621 | 4120.038 | 839.553 | 5.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34278 | 2768 | 10 | 341 | 0.000 | 0.000 | 3618.586 | 1182.954 | 4.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34278 | 2735 | 10 | 334 | 0.000 | 0.000 | 3477.668 | 1291.852 | 4.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35996 | 3430 | 3220 | 373 | 39.425 | 19.260 | 3762.673 | 963.809 | 5.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35996 | 3669 | 3220 | 475 | 32.814 | 22.191 | 5018.398 | 985.160 | 6.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 5 | 7 | 53290 | 6774 | 12 | 818 | 0.000 | 0.000 | 6310.902 | 1480.871 | 7.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 6 | 7 | 68395 | 9245 | 14 | 1082 | 0.000 | 0.000 | 6517.210 | 1280.626 | 7.7 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 5 | 37863 | 4872 | 4089 | 923 | 35.220 | 30.600 | 5779.592 | 1293.354 | 7.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 5 | 52160 | 7494 | 6087 | 1278 | 53.239 | 49.648 | 8725.396 | 1321.851 | 10.4 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 1 | yes | 6 | 7 | 78590 | 10839 | 14 | 1869 | 0.000 | 0.000 | 9279.170 | 1413.369 | 10.6 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | pi | 2 | yes | 6 | 8 | 79467 | 11279 | 14 | 1876 | 0.000 | 0.000 | 10076.432 | 1366.653 | 11.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 4 | 3 | 47630 | 2742 | 4032 | 297 | 48.853 | 18.217 | 3823.298 | 994.933 | 5.1 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 35121 | 2113 | 2826 | 251 | 30.179 | 19.256 | 3373.309 | 859.543 | 4.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34814 | 2902 | 10 | 374 | 0.000 | 0.000 | 2432.541 | 1238.985 | 3.6 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 5 | 5 | 45549 | 3593 | 12 | 413 | 0.000 | 0.000 | 2781.095 | 1224.680 | 4.0 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 37684 | 5104 | 3982 | 914 | 29.254 | 23.847 | 6639.543 | 1119.861 | 8.0 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 37531 | 5289 | 3950 | 722 | 39.586 | 28.038 | 6134.695 | 1108.623 | 7.5 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 1 | yes | 5 | 7 | 58366 | 8785 | 12 | 1519 | 0.000 | 0.000 | 8493.519 | 1413.484 | 9.9 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | pi | 2 | yes | 4 | 5 | 43841 | 7462 | 10 | 1186 | 0.000 | 0.000 | 6372.589 | 1336.635 | 7.7 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35718 | 4474 | 3032 | 421 | 42.510 | 29.176 | 3777.976 | 920.515 | 5.0 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35700 | 2646 | 3045 | 441 | 28.857 | 17.260 | 3743.136 | 991.089 | 5.0 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 1 | yes | 5 | 5 | 50733 | 6453 | 12 | 620 | 0.000 | 0.000 | 4656.727 | 1179.691 | 5.8 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | pi | 2 | yes | 6 | 6 | 70044 | 8507 | 14 | 859 | 0.000 | 0.000 | 5610.418 | 1357.308 | 6.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35451 | 2343 | 2999 | 335 | 31.601 | 15.014 | 3129.237 | 815.802 | 4.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35451 | 2313 | 2999 | 318 | 32.738 | 22.671 | 3360.077 | 1122.963 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 5 | 5 | 45868 | 3755 | 12 | 494 | 0.000 | 0.000 | 3992.024 | 1396.447 | 5.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 5 | 5 | 45742 | 3699 | 12 | 465 | 0.000 | 0.000 | 3653.845 | 1977.224 | 5.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 52801 | 8368 | 6489 | 1446 | 111.298 | 78.531 | 9197.106 | 3466.645 | 13.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 4 | 6 | 52829 | 9584 | 6491 | 1518 | 43.183 | 47.606 | 8817.422 | 1767.317 | 11.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 10 | 16 | 210590 | 25053 | 22 | 3812 | 0.000 | 0.000 | 20783.419 | 1442.170 | 22.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 6 | 9 | 87448 | 12259 | 14 | 1887 | 0.000 | 0.000 | 11568.978 | 1629.743 | 13.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 24147 | 6077 | 2254 | 1079 | 20.372 | 25.730 | 6646.843 | 730.134 | 7.6 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 24179 | 6540 | 2280 | 1377 | 19.351 | 33.505 | 7682.422 | 742.856 | 8.7 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 5 | 5 | 65750 | 10540 | 12 | 1402 | 0.000 | 0.000 | 7624.919 | 1798.246 | 9.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | yes | 3 | 3 | 32929 | 6304 | 8 | 948 | 0.000 | 0.000 | 5203.359 | 1589.129 | 6.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35416 | 2117 | 2910 | 245 | 40.327 | 16.335 | 2932.678 | 800.288 | 4.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 35416 | 2118 | 2910 | 246 | 28.541 | 14.665 | 2997.456 | 927.565 | 4.2 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 25424 | 2075 | 8 | 226 | 0.000 | 0.000 | 1961.901 | 1155.136 | 3.1 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 4 | 3 | 35008 | 2771 | 10 | 342 | 0.000 | 0.000 | 2702.452 | 1322.789 | 4.0 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 4 | 36733 | 4681 | 3608 | 556 | 43.613 | 37.598 | 4028.301 | 1015.661 | 5.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 4 | 36818 | 3676 | 3669 | 554 | 29.901 | 25.203 | 4934.487 | 1254.734 | 6.4 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 5 | 6 | 53522 | 6995 | 12 | 864 | 0.000 | 0.000 | 5382.246 | 1331.424 | 6.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 6 | 7 | 68892 | 9221 | 14 | 1066 | 0.000 | 0.000 | 7016.123 | 1545.809 | 8.5 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 24036 | 5890 | 2250 | 1064 | 20.596 | 36.871 | 7110.758 | 727.921 | 8.1 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 3 | 37394 | 8677 | 3958 | 1553 | 39.835 | 43.035 | 9400.357 | 1257.435 | 10.9 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 1 | yes | 4 | 5 | 50947 | 8911 | 10 | 1307 | 0.000 | 0.000 | 7148.509 | 1404.226 | 8.5 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | pi | 2 | yes | 4 | 5 | 50573 | 8644 | 10 | 1225 | 0.000 | 0.000 | 6685.737 | 1346.022 | 8.0 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 5 | 6 | 63966 | 10406 | 6712 | 1495 | 48.036 | 47.909 | 10140.956 | 1455.368 | 11.9 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 4 | 5 | 50062 | 10840 | 4936 | 1684 | 45.756 | 53.941 | 11433.203 | 1246.648 | 12.9 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 6 | 7 | 82091 | 12579 | 14 | 1563 | 0.000 | 0.000 | 8523.454 | 1228.802 | 9.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | yes | 6 | 8 | 78837 | 11115 | 14 | 1393 | 0.000 | 0.000 | 7965.347 | 1200.191 | 9.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 23817 | 5190 | 2100 | 790 | 21.058 | 23.993 | 4375.943 | 742.486 | 5.3 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 23728 | 4640 | 2083 | 640 | 28.397 | 20.377 | 3805.643 | 695.101 | 4.7 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 5 | 5 | 58202 | 7695 | 12 | 767 | 0.000 | 0.000 | 7597.351 | 1349.979 | 8.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | yes | 4 | 4 | 44143 | 6416 | 10 | 839 | 0.000 | 0.000 | 6284.110 | 1224.856 | 7.5 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 1 | yes | 3 | 5 | 38218 | 8040 | 3993 | 1183 | 31.363 | 43.230 | 6780.342 | 969.809 | 8.0 s |  |
| multi-file-global-not-declared | medium | multi-file | no | femtoclaw | 2 | yes | 3 | 5 | 37838 | 7343 | 3966 | 1123 | 27.751 | 40.145 | 6020.201 | 947.153 | 7.2 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 1 | yes | 5 | 7 | 63624 | 10247 | 12 | 1256 | 0.000 | 0.000 | 6552.627 | 1139.994 | 7.6 s |  |
| multi-file-global-not-declared | medium | multi-file | no | pi | 2 | yes | 5 | 7 | 57680 | 8571 | 12 | 1082 | 0.000 | 0.000 | 6231.453 | 1246.288 | 7.4 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 1 | yes | 4 | 4 | 49334 | 7369 | 4836 | 918 | 39.364 | 34.533 | 7125.583 | 1196.974 | 8.6 s |  |
| multi-file-redeclared-main | easy | multi-file | no | femtoclaw | 2 | yes | 4 | 5 | 50351 | 9300 | 5267 | 1353 | 39.012 | 41.942 | 8645.354 | 1378.520 | 10.3 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 1 | yes | 5 | 7 | 56720 | 8709 | 12 | 1064 | 0.000 | 0.000 | 6541.359 | 1171.256 | 7.7 s |  |
| multi-file-redeclared-main | easy | multi-file | no | pi | 2 | yes | 9 | 16 | 157665 | 24119 | 20 | 4352 | 0.000 | 0.000 | 21574.068 | 1320.859 | 22.8 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 1 | yes | 3 | 7 | 41487 | 12361 | 5350 | 2837 | 29.652 | 55.655 | 12732.077 | 1285.344 | 14.3 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | femtoclaw | 2 | yes | 5 | 9 | 74363 | 12439 | 11026 | 2148 | 54.928 | 58.837 | 11941.706 | 1887.442 | 14.1 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 1 | yes | 6 | 9 | 89169 | 12661 | 14 | 1651 | 0.000 | 0.000 | 8505.276 | 1195.328 | 9.6 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | pi | 2 | yes | 14 | 21 | 358111 | 30942 | 30 | 4140 | 0.000 | 0.000 | 21457.870 | 1538.074 | 22.9 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 35927 | 4665 | 3280 | 542 | 35.697 | 24.689 | 4334.563 | 833.700 | 5.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 36039 | 4618 | 3314 | 518 | 33.636 | 23.517 | 3823.851 | 841.946 | 4.9 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 6 | 7 | 67654 | 9825 | 14 | 1005 | 0.000 | 0.000 | 6319.686 | 1148.223 | 7.4 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 4 | 4 | 37398 | 4081 | 10 | 456 | 0.000 | 0.000 | 3341.438 | 1089.183 | 4.4 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 2 | 35098 | 2169 | 2802 | 245 | 28.024 | 13.658 | 2896.634 | 770.745 | 3.9 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 2 | 35098 | 2156 | 2802 | 246 | 30.989 | 14.754 | 2951.174 | 784.160 | 4.0 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 5 | 5 | 47959 | 6100 | 12 | 507 | 0.000 | 0.000 | 4459.134 | 1490.944 | 5.6 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 5 | 5 | 48041 | 6119 | 12 | 497 | 0.000 | 0.000 | 4265.469 | 1757.346 | 6.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 5 | 36457 | 3982 | 3446 | 600 | 30.398 | 20.237 | 5070.751 | 840.359 | 6.2 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 5 | 36457 | 3922 | 3446 | 578 | 35.962 | 24.397 | 4695.385 | 854.385 | 5.8 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 6 | 8 | 68436 | 8985 | 14 | 1043 | 0.000 | 0.000 | 6503.918 | 1146.234 | 7.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 5 | 6 | 50820 | 5349 | 12 | 746 | 0.000 | 0.000 | 4734.988 | 1155.107 | 5.8 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 1 | yes | 5 | 9 | 67556 | 9243 | 8554 | 1463 | 45.272 | 43.275 | 8903.782 | 1441.882 | 10.6 s |  |
| organize-files-partial-rename | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 13 | 55218 | 7430 | 7708 | 1526 | 36.460 | 37.144 | 7770.976 | 1374.800 | 9.4 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 1 | yes | 6 | 10 | 63213 | 6473 | 14 | 1040 | 0.000 | 0.000 | 7188.844 | 1171.579 | 8.3 s |  |
| organize-files-partial-rename | medium | organize-files | no | pi | 2 | yes | 6 | 15 | 80566 | 10798 | 14 | 1404 | 0.000 | 0.000 | 10284.209 | 1289.363 | 11.5 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 49359 | 5686 | 4867 | 706 | 37.415 | 29.019 | 5801.398 | 1059.350 | 7.1 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 5 | 49173 | 6791 | 4821 | 757 | 37.654 | 30.861 | 6172.835 | 1095.545 | 7.5 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 3 | 5 | 28167 | 4568 | 8 | 850 | 0.000 | 0.000 | 4721.299 | 1190.394 | 5.9 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 3 | 5 | 28475 | 4812 | 8 | 915 | 0.000 | 0.000 | 5093.040 | 1157.670 | 6.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 8 | 55140 | 8160 | 7365 | 1292 | 37.599 | 38.816 | 6974.157 | 1303.954 | 8.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 4 | 8 | 53737 | 9174 | 6771 | 1343 | 37.738 | 40.586 | 7802.651 | 1265.423 | 9.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 5 | 8 | 56926 | 7231 | 12 | 1120 | 0.000 | 0.000 | 5767.567 | 1171.123 | 6.9 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 6 | 12 | 80859 | 11185 | 14 | 1493 | 0.000 | 0.000 | 7639.710 | 1162.611 | 8.7 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 5 | 50612 | 4990 | 5174 | 497 | 38.219 | 26.866 | 4306.051 | 1097.428 | 5.7 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 3 | 5 | 37551 | 4517 | 3787 | 513 | 27.203 | 21.069 | 3870.680 | 881.621 | 5.0 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 5 | 6 | 51331 | 4819 | 12 | 616 | 0.000 | 0.000 | 4080.708 | 1640.623 | 5.7 s |  |
| report-change-one-setting | medium | report | no | pi | 2 | no | 5 | 7 | 53350 | 5108 | 12 | 623 | 0.000 | 0.000 | 4318.698 | 1221.680 | 5.5 s | not solved: the report: TESTS says 'not-run', the agent called run_cx or check: true, want ran |
| report-false-tests-line | medium | report | no | femtoclaw | 1 | yes | 3 | 3 | 36837 | 3381 | 3443 | 380 | 27.493 | 17.684 | 3304.711 | 911.312 | 4.4 s |  |
| report-false-tests-line | medium | report | no | femtoclaw | 2 | yes | 3 | 3 | 36849 | 3421 | 3444 | 390 | 28.213 | 17.117 | 3599.889 | 858.579 | 4.7 s |  |
| report-false-tests-line | medium | report | no | pi | 1 | yes | 5 | 6 | 53003 | 6316 | 12 | 604 | 0.000 | 0.000 | 5442.684 | 1193.475 | 6.6 s |  |
| report-false-tests-line | medium | report | no | pi | 2 | no | 5 | 6 | 53039 | 6307 | 12 | 607 | 0.000 | 0.000 | 6439.962 | 1160.938 | 7.5 s | not solved: the report: TESTS says 'ran (check, passes)', the agent called run_cx or check: true, want ran |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 4 | 6 | 52474 | 7253 | 6141 | 1019 | 38.780 | 34.009 | 6368.204 | 1205.830 | 7.8 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | yes | 4 | 6 | 52462 | 6644 | 6135 | 1048 | 35.936 | 34.421 | 6329.740 | 1178.179 | 7.8 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 6 | 9 | 77793 | 10908 | 14 | 1400 | 0.000 | 0.000 | 8527.071 | 1150.381 | 9.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 6 | 9 | 82755 | 14657 | 14 | 2188 | 0.000 | 0.000 | 12457.842 | 1201.856 | 13.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 3 | 3 | 36067 | 2247 | 3183 | 315 | 29.076 | 14.526 | 3571.877 | 800.886 | 4.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 3 | 3 | 36067 | 2234 | 3183 | 311 | 29.074 | 13.116 | 3470.527 | 807.165 | 4.5 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 5 | 5 | 48292 | 5048 | 12 | 582 | 0.000 | 0.000 | 5426.111 | 1118.282 | 6.5 s |  |
| report-fix-typo | easy | report | no | pi | 2 | yes | 5 | 6 | 49875 | 6378 | 12 | 630 | 0.000 | 0.000 | 5530.868 | 1152.020 | 6.6 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 1 | yes | 3 | 6 | 39069 | 6476 | 4508 | 945 | 31.131 | 35.283 | 5914.253 | 970.097 | 7.1 s |  |
| report-missing-tests-line | hard | report | no | femtoclaw | 2 | yes | 4 | 6 | 52942 | 7082 | 6356 | 973 | 36.556 | 33.794 | 6103.946 | 1221.156 | 7.6 s |  |
| report-missing-tests-line | hard | report | no | pi | 1 | yes | 4 | 6 | 43170 | 5438 | 10 | 945 | 0.000 | 0.000 | 5556.223 | 1198.425 | 6.7 s |  |
| report-missing-tests-line | hard | report | no | pi | 2 | yes | 5 | 9 | 60804 | 10039 | 12 | 1287 | 0.000 | 0.000 | 7237.948 | 1894.833 | 9.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 55009 | 7848 | 7421 | 1137 | 45.420 | 37.134 | 7379.367 | 1283.026 | 8.9 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 5 | 39853 | 7326 | 5030 | 1127 | 27.119 | 32.334 | 6430.573 | 983.645 | 7.7 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 5 | 47040 | 6283 | 10 | 903 | 0.000 | 0.000 | 6150.797 | 1117.810 | 7.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 6 | 8 | 85707 | 10768 | 14 | 1471 | 0.000 | 0.000 | 9393.802 | 1166.820 | 10.5 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 36719 | 5081 | 3514 | 605 | 28.131 | 23.204 | 4915.794 | 856.097 | 6.0 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 36707 | 4994 | 3514 | 600 | 27.176 | 22.998 | 4967.323 | 923.713 | 6.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 5 | 6 | 55682 | 8129 | 12 | 881 | 0.000 | 0.000 | 6631.687 | 1132.894 | 7.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 5 | 5 | 50655 | 5312 | 12 | 702 | 0.000 | 0.000 | 5483.030 | 1117.897 | 6.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 4 | 4 | 50801 | 5390 | 5511 | 611 | 45.694 | 28.286 | 6109.225 | 1605.710 | 8.0 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37586 | 6175 | 3970 | 758 | 50.306 | 43.149 | 5523.698 | 1016.738 | 6.8 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 5 | 7 | 58974 | 8518 | 12 | 1069 | 0.000 | 0.000 | 7399.852 | 1149.358 | 8.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 5 | 7 | 58366 | 8261 | 12 | 966 | 0.000 | 0.000 | 7909.720 | 1208.056 | 9.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 37097 | 3684 | 3783 | 483 | 28.072 | 19.641 | 4976.430 | 878.058 | 6.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37102 | 3564 | 3782 | 451 | 26.885 | 18.967 | 4849.712 | 851.814 | 5.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 5 | 5 | 47689 | 3824 | 12 | 522 | 0.000 | 0.000 | 4189.616 | 1119.949 | 5.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 5 | 6 | 48963 | 3967 | 12 | 529 | 0.000 | 0.000 | 3989.652 | 1149.985 | 5.1 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 36971 | 4702 | 3538 | 495 | 27.285 | 22.199 | 4018.994 | 918.756 | 5.2 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 36978 | 4657 | 3540 | 489 | 33.796 | 21.738 | 3869.381 | 861.128 | 5.0 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 1 | yes | 4 | 4 | 38615 | 4080 | 10 | 422 | 0.000 | 0.000 | 3289.587 | 1095.265 | 4.3 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | pi | 2 | yes | 4 | 4 | 38803 | 4178 | 10 | 452 | 0.000 | 0.000 | 3751.376 | 1166.788 | 4.9 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 53747 | 10758 | 6550 | 1642 | 36.172 | 46.152 | 9819.460 | 1364.247 | 11.5 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | femtoclaw | 2 | yes | 4 | 6 | 53521 | 9398 | 6588 | 1316 | 36.049 | 41.468 | 7936.622 | 1273.543 | 9.5 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 1 | yes | 5 | 8 | 59901 | 6812 | 12 | 1382 | 0.000 | 0.000 | 7963.407 | 1116.699 | 9.0 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | pi | 2 | yes | 5 | 8 | 59924 | 6890 | 12 | 1426 | 0.000 | 0.000 | 8044.976 | 1139.498 | 9.1 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 5 | 39064 | 9829 | 4478 | 1906 | 28.429 | 42.910 | 9924.442 | 1628.371 | 11.9 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 5 | 39118 | 8803 | 4499 | 1912 | 38.286 | 45.430 | 9304.546 | 1020.176 | 10.6 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 1 | yes | 6 | 8 | 82262 | 13283 | 14 | 2044 | 0.000 | 0.000 | 12413.909 | 1210.532 | 13.6 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | pi | 2 | yes | 6 | 8 | 82309 | 13253 | 14 | 2025 | 0.000 | 0.000 | 11617.937 | 1232.579 | 12.8 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 1 | yes | 5 | 7 | 68447 | 13784 | 9316 | 2547 | 50.316 | 56.570 | 13682.969 | 1582.990 | 15.6 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37537 | 8228 | 3994 | 1736 | 27.789 | 32.549 | 9189.898 | 971.444 | 10.4 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 1 | yes | 5 | 6 | 63600 | 10565 | 12 | 1736 | 0.000 | 0.000 | 9724.470 | 1177.716 | 10.8 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | pi | 2 | yes | 5 | 5 | 57960 | 8230 | 12 | 1425 | 0.000 | 0.000 | 9332.967 | 1150.463 | 10.4 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 1 | yes | 4 | 4 | 51977 | 13231 | 5938 | 2541 | 44.121 | 51.324 | 14441.541 | 1294.180 | 16.0 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | femtoclaw | 2 | yes | 4 | 4 | 49352 | 11093 | 4757 | 1964 | 36.053 | 45.003 | 11001.364 | 1177.471 | 12.4 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 1 | yes | 4 | 5 | 55796 | 11207 | 10 | 2146 | 0.000 | 0.000 | 12620.353 | 1157.324 | 13.7 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | pi | 2 | yes | 6 | 7 | 79085 | 13073 | 14 | 2148 | 0.000 | 0.000 | 13013.828 | 1148.723 | 14.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23717 | 5276 | 2148 | 889 | 18.907 | 24.865 | 4868.333 | 666.666 | 5.8 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23728 | 4911 | 2142 | 747 | 17.690 | 20.680 | 4233.434 | 643.848 | 5.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 4 | 6 | 39751 | 5089 | 10 | 791 | 0.000 | 0.000 | 6609.837 | 1186.755 | 7.7 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | yes | 6 | 8 | 73418 | 10955 | 14 | 1348 | 0.000 | 0.000 | 9584.311 | 1344.705 | 10.9 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 52982 | 11728 | 6266 | 2039 | 47.172 | 51.073 | 10977.879 | 1334.124 | 12.7 s |  |
| write-program-guessed-language | medium | write-program | no | femtoclaw | 2 | yes | 4 | 6 | 52983 | 12599 | 6272 | 2196 | 36.288 | 55.950 | 11138.336 | 1309.251 | 12.7 s |  |
| write-program-guessed-language | medium | write-program | no | pi | 1 | yes | 5 | 8 | 69573 | 12176 | 12 | 1867 | 0.000 | 0.000 | 10283.518 | 1164.749 | 11.4 s |  |
| write-program-guessed-language | medium | write-program | no | pi | 2 | yes | 5 | 7 | 70040 | 12163 | 12 | 1861 | 0.000 | 0.000 | 11378.212 | 1156.412 | 12.5 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23255 | 1654 | 1884 | 249 | 17.852 | 9.603 | 2206.152 | 574.685 | 3.0 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23255 | 1648 | 1884 | 244 | 27.089 | 12.672 | 2156.250 | 623.053 | 3.0 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 4 | 5 | 38420 | 5448 | 10 | 473 | 0.000 | 0.000 | 3403.113 | 1115.279 | 4.5 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 4 | 4 | 36935 | 4100 | 10 | 356 | 0.000 | 0.000 | 3616.133 | 1083.421 | 4.6 s |  |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 1 | no | 2 | 2 | 25218 | 8548 | 2628 | 2013 | 20.360 | 32.926 | 9601.828 | 800.634 | 10.7 s | not solved: cx change.cx printed '87 cents:
VALUE 25 3
VALUE 10 1
VALUE 1 2
coins 6
30 cents:
VALUE 25 1
VALUE 5 1
coins 2', want '87 cents:
25 x 3
10 x 1
1 x 2
coins 6
30 cents:
25 x 1
5 x 1
coins 2' |
| write-program-no-file-written | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 54291 | 12995 | 6852 | 2859 | 37.854 | 53.337 | 13950.325 | 1467.218 | 15.7 s |  |
VALUE 25 3
VALUE 10 1
VALUE 1 2
coins 6
30 cents:
VALUE 25 1
VALUE 5 1
coins 2', want '87 cents:
25 x 3
10 x 1
1 x 2
coins 6
30 cents:
25 x 1
5 x 1
coins 2' |
| write-program-no-file-written | medium | write-program | no | pi | 1 | yes | 10 | 12 | 194005 | 19661 | 22 | 3026 | 0.000 | 0.000 | 15277.553 | 1348.284 | 16.6 s |  |
| write-program-no-file-written | medium | write-program | no | pi | 2 | yes | 4 | 5 | 54826 | 10212 | 10 | 1777 | 0.000 | 0.000 | 8420.874 | 1159.221 | 9.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23903 | 4381 | 2125 | 882 | 18.335 | 19.349 | 4574.669 | 671.560 | 5.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23903 | 4525 | 2126 | 889 | 18.596 | 20.517 | 4492.026 | 710.993 | 5.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 4 | 31788 | 5962 | 8 | 955 | 0.000 | 0.000 | 4675.221 | 1142.953 | 5.8 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | yes | 3 | 4 | 31896 | 5882 | 8 | 919 | 0.000 | 0.000 | 4400.340 | 1137.935 | 5.5 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 24687 | 6813 | 2488 | 1503 | 25.865 | 28.938 | 6997.720 | 750.400 | 8.0 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 24642 | 6931 | 2476 | 1482 | 18.756 | 27.018 | 6542.193 | 733.732 | 7.5 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 5 | 5 | 71277 | 11722 | 12 | 1893 | 0.000 | 0.000 | 10549.554 | 1140.343 | 11.6 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 2 | yes | 8 | 12 | 139383 | 18091 | 18 | 3533 | 0.000 | 0.000 | 19356.633 | 1301.333 | 20.6 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 49408 | 5352 | 5052 | 670 | 36.543 | 27.663 | 5397.031 | 1122.462 | 6.8 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 49300 | 5256 | 5004 | 632 | 38.970 | 26.094 | 4957.212 | 1068.610 | 6.3 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 6 | 8 | 69595 | 8613 | 14 | 957 | 0.000 | 0.000 | 6575.288 | 1278.953 | 7.8 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 5 | 8 | 55157 | 8154 | 12 | 1022 | 0.000 | 0.000 | 6567.942 | 1152.862 | 7.7 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 1 | yes | 6 | 8 | 82505 | 16761 | 10286 | 3009 | 56.903 | 70.714 | 15997.157 | 1900.043 | 18.2 s |  |
| write-program-string-ops | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 53601 | 15290 | 6114 | 3003 | 38.349 | 66.222 | 14824.321 | 1369.952 | 16.5 s |  |
unique 4', want 'ana, bo, cy
unique 3' |
| write-program-string-ops | medium | write-program | no | pi | 1 | yes | 6 | 7 | 82364 | 14278 | 14 | 2457 | 0.000 | 0.000 | 14017.900 | 1175.636 | 15.1 s |  |
| write-program-string-ops | medium | write-program | no | pi | 2 | yes | 6 | 7 | 75725 | 12385 | 14 | 1872 | 0.000 | 0.000 | 10731.928 | 1134.275 | 11.8 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 2 | 2 | 24297 | 6509 | 2236 | 1416 | 18.134 | 25.501 | 7503.541 | 747.271 | 8.5 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | no | 2 | 3 | 24442 | 7274 | 2344 | 1435 | 18.667 | 30.123 | 7120.888 | 743.455 | 8.1 s | not solved: data.txt was changed |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 6 | 6 | 84235 | 12545 | 14 | 1443 | 0.000 | 0.000 | 10843.094 | 1154.099 | 11.9 s |  |
| write-script-count-lines | easy | write-script | no | pi | 2 | yes | 5 | 6 | 61937 | 9897 | 12 | 1149 | 0.000 | 0.000 | 7881.521 | 1143.577 | 9.0 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 1 | no | 2 | 3 | 24134 | 17870 | 2114 | 5136 | 19.481 | 59.373 | 23256.880 | 727.754 | 24.3 s | the agent ended with exit status 1. not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | femtoclaw | 2 | no | 1 | 0 | 11796 | 14716 | 969 | 4096 | 8.746 | 43.324 | 18323.036 | 474.628 | 19.0 s | the agent ended with exit status 1. not solved: readings.cx is missing |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 1 | yes | 10 | 9 | 211603 | 26845 | 22 | 4704 | 0.000 | 0.000 | 28460.389 | 1241.909 | 29.6 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | pi | 2 | no | 3 | 2 | 28193 | 16861 | 8 | 4240 | 0.000 | 0.000 | 21969.754 | 1155.290 | 23.1 s | not solved: readings.cx is missing |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 2 | 2 | 24914 | 7862 | 2500 | 1689 | 35.972 | 31.464 | 8205.348 | 882.840 | 9.3 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | yes | 3 | 3 | 38352 | 11077 | 4146 | 2260 | 32.796 | 43.393 | 10789.354 | 1045.035 | 12.1 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 5 | 6 | 63588 | 11406 | 12 | 2033 | 0.000 | 0.000 | 10365.068 | 1141.553 | 11.5 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 2 | yes | 6 | 7 | 79091 | 12682 | 14 | 1933 | 0.000 | 0.000 | 11034.505 | 1162.985 | 12.1 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 1 | yes | 5 | 8 | 65512 | 19128 | 7503 | 4001 | 47.886 | 86.204 | 20032.547 | 1772.291 | 22.1 s |  |
| write-script-integer-conversion | hard | write-script | no | femtoclaw | 2 | yes | 6 | 9 | 84224 | 29767 | 11399 | 6961 | 61.259 | 108.455 | 33814.361 | 2148.559 | 36.4 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 1 | yes | 16 | 15 | 274171 | 27326 | 34 | 4473 | 0.000 | 0.000 | 28911.436 | 1301.594 | 30.2 s |  |
| write-script-integer-conversion | hard | write-script | no | pi | 2 | yes | 16 | 20 | 469650 | 37846 | 34 | 6824 | 0.000 | 0.000 | 38467.828 | 1389.759 | 39.8 s |  |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 1 | no | 3 | 5 | 37492 | 20500 | 3608 | 5631 | 31.105 | 72.859 | 26021.044 | 1082.926 | 27.4 s | not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | femtoclaw | 2 | no | 6 | 8 | 81277 | 27047 | 9508 | 6604 | 59.958 | 99.140 | 34522.373 | 2138.268 | 37.0 s | not solved: stock.cx is missing |
| write-script-overwrote-input-data | hard | write-script | no | pi | 1 | yes | 25 | 38 | 1076627 | 69627 | 52 | 12522 | 0.000 | 0.000 | 62000.539 | 1766.261 | 63.7 s |  |
| write-script-overwrote-input-data | hard | write-script | no | pi | 2 | yes | 20 | 20 | 584876 | 50807 | 42 | 10854 | 0.000 | 0.000 | 51132.357 | 1431.254 | 52.5 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | yes | 6 | 7 | 83416 | 26168 | 10555 | 6040 | 57.570 | 103.006 | 29798.110 | 2204.867 | 32.4 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | yes | 6 | 8 | 84006 | 25276 | 10897 | 5689 | 60.766 | 95.902 | 26961.577 | 2516.407 | 29.8 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 9 | 12 | 183292 | 23562 | 20 | 4987 | 0.000 | 0.000 | 22146.041 | 1762.252 | 23.9 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | yes | 9 | 11 | 165088 | 22314 | 20 | 3830 | 0.000 | 0.000 | 21650.145 | 1212.246 | 22.8 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 49 of 53 | 15 of 16 | 21 of 22 | 13 of 15 | 8 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 3 of 6 | 5 of 5 | 3 of 3 |
| pi | 50 of 53 | 16 of 16 | 20 of 22 | 14 of 15 | 9 of 9 | 10 of 10 | 8 of 8 | 6 of 6 | 6 of 6 | 5 of 6 | 3 of 5 | 3 of 3 |

Each task ran 2 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 49 of 53 tasks; easy 15 of 16, medium 21 of 22, hard 13 of 15; write-program 8 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 3 of 6, report 5 of 5, multi-file 3 of 3
summary pi: solved 50 of 53 tasks; easy 16 of 16, medium 20 of 22, hard 14 of 15; write-program 9 of 9, fix-bug 10 of 10, run-and-debug 8 of 8, organize-files 6 of 6, follow-instructions 6 of 6, write-script 5 of 6, report 3 of 5, multi-file 3 of 3
