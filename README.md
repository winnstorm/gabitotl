<p align="center">
  <img src="docs/assets/banner.svg" alt="GabitoTL: your coding agent, with memory, manners and teammates" width="100%">
</p>

<p align="center">
  <strong>A single Go binary that gives Claude Code, OpenCode and Kiro a persona, a project memory, Git discipline and team coordination.</strong>
</p>

<p align="center">
  <img alt="Go 1.26" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue">
  <img alt="Runtimes" src="https://img.shields.io/badge/runtimes-Claude%20Code%20%C2%B7%20OpenCode%20%C2%B7%20Kiro%20IDE%2FCLI-blueviolet">
  <img alt="Git hosts" src="https://img.shields.io/badge/git-GitHub%20%7C%20GitLab%20%7C%20Bitbucket-orange">
  <img alt="Memory" src="https://img.shields.io/badge/memory-Engram%20%7C%20Team%20server-blue">
  <img alt="Status" src="https://img.shields.io/badge/status-V1%20core-yellow">
</p>

<p align="center">
  <a href="#-features">✨ Features</a> ·
  <a href="#-how-it-works">🔧 How it works</a> ·
  <a href="#-30-second-quickstart">⚡ Quickstart</a> ·
  <a href="#-install">📦 Install</a> ·
  <a href="#-commands-at-a-glance">🧰 Commands</a> ·
  <a href="docs/GUIDE.md">📖 User guide</a> ·
  <a href="#-roadmap-and-status">🧭 Roadmap</a>
</p>

---

## 🤖 What is GabitoTL

Think of your coding agent (Claude Code, OpenCode or Kiro) as a very capable contractor who forgets everything
when the job site closes for the night. GabitoTL is the site notebook, the house rules and the foreman's
whistle: it gives that agent a memory that survives between chats, a consistent way of working, safe Git habits,
and a view of who else is working on the same project.

GabitoTL is **not an LLM and does not call one**. It is the layer around the agent you already use, so a project
"remembers how to work" across chats, models and people. You keep your agent and your model; GabitoTL adds the
parts that chats and models do not keep.

## ✨ Features

