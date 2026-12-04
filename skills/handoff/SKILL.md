---
name: handoff
description: Write the durable handoff note for the current task, so a fresh session continues without a paste. Use when the user asks for a handoff, before the context fills, or when work stops mid-task.
---

Call the `handoff` tool with action `write`. The tool owns the store path, the frontmatter, the required headings, the secret check, and the git commit. Its description lists the headings.

1. Pick the task key. The tool reads `ABC-123` from the branch name. Pass `task` when the branch has no key or the work is for another task.
2. Write the body for an agent that has none of this conversation:
   - State is the current state only. The tool keeps earlier versions in git, so drop superseded detail.
   - Reference plans, ADRs, issues, PRs, commits, and diffs by path or URL.
   - Quote the user's recent instructions verbatim under "User's words".
   - Name the skills the next agent should load under "Read first".
   - If the user passed arguments, they describe the next session's focus. Shape Goal and Next steps around them.
3. If the tool refuses the write, fix what the refusal names and write again. For a secret, put a placeholder such as `<password>` in its place.

Done when the tool returns `Wrote <path>`. Reply with that path and the Next steps section.

When the tool is not available, as in Pi, write the same headings to `~/.local/share/opencode/handoffs/<repository>/<task>.md` and tell the user that no commit or secret check ran.
