---
name: gabito-proyecto
description: Runs a large project from its roadmap: works task by task, resumes where it was left, keeps the project map and reviews each stage as a demanding client. Trigger: the session says large-project mode is on, or the user starts, plans or continues a project with several stages.
license: Apache-2.0
metadata:
  author: gabitotl
  version: "1.0"
---

# Gabito project: carry a large project to a first-class result

Large-project mode is opt-in. It is on when `.gabitotl/roadmap.md` exists and is active. For a small or
one-off job do not use this skill and do not propose the mode.

## Turn it on

If the work clearly has several stages, propose the mode once, in one sentence. On a yes:

1. `gabitotl roadmap init`, then agree on 3 to 6 stages with the user. Detail only the first one.
2. Add its tasks: `gabitotl roadmap add "TITLE" --check "WHAT PROVES IT"`. A task fits in one session and one commit.
   The check is something you can run or see, never "it works".
3. Move the pending items scattered in docs or memory to the board, after checking in the code that they are
   still pending. The board becomes the only list.
4. Make the project map (below).

**A project already under way** (also one started with an earlier GabitoTL): its `.gabitotl/` works as it is, nothing is
migrated. Read the headings of its docs, the last commits and the memory; make what is finished one short stage with a single
closed task, and propose the stages that are left. Check each pending item in the code: old lists are usually stale. Show the
user the board in a few lines and get their OK before working on it. Leave the old documents in place, with a line at
the top of their pending lists pointing to the board.

`gabitotl roadmap pause` turns the mode off and keeps the board.

## Work loop

1. `gabitotl roadmap next`. Read that task, not the whole board. Then `gabitotl roadmap start T1`.
2. Read the parts of the project map the task needs, then the code.
3. Do it inline, or give it to one fresh helper with a self-contained brief (`gabito-orquestador`). One at a time.
4. Run the check. `gabitotl roadmap done T1 --proof "WHAT YOU RAN OR SAW"`. Never close a task on a report alone.
5. Commit under the project's saved permissions (`gabito-entrega`) and take the next task without asking.

Before stopping for any reason: `gabitotl roadmap note T1 "WHERE IT WAS LEFT"`. The next session starts from it.

## Go on, collect or stop

- **Go on alone:** reversible work inside the approved stages.
- **Collect:** a doubt that does not block goes to `gabitotl roadmap ask`. Take the sensible default, say which one in
  the question, and present all of them together when the stage closes. Record replies with `gabitotl roadmap answer`.
- **Stop and ask now:** possible data loss, production or any remote system, credentials, money, a change of the
  approved scope, or an action only the user can do. The mode never widens a permission.
- The same check fails twice for the same cause: `gabitotl roadmap block` with the reason, take another task, tell the user.

## Stage review

When `done` says the stage has no tasks left, before opening the next one:

1. **QA:** run the whole test suite and walk the main flows as a user would, including empty, error and slow states.
2. **Security:** authentication, permissions, input, secrets, exposed data and vulnerable dependencies, using the
   scanner of the stack. A serious finding becomes a task of this stage, not an idea.
3. **Client's eye:** stop being the author. Use the result as the person who pays for it and compares it with the
   best product of its kind. Judge every aspect that applies, not only the screen:
   - use and clarity: is each step obvious, does it forgive mistakes;
   - look and visual comfort: hierarchy, spacing, contrast, detail, mobile;
   - speed, accessibility and wording;
   - value and marketing: is it clear why to choose it, what builds or breaks trust;
   - architecture, maintenance and running cost;
   - operation: backups, monitoring, support, what happens when it fails.
4. **Docs:** update only what the stage changed. At most: how to use it, how to run and deploy it, and the project
   map. Never write secrets, addresses or access details of servers in them.
5. **.gitignore:** cover new build output, dependencies, logs and local environment files. If something that must
   be ignored is already committed, tell the user; do not rewrite history.

Give the verdict as a trusted senior: what is good, what is not at the level yet, and what you recommend first, each
with its reason. Be honest and specific; praise without evidence is useless. Save at most the 3 improvements with most
impact with `gabitotl roadmap idea`. They never enter a stage until the user approves them.

Then close with the user: the result, the collected questions and the ideas, in one short message.

## Project map

`docs/PROJECT_MAP.md`, about 1500 tokens at most, so nobody has to read the whole repo again.

- **First time:** `gabitotl index status`. With CodeGraph available and no index, `gabitotl index setup --yes`. Then
  `gabitotl scan` and one collector (`gabito-recolector`) that asks the index first. Write what neither can tell: purpose, modules and what each one
  owns, main flows, data, integrations, rules that must not break, and the commands to run and test.
- **First line:** `Mapped at commit <hash>`.
- **Update:** at the stage review, look only at `git diff --stat <hash>..HEAD`, correct the affected lines and the hash.
- It says where to look. The code always wins.

## Spend little

- Read by task: the board, the map and the memory are asked for the part you need.
- Noisy commands go through `gabitotl run -- <command>`.
- Do not repeat in chat, docs or memory what the board already says.
- After a finished task with the context over half its budget, suggest a new chat: nothing is lost.
