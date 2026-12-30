# References

The sources of the method, and the public data that the checks use.

## The method

**The interval of the difference.** The interval of agentab starts from the method of Bonett and Price for paired data:

> Douglas G. Bonett and Robert M. Price (2012). Adjusted Wald Confidence Interval for a Difference of Binomial Proportions Based on Paired Data. *Journal of Educational and Behavioral Statistics*, 37(4), 479 to 488. https://doi.org/10.3102/1076998611411915

The form for repeated runs, with the task as the unit, comes from the Python package evalstats:

> evalstats, version 0.3.4, the function `bonett_price_paired_ci_multirun_cluster`. https://github.com/ianarawjo/evalstats (MIT license, copyright 2026 Ian Arawjo). The paper of the package: "How to Run Statistics over LLM Judges and Trust the Results: Calibrated Inference for Small-Sample AI Evaluation with evalstats", arXiv 2609.35815.

The code of agentab is a new implementation from the formula. It is not a translation of the code of evalstats. Three things are different ([ADR 0011](adr/0011-the-interval-method.md) has the reasons and the measurements):

- The weight of the added tasks is `z^2` (3.84 for a 95% interval), and the weight of evalstats is 2.
- An exact test must confirm an interval that does not hold 0. evalstats does not have this condition.
- A score between 0 and 1 is used as it is. evalstats changes each score to pass or fail.

With a weight of 2 and scores of pass and fail, the function of agentab gives the same numbers as evalstats 0.3.4. A unit test checks this (`TestIntervalWithAWeightOf2AgreesWithEvalstats`).

## The public data

agentab does not copy these data. The scripts in [`validation/`](../validation/) download them, and the repository has only the numbers that the scripts calculate. [`validation/README.md`](../validation/README.md) describes each data set.

| Data set | Source | License | Reference |
|---|---|---|---|
| tau2-bench, the domain `banking_knowledge`: 17 versions | The public result files of the benchmark. https://github.com/sierra-research/tau2-bench | The repository of the benchmark has the MIT license (copyright 2025 Sierra Research). No license sentence was found for the result files | Quan Shi, Alexandra Zytek, Pedram Razavi, Karthik Narasimhan, and Victor Barres (2026). tau-Knowledge: Evaluating Conversational Agents over Unstructured Knowledge. arXiv 2603.04370. And: Victor Barres, Honghua Dong, Soham Ray, Xujie Si, and Karthik Narasimhan (2025). tau2-Bench: Evaluating Conversational Agents in a Dual-Control Environment. arXiv 2506.07982 |
| SWE-bench Verified: 12 versions | The Hugging Face dataset `ASSERT-KTH/agentic-evals-artifacts`, at a fixed revision | CC BY 4.0 | Bjarni Haukur Bjarnason, André Silva, and Martin Monperrus (2026). On Randomness in Agentic Evals. arXiv 2602.07150 |
| Terminal-Bench 2.0, the agent Terminus 2: 7 versions | The Hugging Face dataset `harborframework/terminal-bench-2-leaderboard`, at a fixed revision | Apache-2.0 | Mike A. Merrill, Alexander G. Shaw, Nicholas Carlini, and others (2026). Terminal-Bench: Benchmarking Agents on Hard, Realistic Tasks in Command Line Interfaces. arXiv 2601.11868 |

The names of the tau2-bench papers are written here with "tau" and "tau2" for the Greek letter of their titles.
