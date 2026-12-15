---
name: why
description: "Answer why code works this way from the commits, pull requests, and issue record, with citations kept separate from inference. Use for design rationale, 'why did we pick Y', regressions, and postmortems. Use debug-loop for a runtime failure."
metadata:
  source: cursor/plugins (pstack)
  version: "main 2026-11-22"
---

# Why

Answer from the record, not from the code alone. The code shows the shape; the record shows the choice.

## 1. Find the target

Name the symbol, file, threshold, or behaviour. Find when it arrived:

```bash
git log -S '<symbol>' --oneline -- <path>
git log --follow --oneline -- <path>
git blame -L <start>,<end> -- <path>
```

Read the commit message and the full diff, not only the blamed line. Then follow later changes to the same lines.

## 2. Read the discussion

Find the pull request that owns each commit:

```bash
gh api repos/{owner}/{repo}/commits/<sha>/pulls --jq '.[].html_url'
```

Read the description and the review comments that argue about the decision. When the trail is thin, read the issue, the ADR, and the design doc it names.

## 3. Answer

- Cite the commit, PR, issue, or doc for each claim: short SHA, URL, or `file:line`.
- Quote what the authors wrote. Do not turn a reason into a stronger claim than they made.
- Mark your own step as `Inference:` and keep it separate.
- Say what the record does not answer. A missing reason is a finding, not a gap to fill with a guess.

Done when every stated reason has a source, and the unknown reasons are named.

## Report

The decision, the tradeoff, the evidence, and the open questions. Keep it short.

## Guardrails

- Do not present the current code as the reason; it is the result.
- Do not treat a commit subject as the discussion; open the pull request.
- When the record is empty, say so. The safety question belongs to a separate impact review, not here.
