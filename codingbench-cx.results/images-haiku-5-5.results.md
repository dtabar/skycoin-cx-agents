# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-12-02 20:08 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $0.0026 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| image-caption-shapes | easy | image-caption | no | femtoclaw | 1 | yes | 1 | 0 | 8721 | 616 | 137 | 20 | 0.821 | 0.372 | 729.853 | 20.696 | 1.0 s |  |
| image-caption-shapes | easy | image-caption | no | zclaw | 1 | yes | 1 | 0 | 6600 | 616 | 138 | 20 | 0.000 | 0.000 | 0.000 | 0.000 | 0.9 s |  |
| image-caption-shapes | easy | image-caption | no | cx-agent | 1 | yes | 1 | 0 | 2383 | 616 | 138 | 20 | 0.003 | 0.089 | 1536.747 | 0.283 | 1.7 s |  |
| image-compare-two | medium | image-compare | no | femtoclaw | 1 | yes | 1 | 0 | 8891 | 1728 | 191 | 79 | 1.481 | 0.700 | 1447.295 | 23.246 | 1.7 s |  |
| image-compare-two | medium | image-compare | no | zclaw | 1 | yes | 1 | 0 | 6770 | 1711 | 192 | 74 | 0.000 | 0.000 | 0.000 | 0.000 | 1.1 s |  |
| image-compare-two | medium | image-compare | no | cx-agent | 1 | yes | 1 | 0 | 2553 | 1712 | 192 | 75 | 0.002 | 0.100 | 822.880 | 0.305 | 1.0 s |  |
| image-count-squares | medium | image-count | no | femtoclaw | 1 | yes | 1 | 0 | 8728 | 1581 | 138 | 60 | 0.821 | 0.649 | 1282.973 | 22.311 | 1.5 s |  |
| image-count-squares | medium | image-count | no | zclaw | 1 | yes | 1 | 0 | 6607 | 1649 | 139 | 75 | 0.000 | 0.000 | 0.000 | 0.000 | 1.2 s |  |
| image-count-squares | medium | image-count | no | cx-agent | 1 | yes | 1 | 0 | 2390 | 1661 | 139 | 81 | 0.001 | 0.103 | 1202.325 | 0.266 | 1.3 s |  |
| image-describe-stripes | easy | image-describe | no | femtoclaw | 1 | yes | 1 | 0 | 8764 | 1910 | 142 | 145 | 0.774 | 0.803 | 1082.798 | 23.885 | 1.3 s |  |
| image-describe-stripes | easy | image-describe | no | zclaw | 1 | yes | 1 | 0 | 6643 | 782 | 143 | 84 | 0.000 | 0.000 | 0.000 | 0.000 | 1.2 s |  |
| image-describe-stripes | easy | image-describe | no | cx-agent | 1 | yes | 1 | 0 | 2426 | 1927 | 143 | 137 | 0.003 | 0.110 | 1162.833 | 0.387 | 1.4 s |  |
| image-read-text-label | medium | image-read-text | no | femtoclaw | 1 | yes | 1 | 0 | 8737 | 1559 | 129 | 49 | 0.774 | 0.645 | 760.794 | 20.120 | 1.0 s |  |
| image-read-text-label | medium | image-read-text | no | zclaw | 1 | yes | 1 | 0 | 6616 | 552 | 130 | 7 | 0.000 | 0.000 | 0.000 | 0.000 | 0.8 s |  |
| image-read-text-label | medium | image-read-text | no | cx-agent | 1 | yes | 1 | 0 | 2399 | 552 | 130 | 7 | 0.002 | 0.190 | 535.492 | 0.365 | 0.7 s |  |

| Agent | all | easy | medium | hard | image-caption | image-describe | image-count | image-read-text | image-compare |
|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| femtoclaw | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| zclaw | 5 of 5 | 2 of 2 | 3 of 3 | 0 of 0 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |


summary cx-agent: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
summary femtoclaw: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
summary zclaw: solved 5 of 5 tasks; easy 2 of 2, medium 3 of 3, hard 0 of 0; image-caption 1 of 1, image-describe 1 of 1, image-count 1 of 1, image-read-text 1 of 1, image-compare 1 of 1
