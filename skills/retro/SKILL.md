---
name: retro
description: "Review a finished session and change the environment, not the code: pointers, checks, standards, and tool economy. Use after a task when a mistake should not happen twice, when the user asks for a retrospective, or when a rule exists but nothing enforces it."
metadata:
  source: mattpocock/skills, cursor/plugins (pstack)
  version: "mattpocock 1.3.2; pstack main 2026-11-22"
  opencode/autoinvoke: false
---

# Retro

A session that needed a correction leaves a lesson. Put the lesson where the next run cannot miss it: a check, a type, a pointer, or a rule. Code changes belong in another skill.

## 1. Collect the session

Use the current conversation as the primary source. When the user names another session, read its log. When the correction is about a repeated repository mistake, also read recent commits, reverts, and review comments. List each correction and each place the agent lost time. A class counts once it appears twice.

## 2. Find candidates

Look at these in order of durability:

- **Architecture.** One owner for each piece of state. One supported way to do the task. Delete the old path that an agent would copy.
- **Types.** Make the bad state impossible to write.
- **Checks.** A lint rule, a test, or a CI job that fails on the old mistake and whose error names the fix. Read the repo's existing check command first; an unwired or broken check is the finding.
- **Navigation.** A pointer to the file, doc, or command that took too long to find.
- **Standards.** A written rule for judgement calls only, such as cross-file consistency.
- **Steering.** Move a rule out of `AGENTS.md` when a check or a standards file can carry it. A large `AGENTS.md` with no-ops is a finding.
- **Tool economy.** An expensive call that a script or a narrower tool replaces.
- **Information access.** A log, a read-only service, or a dashboard that the agent could not see.

A repository with no guardrail at all is a finding in its own right.

## 3. Choose the level

For each finding, name the highest level that works, and why a higher level does not. Prefer deleting the path over warning about it. A mechanical violation gets a deterministic check. A judgement call gets a written rule. Docs come last, because nothing fails when an agent skips them.

## 4. Prove and apply

Present the findings in severity order and wait for approval. For each accepted check:

1. Reproduce the old mistake.
2. Add the check and show it fails.
3. Fix the mistake and show the check passes.
4. Run the same command locally and in CI.

Apply one change per commit. When a rule already exists and nothing enforces it, treat that as a repeat and raise the level.

Done when each accepted finding has a check that fails on the old mistake, or a written rule with the reason a check cannot carry it.

## Report

- The corrections, with evidence.
- Each chosen level and why a higher one was not possible.
- Checks added, with the fail and pass output.
- Rules added or removed.
- Findings left open.

## Guardrails

- Do not change product behaviour to satisfy a retro.
- Do not add a check that passes on the old mistake; prove the red first.
- Do not rewrite the whole `AGENTS.md`; move one rule at a time.
