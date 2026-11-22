---
name: no-comments
description: "Delete comments that restate code, excuse a hack, or went stale, move real decisions into ADRs, and add a ratchet check that keeps them out. Use when the user asks to remove comment slop, clean up comments, or run a no-comments pass."
---

# No comments

Run this pass only when the user asks for it. It deletes code and changes the repository, so do not start it during unrelated work.

A comment must earn its place. Most do not: they repeat the code, they excuse a hack, or they describe code that changed. A comment that holds a real decision belongs in an ADR, where it stays findable and cannot drift away from one function.

## 1. Fix the scope and the count

Use the files or diff the user named. If they named nothing, use the working tree and the diff against the base branch (`main` unless the user names another). List the files before you edit.

Count the comment lines with the script beside this skill:

```bash
bash <this-skill-dir>/scripts/comment-count.sh <paths>
```

When the repository has no baseline, this count is the starting value for step 4 and the maximum for the lines this pass can shed. Done when the file list and the count are recorded.

## 2. Classify every comment in scope

Read each comment with the code beside it. Put it in one category:

| Category  | Test                                                                              | Action                                    |
| --------- | --------------------------------------------------------------------------------- | ----------------------------------------- |
| Tautology | The code already says it. Includes banners, narration, and commented-out code.     | Delete.                                   |
| Excuse    | The code is a workaround, and the comment asks the reader to accept it.            | Delete, then fix the cause or open an issue. |
| Stale     | It names code, a symbol, a path, or a behaviour that no longer exists.            | Delete.                                   |
| Decision  | It records a non-obvious choice that the code cannot show, and the choice holds.  | Move it to an ADR, then delete.           |

A decision earns an ADR when it is hard to reverse, surprising to a reader, and a real tradeoff. A choice that is cheap to reverse, obvious, or has no alternative stays in the commit message.

These comments survive:

- a legal or license header;
- a doc comment that defines a public API contract;
- a tool directive, such as `prettier-ignore` or a lint suppression, when the rule is wrong for this line;
- a constraint forced by a platform, vendor, or protocol outside the repository, which the code cannot remove;
- a link to an issue or RFC that explains such a constraint.

Everything else is deleted. When you are not sure, delete: the code, the ADR, or git history can return a lost fact.

Done when every comment in scope has one category, and every kept comment names the exception that saves it.

## 3. Act on each category

**Tautology and stale.** Delete the comment. Keep the blank line that separates code blocks.

**Excuse.** Delete the comment. Then name the hack in one line and choose:

- Fix it now when the fix is small and inside the scope: delete dead code, drop an unused parameter, replace a cast with a check, call the real API. Fix the cause; do not add a symptom guard. Keep the same result; if the fix changes behaviour, open the issue instead.
- If the comment hides a workaround that needs a reshape, name the exact symbol and the reshape in the report. Do not widen the scope to fix it.
- Otherwise open one issue per distinct cause, with the symbol, why the hack exists, and the smallest fix. When the tracker is not clear, list the issues in the report instead.

**Decision.** Find the ADR directory the repository already uses: `docs/adr/`, `adr/`, `.agents/adr/`, or `docs/decisions/`. If there is none, create `docs/adr/` only when the user agrees.

Write a short record with the existing numbering and template: title, status, context, decision, consequence, one short paragraph each. Then delete the comment. If the code must point to the reason, leave one line: `ADR 0007.` A pointer is not prose. If the user declines the ADR, keep the comment and list it in the report.

Done when no comment in scope is left unclassified and unhandled.

## 4. Encode the rule as a check

Deleting today's comments does not stop tomorrow's. Add a ratchet:

1. Copy `scripts/comment-count.sh` into the repository.
2. Run `scripts/comment-count.sh --write` to store the current count in `.comment-ratchet`.
3. Run the script in CI or a pre-commit hook. It fails when the count rises, and its error names the fix.
4. When the count falls, lower the baseline in the same commit.

Prove the check: add a test comment, confirm the script fails, remove the comment, confirm it passes.

Use a lint rule instead when the language has one that bans comments without false positives; the ratchet is the fallback because it is language-agnostic and its count stays stable. Add generated paths to `.comment-ignore`, one shell glob per line.

The ratchet does not judge style. A legitimate new comment, such as a license header, still needs the baseline raised with `--write`, and the commit message must say why.

Done when the check runs in the repository and fails on a new comment.

## Report

- Scope, comment count before and after, and lines removed.
- Deletions by category.
- Comments kept, each with the exception that saved it.
- ADRs written.
- Hacks fixed, and issues opened or listed.
- The baseline value and where the check runs.
- Open work.

## Guardrails

- Never delete a comment that explains a platform constraint you did not verify. Read the code and trace the symbol first.
- Never restore a deleted comment to silence the ratchet.
- Do not change behaviour in this pass.
- Do not edit generated files; exclude them from the count.
- When the user rejects a class of deletions, restore that class and do not repeat it.
