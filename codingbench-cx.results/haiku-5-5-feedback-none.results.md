# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-30 16:57 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.2365 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 45335 | 5679 | 4629 | 751 | 35.115 | 38.474 | 6544.459 | 964.582 | 7.8 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 6 | 45339 | 5622 | 4624 | 726 | 37.299 | 29.403 | 6806.398 | 963.011 | 8.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 5 | 45066 | 6709 | 4493 | 774 | 36.977 | 33.427 | 5974.602 | 982.326 | 7.2 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 1 | yes | 5 | 6 | 43832 | 5121 | 12 | 725 | 0.000 | 0.000 | 4690.519 | 886.269 | 5.5 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 2 | yes | 4 | 6 | 39004 | 5631 | 10 | 779 | 0.000 | 0.000 | 4401.886 | 844.729 | 5.2 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | pi | 3 | yes | 5 | 6 | 43798 | 5147 | 12 | 784 | 0.000 | 0.000 | 4841.158 | 887.368 | 5.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 32344 | 2091 | 2756 | 241 | 31.172 | 14.498 | 2698.181 | 695.957 | 3.6 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 32344 | 2095 | 2756 | 240 | 34.668 | 15.812 | 2719.228 | 720.052 | 3.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 32344 | 2054 | 2756 | 229 | 25.978 | 12.587 | 2799.266 | 708.154 | 3.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 31090 | 2760 | 10 | 335 | 0.000 | 0.000 | 3389.637 | 807.410 | 4.1 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 31090 | 2779 | 10 | 348 | 0.000 | 0.000 | 3962.930 | 847.321 | 4.8 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 31090 | 2811 | 10 | 342 | 0.000 | 0.000 | 3617.630 | 780.662 | 4.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 33294 | 3744 | 3138 | 512 | 27.677 | 20.113 | 3977.068 | 787.202 | 5.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 33291 | 3605 | 3138 | 443 | 25.745 | 19.718 | 3889.651 | 764.629 | 4.9 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 33291 | 3628 | 3138 | 473 | 30.109 | 22.001 | 3954.869 | 762.647 | 5.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 1 | yes | 4 | 3 | 33019 | 3488 | 10 | 605 | 0.000 | 0.000 | 3971.533 | 833.643 | 4.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 2 | yes | 4 | 3 | 33093 | 3353 | 10 | 537 | 0.000 | 0.000 | 3880.008 | 822.091 | 4.7 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | pi | 3 | yes | 4 | 3 | 33720 | 3532 | 10 | 606 | 0.000 | 0.000 | 3914.149 | 813.066 | 4.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 32532 | 2106 | 2826 | 243 | 28.268 | 13.260 | 3405.545 | 715.075 | 4.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 32532 | 2127 | 2826 | 253 | 27.462 | 13.641 | 3983.339 | 698.322 | 5.0 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 32532 | 2127 | 2826 | 253 | 28.740 | 13.137 | 3532.635 | 696.788 | 4.5 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 31626 | 2888 | 10 | 380 | 0.000 | 0.000 | 3078.540 | 822.003 | 3.9 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 2 | yes | 4 | 3 | 31626 | 2886 | 10 | 383 | 0.000 | 0.000 | 2932.828 | 813.015 | 3.7 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 31626 | 2872 | 10 | 380 | 0.000 | 0.000 | 3048.292 | 783.807 | 3.8 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 32661 | 3278 | 2909 | 381 | 28.005 | 18.049 | 4033.397 | 717.917 | 5.0 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 32703 | 3321 | 2933 | 401 | 27.002 | 17.651 | 4656.451 | 776.055 | 5.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 32680 | 3303 | 2921 | 391 | 30.409 | 25.908 | 4822.531 | 759.936 | 5.8 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 1 | yes | 4 | 3 | 31759 | 2983 | 10 | 446 | 0.000 | 0.000 | 4817.426 | 821.829 | 5.6 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 2 | yes | 3 | 2 | 22885 | 2253 | 8 | 314 | 0.000 | 0.000 | 4389.786 | 821.355 | 5.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | pi | 3 | yes | 4 | 3 | 31629 | 2940 | 10 | 432 | 0.000 | 0.000 | 4020.926 | 814.359 | 4.8 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 4 | 35486 | 8779 | 4152 | 1694 | 27.065 | 35.779 | 8583.529 | 905.927 | 9.7 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 4 | 35777 | 8418 | 4247 | 1608 | 26.413 | 35.759 | 7909.437 | 1132.986 | 9.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 3 | 5 | 35658 | 8612 | 4279 | 1655 | 30.702 | 42.016 | 8489.297 | 1428.594 | 10.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 1 | yes | 3 | 4 | 29737 | 6736 | 8 | 1268 | 0.000 | 0.000 | 7087.742 | 879.720 | 7.9 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 2 | yes | 3 | 4 | 28011 | 6004 | 8 | 1342 | 0.000 | 0.000 | 7541.891 | 827.140 | 8.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | pi | 3 | yes | 3 | 4 | 29744 | 7930 | 8 | 1399 | 0.000 | 0.000 | 9418.605 | 894.270 | 10.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 22746 | 5788 | 2326 | 985 | 19.158 | 24.746 | 5569.232 | 641.788 | 6.4 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | yes | 2 | 1 | 22066 | 6466 | 2054 | 1190 | 17.778 | 23.221 | 6909.490 | 668.263 | 7.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | yes | 2 | 1 | 22054 | 6195 | 2048 | 1111 | 19.349 | 24.167 | 6011.765 | 624.933 | 6.8 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 1 | yes | 2 | 1 | 18862 | 5599 | 6 | 1230 | 0.000 | 0.000 | 6804.522 | 796.178 | 7.5 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 2 | yes | 2 | 1 | 18198 | 4786 | 6 | 988 | 0.000 | 0.000 | 5379.880 | 783.179 | 6.1 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | pi | 3 | yes | 2 | 1 | 18378 | 4950 | 6 | 1121 | 0.000 | 0.000 | 5642.608 | 808.581 | 6.4 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 32827 | 4335 | 2910 | 394 | 26.824 | 19.717 | 3390.271 | 753.690 | 4.4 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 32827 | 4245 | 2910 | 353 | 29.233 | 18.824 | 3323.796 | 768.757 | 4.4 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 32827 | 3143 | 2910 | 291 | 26.476 | 17.380 | 3059.547 | 726.465 | 4.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 1 | yes | 3 | 2 | 23033 | 2092 | 8 | 230 | 0.000 | 0.000 | 2043.646 | 849.707 | 2.8 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 2 | yes | 3 | 2 | 23033 | 2061 | 8 | 224 | 0.000 | 0.000 | 2065.435 | 861.139 | 2.9 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | pi | 3 | yes | 3 | 2 | 23033 | 2073 | 8 | 227 | 0.000 | 0.000 | 2181.105 | 840.127 | 3.0 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 33903 | 4881 | 3469 | 608 | 26.558 | 22.942 | 5761.239 | 809.912 | 6.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 3 | 33903 | 4854 | 3469 | 601 | 28.241 | 22.687 | 5514.558 | 813.970 | 6.6 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 4 | 34290 | 4806 | 3683 | 628 | 26.585 | 23.863 | 4822.981 | 822.456 | 5.9 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 1 | yes | 3 | 3 | 25212 | 3612 | 8 | 512 | 0.000 | 0.000 | 4000.798 | 858.010 | 4.8 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 2 | yes | 3 | 3 | 24139 | 2583 | 8 | 472 | 0.000 | 0.000 | 4380.819 | 893.357 | 5.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | pi | 3 | yes | 3 | 3 | 24199 | 3797 | 8 | 589 | 0.000 | 0.000 | 5364.779 | 876.853 | 6.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 4 | 4 | 45907 | 14131 | 4632 | 2670 | 35.667 | 57.387 | 13627.506 | 1119.718 | 15.0 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 4 | 4 | 45928 | 12479 | 4642 | 2251 | 36.294 | 47.935 | 11301.163 | 1143.043 | 12.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | no | 4 | 4 | 45916 | 12484 | 4638 | 2282 | 44.463 | 48.268 | 11361.085 | 1109.484 | 12.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/data.cx:3:6 'main' redeclared in this block, other declaration at report/main.cx:5:6 |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 1 | yes | 4 | 4 | 41259 | 7692 | 10 | 1341 | 0.000 | 0.000 | 6652.212 | 795.513 | 7.4 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 2 | yes | 4 | 4 | 41964 | 9252 | 10 | 1516 | 0.000 | 0.000 | 7459.901 | 817.168 | 8.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | pi | 3 | yes | 4 | 4 | 45216 | 10111 | 10 | 1729 | 0.000 | 0.000 | 8342.971 | 787.941 | 9.1 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 2 | 2 | 22252 | 3959 | 2177 | 711 | 17.236 | 21.264 | 4065.342 | 627.848 | 4.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | yes | 2 | 2 | 22300 | 3980 | 2199 | 720 | 17.291 | 24.979 | 4173.060 | 609.002 | 5.0 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | yes | 2 | 1 | 21858 | 4013 | 1989 | 713 | 17.220 | 22.491 | 4432.917 | 583.079 | 5.2 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 1 | yes | 2 | 1 | 16982 | 3634 | 6 | 606 | 0.000 | 0.000 | 3159.828 | 772.426 | 3.9 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 2 | yes | 2 | 1 | 17194 | 3840 | 6 | 636 | 0.000 | 0.000 | 3271.502 | 800.521 | 4.0 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | pi | 3 | yes | 2 | 1 | 16806 | 3372 | 6 | 540 | 0.000 | 0.000 | 2867.162 | 768.136 | 3.6 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 33074 | 5790 | 3132 | 563 | 34.645 | 24.772 | 4968.421 | 789.257 | 6.0 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 33074 | 6538 | 3132 | 764 | 25.929 | 27.725 | 6899.428 | 794.256 | 7.9 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 33074 | 6547 | 3132 | 760 | 26.749 | 26.859 | 9136.177 | 795.958 | 10.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 1 | yes | 3 | 3 | 24459 | 3645 | 8 | 468 | 0.000 | 0.000 | 3861.018 | 845.959 | 4.7 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 2 | yes | 3 | 3 | 24411 | 3570 | 8 | 432 | 0.000 | 0.000 | 3466.519 | 846.498 | 4.3 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | pi | 3 | yes | 3 | 3 | 24423 | 3555 | 8 | 439 | 0.000 | 0.000 | 3545.020 | 1043.557 | 4.5 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 2 | 32509 | 3083 | 2802 | 262 | 27.422 | 17.041 | 2647.930 | 715.083 | 3.6 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 2 | 32509 | 2173 | 2802 | 250 | 28.038 | 13.582 | 2648.496 | 715.656 | 3.6 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 2 | 32509 | 2165 | 2802 | 248 | 35.193 | 13.231 | 2387.361 | 698.156 | 3.3 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 1 | yes | 3 | 2 | 22717 | 2150 | 8 | 241 | 0.000 | 0.000 | 2161.377 | 849.135 | 3.0 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 2 | yes | 3 | 2 | 22717 | 2086 | 8 | 220 | 0.000 | 0.000 | 1990.704 | 847.315 | 2.8 s |  |
| organize-files-copy-template | easy | organize-files | no | pi | 3 | yes | 3 | 2 | 22717 | 2078 | 8 | 214 | 0.000 | 0.000 | 1998.932 | 843.894 | 2.8 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 33196 | 4773 | 3096 | 552 | 28.653 | 23.056 | 3863.243 | 765.384 | 4.9 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 33196 | 4896 | 3096 | 580 | 25.876 | 21.956 | 4045.680 | 764.039 | 5.0 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 33526 | 6199 | 3247 | 746 | 28.341 | 29.854 | 4584.352 | 806.777 | 5.6 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 1 | yes | 3 | 4 | 24920 | 3891 | 8 | 590 | 0.000 | 0.000 | 3188.862 | 817.416 | 4.0 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 2 | yes | 5 | 6 | 46925 | 5614 | 12 | 874 | 0.000 | 0.000 | 5093.709 | 800.731 | 5.8 s |  |
| organize-files-move-function | medium | organize-files | no | pi | 3 | yes | 4 | 6 | 36151 | 4925 | 10 | 800 | 0.000 | 0.000 | 4539.323 | 814.373 | 5.3 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 33521 | 7074 | 3315 | 947 | 26.713 | 30.781 | 6768.465 | 812.248 | 7.8 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 33521 | 7005 | 3315 | 940 | 28.490 | 28.590 | 7437.892 | 821.597 | 8.5 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 33521 | 6777 | 3315 | 877 | 27.158 | 29.477 | 7196.005 | 826.208 | 8.3 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 1 | yes | 3 | 4 | 25456 | 5558 | 8 | 767 | 0.000 | 0.000 | 5491.876 | 821.303 | 6.3 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 2 | yes | 4 | 6 | 40524 | 7568 | 10 | 1030 | 0.000 | 0.000 | 6829.133 | 917.980 | 7.7 s |  |
| organize-files-rename-global | medium | organize-files | no | pi | 3 | yes | 4 | 6 | 41436 | 7842 | 10 | 1095 | 0.000 | 0.000 | 6624.164 | 827.592 | 7.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 3 | 6 | 36223 | 7189 | 4436 | 1163 | 26.524 | 33.426 | 6686.585 | 897.659 | 7.8 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 3 | 7 | 36471 | 7712 | 4553 | 1339 | 26.606 | 35.507 | 7539.882 | 918.710 | 8.7 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 4 | 7 | 49976 | 9451 | 6597 | 1445 | 38.577 | 43.683 | 8904.792 | 1187.366 | 10.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 1 | yes | 4 | 7 | 39933 | 6807 | 10 | 1134 | 0.000 | 0.000 | 7662.436 | 835.064 | 8.4 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 2 | yes | 4 | 6 | 39507 | 8207 | 10 | 1262 | 0.000 | 0.000 | 7641.363 | 864.840 | 8.5 s |  |
| organize-files-split-into-library | hard | organize-files | no | pi | 3 | yes | 4 | 6 | 39235 | 7776 | 10 | 1123 | 0.000 | 0.000 | 6494.857 | 816.249 | 7.3 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 1 | yes | 4 | 5 | 46476 | 6639 | 4856 | 674 | 34.727 | 30.823 | 5343.265 | 1025.534 | 6.6 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 2 | yes | 4 | 5 | 46485 | 6796 | 4864 | 702 | 35.787 | 31.593 | 5203.956 | 1034.574 | 6.5 s |  |
| report-change-one-setting | medium | report | no | femtoclaw | 3 | yes | 4 | 5 | 46414 | 6432 | 4771 | 614 | 35.631 | 30.719 | 4920.739 | 1039.540 | 6.2 s |  |
| report-change-one-setting | medium | report | no | pi | 1 | yes | 4 | 5 | 36855 | 4381 | 10 | 599 | 0.000 | 0.000 | 3719.622 | 812.071 | 4.5 s |  |
| report-change-one-setting | medium | report | no | pi | 2 | yes | 4 | 6 | 40964 | 5637 | 10 | 714 | 0.000 | 0.000 | 4353.070 | 823.040 | 5.1 s |  |
| report-change-one-setting | medium | report | no | pi | 3 | yes | 4 | 5 | 39958 | 6771 | 10 | 699 | 0.000 | 0.000 | 4109.857 | 817.149 | 4.9 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 1 | yes | 3 | 5 | 35649 | 8022 | 4142 | 1338 | 25.773 | 31.775 | 6915.541 | 883.165 | 8.0 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 2 | yes | 3 | 5 | 35604 | 7414 | 4108 | 1105 | 25.812 | 30.625 | 6337.641 | 875.407 | 7.5 s |  |
| report-fix-and-changelog | hard | report | no | femtoclaw | 3 | yes | 3 | 5 | 35805 | 7387 | 4212 | 1151 | 27.018 | 31.870 | 6427.457 | 886.464 | 7.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 1 | yes | 3 | 5 | 27654 | 4836 | 8 | 908 | 0.000 | 0.000 | 4989.162 | 837.510 | 5.8 s |  |
| report-fix-and-changelog | hard | report | no | pi | 2 | yes | 3 | 5 | 27644 | 6196 | 8 | 1009 | 0.000 | 0.000 | 5788.494 | 849.674 | 6.6 s |  |
| report-fix-and-changelog | hard | report | no | pi | 3 | yes | 3 | 5 | 27633 | 4734 | 8 | 906 | 0.000 | 0.000 | 5023.119 | 863.872 | 5.8 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 1 | yes | 3 | 2 | 33235 | 3542 | 3050 | 395 | 28.066 | 17.323 | 3527.998 | 760.055 | 4.5 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 2 | yes | 3 | 2 | 33235 | 3399 | 3050 | 374 | 28.497 | 17.657 | 3425.527 | 778.267 | 4.4 s |  |
| report-fix-typo | easy | report | no | femtoclaw | 3 | yes | 3 | 2 | 33235 | 3390 | 3050 | 371 | 26.166 | 16.570 | 3591.312 | 745.753 | 4.6 s |  |
| report-fix-typo | easy | report | no | pi | 1 | yes | 3 | 2 | 23441 | 2140 | 8 | 260 | 0.000 | 0.000 | 2433.529 | 820.651 | 3.2 s |  |
| report-fix-typo | easy | report | no | pi | 2 | yes | 3 | 2 | 23441 | 2117 | 8 | 255 | 0.000 | 0.000 | 2090.803 | 810.344 | 2.8 s |  |
| report-fix-typo | easy | report | no | pi | 3 | yes | 3 | 2 | 23433 | 3287 | 8 | 329 | 0.000 | 0.000 | 2580.208 | 811.006 | 3.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 37062 | 7734 | 4909 | 1245 | 29.758 | 31.696 | 7124.836 | 949.843 | 8.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 37100 | 7631 | 4928 | 1228 | 26.090 | 30.408 | 6900.869 | 900.769 | 8.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 3 | 4 | 37021 | 7561 | 4907 | 1242 | 25.759 | 31.177 | 6997.718 | 913.173 | 8.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 1 | yes | 4 | 6 | 47867 | 8634 | 10 | 1459 | 0.000 | 0.000 | 9005.134 | 810.631 | 9.8 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 2 | yes | 4 | 6 | 46665 | 8495 | 10 | 1445 | 0.000 | 0.000 | 8579.978 | 797.456 | 9.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | pi | 3 | yes | 5 | 7 | 62370 | 8885 | 12 | 1420 | 0.000 | 0.000 | 10414.769 | 799.666 | 11.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 33879 | 6142 | 3375 | 660 | 27.836 | 27.619 | 5533.540 | 809.077 | 6.6 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 33872 | 5259 | 3375 | 671 | 33.328 | 28.232 | 5912.912 | 804.036 | 7.0 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 33897 | 5265 | 3386 | 677 | 28.615 | 26.247 | 5878.185 | 805.714 | 6.9 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 1 | yes | 3 | 3 | 25349 | 3966 | 8 | 550 | 0.000 | 0.000 | 4308.263 | 866.503 | 5.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 2 | yes | 3 | 3 | 25384 | 3974 | 8 | 562 | 0.000 | 0.000 | 4244.270 | 858.649 | 5.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | pi | 3 | yes | 3 | 3 | 25421 | 4088 | 8 | 586 | 0.000 | 0.000 | 4548.127 | 872.430 | 5.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 34613 | 6248 | 3792 | 871 | 27.342 | 26.876 | 5340.973 | 848.695 | 6.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 34609 | 6223 | 3792 | 854 | 26.167 | 25.681 | 5169.123 | 860.693 | 6.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 34851 | 6547 | 3856 | 928 | 26.372 | 32.718 | 5637.897 | 841.650 | 6.7 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 1 | yes | 3 | 3 | 26050 | 3863 | 8 | 608 | 0.000 | 0.000 | 3750.956 | 806.142 | 4.5 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 2 | yes | 4 | 4 | 37371 | 4755 | 10 | 800 | 0.000 | 0.000 | 4658.554 | 809.449 | 5.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | pi | 3 | yes | 4 | 4 | 37106 | 4655 | 10 | 754 | 0.000 | 0.000 | 4385.809 | 791.994 | 5.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 34289 | 4646 | 3657 | 533 | 28.304 | 21.353 | 4506.500 | 789.698 | 5.5 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 34284 | 3655 | 3656 | 484 | 27.489 | 18.300 | 5275.989 | 789.766 | 6.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 34291 | 4624 | 3655 | 517 | 26.651 | 24.411 | 4760.495 | 798.346 | 5.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 1 | yes | 3 | 3 | 24543 | 2578 | 8 | 411 | 0.000 | 0.000 | 2850.238 | 826.469 | 3.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 2 | yes | 4 | 4 | 34094 | 3322 | 10 | 547 | 0.000 | 0.000 | 3797.553 | 831.564 | 4.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | pi | 3 | yes | 4 | 4 | 34240 | 3337 | 10 | 555 | 0.000 | 0.000 | 3629.683 | 818.481 | 4.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 22171 | 4412 | 2216 | 977 | 18.738 | 19.306 | 5144.583 | 612.491 | 6.0 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 22171 | 4317 | 2216 | 909 | 18.885 | 18.254 | 4569.374 | 636.482 | 5.4 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | yes | 2 | 2 | 22171 | 4123 | 2216 | 877 | 17.844 | 19.623 | 4834.676 | 661.257 | 5.7 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 1 | yes | 2 | 1 | 17380 | 4197 | 6 | 854 | 0.000 | 0.000 | 4218.135 | 788.630 | 5.0 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 2 | yes | 2 | 1 | 17460 | 4237 | 6 | 855 | 0.000 | 0.000 | 4138.779 | 848.960 | 4.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | pi | 3 | yes | 2 | 1 | 17293 | 4169 | 6 | 866 | 0.000 | 0.000 | 4389.533 | 803.062 | 5.1 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 21293 | 2730 | 1755 | 290 | 18.000 | 12.486 | 2600.813 | 538.282 | 3.4 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 1 | 21293 | 2687 | 1755 | 271 | 17.281 | 13.373 | 2338.037 | 538.666 | 3.1 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 2 | 1 | 21293 | 2739 | 1755 | 289 | 17.259 | 13.390 | 2588.286 | 528.192 | 3.3 s |  |
| write-program-hello | easy | write-program | no | pi | 1 | yes | 2 | 1 | 16078 | 2846 | 6 | 317 | 0.000 | 0.000 | 5717.691 | 808.775 | 6.5 s |  |
| write-program-hello | easy | write-program | no | pi | 2 | yes | 2 | 1 | 15934 | 2739 | 6 | 293 | 0.000 | 0.000 | 3604.738 | 800.177 | 4.4 s |  |
| write-program-hello | easy | write-program | no | pi | 3 | yes | 2 | 1 | 16018 | 2807 | 6 | 302 | 0.000 | 0.000 | 2445.725 | 754.438 | 3.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | yes | 2 | 2 | 22689 | 6199 | 2309 | 1110 | 17.053 | 24.404 | 6531.193 | 642.990 | 7.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | yes | 3 | 2 | 32960 | 7599 | 2920 | 1098 | 26.521 | 31.775 | 7774.681 | 814.448 | 8.8 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | yes | 2 | 1 | 21905 | 5902 | 1975 | 1067 | 22.299 | 25.455 | 6522.210 | 622.424 | 7.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 1 | yes | 2 | 1 | 18137 | 4887 | 6 | 1026 | 0.000 | 0.000 | 5698.009 | 786.601 | 6.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 2 | yes | 2 | 1 | 17392 | 4116 | 6 | 776 | 0.000 | 0.000 | 4753.289 | 800.826 | 5.5 s |  |
| write-program-primes-below-30 | medium | write-program | no | pi | 3 | yes | 3 | 2 | 27598 | 6114 | 8 | 979 | 0.000 | 0.000 | 9542.104 | 847.621 | 10.3 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 22644 | 8055 | 2316 | 1873 | 17.328 | 29.352 | 8670.918 | 693.686 | 9.6 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | yes | 2 | 2 | 23839 | 6200 | 2895 | 1631 | 17.078 | 26.205 | 7223.200 | 704.840 | 8.2 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | yes | 3 | 2 | 35321 | 8786 | 4023 | 1975 | 26.166 | 36.822 | 11224.963 | 952.197 | 12.4 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 1 | yes | 2 | 1 | 19463 | 6114 | 6 | 1605 | 0.000 | 0.000 | 6962.984 | 770.437 | 7.7 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 2 | yes | 2 | 1 | 19969 | 6479 | 6 | 1654 | 0.000 | 0.000 | 7127.062 | 800.045 | 7.9 s |  |
| write-program-sort-ints | hard | write-program | no | pi | 3 | yes | 2 | 1 | 20046 | 6455 | 6 | 1679 | 0.000 | 0.000 | 7190.326 | 768.811 | 7.9 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 33553 | 6413 | 3343 | 824 | 27.677 | 29.193 | 5109.921 | 803.809 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 3 | 4 | 33583 | 6226 | 3409 | 813 | 27.407 | 27.813 | 5172.190 | 799.769 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 33553 | 6530 | 3343 | 852 | 26.301 | 26.946 | 5057.108 | 800.404 | 6.1 s |  |
| write-program-square-function | medium | write-program | no | pi | 1 | yes | 3 | 4 | 25058 | 4120 | 8 | 715 | 0.000 | 0.000 | 3918.494 | 842.212 | 4.7 s |  |
| write-program-square-function | medium | write-program | no | pi | 2 | yes | 3 | 4 | 26908 | 5136 | 8 | 763 | 0.000 | 0.000 | 3965.921 | 855.740 | 4.8 s |  |
| write-program-square-function | medium | write-program | no | pi | 3 | yes | 3 | 4 | 25146 | 4092 | 8 | 693 | 0.000 | 0.000 | 3778.368 | 844.518 | 4.6 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 1 | yes | 2 | 1 | 22262 | 7162 | 2105 | 1415 | 17.612 | 27.682 | 6941.207 | 685.750 | 7.9 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 2 | yes | 2 | 1 | 22441 | 9581 | 2169 | 2147 | 17.309 | 35.936 | 10055.214 | 719.936 | 11.0 s |  |
| write-script-count-lines | easy | write-script | no | femtoclaw | 3 | yes | 2 | 1 | 22199 | 7219 | 2081 | 1430 | 18.905 | 27.016 | 7202.142 | 705.574 | 8.1 s |  |
| write-script-count-lines | easy | write-script | no | pi | 1 | yes | 2 | 1 | 19995 | 6686 | 6 | 1522 | 0.000 | 0.000 | 7380.904 | 812.786 | 8.1 s |  |
| write-script-count-lines | easy | write-script | no | pi | 2 | yes | 2 | 1 | 19970 | 6556 | 6 | 1518 | 0.000 | 0.000 | 7169.801 | 805.872 | 7.9 s |  |
| write-script-count-lines | easy | write-script | no | pi | 3 | yes | 2 | 1 | 19677 | 6421 | 6 | 1464 | 0.000 | 0.000 | 6891.673 | 804.940 | 7.6 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 1 | yes | 2 | 1 | 22894 | 9774 | 2368 | 2291 | 17.366 | 37.318 | 10430.445 | 743.224 | 11.4 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 2 | yes | 2 | 2 | 24039 | 8278 | 2849 | 1811 | 18.767 | 32.561 | 8589.819 | 731.375 | 9.6 s |  |
| write-script-filter-errors | medium | write-script | no | femtoclaw | 3 | yes | 2 | 2 | 24191 | 9524 | 2893 | 2135 | 17.465 | 35.261 | 9844.874 | 789.139 | 10.9 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 1 | yes | 2 | 1 | 22641 | 9172 | 6 | 2440 | 0.000 | 0.000 | 10424.962 | 754.241 | 11.1 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 2 | yes | 2 | 1 | 20675 | 7302 | 6 | 1837 | 0.000 | 0.000 | 8154.185 | 775.560 | 8.9 s |  |
| write-script-filter-errors | medium | write-script | no | pi | 3 | yes | 2 | 1 | 21180 | 7430 | 6 | 1854 | 0.000 | 0.000 | 8336.912 | 788.207 | 9.1 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 1 | yes | 2 | 2 | 24428 | 14263 | 2964 | 3713 | 18.441 | 51.029 | 16248.596 | 873.874 | 17.4 s |  |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 2 | no | 3 | 2 | 38049 | 17844 | 4983 | 4337 | 26.416 | 65.592 | 20161.059 | 1206.597 | 21.6 s | not solved: cx sum.cx failed: error: sum.cx:15:18 cannot assign value of type 'i32' to identifier 'grand' of type 'i64' |
| write-script-sum-by-name | hard | write-script | no | femtoclaw | 3 | yes | 2 | 1 | 24658 | 17055 | 2871 | 4320 | 18.981 | 58.004 | 18210.969 | 942.162 | 19.4 s |  |
| write-script-sum-by-name | hard | write-script | no | pi | 1 | no | 5 | 7 | 85530 | 19221 | 12 | 4134 | 0.000 | 0.000 | 18423.050 | 941.923 | 19.3 s | not solved: cx sum.cx failed: error: sum.cx:13:19 cannot assign value of type 'i32' to identifier 'grand' of type 'i64' |
| write-script-sum-by-name | hard | write-script | no | pi | 2 | no | 5 | 4 | 65428 | 13200 | 12 | 2628 | 0.000 | 0.000 | 12999.179 | 806.872 | 13.8 s | not solved: cx sum.cx failed: error: sum.cx:15:18 cannot assign value of type 'i32' to identifier 'grand' of type 'i64' |
| write-script-sum-by-name | hard | write-script | no | pi | 3 | no | 6 | 5 | 86918 | 20141 | 14 | 4251 | 0.000 | 0.000 | 20644.133 | 843.084 | 21.4 s | not solved: cx sum.cx failed: error: sum.cx:21:19 cannot assign value of type 'i32' to identifier 'grand' of type 'i64' |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| pi | 30 of 31 | 12 of 12 | 12 of 12 | 6 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 2 of 3 | 3 of 3 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
summary pi: solved 30 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 6 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 2 of 3, report 3 of 3
