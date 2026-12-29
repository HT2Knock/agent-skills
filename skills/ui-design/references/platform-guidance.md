# Platform guidance

Use the local guides for modern web platform patterns when building or
changing HTML, CSS, forms, dialogs, tabs, motion, dark mode, responsive
layout, and client-side UI behavior for the web.

## Workflow

1. Search `references/guides/index.md` for the task keywords (for example
   `rg -i 'dialog|form|table' references/guides/index.md`) and select the guide
   IDs that match. Read only the matching files from `references/guides/<id>.md`.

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

## Browser support

- Baseline widely available features need no fallback.
- For all other features, follow the fallback in the guide.
- If the project states a browser target (for example in `AGENTS.md`), use
  that target instead of the default.

## Legacy scans

For platform-pattern checks or an open-ended modernization request, run the
skill wrapper:

```sh
<skill-dir>/scripts/scan-ui --legacy-scan <path>
```

It runs `npx -y modern-web-guidance@latest legacy-scan --json` and prints
each finding with its `keepWhen` / `dropWhen` rubric. Use `--guide <id>` to
limit it to one guide. Check each finding against its rubric and drop false
positives before reporting. The fast local `scan-ui` scan covers code-level UI
rules and a small port of upstream CSS/DOM detectors; the upstream scanner
covers the rest of the modern platform catalog.

## Updating the local guides

`scripts/update-guides.sh` re-syncs the curated subset from
`GoogleChrome/modern-web-guidance` and regenerates
`references/guides/index.md`. Run it from the skill directory after reviewing
the diff.
