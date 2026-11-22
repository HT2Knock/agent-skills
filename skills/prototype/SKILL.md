---
name: prototype
description: "Build a throwaway prototype to settle one design question, then keep the verdict and take the code off the main branch. Use when a state model or a piece of logic needs a sanity check, or when the user asks what a UI should look like."
metadata:
  source: mattpocock/skills
  version: "1.3.2"
---

# Prototype

A prototype is throwaway code that answers one question. The question decides the shape, and the answer is the only thing that ships.

## 1. Name the question

Write it in one line: "Does this state model handle X?", "Which layout reads faster?". If running code cannot answer it, this is not a prototype; use `codebase-design`.

## 2. Pick the shape

- **Logic or state model.** One runnable file with a control for each event, and a walkthrough for the cases that are hard to reason about on paper. Print the full state after every event.
- **UI.** Several different variants on one route, switched by a query parameter or a small bar. Keep the data identical so the comparison is about the layout.

## 3. Build it

1. Put it near the code it explores, and name it so a reader sees it is a prototype.
2. Make it start with one command from the project's task runner, or one double-click for a single HTML file.
3. Keep state in memory. When the question needs a database, use a scratch database whose name says to delete it.
4. Skip tests, error handling, and abstraction. Add only what makes it run.
5. Show the relevant state after every action or variant switch.

## 4. Capture the answer

Run it with the user when they are available. Record the verdict and the question it settled. Fold the validated decision into the real code. Commit the prototype to a throwaway branch (`prototype/<slug>`) and link it from the issue or commit; the main branch keeps the decision, not the sketch. Delete the branch when the decision is no longer in doubt.

Done when the question has a verdict, the decision is in the real code, and the prototype is off the main branch.

## Guardrails

- Do not polish a prototype into production code.
- Do not add persistence or error handling that the question does not need.
- Do not let a prototype settle an interface that `codebase-design` should settle.
