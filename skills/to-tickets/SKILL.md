---
name: to-tickets
description: "Break a plan, spec, or conversation into vertical slices with blocking edges, and publish them as tickets to Jira, GitHub, or local files. Use when work must be split before implementation, or when the user asks for tickets from a spec."
metadata:
  source: mattpocock/skills
  version: "1.3.2"
---

# To tickets

Break the work into tickets: vertical slices that each deliver something a user can check, and that declare what blocks them. The tickets are a task graph, not a list of steps.

## 1. Gather the source

Work from the conversation, or fetch the spec or issue the user names. Read its full body and comments.

## 2. Explore enough

Find the code the work touches, and the project's domain words in `GLOSSARY.md` or in the code. Look for a prefactor that makes the change easy, and put it first: make the change easy, then make the easy change.

## 3. Draft vertical slices

- A slice cuts a narrow but complete path through every layer: data, API, UI, tests.
- A finished slice is demoable or verifiable on its own.
- A slice fits in one fresh context window.
- Each ticket names the tickets that block it. No blockers means it can start now.

Wide refactors are the exception. A mechanical change across many call sites cannot land green as a vertical slice. Sequence it as expand, migrate, contract:

1. Add the new form beside the old form, so nothing breaks.
2. Migrate the call sites in batches, per package or directory. Each batch is blocked by the expand.
3. Delete the old form once no caller remains. This ticket is blocked by every batch.

When a batch cannot stay green alone, give the batches an integration branch and add a final integrate-and-verify ticket that all of them block.

## 4. Quiz the user

Present a numbered list. For each ticket show the title, the tickets that block it, and the behaviour it delivers. Ask:

- Is the granularity right?
- Is each blocking edge real?
- Should any tickets merge or split?

Iterate until the user approves.

## 5. Publish

Pick the tracker by what the repository already uses:

- **Jira.** Use the `atlassian-cli` skill. Create blockers first, then the tickets that depend on them, and add the links. Apply the project's ready label.
- **GitHub.** Use `gh issue create`, blockers first. When the source is an issue, make each ticket a sub-issue.
- **Local.** Write one file per ticket at `.scratch/<slug>/issues/NN-<slug>.md`, numbered in dependency order.

Local template:

```markdown
# <NN>: <title>

**What to build:** the end-to-end behaviour, from the user's point of view.

**Blocked by:** the ticket numbers that gate this one, or "None".

**Status:** ready

- [ ] Acceptance criterion
- [ ] Acceptance criterion
```

Keep file paths and code snippets out of tickets; they go stale before the work starts. Inline a snippet only when a prototype decided a shape that prose cannot carry, such as a schema or a state machine, and say it came from the prototype.

Done when every ticket has a title, a blocking list, acceptance criteria, and a published location.

## Guardrails

- Do not close or edit the source issue.
- Do not publish to a tracker the user did not name or the repository does not use.
- Do not slice by layer. A ticket that only adds a schema is not a vertical slice.
