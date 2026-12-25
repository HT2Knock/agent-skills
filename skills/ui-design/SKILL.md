---
name: ui-design
description: "Design, build, or review web UI: hierarchy, layout, spacing, typography, color, depth, images, states, accessibility, forms, motion, responsive behavior, and page performance. Use for a page, component, HTML, CSS, or client UI; a screenshot, design review, audit, or checklist; or Refactoring UI rules."
---

# UI design

Use the project's existing design system, components, and content first. The
references below fill gaps and judge the result; they do not replace a product's
own visual direction.

## 1. Inspect the context

Before changing or reviewing UI:

- Read the project instructions, styles, tokens, components, framework, and
  browser target.
- Identify the screen's purpose, primary user task, real content, and states.
- For a rendered screen, capture the current view at desktop (about 1280px)
  and mobile (about 375px). Read the pixels before judging. Source shows what
  exists; it does not show how it looks.

Where the project already defines a scale, palette, component, or convention,
use it. Where it has no system, choose a small consistent one from the rules in
`references/design-principles.md`.

## 2. Choose the mode

### Build or change UI

1. Read `references/design-principles.md` before choosing layout or styling.
2. For HTML, CSS, forms, dialogs, tabs, motion, dark mode, responsive layout,
   or page performance, read `references/platform-guidance.md` and only the
   matching guides.
3. Build in this order:
   - the feature and real content first, then the page shell;
   - visual hierarchy and grayscale structure: size, weight, spacing, contrast;
   - layout and spacing from the project's scale;
   - typography, color, depth, and images;
   - all relevant states: empty, loading, error, success, disabled, hover,
     focus-visible, active, selected, and long content.
4. Verify the rendered result at desktop and mobile widths. Check the image, not
   only the source.

### Review or audit UI

1. Read `references/design-review.md` and choose audit against a matching
   checklist, or critique when no checklist fits or the request is narrow.
2. Use `references/design-principles.md` for visual craft findings.
3. When source is in scope, run
   `python3 <skill-dir>/scripts/scan-ui.py <target files or dirs>` first. Open
   each hit: keep it as a finding with `file:line`, or drop it with a reason.
   Treat inventory sections as places to check, not as findings.
4. Then walk `references/interface-guidelines.md` rule by rule against the
   code. The scan covers only rules that a pattern can find. For each section
   under "Rules", in order, search the target files for what each rule names
   and give every rule one mark: flagged (with `file:line`), clear, or not
   applicable. Put a coverage table in the report: one row per section, with
   the flagged rules and their `file:line`, and the count of rules marked clear
   and not applicable. Every flagged rule also becomes a finding.
5. Read `references/checklists/index.md` only to select a matching checklist.
6. Keep the review read-only unless the user asks for changes. Report the
   evidence you actually saw and any gap a screenshot would settle.

### Fix a specific issue

For "make this look better" or one visual complaint, read
`references/design-principles.md` and the relevant section of
`references/interface-guidelines.md`. Diagnose the cause before editing, make
the smallest coherent change, and re-render.

## 3. Finish check

Before calling the UI work done:

- The screen's primary purpose and primary action are clear.
- Existing tokens and components are reused; arbitrary spacing, colors, type
  sizes, radii, and shadows are removed.
- The layout holds at desktop and mobile widths without clipping, overlap, or
  unwanted horizontal scroll.
- Contrast, keyboard focus, labels, and touch targets meet the rules in
  `references/interface-guidelines.md`.
- Empty, loading, error, success, and disabled states that apply are present
  and readable.
- The work is verified against the rendered result, or the unverified part is
  named.

## References

- `references/design-principles.md` — visual design rules, ordered by work.
- `references/design-review.md` — evidence, audit tables, critique, and fixes.
- `references/checklists/index.md` — 138 screen and component checklists.
- `references/interface-guidelines.md` — code-level interface rules.
- `references/platform-guidance.md` — platform guides, fallback search, and
  legacy scans.
- `references/guides/index.md` — 38 modern web platform guides.
- `scripts/scan-ui.py` — candidate violations of pattern-checkable interface rules.
