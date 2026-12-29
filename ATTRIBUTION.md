# Attribution

This repository collects skills for local coding agents. Some files adapt or
derive from upstream projects. This notice records the sources and their
licenses. It is the only place the repository keeps them; the skills themselves
carry no credit lines.

## Herdr — Apache-2.0

Source: <https://github.com/herdrdev/herdr>

`archive/herdr/SKILL.md` is modified from the upstream skill: the body is
condensed, and command syntax now points at the installed CLI. The Apache-2.0
license text is at the source repository.

## pstack — MIT

Copyright (c) 2026 Lauren Tan. Source: <https://github.com/cursor/plugins>
(pstack).

`skills/autonomous-run` adapts the `autonomous-run` playbook of `poteto-mode`,
through the `pstack-claude` port by Michael Denyer, and now carries the design
phases of pstack's `figure-it-out`. `skills/catch-up` is adapted from pstack's
`ketchup`. `skills/no-comments` adapts pstack's `no-comments` skill and its
`comment-sicko` agent, and adds the ADR step, the issue step, and the ratchet.
`skills/why` adapts pstack's `why`; `skills/debug-loop/BENCHMARKS.md`
adapts the checklist from pstack's `benchmark-checklist`. `skills/retro` also
carries the enforcement ladder of pstack's `correct`. Several other skills adapt
pstack principles and structure.

## Matt Pocock skills — MIT

Copyright (c) 2026 Matt Pocock. Source: <https://github.com/mattpocock/skills>.

Installed here: `handoff`, `grilling` (with the questionnaire section of
`to-questionnaire`), `codebase-design`, `debug-loop`, `code-review`, `pr`,
`writing-for-agents`, `research`, `retro`, and `prototype`.

`skills/pr` also adapts the `show-me` pull request template by Dex Horthy
(Humanlayer, MIT), through `mattpocock/skills`.

The comment categories in `skills/no-comments` follow a prompt by Matt Pocock.
The skill adds the ADR step, the issue step, and the ratchet.

## Vercel agent skills — MIT

Source: <https://github.com/vercel-labs/agent-skills>.

The Web Interface Guidelines rule snapshot from
<https://github.com/vercel-labs/web-interface-guidelines> at commit `434b7f9`
is adapted in `skills/ui-design/references/interface-guidelines.md`. The merged
skill adds focus management, target size, reflow, async state, and related
code-level rules, and rewrites the review workflow.

## Fallow — MIT

Source: <https://github.com/fallow-rs/fallow> (`.agents/skills/fallow`,
version 3.51.0).

## JetBrains Modern Go Guidelines — Apache-2.0

Source: <https://github.com/JetBrains/go-modern-guidelines>.

`skills/use-modern-go` is modified: the description names the trigger, and the
PowerShell example quotes the path. The Apache-2.0 license text is at the source
repository.

## Checklist Design — MIT

Copyright (c) 2026 Checklist Design. Source:
<https://github.com/Checklist-Design/skills>.

`skills/ui-design/references/checklists/` keeps the upstream corpus of 138
checklists. `skills/ui-design/references/design-review.md` merges the audit
protocol and critique mode into the single `ui-design` skill: Claude and Figma
packaging is removed, the evidence step names a saved verification screenshot,
and the audit closes with a fix list that names the owning route or component.
The source-review walk in `skills/ui-design/SKILL.md` (mark every rule of
`interface-guidelines.md` flagged, clear, or not applicable) applies the audit's
one-row-per-item rule to the code-level rules.

## Modern Web Guidance — Apache-2.0 (code), CC-BY 4.0 (guides)

Source: <https://github.com/GoogleChrome/modern-web-guidance>

`skills/ui-design/references/guides/` holds 38 unmodified upstream guide files
(CC-BY 4.0). `skills/ui-design/references/platform-guidance.md` adapts the
upstream workflow: the trigger is scoped to build tasks, the attribution step
is removed, and the workflow prefers the vendored subset over the CLI.
`skills/ui-design/references/guides/index.md` is generated from the upstream
catalog, and `skills/ui-design/scripts/update-guides.sh` re-syncs both from a
pinned ref. The CC-BY 4.0 license text is at the source repository.
`skills/ui-design/scripts/scanner/` is original Go code. Its scan-then-verify
step (run a pattern scan, then keep or drop each hit) follows the upstream
`legacy-scan` workflow; no upstream code is copied. A small Go detector set
(`complex-shapes`, `deliver-optimized-decorative-images`, `icons`,
`customize-scrollbar-color-and-thickness`, `progress`, `switch`,
`validate-input-after-interaction`, `select-menu-interaction`,
`flicker-free-client-side-ab-testing`) ports the intent of upstream
`legacy-scan` rules. `scan-ui --legacy-scan` calls the upstream CLI for the
rest of the catalog.

## Impeccable — reference only

Source: <https://github.com/pbakaus/impeccable> (Apache-2.0), compared at
`dfc1d23`. Its `detect` step, a deterministic detector whose hits the agent
then reviews, informed `scan-ui`. No Impeccable code or text is included.

