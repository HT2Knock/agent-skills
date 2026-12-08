---
name: modern-web-guidance
description: Write-mode guidance for web UI, CSS, and client-side JavaScript. Use when creating or changing HTML/CSS, components, animations, layouts, forms, dark mode, or page performance. Do not use for reviewing or auditing existing UI (use web-design-guidelines or checklist-design) or for React rendering, hooks, and bundling rules (use vercel-react-best-practices).
---

# Modern Web Guidance

Curated guides for modern web platform patterns. The guide files under
`references/guides/` are the primary source. They are local and need no
network access.

## Workflow

1. Read [references/index.md](references/index.md) and select the guide IDs
   that match the task. Read only the matching files from
   `references/guides/<id>.md`.
2. If no vendored guide matches, search the full catalog with the CLI:

   ```sh
   DISABLE_TELEMETRY=1 npx -y modern-web-guidance@latest search "<2-5 word query>"
   DISABLE_TELEMETRY=1 npx -y modern-web-guidance@latest retrieve "<guide-id>"
   ```

   Judge search results by their `description` field. If results are empty or
   unrelated, rephrase once with the concrete UI component or platform name
   (for example `dialog`, `modal`, `popover`, `table`). If nothing matches
   after that, continue without a guide. If `retrieve` prints a file path
   instead of content, read that file.
3. Apply the selected guide: use the modern pattern, add the fallback the
   guide requires, and do not add features the user did not request.
4. Before concluding, check the implementation against the guide: correct
   pattern, fallback present where required, task fully done.

## Scope

- Trigger: writing or changing web UI code.
- Review and audit tasks belong to `web-design-guidelines` and
  `checklist-design`.
- React rendering, hooks, and bundling rules belong to
  `vercel-react-best-practices`.

## Browser support

- Baseline widely available features need no fallback.
- For all other features, follow the fallback in the guide.
- If the project states a browser target (for example in `AGENTS.md`), use
  that target instead of the default.

## Legacy scans

For an open-ended modernization request, run:

```sh
DISABLE_TELEMETRY=1 npx -y modern-web-guidance@latest legacy-scan <path> --json
```

Check each finding against its `keepWhen` / `dropWhen` rubric and drop false
positives before reporting.
