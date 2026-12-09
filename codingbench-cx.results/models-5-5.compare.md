# Coding benchmark models-5-5

This file puts the model runs side by side. `codingbench -mode compare` writes it and [models-5-5.compare.html](models-5-5.compare.html) from the metrics.tsv of each run. Every number is measured on real model replies. The scripted stub run is a harness check with scripted answers and is kept out.

## Tasks solved

| Model | Agent | Run | All | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | haiku-5-5 | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 |
| claude-sonnet-5-5 | femtoclaw | sonnet-5-5 | 20 of 25 | 8 of 10 | 8 of 10 | 4 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 3 of 5 |

A task counts as solved when 2 of 3 of its runs solved it.

## Model rounds, tokens and cost

Round time is the network time of a round in the recording, the request through `backendstore post` and the local serve to the API and back. Cost is the usage of each reply at the list price.

| Model | Agent | Runs | Rounds | Median round s | 90th percentile round s | Input tokens | Cache write tokens | Cache read tokens | Output tokens | Cost USD |
|---|---|---|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | 75 | 242 | 1.60 | 3.06 | 111630 | 3483 | 839403 | 67602 | 0.0538 |
| claude-sonnet-5-5 | femtoclaw | 75 | 250 | 2.14 | 4.33 | 113211 | 3483 | 867267 | 55302 | 0.9616 |

## Local work per round in each harness

Each harness replays the recorded traffic. Mean milliseconds per round, network and model time left out.

| Model | Agent | Harness | Rounds | Encode ms | Decode ms | Other ms |
|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | c-reference | 242 | 0.113 | 0.032 | 2.049 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop | 242 | 8.599 | 8.183 | 4.311 |
| claude-haiku-5-5 | femtoclaw | cx-wasm | 242 | 73.157 | 68.401 | 54.202 |
| claude-sonnet-5-5 | femtoclaw | c-reference | 250 | 0.111 | 0.029 | 2.136 |
| claude-sonnet-5-5 | femtoclaw | cx-old-loop | 250 | 8.536 | 6.752 | 4.029 |
| claude-sonnet-5-5 | femtoclaw | cx-wasm | 250 | 76.456 | 63.164 | 55.988 |

## Charts

![Tasks solved per model and agent, by tier](models-5-5.compare-pass-rate-tier.png)

![Tasks solved per model and agent, by category](models-5-5.compare-pass-rate-category.png)

![Runs per task, model and agent, part 1 of 2](models-5-5.compare-tasks-1.png)

![Runs per task, model and agent, part 2 of 2](models-5-5.compare-tasks-2.png)

