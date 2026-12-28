# Words of this project

Use these words in the code, the tests, the documents, and the output. Use one word for one thing.

| Word | Meaning |
|---|---|
| **agent** | A program that uses a model and tools to do a task. |
| **version** | One exact configuration of an agent: its model, prompts, tools, and code. A change of one of these makes a new version. |
| **baseline** | The version that you have now. |
| **candidate** | The version that you want to use in place of the baseline. |
| **control** | A second set of runs of the baseline, made at the same time and in the same way as the runs of the candidate. When it is given, the verdict comes from the candidate against the control. |
| **task** | One unit of work that an agent can do more than one time, with an identifier. The task is the unit of all statistics. |
| **run** | One execution of one task by one version. |
| **score** | The result of one run as a number. A higher score is better. For pass and fail, the score is 1 or 0. |
| **lost run** | A run with no score because of a fault outside the agent (for example an infrastructure error). |
| **pass rate** | The mean score of a version when the scores are 1 and 0, as a percentage. |
| **point** | One hundredth of the range from 0 to 1. A pass rate that goes from 40% to 43% goes up by 3 points. |
| **comparison** | The results of the baseline and of the candidate on the same tasks, plus the question "is the candidate better or worse". |
| **difference** | The mean score of the candidate minus the mean score of the baseline, on the tasks that the two versions share. |
| **interval** | The range that holds the true difference with a stated confidence (95% by default). The true difference is the difference for the kind of work that the tasks are a sample of. |
| **drift** | The difference between the baseline and the control. The two are the same version at two different times, so the drift shows a change of the environment. |
| **noise** | The variation of the score between runs of the same version on the same task. |
| **noise report** | The output of the `noise` command for one version: how much its results change with no change of the version. |
| **agent identity** | A stable name of an agent that stays the same when the version changes. It can be a workload identity such as a SPIFFE ID. |
| **margin** | The smallest difference that is important to the user. The user sets it. |
| **verdict** | The answer of agentab: `better`, `worse`, `not different`, or `not known`. |
| **false alarm** | A verdict of `better` or `worse` when the candidate is not better and not worse on average. |
| **comparison quality** | How strong the evidence can be, from the shape of the data: same tasks or not, repeated runs or not, control or not. |
| **runner** | A tool that runs an agent on tasks and writes result files. agentab is not a runner. |
| **reader** | The code that reads the result files of one runner and gives runs to agentab. |

## Words that we do not use

| Do not use | Use |
|---|---|
| trial, attempt, repeat, sample (for one execution) | run |
| test case, example, scenario, item | task |
| old version, current version | baseline |
| new version, treatment, variant | candidate |
| significant | say the verdict and give the interval |
| adapter, parser, importer | reader |
| eval tool, harness, framework | runner |

Two exceptions. The README explains the baseline as "the version that you have now", the candidate as "the new version", and the runner as "your eval tool", one time each, for a first reader. The scripts in `validation/` use the words of the data source (submission for version, trial for run).