<table>
  <tr>
    <td width="33%" valign="top">🎭 <b>Persona and chat modes</b><br>Gabito, a pragmatic Technical Leader. Chats in 🇦🇷 Argentine Spanish or 🇺🇸 English (chosen at install); <code>normal</code>, <code>lite</code> and <code>full</code> chat modes.</td>
    <td width="33%" valign="top">🧠 <b>Project memory</b><br>Engram for one person, or GabitoTL's own Memory MCP server over PostgreSQL for a team. Chosen per project.</td>
    <td width="33%" valign="top">💸 <b>Token savings</b><br>75% context warning (also from Kiro's own usage %), <code>memory context</code>, <code>run</code> digests, scan cache and <code>stats</code>.</td>
  </tr>
  <tr>
    <td valign="top">🔐 <b>Authorship guard</b><br>No AI branding or co-author trailers in commits, PRs, files or memory. Authorship stays with the person.</td>
    <td valign="top">🚢 <b>Git delivery</b><br>Commit, push, PR and merge from settings you answer once. Stacked PRs for big work; push by milestone on GitHub and GitLab to save CI minutes.</td>
    <td valign="top">👥 <b>Team coordination</b><br><code>who</code>, one worktree per task and advisory <code>OJO</code> overlap warnings. Nothing ever blocks anyone.</td>
  </tr>
  <tr>
    <td valign="top">🧩 <b>Nine skills</b><br>Orchestrator, large projects, collector, writer, verifier, memory, team, delivery and terminal. Loaded only when needed.</td>
    <td valign="top">🔎 <b>Code index included</b><br>Installs CodeGraph (pinned and verified) so the agent asks an index before reading files. Decline with <code>--no-codegraph</code>.</td>
    <td valign="top">🔄 <b>Gentle-AI migration</b><br>Soft landing: snapshot, import, verify, then retire the old setup into a restorable backup.</td>
  </tr>
  <tr>
    <td valign="top">💾 <b>Backups first</b><br>A local snapshot before every modification, restorable with one command.</td>
    <td valign="top">📦 <b>Single Go binary</b><br>No runtime to install. Also a full-screen installer on a terminal.</td>
    <td valign="top">🩺 <b>Doctor</b><br>A read-only health check of the install and the project.</td>
  </tr>
  <tr>
    <td valign="top">🪟 <b>Windows setup and Manager</b><br>One downloaded <code>.exe</code> opens a bilingual setup wizard, installs per user (no admin) and then becomes the Manager app.</td>
    <td valign="top">🎨 <b>GabitoDesign (optional)</b><br>Design judgment for any visual task: web and UI, Word, PowerPoint, PDF, charts, diagrams and images. Four modes, 23 commands and a per-project <code>DESIGN.md</code>. Off until you turn it on.</td>
    <td></td>
  </tr>
</table>

## 🔧 How it works

One Core, with thin adapters per runtime. Only adapters know a runtime's file formats; the Core never branches on
runtime names, and memory is a contract that Engram or the team server fulfils.

<p align="center">
  <img src="docs/assets/architecture.svg" alt="Architecture: one Core with adapters for Claude Code, OpenCode, Kiro IDE and Kiro CLI, plus memory providers, .gabitotl config and Git delivery" width="860">
</p>

When the agent works, the skills walk it through a short ladder, only as far as the work needs:

<p align="center">
  <img src="docs/assets/workflow.svg" alt="Workflow: understand, remember, investigate, act, verify, deliver" width="860">
</p>

Truth priority: current code > `.gabitotl/` > Git > memory > imported docs. Code layout and invariants:
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Core concepts: [User guide](docs/GUIDE.md#core-concepts).

## ⚡ 30-second quickstart

```bash
go install github.com/winnstorm/gabitotl/cmd/gabitotl@latest   # or: make build

gabitotl install --dry-run   # see exactly what would change; nothing is written
gabitotl install --persona-lang en   # optional: Gabito chats in English (default: es)
gabitotl                     # in a project: onboard it (or show its status)
gabitotl doctor              # read-only health check
```

Without a terminal, mutating commands refuse to run unless you pass `--yes`.
`--dry-run` never mutates anything. On a terminal, `gabitotl` opens a full-screen installer
([details](docs/GUIDE.md#the-installer-screen-tui)).

## 📦 Install

```bash
# From source
go install github.com/winnstorm/gabitotl/cmd/gabitotl@latest

# From a checkout
make build        # writes bin/gabitotl
```

Prebuilt binaries for Linux, macOS and Windows (amd64 and arm64) are published on the
[releases page](https://github.com/winnstorm/gabitotl/releases).

### 🪟 Windows setup

Download `GabitoTL-Setup-<version>-windows-amd64.exe` from the releases page and double-click it. It is a
single file: it carries the `gabitotl` CLI inside, installs both under `%LOCALAPPDATA%\Programs\GabitoTL`,
adds that folder to your user PATH, creates the Start menu entry (and optionally a desktop shortcut) and
registers in Settings > Apps. No administrator rights are needed. Afterwards the same app is the Manager
(doctor, integrations, settings, backups, uninstall).

The setup is published since [v0.3.0](https://github.com/winnstorm/gabitotl/releases/tag/v0.3.0), together with
Bitbucket Data Center support and the optional GabitoDesign skill. Install, the Manager and uninstall have been
tried on a real Windows machine. It is not code-signed yet, so SmartScreen may warn on first run.

> Screenshot: to be added once the first signed-off Windows build is published (no mock image on purpose).

Build it yourself (cross-compiles from Linux or macOS, no CGO, no wails CLI):

```bash
make manager-windows VERSION=0.3.0   # writes dist/GabitoTL-Setup-0.3.0-windows-amd64.exe
```

See [docs/GUIDE.md](docs/GUIDE.md#windows-setup-and-manager) for details.

Requires Go 1.26 (see `go.mod`) to build, and Git. Engram, Claude Code, OpenCode, Kiro and `gh` are optional:
GabitoTL detects what exists and never installs a missing tool behind your back.

## 🧰 Commands at a glance

| Command | What it does |
|---------|--------------|
| `gabitotl` | Installer screen on a terminal; otherwise onboard the project or show a short status. |
| `install`, `uninstall`, `restore`, `cleanup` | Configure runtimes with snapshots; remove only what GabitoTL installed. |
| `init`, `doctor` | Create `.gabitotl/`; read-only health check. |
| `migrate gentle-ai` | Soft landing from Gentle-AI. |
| `memory ...` | Search, context bundles, compaction, provider change, team server and tokens. |
| `scan`, `index`, `run`, `stats` | Project map, optional code index, noisy-command digests, measured savings. |
| `context ...`, `persona ...` | Context budget (75% rule) and the persona and chat modes. |
| `guard ...` | Authorship scan, fix and Git hooks. |
| `vcs ...` | Status, commit, push, PR, merge, ship, setup and login. |
| `who`, `session`, `work`, `worktree` | Team presence, active work and worktrees. |
| `runtime ...`, `import ...`, `backup ...` | Runtime config, knowledge importers, local snapshots. |
| `version`, `help` | |

Every flag and subcommand: [User guide, Commands](docs/GUIDE.md#commands) or `gabitotl help`.

## 🎭 Persona and chat modes

| Language | How to get it | Long-work blocks |
|---|---|---|
| 🇦🇷 Español (Argentina) — default | `gabitotl install` | *Qué hice / Progreso / Qué sigue* · `OJO` · `TIP` |
| 🇺🇸 English | `gabitotl install --persona-lang en`, or pick it when the installer asks | *What I did / Progress / Next* · *Heads-up* · `TIP` |

Your choice is saved in `~/.gabitotl/persona.md` and kept on reinstall; run `install --persona-lang es|en` again to switch.

Both languages follow the same rules; only the chat voice changes, and code, commits and docs stay in English.
`OJO`/*Heads-up* and `TIP` appear only when they apply. Ask for shorter chat replies with
`gabitotl persona mode lite|full` (back with `normal`); code, commits, PRs and memory are never touched.
More: [persona](docs/GUIDE.md#the-gabito-persona), [chat modes](docs/GUIDE.md#chat-modes).

## 🧠 Project memory

```bash
gabitotl memory use memory-mcp --role host --migrate --dry-run   # plan a move to team memory
gabitotl memory token create --user gonza --projects shop        # one scoped token per teammate
```

The provider is chosen per project by one question ("alone or with other people?"). The team server runs on a
PostgreSQL that GabitoTL creates and labels itself; it never touches yours. Tokens are project-scoped. More:
[Team memory](docs/GUIDE.md#team-memory), [Changing the provider](docs/GUIDE.md#changing-the-provider),
[docs/MEMORY_SERVER.md](docs/MEMORY_SERVER.md).

## 💸 Token savings

```bash
gabitotl run -- go test ./...   # the agent sees the exit code, failures and the tail, not thousands of lines
gabitotl stats --since 7d       # measure your own savings; nothing here is a promised percentage
```

Also: the 75% context rule (Claude Code and Kiro hooks), capped `memory context` bundles, a project map cached
while `HEAD` is unchanged. More: [Saving tokens](docs/GUIDE.md#saving-tokens), [Kiro](docs/GUIDE.md#kiro).

## 🔐 Authorship guard

```bash
gabitotl guard scan --staged   # read-only; exit 1 on findings
gabitotl guard fix --dry-run   # remove only attribution lines, after a backup
```

Detects LLM branding that credits a tool as author and removes it or refuses to introduce it. History is never
rewritten. More: [Authorship](docs/GUIDE.md#authorship-no-ai-branding), [docs/GUARD.md](docs/GUARD.md).

## 🚢 Git delivery

```bash
gabitotl vcs setup                                  # answer the delivery questions once
gabitotl vcs ship --title "feat(auth): add login" --dry-run   # only the plan
```

GitHub and GitLab through `gh` and `glab`, Bitbucket Cloud through its REST API. Work over 400 lines is cut into
stacked PRs automatically, and on GitHub and GitLab the agent pushes by milestone to spare CI minutes. More:
[Delivery settings](docs/GUIDE.md#delivery-settings), [Platforms and login](docs/GUIDE.md#platforms-and-login).

## 👥 Team coordination

```bash
gabitotl who                              # who is active here, in other worktrees and in pushed work
gabitotl worktree add --task ID           # one worktree per developer and task
```

Overlaps raise an advisory `OJO`; nothing blocks anyone. More: [Who is here](docs/GUIDE.md#who-is-here).

## 🧩 Skills

Nine skills are installed next to the persona: `gabito-orquestador`, `gabito-proyecto`, `gabito-recolector`, `gabito-escritor`,
`gabito-verificador`, `gabito-memoria`, `gabito-equipo`, `gabito-entrega` and `gabito-terminal`. The persona has
one rule, "load the matching skill", so the base prompt stays small. More: [Skills](docs/GUIDE.md#skills),
[at a glance](docs/GUIDE.md#the-skills-at-a-glance).

A ninth, **optional** skill, `gabito-design`, is described in the next section.

## 🎨 GabitoDesign (optional)

`gabito-design` gives agents design judgment for any visual task, so the result looks intended instead of
generic. It loads on its own when the agent has to design, restyle, critique or polish something, and it works
next to the format skills (docx, pptx, pdf, xlsx): those produce the file, GabitoDesign decides how it looks.

| Medium | What it covers |
|---|---|
| 🌐 Web and UI | pages, apps, components and CSS |
| 📄 Documents | Word, PDF, reports, letters and one-pagers |
| 📊 Presentations | PowerPoint, Keynote and pitch decks |
| 📈 Data | spreadsheets, charts, dashboards and tables |
| 🧭 Diagrams | flows, architecture and maps |
| 🖼️ Images | logos, icons, posters and covers |

- **Four modes**, picked by the surface: *Persuade* (landing pages, decks, posters), *Experience* (onboarding,
  portfolios, editorial), *Operate* (dashboards, tools, forms) and *Read* (long documents, reports, docs).
- **23 commands** you invoke by naming them, for example `critique`, `audit`, `polish`, `typeset`, `layout`,
  `colorize`, `distill`, `harden`, `bolder`, `quieter` and `variants`.
- **A quality floor and an anti-patterns list per medium**, so typical AI tells (default gradients, everything
  centered, emoji bullets, unreadable charts) get caught.
- **`DESIGN.md` per project**: the type scale, color roles and spacing are written down once and reused, so the
  design stays consistent across sessions.

It is **off by default**. Turn it on in the setup (*Extras* card in the Profile step), in the Manager
(*Integrations › Optional skills*, shows the plan first) or from the CLI:

```bash
gabitotl skills list
gabitotl skills enable gabito-design --dry-run   # see what would change
gabitotl skills enable gabito-design             # Claude Code, OpenCode and Kiro
gabitotl skills disable gabito-design            # removes only its own, unedited files
```

The content is original and Apache-2.0, inspired by [Impeccable](https://impeccable.style) by Paul Bakaus.
More: [GabitoDesign](docs/GUIDE.md#gabitodesign-optional).

## 🔎 Code index and 🔄 migration

`gabitotl index status` shows the code index; `gabitotl index install --yes` adds CodeGraph if you declined it. `gabitotl update` installs a newer release; Gabito mentions each one once. For a project with several stages, `gabitotl roadmap init` turns on the large-project mode: a board the agent works through, and every new session starts where the last one ended. Coming from
Gentle-AI? `gabitotl migrate gentle-ai` snapshots, imports, verifies and only then retires the old setup. More:
[Code index](docs/GUIDE.md#code-index-optional), [Migrating](docs/GUIDE.md#migrating-from-gentle-ai).

## 🧭 Roadmap and status

V1 is deliberately small: the core is in place, and some paths are tested only against fakes (Kiro, the real Git
hosts), and Windows has been tried by hand on one machine. See [Status and limitations](docs/GUIDE.md#status-and-limitations) and
[docs/ROADMAP.md](docs/ROADMAP.md). Also: [Security](docs/GUIDE.md#security),
[Project layout](docs/GUIDE.md#project-layout).

## 🤝 Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Short version: `make test`, Conventional Commits, no
AI attribution trailers, no secrets.

## 📄 License

[Apache License 2.0](LICENSE). See also [NOTICE](NOTICE).

## 📚 Docs

- [docs/GUIDE.md](docs/GUIDE.md) - the full user guide
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) - packages, invariants
- [docs/DECISIONS.md](docs/DECISIONS.md) - why it is built this way
- [docs/GUARD.md](docs/GUARD.md) - the authorship guard: what it detects, modes, hooks, allowlist
- [docs/MEMORY_SERVER.md](docs/MEMORY_SERVER.md) - running the team Memory MCP server and its managed PostgreSQL
- [docs/ROADMAP.md](docs/ROADMAP.md) - what comes after V1
- [docs/GABITOTL_SPEC_V1.md](docs/GABITOTL_SPEC_V1.md), [docs/GABITOTL_INSTALLER_MIGRATION_SPEC.md](docs/GABITOTL_INSTALLER_MIGRATION_SPEC.md), [docs/GABITOTL_BUILD_PROMPT.md](docs/GABITOTL_BUILD_PROMPT.md) - original specs
