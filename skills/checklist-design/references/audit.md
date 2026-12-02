# Audit

Work through one checklist item by item, then close with a fix list. Write as a colleague who knows the checklist telling someone what they would chase down before shipping — not a scorecard read aloud.

If two checklists clearly apply — a settings screen with a permissions section, say — audit each and keep them clearly separate. Do not blend their items into one list.

## What the evidence can answer

Source, a screenshot, and saved evidence are strongest together: the source shows the whole page including what sits below the fold, and the picture shows what renders.

Before writing anything, sort the checklist items into two groups:

- **What is on the page** — "is there an origin story", "is there a forgot-password link", "is there a team section". Source answers these well, often better than a screenshot.
- **How it looks and behaves** — "is the contrast strong enough", "is the button easy to spot", "does the hover state read". Source can show a rule exists, not that it works on screen. These need a picture.

When several items fall in the second group and all you have is source, say so above the table, on its own line:

> ⚠️ Four of these seven are about how the page looks rather than what is on it. I can see the code is there, but not whether it works on screen — a screenshot would let me look properly.

Say it plainly, put it where it will be seen, and do not apologise. It tells the person what you can and cannot see.

If almost nothing can be answered — a component checklist that is mostly appearance, and all you have is a `.tsx` file — do not produce a table of question marks. Ask for a screenshot before going further.

## Judge each item

Every item gets one of five markers (listed under Output). Getting these right is most of the work:

- **Partially present** is usually the most useful answer. Use it when "present" would overstate and "missing" would be unfair — an error message that fires but does not distinguish a wrong email from a wrong password, a password field with no reveal toggle. It points at a specific improvement instead of a pass or a fail.
- **Not needed here** needs a real reason. Either another item on the same checklist covers the need through a different pattern (a magic-link item and a password-field item are often alternatives), or the item does not apply to this product (not every login needs social sign-in). If you cannot articulate why it does not matter, it is missing.
- **Can't tell** is an honest answer, but say why, because the two reasons need different wording: the evidence did not show it (a screenshot or the source would settle it), or the design does not show it here (a static screenshot cannot show an error state, and another screenshot would not help).

Do not call something missing because it is not visible — check whether it is needed first. Do not invent presence: if you cannot see it, you cannot confirm it, however likely it is to exist.

## Output

Open with the checklist name and a link to its page. If the product takes a different approach to the whole category — a passwordless product against a password-oriented checklist — add one line saying so, so the ⚪ rows read as deliberate choices.

Then a table, one row per checklist item, in the checklist's own order:

| | Item | Why |
|---|---|---|
| 🟢 | **Item name** — its description | Short reason |

Markers:

| Marker | Status | Meaning |
|---|---|---|
| 🟢 | Present | there, doing what the item describes |
| 🟡 | Partially present | there but incomplete or weakened |
| 🔴 | Missing | not there, and it should be |
| ⚪ | Not needed here | not there, and that is fine — not a failure |
| ❔ | Can't tell | the evidence does not show enough to know |

Rules that keep the table honest and readable:

- **One row per checklist item, in the checklist's order.** Do not merge, split, reorder, or skip. A composite item ("Email and password fields") with one part present is exactly what 🟡 is for — say which part is missing.
- **Keep item names and descriptions faithful.** Do not paraphrase or trim them for width. Abbreviating hides what is being checked, which is the one thing an audit cannot afford.
- **Every row needs a Why, including 🟢 ones.** Say what is weak and what would finish it (🟡), the specific reason it does not apply (⚪), or what a gap costs the user (🔴): "no forgot-password link" is a status; "anyone who forgot their password has no way back into their account from here" is the reason it matters.
- **❔ rows say whether more evidence would help.** "I cannot see this in the code — a screenshot would show me" is worth acting on. "There is no error showing here" is not, and another screenshot would not change it.
- **No score, count, or percentage.** "4 of 7 present" treats ⚪ rows as failures and turns a review into a grade.

When some rows are ❔ only because of what you could see, close with one line naming them and what would settle it.

## Fix list

After the table, list every 🔴 and 🟡, most costly first:

- 🔴 **Item name** — what to change — `route` or `component/file.tsx`
- 🟡 **Item name** — what would finish it — `route` or `component/file.tsx`

Name a location only when the source or the evidence shows it. When you cannot, leave the location out. Keep one line per item, and keep item names identical to the table so the two read together.

## Beyond the checklist

The checklist bounds what you check, not what you may notice. When something clearly matters and is not on the list — a heading that does not say what happens next, a control that is easy to miss — add it at the end, flagged as your own observation. Keep it to one or two things; the audit is the main event.
