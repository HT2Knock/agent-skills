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
