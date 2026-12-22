# Release benchmark

Every release is compared with an earlier one. Results are published whether they are better or worse. These tables
compare versions of GabitoTL with each other; they do not say what it costs or saves against not using it.

## 1. Tokens (no AI, free, repeatable)

What GabitoTL controls directly. The tool sets up each released binary in an empty home and reads what it produces.

| Estimated tokens (lower is better) | 0.3.1 | 0.4.1 | Change |
|---|---|---|---|
| Fixed cost of every chat | 2180 | 2262 | +3.8% |
| Opening a chat after a checkpoint | 2180 | 2312 | +6.1% |
| …and it already says what comes next | no | yes | no → yes |
| Reading a 400-test log with one failure | 201 | 201 | same |
| …and the failure is still there | yes | yes | same |

- Tokens are estimated (about 3.6 characters each), not counted by a provider.
- The fixed cost is the persona, the skill descriptions and the session start text. Tool lists of MCP servers
  (memory, code index) are not included.
- 0.4.0 gives the same numbers as 0.4.1.

## 2. Solving a task (real agent, uses your plan)

The same agent solves the same task with each version. Hidden tests, which it never sees, decide whether it is solved.

Task `fix-bug`, model `sonnet`, median of each case (range in brackets).

| Version | Solved | New tokens | Reused tokens | Cost at API prices | Steps | Seconds |
|---|---|---|---|---|---|---|
| 0.3.1 | 3/3 | 18193 [17844–20237] | 112211 [111408–175868] | $0.101 [$0.100–$0.121] | 15 [15–15] | 25 [23–29] |
| 0.4.1 | 3/3 | 19733 [17740–22416] | 134671 [91600–136801] | $0.115 [$0.097–$0.125] | 13 [13–15] | 27 [24–31] |

This is a **pilot**: one small task, three runs per version. What it can and cannot say:

- The ranges of the two versions overlap, so it shows no change in cost, tokens or time.
- It does not cover what 0.4.x adds: resuming work, large projects, the code index and whole notes from memory. The
  code index and the memory servers were not connected. Those tasks come next.

"New tokens" are input, cache writes and output; "reused" are cache reads, which cost far less. The raw results are in
`results/`, together with those of 0.4.0. The 0.4.0 round also had a case without GabitoTL, left out of its file.

## Measure a release

Do this before every release, on a quiet machine: a busy one makes the seconds useless.

```sh
go build -o bin/gabitotl-bench ./cmd/gabitotl-bench
bin/gabitotl-bench release --task bench/tasks/fix-bug --version 0.3.1=PATH --version 0.4.1=PATH
bin/gabitotl-bench report
```

`release` measures the tokens and then every `--task` (repeatable) with each version, three runs per case.
`--baseline` adds a case without GabitoTL, for development. It saves the raw results in `--results` (default
`bench/results`), one file per release and task. `report` turns everything saved into one history. It says "better" or "worse" only when no run of one version overlaps the
other; everything else is "no change", and fewer than three runs is "too few runs".

`tokens` and `agent` run one part alone and print it. `--keep DIR` saves the transcripts, the final diff and the check
output, which is where the reason behind a number is found.

The agent runs need Claude Code signed in and use your plan. They load only the project's settings, so your own
instructions, skills and servers do not take part, and each session stops at `--max-usd`. The agent runs on your
machine with a short list of allowed commands, not in a sandbox: use only tasks you trust.

## What a large task measures

The cost of one chat says little. What matters is what it takes to get the work **finished**, so a large
task is split in several chats and goes on until every check passes:

- **Corrections by the person:** how many times someone has to come back and say what is missing. The message is the
  same for every case and says it as a person would. Fewer is better.
- **Cost, tokens and seconds until finished:** the corrections are included.
- **Solved without corrections:** the work was right at the first attempt.
- **Working rules:** commits, tests, migrations and documents as asked in the first chat and never repeated.
- **Lines added:** the size of the code that solves the same thing.

Every case keeps Claude Code's own memory, as a person has it.

## Add a task

- **Small:** a directory with `prompt.txt`, `repo/` and `hidden/` (Go tests), like `bench/tasks/fix-bug`.
- **On a real repository:** a directory with `task.json`. The repository is cloned without its remote, so nothing can be
  pushed. Several sessions share the files but not the conversation, which measures how well work is resumed.

| Field of `task.json` | Meaning |
|---|---|
| `repo` | local Git repository; uncommitted changes are not included |
| `remove` | paths removed from the `--baseline` case |
| `sessions` | one prompt file per session, in order |
| `allow` | extra tools the agent may use |
| `setup` | script; the `KEY=VALUE` lines it prints become the environment |
| `check` | script; prints `ok NAME` or `not ok NAME` for every hidden check |
| `corrections` | how many times the person comes back, in a new chat, to say what is missing |
| `opening`, `fixes` | the words of that message: one `{"check", "say"}` per check, by the start of its name |

Run the check on the untouched repository first: the checks of the new feature must fail there. A check that uses a
database or the network should repeat a failed suite once and say so, or a race counts against the agent.

Tasks on private code go in `bench/private/`, which Git ignores, with `--results bench/private/results`. Never publish
their results.

## Still missing

- A hard task, to run on every later release: the person changes a decision halfway, someone else continues from
  another computer, and the project has many old notes. The current large task is too easy to show how
  much work the person saves.
- A very long chat, a task about security and permissions, and a large public project that anyone can repeat.
