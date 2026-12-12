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
`skills/why` adapts pstack's `why`; `skills/diagnosing-bugs/BENCHMARKS.md`
adapts the checklist from pstack's `benchmark-checklist`. `skills/retro` also
carries the enforcement ladder of pstack's `correct`. Several other skills adapt
pstack principles and structure.

## Matt Pocock skills — MIT

Copyright (c) 2026 Matt Pocock. Source: <https://github.com/mattpocock/skills>.

Installed here: `handoff`, `grilling` (with the questionnaire section of
`to-questionnaire`), `codebase-design`, `diagnosing-bugs`, `code-review`, `pr`,
`writing-for-agents`, `research`, `retro`, `prototype`, and `to-tickets`.

`skills/pr` also adapts the `show-me` pull request template by Dex Horthy
(Humanlayer, MIT), through `mattpocock/skills`.

The comment categories in `skills/no-comments` follow a prompt by Matt Pocock.
The skill adds the ADR step, the issue step, and the ratchet.

## Vercel agent skills — MIT

Source: <https://github.com/vercel-labs/agent-skills>.

Installed here: `vercel-react-best-practices` and `web-design-guidelines`, both
unmodified. `skills/web-design-guidelines/references/command.md` is the rule
snapshot from <https://github.com/vercel-labs/web-interface-guidelines> at commit
`434b7f9`, pinned by SHA-256 in that skill.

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

`skills/checklist-design` keeps the upstream corpus of 138 checklists and the
audit rules. The skill is modified: Claude and Figma packaging is removed, the
critique mode is merged into `SKILL.md`, the evidence step names a saved
verification screenshot, and the audit closes with a fix list that names the
owning route or component.

## Modern Web Guidance — Apache-2.0 (code), CC-BY 4.0 (guides)

Source: <https://github.com/GoogleChrome/modern-web-guidance>

`skills/modern-web-guidance` adapts the upstream skill. `SKILL.md` is rewritten:
the trigger is scoped to write-mode tasks, the attribution step is removed, and
the workflow prefers the vendored subset over the CLI. `references/guides/`
holds 38 unmodified upstream guide files (CC-BY 4.0). `references/index.md` is
generated from the upstream catalog, and `scripts/update-guides.sh` re-syncs
both from a pinned ref. The CC-BY 4.0 license text is at the source repository.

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
`socratic-tutor` added 2026-12-12. Compare these when you check for updates.

| Skill                         | Upstream                              | Revision                       |
| ----------------------------- | ------------------------------------- | ------------------------------ |
| `vercel-react-best-practices` | `vercel-labs/agent-skills`            | `5a37a63`, 2026-11-20          |
| `web-design-guidelines`       | `vercel-labs/agent-skills`            | `5a37a63`; rules `434b7f9`     |
| `fallow`                      | `fallow-rs/fallow`                    | tag `v3.51.0`                  |
| `use-modern-go`               | `JetBrains/go-modern-guidelines`      | tag `v0.1.1`                   |
| `checklist-design`            | `Checklist-Design/skills`             | `bfae71e`, 2026-10-30          |
| `modern-web-guidance`         | `GoogleChrome/modern-web-guidance`    | `583b65a`, 2026-12-08          |
| `socratic-tutor`              | `janestreet/agent_skills`             | `45a7e47`, 2026-11-30          |