## Refactoring UI — book reference

Source: *Refactoring UI* by Adam Wathan and Steve Schoger (2018).

`skills/ui-design/references/design-principles.md` is an original checklist of
visual design rules written for this repository from the book's principles. It
does not reproduce text from the book.

## UI tips on X — reference only

Read 2026-12-27 and 2026-12-29. Rules in `skills/ui-design` that come from
these posts are paraphrased; no post text or image is included. Tips that only
state a taste (one icon pack, no serif, no bold, no middle dots) or a process
were not used.

- gokhan (@gkurttech), "How to unslop your UI", parts 1-5:
  <https://x.com/gkurttech/status/2136014514784989589>,
  <https://x.com/gkurttech/status/2136422260567314558>,
  <https://x.com/gkurttech/status/2137095387035128179>,
  <https://x.com/gkurttech/status/2137453999968153607>,
  <https://x.com/gkurttech/status/2137800281685471526>. Used from parts 1-3:
  no colored left borders, delete repeated helper text, no nested dialogs,
  literal labels, critique then delete more, badges for exceptions, one
  skeleton in the final shape, full-row click targets with hover, no glows or
  gradients, no emoji as icons, no fake live dots, no eyebrow labels, fewer
  type sizes, real numbers only, one control per job, no sparkle icons, one
  date and number format, color only for meaning, one primary button, no
  filler words, fewer nested borders, same page width across a section. Used
  from part 4: one-app consistency across screens, no toast for obvious
  state, error messages with the real cause and matching action, right-aligned
  tabular numbers, no decorative arrows on buttons, plain domain words, no
  grid backgrounds, no fade-in on load, numbers only for real steps,
  concentric nested corners. Used from part 5: one strong visual anchor,
  deliberate surfaces instead of default beige pages, filters in the URL, no
  separator characters, give text room instead of squeezing narrow controls,
  controls next to what they change, skip greetings, group related fields,
  deliberate typeface and icon style instead of defaults, and logos for brands
  and integrations.
- Hewar (@hewarsaber): <https://x.com/hewarsaber/status/2135501716111954270>
  ("Unable to" error copy), <https://x.com/hewarsaber/status/2133954730334335445>
  and <https://x.com/hewarsaber/status/2134376812696252793> (template markers,
  pulse icons, scroll reveal, fake hero dashboard, placeholder people),
  <https://x.com/hewarsaber/status/2133868564612329614> (one number per stat
  card, semibold as the maximum weight),
  <https://x.com/hewarsaber/status/2130744077691846889> and
  <https://x.com/hewarsaber/status/2131082481931583498> (closed token
  system, token lint).

## deslop-ui — reference only (MIT)

Source: <https://github.com/gwevans/skills> (`skills/deslop-ui`,
<https://github.com/gwevans/skills/blob/main/skills/deslop-ui/SKILL.md>),
copyright Grant Evans. Checked 2026-12-29 after @gkurttech pointed to it as a
skill for the "How to unslop your UI" rules. Rules in `skills/ui-design` that
follow it are paraphrased; no text is copied. Product-specific tips
(promotional UI exceptions) were not used.

## Jane Street socratic-tutor — MIT

Copyright (c) 2026 Jane Street Group, LLC. Source:
<https://github.com/janestreet/agent_skills>, commit `45a7e47` on 2026-11-30.

`skills/socratic-tutor` is rewritten. The text is in Simplified Technical
English. Lesson state moves from the chat to one topic file per subject, in a
notebook outside the repository under study. `drill` and `review` modes are
added, the diagnostic marks untested subskills, the ASCII map becomes a
Markdown table, and a source check, a review schedule, a session end, and
work-topic rules are added. The upstream skill has no template;
`assets/topic.md` and `references/work.md` are new.

## MIT License

The MIT-licensed works above are used under the following terms:

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

## Pinned revisions

Installed on 2026-11-29; `modern-web-guidance` added 2026-12-08;
`socratic-tutor` added 2026-12-12; the UI skills merged into `ui-design` on
2026-12-23. Compare these when you check for updates.

| Skill                         | Upstream                              | Revision                       |
| ----------------------------- | ------------------------------------- | ------------------------------ |
| `ui-design` (interface rules) | `vercel-labs/web-interface-guidelines` | `434b7f9`                      |
| `fallow`                      | `fallow-rs/fallow`                    | tag `v3.51.0`                  |
| `use-modern-go`               | `JetBrains/go-modern-guidelines`      | tag `v0.1.1`                   |
| `ui-design` (checklists)      | `Checklist-Design/skills`             | `bfae71e`, 2026-10-30          |
| `ui-design` (platform guides) | `GoogleChrome/modern-web-guidance`    | `f86bda7`, 2026-12-14          |
| `socratic-tutor`              | `janestreet/agent_skills`             | `45a7e47`, 2026-11-30          |
