# agent-skills

One shared source of skills for local coding agents. The clone is only the
source: `mise skills sync` links each declared skill into the directories that
agents read, so every machine gets the same set.

## Install

```bash
git clone git@github.com:HT2Knock/agent-skills.git ~/src/agent-skills
mise skills sync
```

Keep the clone outside `~/.agents`. mise owns the agent directories, and
`prune = true` removes a link that is no longer declared.

## Layout

Each skill is one directory with a `SKILL.md`:

```text
skills/
  diagnosing-bugs/
    SKILL.md
  technical-writing/
    SKILL.md
```

`SKILL.md` starts with frontmatter:

```markdown
---
name: skill-name
description: When to use this skill, in one or two sentences.
---
```

The agent reads `name` and `description` when it decides which skill to load, so
the description must name the trigger, not summarise the content. Keep both
short.

## Skills

### Code work

| Skill                       | Use it when                                                         |
| --------------------------- | ------------------------------------------------------------------- |
| `code-review`               | Reviewing a branch, a PR, or work in progress.                      |
| `no-comments`               | Comments restate code, excuse a hack, or went stale.                |
| `why`                       | Why the code is shaped this way, from commits and PRs.              |
| `prototype`                 | One design question needs running code to settle it.                |
| `fix-pr`                    | CI is red, the branch conflicts, or review comments need an answer. |
| `diagnosing-bugs`           | Something is broken, failing, or slow.                              |
| `blast-radius`              | A change may break code that the diff does not touch.               |
| `codebase-design`           | Designing a module interface or finding a deeper seam.              |
| `create-verification-skill` | A repo has no scripted way to prove behaviour.                      |

### Writing

| Skill                | Use it when                                             |
| -------------------- | ------------------------------------------------------- |
| `technical-writing`  | Writing or reviewing docs, RFCs, READMEs, or PR bodies. |
| `unslop`             | Cutting AI tells from any text.                         |
| `writing-for-agents` | Writing skills, `AGENTS.md`, or `CLAUDE.md`.            |
| `pr`                 | Writing or improving a pull request body.               |

### Workflow

| Skill               | Use it when                                           |
| ------------------- | ----------------------------------------------------- |
| `autonomous-run`    | One long task must finish without a human.            |
| `catch-up`          | Summarising what changed since the last check-in.     |
| `handoff`           | Compacting a session into a handoff document.         |
| `wip-handoff`       | Moving work to knockon before the Mac sleeps.         |
| `show-me-your-work` | Keeping a decision trail for long or unattended work. |
| `grilling`          | Stress-testing a plan or a decision.                  |
| `research`          | A question needs primary sources and a cited file.    |
| `to-tickets`        | Splitting a spec or plan into ordered tickets.        |
| `retro`             | A mistake should become a check, not a note.          |

### Learning

| Skill            | Use it when                                              |
| ---------------- | -------------------------------------------------------- |
| `socratic-tutor` | Learning a domain or a system by answering questions.    |

### Tools

| Skill            | Use it when                                          |
| ---------------- | ---------------------------------------------------- |
| `rex`            | Driving Rex sessions, tabs, and terminal output.     |
| `security-audit` | Reviewing code or a service for security problems.   |

### Vendor skills

Published by the library maintainer and installed here pinned. See
`ATTRIBUTION.md` for sources and licenses. Update them from the upstream
repository, not by hand.

A vendor body is unmodified unless its `ATTRIBUTION.md` entry says otherwise.
In every copy the description is rewritten as the trigger pointer, harness-only
frontmatter is removed, and `metadata.source` and `metadata.revision` are added,
so a `diff` against upstream shows the drift.

| Skill                         | Use it when                                                   |
| ----------------------------- | ------------------------------------------------------------- |
| `vercel-react-best-practices` | Writing or reviewing React and Next.js for performance.       |
| `web-design-guidelines`       | Auditing UI against the Web Interface Guidelines.             |
| `use-modern-go`               | Writing Go against the language version the module declares.  |
| `fallow`                      | Auditing TypeScript/JavaScript for unused code and risk.      |
| `checklist-design`            | Auditing a rendered screen against design checklists.         |

Work-only skills are not here. They live in the workspace that uses them, such
as `~/work/airrlabs/adam/.agents/skills/`, which OpenCode reads for any session
under that directory. A skill that one workspace needs does not belong in a
shared personal repository.

## Add a skill

1. Create `skills/<name>/SKILL.md`.
2. Add the frontmatter, then the instructions.
3. Keep the file small. Move long reference material into files beside it and
   point to them from `SKILL.md`.
4. Commit and push. Run `git pull` on the other machines.
