---
name: ui-design
description: "Build, fix, or review web UI: hierarchy, layout, typography, color, depth, images, states, accessibility, forms, motion, responsive behavior, and performance. Use for a page, component, HTML, or CSS; a screenshot, mockup, or URL design review; a checklist audit or critique; a visual complaint; or a UI that looks generic, templated, cluttered, or AI-generated, or asks to unslop it."
---

# UI design

Use the project's design system, components, and content first. The references
fill gaps and judge the result.

## 1. Inspect the context

- Read the project instructions, styles, tokens, components, framework, and
  browser target. Where the project defines a scale, palette, component, or
  convention, use it.
- Identify the screen's purpose, primary task, real content, and states.
- For a rendered screen, capture desktop (about 1280px) and mobile (about
  375px) and read the pixels. Source shows what exists, not how it looks.

## 2. Choose the mode, then read only its references

### Build or change UI

1. Read `references/design-principles.md`.
2. For code-level markup and styles, read `references/interface-guidelines.md`.
   For HTML, CSS, forms, dialogs, tabs, motion, dark mode, responsive layout,
   or page performance, also read `references/platform-guidance.md` and only
   the guides that match.
3. Build the feature with real content first, then hierarchy, layout, type,
   color, depth, and every state that applies: empty, loading, error, success,
   disabled, hover, focus-visible, active, selected, and long content.
4. Done when the finish check below passes on the rendered result at both
   widths.

### Review source code

For a review or audit of components, pages, or a diff.

1. Run `<skill-dir>/scripts/scan-ui <target files or dirs>`. Use `--changed`
   to scan only git changed files and `--guide <id>` to filter rules. Open each
   hit: keep it as a finding with `file:line`, or drop it with a reason.
   Inventory sections are places to check, not findings.
2. Walk `references/interface-guidelines.md`. For each section under "Rules",
   in order, search the target files for what each rule names and give every
   rule one mark: flagged (`file:line`), clear, or not applicable.
3. For Modern Web Guidance platform patterns, run
   `<skill-dir>/scripts/scan-ui --legacy-scan <paths>`. It calls the upstream
   scanner and prints each finding with its keep/drop rubric. Keep verified
   findings with `file:line`.
4. Done when every rule in `interface-guidelines.md` has a mark and each
   scanner hit is kept or dropped. Report in the "Output" format of that file.
   Keep the review read-only unless the user asks for changes.

### Review a rendered screen

For a screenshot, URL, mockup, or a request for a checklist audit or critique,
read `references/design-review.md`. When source is also in scope, do the
source review too and keep the two reports separate. Done when the report
follows that file's output format and names the mode and checklist in its
first line.

### Fix a specific issue

For one visual complaint or "make this look better": read the symptom guide in
`references/design-principles.md` and the matching section of
`references/interface-guidelines.md`. Find the cause before editing, make the
smallest coherent change, and re-render. Done when the cause is fixed and the
finish check passes on the rendered result.

## 3. Finish check

- The primary purpose and primary action are clear.
- Values come from the project's tokens and components.
- The layout holds at desktop and mobile widths with the longest real content:
  no clipping, overlap, or horizontal scroll that is not intended.
- Contrast meets `references/design-principles.md`; focus, labels, and targets
  meet `references/interface-guidelines.md`.
- Every state that applies is present and readable.
- The rendered result is checked, or the unchecked part is named.
