# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-30 18:12 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.2669 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 5 | 7 | 62430 | 6228 | 6342 | 727 | 46.347 | 33.988 | 7157.021 | 1406.423 | 8.8 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 6 | 37073 | 3925 | 3784 | 651 | 28.991 | 21.703 | 4489.277 | 885.311 | 5.7 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 6 | 37079 | 3916 | 3778 | 640 | 29.015 | 21.208 | 6044.210 | 828.979 | 7.1 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 8 | 13 | 97535 | 12872 | 18 | 1705 | 0.000 | 0.000 | 9688.367 | 1330.753 | 11.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 7 | 11 | 78773 | 10160 | 16 | 1292 | 0.000 | 0.000 | 8020.967 | 1251.508 | 9.2 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 3 | yes | 8 | 11 | 95429 | 11339 | 18 | 1146 | 0.000 | 0.000 | 7268.340 | 1238.406 | 8.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35155 | 2149 | 2856 | 245 | 27.125 | 12.884 | 4248.346 | 757.463 | 5.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35155 | 2149 | 2856 | 245 | 31.141 | 14.498 | 4129.012 | 763.599 | 5.1 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 35155 | 2149 | 2856 | 245 | 32.723 | 16.693 | 3593.237 | 794.523 | 4.6 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 5 | 4 | 43790 | 3361 | 12 | 347 | 0.000 | 0.000 | 4073.790 | 1204.821 | 5.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34278 | 2745 | 10 | 338 | 0.000 | 0.000 | 3439.396 | 1106.549 | 4.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 3 | yes | 5 | 4 | 45897 | 4344 | 12 | 380 | 0.000 | 0.000 | 4620.766 | 1115.420 | 5.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 36159 | 2595 | 3266 | 396 | 27.040 | 15.051 | 4030.708 | 810.283 | 5.1 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 36155 | 2641 | 3264 | 408 | 32.313 | 14.840 | 4910.521 | 807.034 | 5.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 36148 | 2644 | 3261 | 415 | 28.691 | 16.742 | 4133.430 | 887.723 | 5.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 7 | 7 | 83985 | 10582 | 16 | 1028 | 0.000 | 0.000 | 6823.845 | 1176.421 | 7.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 5 | 6 | 52977 | 6683 | 12 | 778 | 0.000 | 0.000 | 5248.744 | 1220.138 | 6.4 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 3 | yes | 6 | 6 | 67789 | 9252 | 14 | 1077 | 0.000 | 0.000 | 6568.657 | 1198.950 | 7.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 35121 | 2135 | 2826 | 254 | 26.884 | 13.003 | 2697.589 | 753.274 | 3.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 35121 | 3185 | 2826 | 294 | 29.612 | 18.698 | 3318.094 | 765.808 | 4.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 4 | 3 | 47630 | 2744 | 4032 | 296 | 35.715 | 16.889 | 3561.086 | 969.600 | 4.8 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 34814 | 2902 | 10 | 373 | 0.000 | 0.000 | 2622.718 | 1096.577 | 3.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 34814 | 2864 | 10 | 364 | 0.000 | 0.000 | 2519.189 | 1095.360 | 3.6 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 34814 | 2886 | 10 | 373 | 0.000 | 0.000 | 2475.512 | 1056.075 | 3.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35451 | 2312 | 2999 | 319 | 26.961 | 14.332 | 3150.911 | 842.440 | 4.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35465 | 2346 | 3011 | 342 | 34.397 | 18.765 | 3131.761 | 827.495 | 4.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 35456 | 2348 | 3007 | 342 | 35.379 | 14.697 | 3219.269 | 789.165 | 4.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 5 | 6 | 49697 | 6497 | 12 | 675 | 0.000 | 0.000 | 4984.039 | 1171.304 | 6.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 5 | 4 | 44531 | 3529 | 12 | 439 | 0.000 | 0.000 | 4019.934 | 1146.083 | 5.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 3 | yes | 5 | 4 | 44687 | 3545 | 12 | 448 | 0.000 | 0.000 | 4009.786 | 1477.508 | 5.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 52735 | 9373 | 6459 | 1456 | 41.306 | 42.158 | 8889.853 | 1306.334 | 10.5 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 4 | 7 | 52938 | 9842 | 6554 | 1581 | 37.836 | 44.646 | 14975.636 | 1284.516 | 16.5 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 4 | 6 | 52737 | 10049 | 6459 | 1615 | 40.238 | 49.651 | 12044.023 | 1269.806 | 13.6 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 4 | 6 | 45606 | 6834 | 10 | 1246 | 0.000 | 0.000 | 6745.780 | 1091.941 | 7.8 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 4 | 6 | 47048 | 8060 | 10 | 1166 | 0.000 | 0.000 | 6850.744 | 1214.844 | 8.0 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 3 | yes | 5 | 8 | 68260 | 11104 | 12 | 1647 | 0.000 | 0.000 | 9685.804 | 1259.558 | 10.9 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 24162 | 4913 | 2258 | 1064 | 19.543 | 22.041 | 6705.912 | 692.142 | 7.6 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 24109 | 4327 | 2242 | 813 | 19.856 | 19.308 | 5189.700 | 654.704 | 6.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | no | 2 | 2 | 24178 | 4490 | 2264 | 936 | 20.436 | 20.199 | 5480.840 | 737.219 | 6.4 s | not solved: table.cx still contains '100' |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 4 | 5 | 48173 | 8364 | 10 | 1112 | 0.000 | 0.000 | 6227.632 | 1273.268 | 7.4 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | yes | 4 | 5 | 48177 | 8371 | 10 | 1126 | 0.000 | 0.000 | 6522.149 | 1179.523 | 7.7 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 3 | yes | 5 | 5 | 62629 | 8743 | 12 | 1085 | 0.000 | 0.000 | 6456.876 | 1234.353 | 7.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 35416 | 2117 | 2910 | 245 | 33.147 | 13.582 | 2780.422 | 804.100 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 35416 | 3015 | 2910 | 256 | 27.893 | 17.969 | 2845.611 | 803.581 | 3.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 35416 | 2117 | 2910 | 245 | 32.922 | 14.519 | 2795.615 | 838.636 | 3.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 4 | 3 | 35008 | 2786 | 10 | 344 | 0.000 | 0.000 | 2830.548 | 1119.046 | 3.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 3 | 2 | 25424 | 2067 | 8 | 226 | 0.000 | 0.000 | 1974.892 | 1314.405 | 3.2 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 3 | yes | 3 | 2 | 25424 | 2073 | 8 | 227 | 0.000 | 0.000 | 1971.856 | 1212.184 | 3.1 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 4 | 36747 | 4733 | 3613 | 568 | 28.283 | 24.440 | 3965.949 | 976.198 | 5.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 4 | 36733 | 3617 | 3608 | 510 | 29.568 | 20.108 | 3704.983 | 940.456 | 4.9 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 4 | 36747 | 3665 | 3613 | 520 | 29.211 | 22.005 | 3588.799 | 912.970 | 4.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 6 | 7 | 68754 | 8887 | 14 | 968 | 0.000 | 0.000 | 6074.597 | 1179.829 | 7.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 6 | 7 | 66970 | 7344 | 14 | 857 | 0.000 | 0.000 | 5608.696 | 1164.415 | 6.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 3 | yes | 6 | 7 | 68513 | 8766 | 14 | 946 | 0.000 | 0.000 | 6216.225 | 1208.247 | 7.4 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 5 | 6 | 64249 | 11910 | 6813 | 1913 | 51.022 | 59.824 | 11734.281 | 1605.669 | 13.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 5 | 6 | 63962 | 10976 | 6706 | 1643 | 48.152 | 49.585 | 12278.490 | 1510.336 | 14.1 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | yes | 5 | 6 | 63880 | 10758 | 6678 | 1855 | 47.658 | 49.620 | 19823.277 | 1472.643 | 21.6 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 6 | 9 | 81249 | 12576 | 14 | 1637 | 0.000 | 0.000 | 8494.769 | 1177.383 | 9.6 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | yes | 6 | 9 | 76233 | 10683 | 14 | 1324 | 0.000 | 0.000 | 7171.968 | 1143.057 | 8.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 3 | yes | 6 | 9 | 76104 | 10847 | 14 | 1360 | 0.000 | 0.000 | 7555.908 | 1189.008 | 8.7 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 23735 | 3789 | 2088 | 684 | 23.669 | 17.075 | 3840.442 | 667.621 | 4.8 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 23742 | 4787 | 2090 | 680 | 19.594 | 19.832 | 4020.200 | 640.076 | 4.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | yes | 2 | 2 | 23726 | 3570 | 2083 | 618 | 18.198 | 16.426 | 3717.193 | 623.669 | 4.6 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 3 | 3 | 30762 | 5373 | 8 | 726 | 0.000 | 0.000 | 5766.689 | 1150.883 | 6.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | yes | 3 | 4 | 31707 | 5840 | 8 | 795 | 0.000 | 0.000 | 5131.033 | 1137.070 | 6.2 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 3 | yes | 3 | 4 | 31423 | 5519 | 8 | 735 | 0.000 | 0.000 | 5292.118 | 1335.634 | 6.6 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 36038 | 4526 | 3314 | 493 | 28.005 | 24.933 | 3820.150 | 868.453 | 4.9 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 4 | 4 | 48566 | 5514 | 4531 | 593 | 39.357 | 26.658 | 4781.169 | 1059.336 | 6.1 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 35927 | 4552 | 3280 | 497 | 27.816 | 23.272 | 3634.311 | 824.474 | 4.7 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 4 | 4 | 37174 | 3989 | 10 | 432 | 0.000 | 0.000 | 3075.526 | 1093.539 | 4.1 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 4 | 4 | 38304 | 4552 | 10 | 567 | 0.000 | 0.000 | 3898.668 | 1135.332 | 5.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 3 | yes | 5 | 7 | 54844 | 8305 | 12 | 939 | 0.000 | 0.000 | 5929.252 | 1423.064 | 7.3 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 2 | 35098 | 2168 | 2802 | 245 | 35.977 | 18.572 | 2969.288 | 850.907 | 4.1 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 2 | 35098 | 2168 | 2802 | 245 | 26.947 | 12.949 | 2820.693 | 769.530 | 3.8 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 2 | 35098 | 2168 | 2802 | 245 | 27.889 | 14.263 | 2811.474 | 763.780 | 3.8 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 5 | 6 | 48583 | 6126 | 12 | 513 | 0.000 | 0.000 | 3987.781 | 1141.841 | 5.1 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 5 | 5 | 46758 | 4757 | 12 | 422 | 0.000 | 0.000 | 3845.256 | 1166.365 | 5.0 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 3 | yes | 5 | 5 | 48007 | 6089 | 12 | 496 | 0.000 | 0.000 | 4042.603 | 1443.629 | 5.4 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 5 | 36457 | 4011 | 3446 | 605 | 29.874 | 24.343 | 6865.352 | 870.845 | 8.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 5 | 36457 | 3938 | 3446 | 582 | 28.089 | 20.068 | 6897.809 | 841.446 | 8.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 5 | 36457 | 3857 | 3446 | 563 | 44.707 | 34.898 | 4616.626 | 912.830 | 5.8 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 6 | 8 | 68689 | 9081 | 14 | 1070 | 0.000 | 0.000 | 6325.399 | 1188.038 | 7.5 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 5 | 6 | 50812 | 5240 | 12 | 702 | 0.000 | 0.000 | 4536.572 | 1129.828 | 5.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 3 | yes | 5 | 9 | 54494 | 7179 | 12 | 975 | 0.000 | 0.000 | 5694.641 | 1160.604 | 6.8 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 49391 | 6328 | 4887 | 869 | 38.865 | 33.610 | 7121.949 | 1066.118 | 8.4 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 5 | 49585 | 5807 | 4945 | 735 | 38.138 | 29.120 | 5900.561 | 1132.629 | 7.3 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 4 | 5 | 49173 | 7050 | 4821 | 837 | 38.311 | 32.579 | 6008.358 | 1089.520 | 7.4 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 3 | 5 | 27675 | 4005 | 8 | 681 | 0.000 | 0.000 | 3820.774 | 1309.201 | 5.1 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 3 | 5 | 27847 | 4258 | 8 | 752 | 0.000 | 0.000 | 4456.056 | 1524.876 | 5.9 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 3 | yes | 3 | 5 | 28051 | 4441 | 8 | 823 | 0.000 | 0.000 | 4547.907 | 1187.406 | 5.7 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 8 | 52295 | 8039 | 6128 | 1264 | 36.796 | 39.113 | 8248.843 | 1257.965 | 9.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 5 | 9 | 67783 | 7515 | 8684 | 1233 | 59.969 | 43.269 | 8372.770 | 1805.349 | 10.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 5 | 9 | 67783 | 7273 | 8684 | 1164 | 50.311 | 39.501 | 7691.988 | 1516.695 | 9.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 6 | 12 | 81498 | 11354 | 14 | 1533 | 0.000 | 0.000 | 7810.692 | 1151.680 | 8.9 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 5 | 9 | 58030 | 7464 | 12 | 1203 | 0.000 | 0.000 | 6243.991 | 1168.083 | 7.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 3 | yes | 6 | 13 | 82182 | 11474 | 14 | 1573 | 0.000 | 0.000 | 8471.064 | 1172.967 | 9.6 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 3 | 5 | 37551 | 3615 | 3787 | 499 | 28.601 | 21.023 | 3576.007 | 876.101 | 4.7 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 4 | 5 | 50832 | 5171 | 5238 | 548 | 39.232 | 28.284 | 4509.192 | 1158.426 | 6.0 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 3 | yes | 3 | 5 | 37551 | 4599 | 3787 | 523 | 27.134 | 24.858 | 3723.310 | 941.664 | 4.9 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | no | 5 | 6 | 51645 | 4859 | 12 | 573 | 0.000 | 0.000 | 3817.890 | 1081.186 | 4.8 s | not solved: the report: TESTS says 'not-run', the agent called run_cx or check: true, want ran |
| report-change-one-setting | medium | report | no | pi | 2 | yes | 5 | 6 | 51799 | 4921 | 12 | 621 | 0.000 | 0.000 | 4082.751 | 1127.598 | 5.2 s |  |
| report-change-one-setting | medium | report | no | pi | 3 | yes | 5 | 6 | 51343 | 4804 | 12 | 594 | 0.000 | 0.000 | 4021.872 | 1158.394 | 5.1 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 3 | 6 | 38673 | 6696 | 4341 | 982 | 31.027 | 33.466 | 5218.293 | 1012.748 | 6.5 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | no | 3 | 6 | 38715 | 6881 | 4338 | 1235 | 27.579 | 29.949 | 6837.500 | 998.064 | 8.1 s | not solved: the report: TESTS says 'not-run', the agent called run_cx or check: true, want ran |
| report-fix-and-changelog | hard | report | no | femtoclaw | 3 | yes | 3 | 6 | 38632 | 5650 | 4302 | 957 | 28.327 | 27.879 | 5404.984 | 947.749 | 6.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 5 | 9 | 62232 | 9793 | 12 | 1474 | 0.000 | 0.000 | 11856.094 | 1205.240 | 13.0 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 6 | 10 | 80111 | 11859 | 14 | 1693 | 0.000 | 0.000 | 12309.814 | 1194.090 | 13.5 s |  |
| report-fix-and-changelog | hard | report | no | pi | 3 | yes | 7 | 11 | 98204 | 13486 | 16 | 1670 | 0.000 | 0.000 | 12454.334 | 1209.703 | 13.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 3 | 3 | 36067 | 2273 | 3183 | 329 | 27.788 | 15.239 | 3463.724 | 835.796 | 4.5 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 3 | 3 | 36067 | 2245 | 3183 | 315 | 28.300 | 14.949 | 3511.070 | 845.299 | 4.6 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 3 | yes | 3 | 3 | 36067 | 2277 | 3183 | 327 | 27.602 | 14.762 | 3276.781 | 850.791 | 4.4 s |  |
| report-fix-typo | easy | report | no | pi | 1 | no | 4 | 5 | 37464 | 4491 | 10 | 505 | 0.000 | 0.000 | 5368.054 | 1165.361 | 6.5 s | not solved: the report: TESTS says 'not-run', the agent called run_cx or check: true, want ran |
| report-fix-typo | easy | report | no | pi | 2 | yes | 6 | 6 | 62300 | 6771 | 14 | 589 | 0.000 | 0.000 | 6354.994 | 1403.143 | 7.7 s |  |
| report-fix-typo | easy | report | no | pi | 3 | yes | 5 | 5 | 49611 | 8077 | 12 | 779 | 0.000 | 0.000 | 7025.672 | 1821.497 | 8.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 55013 | 8014 | 7426 | 1190 | 37.677 | 38.860 | 7245.713 | 1331.561 | 8.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 4 | 6 | 54961 | 7755 | 7424 | 1097 | 39.812 | 44.812 | 7164.391 | 1391.781 | 8.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 4 | 6 | 55434 | 8181 | 7546 | 1226 | 41.753 | 58.773 | 7889.701 | 2808.483 | 11.0 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 6 | 8 | 81482 | 9282 | 14 | 1349 | 0.000 | 0.000 | 12508.894 | 5939.375 | 18.4 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 64853 | 8807 | 12 | 1327 | 0.000 | 0.000 | 9103.977 | 7425.228 | 16.5 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 3 | yes | 6 | 8 | 80624 | 9120 | 14 | 1288 | 0.000 | 0.000 | 13220.213 | 4642.172 | 17.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 36614 | 5115 | 3457 | 600 | 175.986 | 103.938 | 6868.939 | 7128.853 | 15.4 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 36661 | 3937 | 3501 | 567 | 61.026 | 26.651 | 6058.437 | 1244.999 | 8.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 36628 | 5019 | 3461 | 572 | 29.376 | 23.947 | 4979.171 | 1046.724 | 6.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 5 | 6 | 55620 | 8166 | 12 | 878 | 0.000 | 0.000 | 6601.920 | 1288.711 | 7.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 5 | 6 | 56001 | 8097 | 12 | 818 | 0.000 | 0.000 | 6217.545 | 1224.134 | 7.4 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 3 | yes | 5 | 6 | 55267 | 7921 | 12 | 817 | 0.000 | 0.000 | 6239.657 | 1248.828 | 7.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 37555 | 6052 | 3951 | 704 | 29.465 | 30.480 | 5350.391 | 1015.097 | 6.6 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37589 | 5946 | 3970 | 676 | 33.997 | 26.920 | 4956.080 | 993.411 | 6.2 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 37625 | 6196 | 3989 | 763 | 41.272 | 28.685 | 5557.879 | 1076.366 | 6.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 5 | 6 | 61456 | 8829 | 12 | 838 | 0.000 | 0.000 | 9382.571 | 5546.212 | 14.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 5 | 7 | 58353 | 8134 | 12 | 937 | 0.000 | 0.000 | 6994.287 | 5384.460 | 12.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 3 | yes | 5 | 7 | 59593 | 8274 | 12 | 955 | 0.000 | 0.000 | 8343.717 | 3970.910 | 12.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 37102 | 3617 | 3786 | 463 | 139.459 | 140.523 | 8287.019 | 1878.378 | 10.9 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37090 | 2669 | 3779 | 445 | 163.915 | 63.282 | 9557.045 | 2278.950 | 13.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 37102 | 3655 | 3786 | 494 | 174.040 | 171.426 | 8830.539 | 2154.613 | 12.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 5 | 6 | 48997 | 4003 | 12 | 546 | 0.000 | 0.000 | 3907.637 | 1232.818 | 5.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 5 | 6 | 48912 | 4018 | 12 | 571 | 0.000 | 0.000 | 4214.514 | 1580.365 | 5.7 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 3 | yes | 5 | 5 | 47959 | 3868 | 12 | 532 | 0.000 | 0.000 | 4390.363 | 2758.998 | 7.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23680 | 5208 | 2142 | 939 | 61.067 | 45.159 | 5562.503 | 878.925 | 7.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | yes | 3 | 3 | 36294 | 5787 | 3516 | 888 | 47.908 | 47.659 | 5792.601 | 3049.084 | 9.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 23694 | 4696 | 2147 | 737 | 40.462 | 50.423 | 4599.158 | 1571.579 | 6.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 7 | 8 | 90845 | 11837 | 16 | 1494 | 0.000 | 0.000 | 11626.149 | 3065.314 | 14.6 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | yes | 5 | 5 | 58814 | 8927 | 12 | 865 | 0.000 | 0.000 | 7187.899 | 2952.254 | 10.1 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 3 | yes | 4 | 4 | 44780 | 6738 | 10 | 1000 | 0.000 | 0.000 | 9230.739 | 2250.524 | 11.4 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23255 | 1640 | 1884 | 242 | 27.003 | 9.869 | 2411.465 | 604.509 | 3.2 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23255 | 1638 | 1884 | 241 | 19.398 | 12.577 | 2227.219 | 869.206 | 3.3 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 23255 | 1649 | 1884 | 246 | 47.002 | 13.999 | 2428.149 | 994.864 | 3.7 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 4 | 4 | 36983 | 4193 | 10 | 379 | 0.000 | 0.000 | 3216.555 | 2432.135 | 5.6 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 4 | 4 | 36923 | 4036 | 10 | 347 | 0.000 | 0.000 | 3042.158 | 1186.329 | 4.2 s |  |
| write-program-hello | easy | write-program | no | pi | 3 | yes | 4 | 4 | 36933 | 4087 | 10 | 359 | 0.000 | 0.000 | 2976.826 | 1161.526 | 4.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23903 | 4163 | 2126 | 827 | 19.313 | 20.757 | 4191.017 | 704.209 | 5.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23895 | 4150 | 2123 | 819 | 20.563 | 21.935 | 4460.977 | 1846.434 | 6.6 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 23895 | 4167 | 2123 | 834 | 124.269 | 68.195 | 5562.768 | 1181.612 | 7.7 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 4 | 6 | 46092 | 6852 | 10 | 1026 | 0.000 | 0.000 | 5236.997 | 1230.986 | 6.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | yes | 3 | 4 | 31814 | 6015 | 8 | 968 | 0.000 | 0.000 | 4813.842 | 1271.962 | 6.0 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 3 | yes | 4 | 5 | 44709 | 6734 | 10 | 1018 | 0.000 | 0.000 | 5184.470 | 1143.534 | 6.3 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 24698 | 7184 | 2510 | 1579 | 20.372 | 45.307 | 7017.920 | 1465.117 | 8.8 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 24560 | 7365 | 2440 | 1600 | 46.804 | 57.594 | 7643.830 | 1038.345 | 10.0 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 24637 | 7036 | 2482 | 1546 | 22.903 | 34.728 | 6932.913 | 900.721 | 8.1 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 5 | 6 | 66471 | 11554 | 12 | 1904 | 0.000 | 0.000 | 10789.959 | 1706.918 | 12.4 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 2 | yes | 3 | 3 | 34573 | 7281 | 8 | 1392 | 0.000 | 0.000 | 9904.915 | 1154.165 | 11.0 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 3 | yes | 4 | 4 | 49331 | 7976 | 10 | 1526 | 0.000 | 0.000 | 9489.379 | 1429.445 | 10.9 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 49288 | 5260 | 4996 | 638 | 38.634 | 27.609 | 5099.925 | 1061.726 | 6.4 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 49300 | 5240 | 5004 | 631 | 39.028 | 26.730 | 4903.510 | 1062.460 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 4 | 5 | 49288 | 5312 | 4996 | 651 | 40.647 | 27.598 | 4994.877 | 1147.273 | 6.4 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 5 | 7 | 54067 | 7921 | 12 | 968 | 0.000 | 0.000 | 5748.628 | 2215.332 | 7.9 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 5 | 8 | 55012 | 8228 | 12 | 1053 | 0.000 | 0.000 | 6581.414 | 2187.263 | 8.7 s |  |
| write-program-square-function | medium | write-program | no | pi | 3 | yes | 6 | 8 | 70634 | 9903 | 14 | 996 | 0.000 | 0.000 | 6603.253 | 3953.279 | 10.5 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 2 | 2 | 24194 | 6982 | 2202 | 1314 | 21.325 | 44.229 | 6769.463 | 1549.787 | 8.7 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | yes | 4 | 5 | 51469 | 11369 | 5608 | 1917 | 77.419 | 125.283 | 11105.898 | 2696.476 | 14.5 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 3 | yes | 5 | 6 | 65735 | 12219 | 7570 | 1964 | 106.893 | 96.601 | 12388.149 | 2399.044 | 15.5 s |  |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 5 | 7 | 65300 | 10263 | 12 | 1590 | 0.000 | 0.000 | 9716.796 | 1395.363 | 11.1 s |  |
| write-script-count-lines | easy | write-script | no | pi | 2 | yes | 3 | 4 | 31206 | 4946 | 8 | 875 | 0.000 | 0.000 | 6761.545 | 1170.002 | 7.9 s |  |
| write-script-count-lines | easy | write-script | no | pi | 3 | yes | 5 | 6 | 68736 | 11384 | 12 | 1677 | 0.000 | 0.000 | 9337.271 | 1196.179 | 10.5 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 2 | 2 | 24924 | 12766 | 2468 | 3056 | 21.839 | 47.127 | 13973.977 | 876.659 | 15.1 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | yes | 2 | 2 | 24908 | 9665 | 2491 | 2230 | 19.652 | 39.308 | 10631.895 | 805.532 | 11.7 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 3 | yes | 2 | 2 | 24840 | 8131 | 2475 | 1733 | 20.591 | 33.673 | 8035.160 | 844.566 | 9.1 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 5 | 4 | 58369 | 9335 | 12 | 1360 | 0.000 | 0.000 | 7912.570 | 1161.125 | 9.0 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 2 | yes | 6 | 7 | 80912 | 11366 | 14 | 1807 | 0.000 | 0.000 | 10152.126 | 1182.135 | 11.3 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 3 | yes | 3 | 4 | 34384 | 6313 | 8 | 1383 | 0.000 | 0.000 | 6673.402 | 1232.845 | 7.9 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | yes | 6 | 11 | 88206 | 27810 | 12891 | 6645 | 72.247 | 126.498 | 33233.742 | 2494.246 | 36.1 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | yes | 5 | 10 | 74476 | 21083 | 11198 | 5024 | 50.971 | 82.341 | 24807.441 | 2168.411 | 27.3 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 3 | yes | 5 | 7 | 73495 | 22565 | 10668 | 5056 | 49.243 | 100.552 | 28304.603 | 2013.983 | 30.7 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 12 | 11 | 226771 | 24090 | 26 | 3876 | 0.000 | 0.000 | 21514.641 | 1543.161 | 23.0 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | yes | 12 | 12 | 226999 | 24900 | 26 | 3853 | 0.000 | 0.000 | 20547.118 | 1541.898 | 22.0 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 3 | yes | 15 | 18 | 338239 | 34827 | 32 | 4964 | 0.000 | 0.000 | 29304.459 | 1597.667 | 30.8 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
summary pi: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
