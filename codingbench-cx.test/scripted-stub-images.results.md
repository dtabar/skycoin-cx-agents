# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-02 20:05 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| image-caption-shapes | easy | image-caption | no | femtoclaw | 1 | yes | 1 | 0 | 8793 | 267 | 2291 | 23 | 0.761 | 0.172 | 30.461 | 21.697 | 0.3 s |  |
| image-caption-shapes | easy | image-caption | no | zclaw | 1 | yes | 1 | 0 | 6672 | 269 | 1760 | 23 | 0.000 | 0.000 | 0.000 | 0.000 | 0.3 s |  |
| image-caption-shapes | easy | image-caption | no | cx-agent | 1 | yes | 1 | 0 | 2455 | 266 | 706 | 23 | 0.002 | 0.064 | 21.313 | 0.262 | 0.2 s |  |
| image-compare-two | medium | image-compare | no | femtoclaw | 1 | yes | 1 | 0 | 8939 | 243 | 2461 | 17 | 0.770 | 0.188 | 36.561 | 20.927 | 0.3 s |  |
| image-compare-two | medium | image-compare | no | zclaw | 1 | yes | 1 | 0 | 6818 | 245 | 1931 | 17 | 0.000 | 0.000 | 0.000 | 0.000 | 0.2 s |  |
| image-compare-two | medium | image-compare | no | cx-agent | 1 | yes | 1 | 0 | 2601 | 242 | 877 | 17 | 0.002 | 0.065 | 19.294 | 0.321 | 0.2 s |  |
| image-count-squares | medium | image-count | no | femtoclaw | 1 | yes | 1 | 0 | 8738 | 204 | 2248 | 7 | 0.771 | 0.271 | 26.312 | 29.740 | 0.3 s |  |
| image-count-squares | medium | image-count | no | zclaw | 1 | yes | 1 | 0 | 6617 | 206 | 1717 | 7 | 0.000 | 0.000 | 0.000 | 0.000 | 0.2 s |  |
| image-count-squares | medium | image-count | no | cx-agent | 1 | yes | 1 | 0 | 2400 | 203 | 663 | 7 | 0.002 | 0.044 | 16.587 | 0.253 | 0.1 s |  |
| image-describe-stripes | easy | image-describe | no | femtoclaw | 1 | yes | 1 | 0 | 8879 | 310 | 2272 | 34 | 0.774 | 0.181 | 45.697 | 19.837 | 0.3 s |  |
| image-describe-stripes | easy | image-describe | no | zclaw | 1 | yes | 1 | 0 | 6758 | 312 | 1742 | 34 | 0.000 | 0.000 | 0.000 | 0.000 | 0.2 s |  |
| image-describe-stripes | easy | image-describe | no | cx-agent | 1 | yes | 1 | 0 | 2541 | 309 | 687 | 34 | 0.001 | 0.063 | 15.883 | 0.272 | 0.2 s |  |
| image-read-text-label | medium | image-read-text | no | femtoclaw | 1 | yes | 1 | 0 | 8753 | 210 | 2268 | 9 | 0.762 | 0.160 | 35.701 | 18.529 | 0.3 s |  |
| image-read-text-label | medium | image-read-text | no | zclaw | 1 | yes | 1 | 0 | 6632 | 212 | 1738 | 9 | 0.000 | 0.000 | 0.000 | 0.000 | 0.3 s |  |
| image-read-text-label | medium | image-read-text | no | cx-agent | 1 | yes | 1 | 0 | 2415 | 209 | 683 | 9 | 0.001 | 0.052 | 14.832 | 0.272 | 0.1 s |  |

| Agent | all | easy | medium | hard | image-caption | image-describe | image-count | image-read-text | image-compare |
|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| femtoclaw | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| zclaw | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |


summary cx-agent: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
summary femtoclaw: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
summary zclaw: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
