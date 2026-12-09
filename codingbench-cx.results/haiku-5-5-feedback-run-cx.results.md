# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-30 17:34 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.2765 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 47654 | 5392 | 4660 | 654 | 37.360 | 28.250 | 5368.903 | 1017.068 | 6.6 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 6 | 47661 | 5394 | 4677 | 675 | 37.152 | 27.234 | 5240.238 | 1010.285 | 6.5 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 6 | 47656 | 5391 | 4678 | 669 | 36.270 | 27.158 | 5720.302 | 1045.002 | 7.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 8 | 13 | 96984 | 14247 | 18 | 1800 | 0.000 | 0.000 | 13719.276 | 1321.590 | 15.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 8 | 13 | 97623 | 13037 | 18 | 1820 | 0.000 | 0.000 | 14589.488 | 1278.085 | 15.8 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 3 | yes | 8 | 13 | 96691 | 12672 | 18 | 1729 | 0.000 | 0.000 | 13155.214 | 1263.142 | 14.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 34291 | 2219 | 2889 | 293 | 28.236 | 14.236 | 3437.074 | 732.591 | 4.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 34291 | 2221 | 2889 | 298 | 27.679 | 13.957 | 3995.614 | 740.690 | 5.0 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 34291 | 2219 | 2889 | 293 | 28.880 | 16.778 | 3322.672 | 762.622 | 4.3 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 33206 | 2756 | 10 | 339 | 0.000 | 0.000 | 2917.276 | 1489.223 | 4.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 5 | 6 | 44601 | 4991 | 12 | 603 | 0.000 | 0.000 | 4236.611 | 1196.312 | 5.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 33206 | 2744 | 10 | 337 | 0.000 | 0.000 | 2880.847 | 1059.742 | 3.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 35237 | 3676 | 3266 | 480 | 28.357 | 19.097 | 3814.710 | 819.727 | 4.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 35248 | 3818 | 3268 | 523 | 28.120 | 19.526 | 3985.410 | 822.277 | 5.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 35226 | 3625 | 3266 | 476 | 26.854 | 17.925 | 3724.733 | 803.392 | 4.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 5 | 6 | 48401 | 7822 | 12 | 1145 | 0.000 | 0.000 | 7607.448 | 1164.772 | 8.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 7 | 9 | 78676 | 10778 | 16 | 1931 | 0.000 | 0.000 | 11280.137 | 1234.471 | 12.5 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 3 | yes | 6 | 7 | 62756 | 9656 | 14 | 1293 | 0.000 | 0.000 | 8698.437 | 1206.973 | 9.9 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 34236 | 2084 | 2826 | 240 | 26.609 | 13.277 | 2668.284 | 726.890 | 3.6 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 34236 | 2084 | 2826 | 240 | 29.304 | 13.951 | 2843.178 | 724.851 | 3.8 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 34236 | 2118 | 2826 | 247 | 27.089 | 12.733 | 2748.941 | 746.119 | 3.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 33742 | 2881 | 10 | 374 | 0.000 | 0.000 | 2978.848 | 1068.440 | 4.0 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 33742 | 2865 | 10 | 374 | 0.000 | 0.000 | 2848.539 | 1076.767 | 3.9 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 33742 | 2865 | 10 | 374 | 0.000 | 0.000 | 2915.172 | 1056.278 | 3.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 3 | 34598 | 3374 | 3041 | 413 | 28.271 | 17.913 | 3469.742 | 782.257 | 4.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 3 | 34577 | 3304 | 3028 | 382 | 26.703 | 17.498 | 3362.831 | 774.229 | 4.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 3 | 34609 | 3323 | 3046 | 395 | 30.296 | 18.540 | 3468.851 | 796.017 | 4.5 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 5 | 5 | 44323 | 3800 | 12 | 562 | 0.000 | 0.000 | 8198.469 | 1143.869 | 9.3 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 5 | 5 | 45519 | 5153 | 12 | 706 | 0.000 | 0.000 | 8011.232 | 1153.656 | 9.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 3 | yes | 5 | 5 | 44351 | 3792 | 12 | 564 | 0.000 | 0.000 | 6885.343 | 1154.167 | 8.0 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 6 | 37539 | 7505 | 4370 | 1276 | 26.433 | 33.807 | 6581.347 | 1001.880 | 7.8 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 5 | 37755 | 7957 | 4385 | 1408 | 35.026 | 35.722 | 7007.877 | 985.938 | 8.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 4 | 6 | 51520 | 10016 | 6433 | 1633 | 36.087 | 41.672 | 8962.962 | 1256.504 | 10.5 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 11 | 15 | 231398 | 27687 | 24 | 4442 | 0.000 | 0.000 | 25876.988 | 1310.211 | 27.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 7 | 11 | 115743 | 19040 | 16 | 2964 | 0.000 | 0.000 | 17860.319 | 1162.309 | 19.0 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 3 | yes | 6 | 10 | 89045 | 14482 | 14 | 2265 | 0.000 | 0.000 | 13878.687 | 1583.160 | 15.4 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 23519 | 5077 | 2242 | 1055 | 19.282 | 20.521 | 5714.030 | 656.214 | 6.6 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 23541 | 4687 | 2241 | 916 | 20.968 | 19.922 | 5019.237 | 656.094 | 5.9 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | yes | 2 | 2 | 23589 | 5314 | 2253 | 1118 | 19.962 | 20.951 | 5906.536 | 686.697 | 6.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 3 | 4 | 31097 | 5887 | 8 | 913 | 0.000 | 0.000 | 4778.730 | 1116.490 | 5.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | yes | 3 | 3 | 32471 | 6706 | 8 | 1091 | 0.000 | 0.000 | 5973.336 | 1133.963 | 7.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 3 | yes | 3 | 3 | 32694 | 6575 | 8 | 1074 | 0.000 | 0.000 | 5522.996 | 1155.725 | 6.6 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 34531 | 3151 | 2910 | 295 | 26.254 | 15.646 | 2938.436 | 760.115 | 3.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 34531 | 2090 | 2910 | 238 | 29.535 | 14.430 | 2876.856 | 727.911 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 34531 | 2117 | 2910 | 245 | 26.837 | 13.799 | 2796.782 | 739.695 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 24620 | 2077 | 8 | 225 | 0.000 | 0.000 | 2621.033 | 1096.203 | 3.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 3 | 2 | 24620 | 2051 | 8 | 223 | 0.000 | 0.000 | 2745.621 | 1105.419 | 3.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 3 | yes | 3 | 2 | 24620 | 2051 | 8 | 223 | 0.000 | 0.000 | 2549.694 | 1103.223 | 3.6 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 4 | 35862 | 4908 | 3613 | 620 | 27.529 | 24.082 | 4853.146 | 845.666 | 5.9 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 4 | 35933 | 4645 | 3669 | 581 | 28.262 | 21.971 | 4741.779 | 845.868 | 5.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 4 | 35862 | 3634 | 3613 | 512 | 26.599 | 19.414 | 7406.725 | 841.701 | 8.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 4 | 5 | 37631 | 4899 | 10 | 771 | 0.000 | 0.000 | 4290.435 | 1098.281 | 5.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 4 | 5 | 37636 | 4928 | 10 | 791 | 0.000 | 0.000 | 4476.504 | 1118.531 | 5.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 3 | yes | 4 | 6 | 37838 | 5030 | 10 | 834 | 0.000 | 0.000 | 4639.010 | 1106.507 | 5.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 5 | 5 | 62154 | 14298 | 6483 | 2392 | 46.622 | 57.176 | 14061.325 | 1447.711 | 15.8 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 5 | 5 | 61857 | 14164 | 6409 | 2339 | 52.277 | 57.055 | 12879.733 | 1477.247 | 14.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | yes | 5 | 5 | 61829 | 11972 | 6397 | 1946 | 48.825 | 49.183 | 11782.716 | 1373.070 | 13.5 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 5 | 7 | 56968 | 9017 | 12 | 1331 | 0.000 | 0.000 | 6836.803 | 1145.342 | 7.9 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | yes | 5 | 7 | 59938 | 10951 | 12 | 1627 | 0.000 | 0.000 | 8094.444 | 1109.610 | 9.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 3 | yes | 5 | 6 | 60076 | 10143 | 12 | 1692 | 0.000 | 0.000 | 8184.048 | 1082.960 | 9.2 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 23169 | 4022 | 2099 | 732 | 22.883 | 16.283 | 3969.434 | 623.773 | 4.8 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 23145 | 3468 | 2088 | 562 | 17.872 | 16.358 | 3437.559 | 608.303 | 4.3 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | yes | 2 | 2 | 23145 | 3366 | 2088 | 521 | 18.353 | 25.085 | 3157.706 | 605.274 | 4.0 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 3 | 4 | 30257 | 5782 | 8 | 855 | 0.000 | 0.000 | 6021.633 | 1117.329 | 7.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | yes | 3 | 4 | 30417 | 5785 | 8 | 856 | 0.000 | 0.000 | 5248.722 | 1160.880 | 6.4 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 3 | yes | 3 | 4 | 29697 | 5417 | 8 | 728 | 0.000 | 0.000 | 7672.924 | 1138.080 | 8.8 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 4 | 47164 | 4762 | 4465 | 403 | 39.766 | 23.463 | 5057.934 | 972.493 | 6.3 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 4 | 4 | 47164 | 4930 | 4465 | 452 | 36.959 | 27.353 | 4251.809 | 1024.588 | 5.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 4 | 4 | 47164 | 4989 | 4465 | 477 | 39.841 | 27.365 | 4355.183 | 1001.875 | 5.6 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 4 | 6 | 38394 | 5846 | 10 | 723 | 0.000 | 0.000 | 4445.330 | 1137.142 | 5.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 5 | 7 | 54450 | 9326 | 12 | 1285 | 0.000 | 0.000 | 7493.427 | 1158.491 | 8.6 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 3 | yes | 4 | 5 | 39331 | 6252 | 10 | 774 | 0.000 | 0.000 | 4703.192 | 1139.611 | 5.8 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 2 | 34213 | 2111 | 2802 | 228 | 26.758 | 13.398 | 2765.681 | 714.547 | 3.7 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 2 | 34213 | 2148 | 2802 | 239 | 26.786 | 12.552 | 2762.956 | 707.013 | 3.7 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 2 | 34213 | 2111 | 2802 | 228 | 29.292 | 14.764 | 2657.966 | 718.689 | 3.6 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 3 | 2 | 24304 | 2088 | 8 | 214 | 0.000 | 0.000 | 1950.061 | 1097.313 | 3.0 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 3 | 2 | 24304 | 2087 | 8 | 214 | 0.000 | 0.000 | 1971.969 | 1054.435 | 3.0 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 3 | yes | 3 | 2 | 24304 | 2078 | 8 | 214 | 0.000 | 0.000 | 1937.550 | 1113.794 | 3.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 35160 | 4944 | 3216 | 616 | 27.509 | 22.455 | 5816.972 | 839.037 | 6.9 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 35160 | 4713 | 3216 | 558 | 27.443 | 23.007 | 5819.792 | 807.584 | 6.9 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 35160 | 3863 | 3216 | 551 | 34.803 | 20.133 | 5468.374 | 847.008 | 6.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 4 | 6 | 39172 | 6120 | 10 | 828 | 0.000 | 0.000 | 4506.066 | 1106.537 | 5.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 4 | 6 | 38844 | 5661 | 10 | 687 | 0.000 | 0.000 | 4194.245 | 1075.668 | 5.2 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 3 | yes | 6 | 8 | 66505 | 9121 | 14 | 1171 | 0.000 | 0.000 | 6816.161 | 1175.568 | 7.9 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 47993 | 6961 | 4821 | 834 | 35.322 | 31.909 | 5770.264 | 1061.698 | 7.1 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 5 | 47993 | 6612 | 4821 | 721 | 35.718 | 29.704 | 5398.151 | 1027.954 | 6.7 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 4 | 5 | 48241 | 5788 | 4887 | 731 | 37.256 | 30.285 | 5940.294 | 1073.637 | 7.3 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 3 | 5 | 27375 | 4569 | 8 | 872 | 0.000 | 0.000 | 4302.251 | 1130.608 | 5.4 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 3 | 5 | 27422 | 4670 | 8 | 884 | 0.000 | 0.000 | 4350.660 | 1108.963 | 5.4 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 3 | yes | 3 | 5 | 27247 | 4510 | 8 | 837 | 0.000 | 0.000 | 4181.293 | 1144.407 | 5.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 5 | 7 | 64808 | 9615 | 7905 | 1318 | 47.583 | 47.477 | 11567.601 | 1389.734 | 13.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 5 | 7 | 64808 | 9565 | 7905 | 1283 | 49.808 | 52.051 | 10478.208 | 1389.019 | 12.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 5 | 7 | 64808 | 9509 | 7905 | 1264 | 45.194 | 43.161 | 11731.287 | 1388.255 | 13.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 5 | 7 | 55350 | 7437 | 12 | 1217 | 0.000 | 0.000 | 6957.540 | 1107.788 | 8.0 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 6 | 9 | 73240 | 10521 | 14 | 1378 | 0.000 | 0.000 | 7359.558 | 1289.023 | 8.6 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 3 | yes | 6 | 10 | 74398 | 10803 | 14 | 1463 | 0.000 | 0.000 | 7653.964 | 1645.689 | 9.2 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 6 | 50376 | 5441 | 5564 | 626 | 41.229 | 28.981 | 7196.287 | 1089.706 | 8.6 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 4 | 6 | 49031 | 5343 | 5013 | 599 | 35.672 | 27.566 | 6810.797 | 1060.114 | 8.1 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 3 | yes | 3 | 6 | 37256 | 4947 | 4037 | 640 | 33.704 | 23.001 | 6202.113 | 920.551 | 7.4 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 5 | 6 | 50300 | 4912 | 12 | 621 | 0.000 | 0.000 | 7250.524 | 1081.709 | 8.3 s |  |
| report-change-one-setting | medium | report | no | pi | 2 | yes | 5 | 8 | 55051 | 7823 | 12 | 862 | 0.000 | 0.000 | 10359.377 | 1194.908 | 11.5 s |  |
| report-change-one-setting | medium | report | no | pi | 3 | yes | 5 | 8 | 55296 | 9139 | 12 | 944 | 0.000 | 0.000 | 12689.676 | 1180.660 | 13.8 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 3 | 6 | 37721 | 6761 | 4286 | 997 | 27.993 | 33.413 | 5638.011 | 969.645 | 6.9 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | yes | 3 | 6 | 37738 | 5742 | 4310 | 980 | 30.604 | 27.698 | 5233.846 | 962.296 | 6.4 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 3 | yes | 3 | 6 | 37771 | 6784 | 4331 | 1002 | 28.473 | 31.711 | 5447.950 | 946.729 | 6.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 6 | 10 | 84494 | 14695 | 14 | 2528 | 0.000 | 0.000 | 14890.945 | 1161.029 | 16.0 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 8 | 12 | 131577 | 18811 | 18 | 2955 | 0.000 | 0.000 | 16327.921 | 1211.200 | 17.5 s |  |
| report-fix-and-changelog | hard | report | no | pi | 3 | yes | 6 | 10 | 81308 | 15600 | 14 | 2502 | 0.000 | 0.000 | 15281.197 | 1165.707 | 16.4 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 3 | 3 | 35182 | 2274 | 3183 | 329 | 27.836 | 13.952 | 3151.193 | 782.322 | 4.2 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 3 | 3 | 35182 | 2241 | 3183 | 312 | 26.130 | 14.289 | 3125.727 | 791.769 | 4.1 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 3 | yes | 3 | 3 | 35182 | 2274 | 3183 | 326 | 27.064 | 14.474 | 3000.226 | 818.760 | 4.0 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 4 | 5 | 36318 | 4647 | 10 | 610 | 0.000 | 0.000 | 5058.979 | 1087.921 | 6.1 s |  |
| report-fix-typo | easy | report | no | pi | 2 | yes | 4 | 5 | 36089 | 5556 | 10 | 593 | 0.000 | 0.000 | 4403.144 | 1113.137 | 5.5 s |  |
| report-fix-typo | easy | report | no | pi | 3 | yes | 4 | 5 | 36148 | 5612 | 10 | 599 | 0.000 | 0.000 | 5549.899 | 1104.433 | 6.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 54078 | 9323 | 7607 | 1337 | 35.720 | 45.313 | 8272.951 | 1259.016 | 9.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 4 | 5 | 53649 | 8078 | 7296 | 1172 | 36.148 | 34.877 | 7562.341 | 1190.791 | 9.0 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 4 | 6 | 53817 | 9268 | 7540 | 1325 | 36.785 | 38.313 | 8283.796 | 1260.592 | 9.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 5 | 7 | 64119 | 7933 | 12 | 1435 | 0.000 | 0.000 | 9584.822 | 1125.916 | 10.7 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 5 | 7 | 64744 | 8817 | 12 | 1362 | 0.000 | 0.000 | 8666.648 | 1145.890 | 9.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 3 | yes | 5 | 7 | 64199 | 7973 | 12 | 1408 | 0.000 | 0.000 | 9085.011 | 1104.239 | 10.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 35800 | 5872 | 3506 | 585 | 28.266 | 28.555 | 4332.347 | 852.463 | 5.4 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 35858 | 6139 | 3529 | 680 | 26.691 | 26.781 | 4592.099 | 880.560 | 5.7 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 35847 | 6114 | 3521 | 700 | 27.425 | 26.567 | 4669.466 | 917.046 | 5.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 5 | 5 | 49639 | 5318 | 12 | 718 | 0.000 | 0.000 | 8977.671 | 1153.090 | 10.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 5 | 6 | 54466 | 8312 | 12 | 963 | 0.000 | 0.000 | 12480.672 | 1148.155 | 13.6 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 3 | yes | 5 | 6 | 54699 | 8318 | 12 | 942 | 0.000 | 0.000 | 12026.818 | 1167.331 | 13.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 36632 | 6297 | 3964 | 844 | 26.830 | 27.113 | 5119.257 | 930.962 | 6.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 36554 | 6238 | 3929 | 807 | 28.369 | 28.011 | 4941.715 | 899.978 | 6.1 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 36638 | 6176 | 3973 | 791 | 28.124 | 28.793 | 4845.342 | 887.204 | 6.0 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 8 | 10 | 110258 | 15033 | 18 | 2046 | 0.000 | 0.000 | 11653.259 | 1189.767 | 12.8 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 7 | 10 | 94783 | 13930 | 16 | 1949 | 0.000 | 0.000 | 10762.287 | 1176.282 | 11.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 3 | yes | 8 | 12 | 110565 | 16382 | 18 | 2343 | 0.000 | 0.000 | 12854.049 | 1206.751 | 14.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 36249 | 4563 | 3798 | 488 | 29.910 | 22.634 | 4436.491 | 884.824 | 5.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 36203 | 2623 | 3780 | 433 | 27.416 | 15.199 | 3971.508 | 820.139 | 5.0 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 36219 | 4626 | 3786 | 528 | 27.893 | 21.853 | 4277.669 | 861.619 | 5.4 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 4 | 4 | 36172 | 3261 | 10 | 530 | 0.000 | 0.000 | 5815.104 | 1039.662 | 6.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 5 | 5 | 47403 | 4829 | 12 | 586 | 0.000 | 0.000 | 5324.665 | 1124.650 | 6.4 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 3 | yes | 4 | 4 | 36172 | 3196 | 10 | 512 | 0.000 | 0.000 | 4823.694 | 1117.424 | 5.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23084 | 3744 | 2139 | 718 | 18.966 | 16.782 | 4097.356 | 617.396 | 4.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23084 | 4032 | 2139 | 817 | 18.909 | 17.321 | 4436.651 | 649.349 | 5.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 23084 | 3756 | 2139 | 770 | 19.709 | 18.745 | 4115.219 | 628.335 | 5.0 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 4 | 4 | 44796 | 7905 | 10 | 1172 | 0.000 | 0.000 | 6943.847 | 1090.311 | 8.0 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | yes | 4 | 4 | 44343 | 6916 | 10 | 1117 | 0.000 | 0.000 | 6344.702 | 1091.790 | 7.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 3 | yes | 3 | 4 | 30378 | 5705 | 8 | 910 | 0.000 | 0.000 | 5204.531 | 1116.645 | 6.3 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 22665 | 1634 | 1884 | 239 | 22.831 | 16.745 | 3500.224 | 742.592 | 4.5 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 22665 | 1620 | 1884 | 239 | 24.800 | 12.963 | 3518.994 | 580.657 | 4.4 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 22665 | 1656 | 1884 | 249 | 17.971 | 10.587 | 3208.973 | 553.741 | 4.0 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 3 | 4 | 25996 | 3568 | 8 | 429 | 0.000 | 0.000 | 3046.511 | 1107.597 | 4.1 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 4 | 5 | 36632 | 4405 | 10 | 533 | 0.000 | 0.000 | 3625.424 | 1090.356 | 4.7 s |  |
| write-program-hello | easy | write-program | no | pi | 3 | yes | 4 | 5 | 36612 | 4424 | 10 | 533 | 0.000 | 0.000 | 3502.092 | 1081.667 | 4.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 23335 | 4125 | 2134 | 810 | 18.521 | 18.070 | 4054.608 | 658.410 | 4.9 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23313 | 4433 | 2126 | 840 | 17.674 | 21.297 | 4474.587 | 670.424 | 5.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 23298 | 4376 | 2121 | 837 | 18.103 | 19.213 | 4398.855 | 649.931 | 5.3 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 3 | 3 | 31216 | 6217 | 8 | 996 | 0.000 | 0.000 | 6998.107 | 1207.352 | 8.2 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | yes | 3 | 4 | 31290 | 6154 | 8 | 1006 | 0.000 | 0.000 | 7886.229 | 1148.605 | 9.0 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 3 | yes | 3 | 3 | 30834 | 5909 | 8 | 925 | 0.000 | 0.000 | 7108.368 | 1140.501 | 8.2 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 24070 | 6550 | 2480 | 1374 | 19.185 | 34.945 | 7158.858 | 896.091 | 8.3 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 24060 | 6740 | 2489 | 1450 | 18.624 | 31.623 | 6693.838 | 1191.337 | 8.1 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 37911 | 9936 | 4491 | 2073 | 44.876 | 39.535 | 9587.981 | 1090.312 | 11.0 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 3 | 4 | 36225 | 8495 | 8 | 1833 | 0.000 | 0.000 | 9272.153 | 1092.315 | 10.3 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 2 | yes | 3 | 3 | 34871 | 7836 | 8 | 1671 | 0.000 | 0.000 | 8327.274 | 1119.962 | 9.4 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 3 | yes | 4 | 4 | 48911 | 8324 | 10 | 1627 | 0.000 | 0.000 | 8391.916 | 1161.474 | 9.5 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 4 | 5 | 48120 | 5253 | 5004 | 647 | 34.893 | 26.354 | 4822.687 | 1015.940 | 6.1 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 4 | 5 | 48120 | 5216 | 5004 | 625 | 37.568 | 25.805 | 4705.618 | 1015.151 | 6.0 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 4 | 5 | 48060 | 4600 | 4872 | 650 | 35.511 | 24.720 | 4844.928 | 1003.196 | 6.1 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 5 | 8 | 54293 | 8518 | 12 | 1145 | 0.000 | 0.000 | 6863.237 | 1212.093 | 8.0 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 5 | 8 | 53662 | 8156 | 12 | 1036 | 0.000 | 0.000 | 6828.458 | 1139.726 | 7.9 s |  |
| write-program-square-function | medium | write-program | no | pi | 3 | yes | 5 | 8 | 53823 | 8288 | 12 | 1078 | 0.000 | 0.000 | 7085.908 | 1134.199 | 8.2 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 3 | 4 | 36361 | 10368 | 3725 | 1914 | 27.342 | 41.429 | 11699.186 | 947.978 | 12.9 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | yes | 2 | 2 | 23666 | 8563 | 2243 | 1825 | 17.624 | 34.443 | 9107.768 | 772.133 | 10.1 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 3 | yes | 4 | 4 | 49171 | 12516 | 5072 | 2127 | 37.264 | 47.487 | 12237.473 | 1166.405 | 13.7 s |  |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 8 | 11 | 146498 | 22286 | 18 | 3892 | 0.000 | 0.000 | 19832.679 | 1230.394 | 21.0 s |  |
| write-script-count-lines | easy | write-script | no | pi | 2 | yes | 4 | 5 | 49731 | 9656 | 10 | 1638 | 0.000 | 0.000 | 8288.940 | 1128.729 | 9.4 s |  |
| write-script-count-lines | easy | write-script | no | pi | 3 | yes | 4 | 5 | 53508 | 10555 | 10 | 1868 | 0.000 | 0.000 | 9778.360 | 1108.387 | 10.8 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 4 | 5 | 51846 | 15548 | 6335 | 3233 | 36.322 | 61.844 | 16381.898 | 1345.978 | 18.0 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | yes | 2 | 2 | 24414 | 9862 | 2548 | 2300 | 17.772 | 38.171 | 11534.278 | 819.476 | 12.6 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 3 | yes | 2 | 2 | 24385 | 9495 | 2525 | 2149 | 17.772 | 37.395 | 10524.645 | 795.263 | 11.6 s |  |
5: ERROR sensor timeout
errors: 2', want '2: ERROR disk full
5: ERROR timeout
errors: 2' |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 5 | 5 | 57645 | 10860 | 12 | 1536 | 0.000 | 0.000 | 13929.936 | 1441.199 | 15.3 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 2 | yes | 9 | 10 | 138677 | 15096 | 20 | 2357 | 0.000 | 0.000 | 21683.676 | 1262.477 | 22.9 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 3 | yes | 3 | 3 | 39433 | 9306 | 8 | 2232 | 0.000 | 0.000 | 16262.408 | 1150.986 | 17.4 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | no | 4 | 7 | 56666 | 21290 | 8359 | 5234 | 45.253 | 80.066 | 23673.853 | 1685.975 | 25.7 s | not solved: cx sum.cx printed 'alice 17
bob 25
carol 3
total 45', want 'ana 15
bo 8
cy 3
total 26' |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | yes | 5 | 7 | 68691 | 24269 | 9282 | 5632 | 54.194 | 94.914 | 25869.926 | 1967.988 | 28.2 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 3 | no | 2 | 3 | 25941 | 9467 | 3168 | 2322 | 17.909 | 38.212 | 10244.456 | 877.386 | 11.4 s | not solved: cx sum.cx printed 'alice 17
bob 25
carol 3
total 45', want 'ana 15
bo 8
cy 3
total 26' |
bob 25
carol 3
total 45', want 'ana 15
bo 8
cy 3
total 26' |
bob 25
carol 3
total 45', want 'ana 15
bo 8
cy 3
total 26' |
bob 3
carol 3
total 23', want 'ana 15
bo 8
cy 3
total 26' |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | yes | 8 | 7 | 120559 | 17406 | 18 | 3103 | 0.000 | 0.000 | 14923.432 | 1166.412 | 16.0 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | yes | 9 | 11 | 158450 | 22375 | 20 | 4200 | 0.000 | 0.000 | 20068.989 | 1282.044 | 21.3 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 3 | yes | 8 | 7 | 145389 | 23503 | 18 | 5258 | 0.000 | 0.000 | 23235.235 | 1556.998 | 24.7 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 30 of 31 | 12 of 12 | 12 of 12 | 6 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 2 of 3 | 3 of 3 |
| pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 30 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 6 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 2 of 3, report 3 of 3
summary pi: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
