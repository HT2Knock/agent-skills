---
name: research
description: "Investigate a question against primary sources and write the findings to one cited Markdown file. Use when the user wants a topic researched, docs or API facts gathered, or reading legwork delegated to a background agent."
metadata:
  source: mattpocock/skills
  version: "1.3.2"
---

# Research

Delegate the reading to a background subagent, so the main session keeps working. The output is one file that a later reader can trust without repeating the search.

## 1. State the question

Write the question in one line, and the decision it serves. If the question is vague, ask one focused question before you dispatch anything.

## 2. Pick the output path

Use the convention the repository already has, such as `docs/research/`, `notes/`, or `.scratch/`. If there is none, use `docs/research/<slug>.md` and say so in the report.

## 3. Dispatch the reader

Use the `subagent` tool with the `general` agent, which starts with fresh context. Give it:

- the question and the decision;
- the output path;
- the source rules below;
- a request for the path and a short summary, not the whole document.

Source rules for the subagent:

1. Read primary sources: official documentation, source code, specifications, and first-party APIs.
2. Follow each claim to the source that owns it. A secondary write-up is a pointer to a source, not evidence.
3. Cite every claim with a URL, or with `file:line` for code. Record a version or commit when the fact depends on one.
4. Mark inference as inference. Do not present a guess as a finding.
5. Write one Markdown file with the question, the answer, the evidence, and the open questions.

## 4. Check the file

Open the file and verify each citation resolves to the claim beside it. Delete a claim that the sources do not support; do not soften it. Confirm the file answers the question on its own, without the chat.

Done when every claim has a working source and the file has the answer at the top.

## Report

Give the file path, the answer in one paragraph, and the open questions. Do not paste the file into the chat.

## Guardrails

- Do not edit product code or existing docs. The new file is the only output.
- Do not dispatch a second reader for the same question; extend the first report instead.
- When the question is about this codebase only, use the `explore` agent and cite `file:line` instead of URLs.
