# Memory of the agents, 2026-12-08 (#35)

Measured with microagents-cx.tools/memorybench-run.sh on the scripted codingbench runs, RUNS=3, EXECUTORS="old vm wasm", on Linux x86_64 with the pinned cx. The wasm rows are the whole Node process, so they include Node and the 29 MB cx.wasm. The zclaw C reference takes no images, so the image tasks, the only ones zclaw runs, give it no c row.

Run on cx CX version v0.9.0-alpha2.0.20261205195303-cf665ec60a4b linux/amd64, Linux x86_64, 3 runs per task

| agent | executor | tapes | runs per tape | fewest turns (n): RSS, heap | most turns (n): RSS, heap | median of all tapes: RSS, heap | largest of all tapes: RSS, heap |
|---|---|---|---|---|---|---|---|
| cx-agent | old | 36 | 3 | (1) 51.7, 102 | (5) 56.5, 101 | 53.3, 102 | 60.0, 102 |
| cx-agent | vm | 36 | 3 | (1) 52.5, 97 | (5) 57.4, 91 | 54.3, 94 | 61.2, 97 |
| cx-agent | wasm | 36 | 3 | (1) 269.3, n/a | (5) 277.6, n/a | 274.2, n/a | 298.4, n/a |
| femtoclaw | c | 31 | 9 | (2) 9.1, n/a | (5) 9.3, n/a | 9.2, n/a | 9.3, n/a |
| femtoclaw | old | 36 | 3 | (1) 73.0, 137 | (5) 84.1, 137 | 79.8, 137 | 90.4, 136 |
| femtoclaw | vm | 36 | 3 | (1) 77.8, 106 | (5) 88.9, 104 | 84.7, 108 | 96.0, 143 |
| femtoclaw | wasm | 36 | 3 | (1) 292.6, n/a | (5) 292.2, n/a | 299.8, n/a | 320.8, n/a |
| zclaw | old | 5 | 3 | (1) 67.2, 121 | (1) 69.4, 119 | 67.5, 121 | 69.4, 119 |
| zclaw | vm | 5 | 3 | (1) 66.0, 119 | (1) 70.5, 119 | 68.4, 120 | 70.5, 119 |
| zclaw | wasm | 5 | 3 | (1) 294.9, n/a | (1) 308.1, n/a | 295.3, n/a | 308.1, n/a |
