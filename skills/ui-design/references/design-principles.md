# Design principles

Visual design rules for web UI. Use this file as build constraints before
writing interface code, and as a review lens after the UI renders.

The order matters. Content and hierarchy come before layout, layout before
typography, and all of them before color, depth, and polish. A later layer can
make an early decision less noticeable; it cannot repair it.

Where a project has an existing system, translate these rules into its tokens
and components. Where it has none, choose a small, consistent system up front.

## 1. Start with the feature and constrained choices

- **Start with the real content.** Design the main feature and its actual
  labels, data, and actions before the shell, navigation, or decorative
  header. The layout follows the information, not the other way around.
- **Compare structure before styling.** For a large redesign, sketch two or
  three structurally different layouts and choose one before coding.
- **Choose hierarchy before style.** Rank content as primary, secondary, and
  tertiary. Decide the one primary action for the screen. Then choose how the
  ranking becomes visible.
- **Work in grayscale first.** In a sketch or first pass, make hierarchy work
  with size, weight, spacing, and contrast before adding color. If it only
  works because of a color, the hierarchy is weak.
- **Choose a small system.** Pick limited scales for spacing, type, color,
  radii, and shadow depth. A system with a few deliberate steps is easier to
  use than many arbitrary values.
  - A spacing scale commonly uses steps such as 4, 8, 12, 16, 24, 32, 48,
    64, and 96. Use tokens; do not hand-tune a new value for one gap.
  - A type scale usually needs five to seven sizes, from small text to one
    display heading. Use fewer sizes when in doubt.
  - A color palette has a neutral ramp, one primary ramp, and semantic roles
    for danger, warning, success, and information. It does not need a new hue
    for every component.
- **Give the product a direction.** Density, type choice, color temperature,
  corner shape, and image treatment should fit the product and audience.
  Choose the typeface and icon style deliberately instead of generator defaults
  (system or Inter-like body font, stock line icons) when the project has no
  system. Remove template markers that come from a generator rather than the
  product: purple gradients, glows and glowing text, glass panels, pills
  everywhere, oversized shadows, colored left-border strips on rows and cards,
  sparkle icons on AI actions, colored icon tiles with no meaning, a row of
  three feature cards, and a fake dashboard in the hero.
- **Keep one app's patterns across screens.** Use the same component, label
  capitalization, and row rhythm for the same job on every screen. Do not let
  two screens style the same control differently.
- **Keep the system closed.** Use only the project's tokens for color, type,
  spacing, radius, and shadow. When a value is missing, add one token with a
  role name; do not write a raw value. Run the project's token lint if it has
  one.

## 2. Hierarchy

- **Not everything can be equally important.** Make the primary content and
  action obvious; make secondary content quieter; keep tertiary content
  available without giving it the same visual weight.
- **Use more than font size.** Size, weight, color, contrast, spacing, and
  alignment all create rank. A slightly smaller bold label can be stronger
  than a larger regular label. Use weight and color before adding another
  font size.
- **Emphasize by de-emphasizing.** When the primary element does not stand out,
  quiet what competes with it: mute secondary text, shrink supporting icons,
  remove borders, or delete duplicate labels. Do not keep making the primary
  element louder.
- **Keep text roles few and consistent.** Most screens need a strong text
  color, a normal body color, a muted secondary color, and a disabled or
  placeholder color. Use the project's tokens; do not invent a new gray for
  one screen.
- **Derive muted text from a colored surface.** Neutral gray reads as dirty on
  a hue. Adjust the lightness and saturation of the background hue, then check
  contrast.
- **Use labels as a last resort.** If context makes the meaning clear, omit the
  label. When a label is needed, make it secondary to its value and place it
  closer to its own content than to the next group.
- **One primary action per screen or section.** Secondary actions use a quieter
  treatment. A destructive action is not automatically the loudest action;
  give it a clear danger treatment and a confirmation or undo path.
- **Separate semantics from style.** Choose heading levels and HTML semantics
  for document structure. Style a section heading as a label when that makes
  the hierarchy clearer; do not turn every section heading into a large
  display heading.

## 3. Layout and spacing

- **Use the spacing scale everywhere.** Margins, padding, gaps, and control
  heights come from the scale. Arbitrary pixel adjustments create visual noise
  and make future changes expensive.
- **Space communicates grouping.** Items that belong together sit closer than
  items in separate groups. Space around a group is larger than space inside
  it. A label sits closer to its field than to the next field. A section title
  sits closer to the content it introduces than to the previous section. Put
  each control beside the content it changes.
- **Start with more whitespace than feels natural.** Add space until the layout
  feels open, then remove only what is clearly too much. Use whitespace to
  separate sections before adding a border, divider, or card.
- **Use containers only when they do work.** A card is for grouping,
  containment, or interaction. Do not wrap every section in a card or add a
  border when spacing already separates the groups.
- **Use one page container.** Reuse the project's shared page container and
  put padding on the parent rather than on each child. Use the available width
  for tables and controls before truncating or wrapping. Constrain reading
  width for prose and forms: body text reads best at about 45–75 characters per
  line, roughly 20–35em. A dashboard may use the full viewport, but a settings
  form or empty-state message does not need to.
- **Let content choose breakpoints.** Add a breakpoint where the content stops
  fitting or stops making sense, not from a fixed device list. Check a narrow
  mobile width, a wider tablet width, and desktop. Keep reading order and
  priority when regions stack.
- **Use deliberate alignment.** Pick one clear edge for related content.
  Left-align reading text; center only short headings, empty states, and
  deliberate symmetrical layouts. Align controls, labels, and actions to the
  same edge. Align mixed-size text and icons optically or on a shared
  baseline. Right-align numbers in columns and use equal-width digits so
  amounts line up down the column.
- **Use relative proportions.** An icon usually matches the size of adjacent
  text. Buttons and inputs share a sensible height family. Avoid one-off
  sizes that fight the scale; if two elements look almost the same size, make
  them clearly the same or clearly different.
- **Keep targets comfortable.** Size rules are in
  `references/interface-guidelines.md`; give small icons a larger hit area.

## 4. Typography

- **Keep the type scale small.** Product UI often needs three or four sizes;
  a marketing page five to seven. Use medium as the default heading weight and
  semibold as the maximum. A screen that uses every size between 12px and 48px
  has no hierarchy. Use weight and color to create rank within the scale.
- **Limit typefaces and weights.** One or two typefaces and a few weights are
  enough. Preserve the project's brand typeface; if none exists, choose a
  readable family and use it consistently. Prefer body text of at least 14px,
  with 16px as a common default.
- **Line height changes with size.** Body text usually sits around 1.5–1.7;
  large headings need a tighter ratio, often 1.1–1.25. Do not apply one
  line-height to every text style. Long lines need slightly more line-height
  than short ones.
- **Keep reading measure in check.** Aim for 45–75 characters per line. Avoid
  full-width paragraphs, centered long text, and justified text in narrow
  columns.
- **Use letter spacing intentionally.** Large headings can tighten slightly;
  small uppercase labels usually need more spacing. Do not add negative
  tracking to body text or use all caps for long passages.
- **Style links by context.** In prose, links need a clear affordance such as
  an underline or a distinct color that is not carried by color alone. In
  navigation, buttons, or cards, context already shows interactivity; use the
  component's own hierarchy and state treatment.
- **Use type as content, not decoration.** Do not add a small label above
  every heading, italicize one word for visual interest, put decorative
  01/02/03 numbers on unordered feature lists, or use a display face for labels
  that must be read quickly. Keep numbers for a real order: process steps,
  ranked lists, and quantities.

## 5. Color

- **Define color by role.** Build a neutral ramp, a primary ramp, and semantic
  colors for danger, warning, success, and information. Each ramp usually
  needs eight to ten shades from light surface tints to dark text and
  borders. Tint neutral grays slightly toward the brand hue when appropriate.
- **Use semantic tokens, not raw values.** Components should reference roles
  such as background, surface, text, muted text, border, primary, danger, and
  focus ring. This keeps light and dark themes consistent and makes a change
  one edit instead of many.
- **Keep large areas quiet.** Use low-saturation neutrals for backgrounds and
  large surfaces. Reserve saturated color for small emphasis: the primary
  action, status, or one brand accent. Multiple loud colors compete and make
  everything look equally important.
- **Choose surface colors deliberately.** Avoid the default warm beige or cream
  page background as well as pure black and pure white defaults. Use the
  project's neutral or brand-tinted surface; pure extremes look harsh and make
  subtle borders and elevation harder to see.
- **Meet contrast on real surfaces.** Normal text needs 4.5:1; large text and
  meaningful UI boundaries or icons need 3:1. Check the actual foreground and
  background pairs, including hover, focus, disabled, and both themes. Do not
  rely on color alone to carry state, error, selection, or meaning.
- **Design dark mode separately.** Do not invert light colors. Dark surfaces
  need their own elevated tints, borders, shadows, and contrast checks. Pure
  white text on a dark background can vibrate; use a slightly softened text
  color. Check images and status colors in both modes.
- **Use color for feedback, not decoration.** Red, yellow, green, and blue
  carry expected status meanings. Pair them with an icon or text so a user who
  cannot distinguish the hues still gets the message.

## 6. Depth and surfaces

- **Light comes from above.** A raised element usually has a lighter top edge
  or highlight and a small shadow below. An inset element has a shadow near
  its top inside edge and a lighter lower edge. Keep the lighting direction
  consistent across the interface.
- **Use an elevation scale.** Define a few levels, such as flat, card,
  dropdown, and modal. Give a level a consistent surface color, border, and
  shadow. Do not put the same shadow on buttons, cards, menus, and modals.
- **Keep shadows subtle and layered.** Use a small contact shadow plus a
  softer ambient shadow, usually with transparent dark color. Avoid opaque
  gray blobs, huge blur radii, and colored glows unless the product explicitly
  calls for them.
- **Use one depth cue at a time.** Surface color, a subtle border, and a
  shadow can work together, but more cues do not mean more depth. Remove a
  border or shadow when background and spacing already explain the group.
- **Use borders sparingly.** Prefer spacing or a surface change first. Keep
  border widths and radii from the project scale; avoid doubled lines where a
  card and its child both draw a border.
- **Keep nested corners concentric.** The inner radius is the outer radius
  minus the padding between the boxes. When padding is larger than the radius,
  the inner corner is square (0). Apply this to cards that hold inputs,
  buttons, images, or stat tiles.
- **Use overlap and background interest with care.** A slight overlap can make
  a layout feel designed, but it must not hide content, break focus order, or
  create unclear click areas. Keep content on a flat surface: avoid
  graph-paper grid backgrounds and repeating decorative patterns. Keep
  background gradients quiet enough for text to remain readable.

## 7. Images and icons

- **Give every image a job.** Choose images that show the real subject, product,
  or people at the right scale. Decorative stock images that do not fit the
  content make a product look generic.
- **Reserve media space.** Give images and video a fixed aspect ratio or
  explicit dimensions before they load to prevent layout shift. Use
  `object-fit: cover` for photos in fixed frames and `contain` for diagrams
  and logos. Never stretch or squash a raster logo or icon.
- **Handle transparent images and logos.** Put a transparent PNG, SVG logo, or
  dark logo on a deliberate background or container so it stays visible in
  both themes. Do not place a busy image behind small text without a scrim or
  overlay that produces sufficient contrast.
- **Treat user images as variable input.** Use a consistent frame, crop, and
  fallback for any aspect ratio. Show initials or a neutral placeholder for a
  missing avatar, and a clear error or retry for a failed image.
- **Draw charts as data.** Use straight lines and square marks, and always show
  isolated data points.
- **Use logos for brands and integrations.** Replace repeated word labels with
  the recognized logo when the project has one, and keep an accessible name.
- **Use one icon family.** Keep stroke width, fill style, size, and alignment
  consistent with the adjacent text. Decorative icons are hidden from
  assistive technology; icon-only controls need an accessible name. Do not mix
  several icon libraries or emoji with line icons without a reason.
- **Give screenshots context.** A product screenshot needs a frame, crop, or
  clear relationship to the text. If a full screenshot would become too small
  to read, crop the important area or pair it with a detail callout.

## 8. States, controls, and finishing touches

- **Design states as part of the feature.** List the states that apply before
  building the happy path: empty (first use, no data, no results), loading or
  busy, error, success, partial or offline, disabled, selected, hover,
  focus-visible, active, and long content.
- **Empty states give direction.** Explain what is empty and offer the next
  action. Hide sections that do not apply and controls such as filters, tabs,
  or bulk actions that cannot do anything yet. Remove onboarding checklists
  once they are complete.
- **Keep layout stable across states.** Reserve space for loading, hover, and
  selected states. Keep font weight unchanged on selection.
- **Loading states preserve the layout.** Use one skeleton that has the final
  content shape (rows for a list, not cards), or a clear progress indicator for
  an action. Avoid a blank flash and avoid shifting content after load. Never
  show success before the operation confirms.
- **Errors are specific and recoverable.** Put field errors inline beside the
  field, focus the first error after submit, and connect the message to the
  control. Name the real cause and the matching action (an expired card and
  "Change card"); never "Something went wrong" or "Oops". Say what happened and
  how to fix it; keep the user's input and say whether anything was saved.
- **Let visible state confirm itself.** A switch, checkbox, or saved row that
  already shows the new state does not need a success toast. Use a toast for a
  background or async result and for an undo offer.
- **Choose the right control.** Use buttons for actions and links for
  navigation. Use checkboxes for independent choices, radios for a few
  exclusive choices, selects for longer exclusive lists, and switches for
  immediate settings. Do not use a control just because it looks more modern.
- **Give each view one dominant element.** Keep the page simple but not bland,
  with one strong visual anchor.
- **Give text room.** Do not squeeze labels into narrow columns or place a
  segmented control beside long wrapping descriptions; stack the row or use a
  dropdown when the labels do not fit.
- **Write action labels in the user's language.** Use the specific verb:
  "Save changes", "Publish", "Delete account". Keep the same term through the
  flow. Use active voice, second person, consistent case, and plain words from
  the user's domain, not internal names, codes, or system jargon. Ask for
  confirmation or provide undo for destructive actions; avoid vague Yes/No
  dialogs.
- **Remove clutter before adding decoration.** Delete redundant labels,
  borders, separators, badges, and explanatory text that do not help a user
  decide or act: helper text that repeats a label, greeting banners, summary
  cards nobody acts on, and borders nested inside a card. A stat card shows one
  number and a short label; details go in a tooltip or the detail view. After
  the first pass, critique the screen again and delete more. Add personality in
  one place, such as a type choice, accent color, illustration, or background
  treatment, and keep supporting elements quiet. When UI is removed, delete
  its styles, props, and dead code.
- **Motion answers an action.** Use motion to show opening, closing, moving,
  or confirming. Content appears immediately on load; animate only state
  changes caused by an action. Avoid scattered entrance animations and hover
  effects on every element. Respect reduced motion and keep feedback
  immediate.

## Symptom guide

Use this table when the problem is visible but the cause is not obvious.

| Symptom | Look first | Usual fix |
| --- | --- | --- |
| Everything feels equally loud | Hierarchy | Pick one primary action; de-emphasize secondary text and controls |
| The page feels flat or unfinished | Hierarchy and spacing | Strengthen size, weight, and contrast; add deliberate whitespace |
| The layout feels cramped | Spacing | Use the spacing scale; separate groups before adding borders |
| It looks like a generic template | Direction and color | Choose type, palette, density, and one accent from the product; remove default decorations |
| Text is hard to scan | Typography | Shorten line length; use the type scale; improve line-height and grouping |
| Colors look harsh or muddy | Color | Lower saturation on large areas; tint neutrals; reduce competing hues |
| Components look disconnected | Depth and alignment | Use consistent radii, borders, shadows, and shared edges from the scales |
| Long or real content breaks it | Layout and states | Test long labels, empty data, loading, and errors; add width limits and wrapping rules |
| Mobile feels like a squeezed desktop | Layout | Let content set breakpoints; stack by priority; increase touch targets |

## Review pass

Run the pass in this order, because earlier problems change what later fixes
mean:

1. Hierarchy: squint at the rendered screen. Is the primary content and action
   obvious? Does it still work in grayscale?
2. Layout and spacing: check grouping, reading width, alignment, and narrow
   widths.
3. Typography: check scale, measure, line-height, wrapping, and weights.
4. Color: check roles, saturation, contrast, color-only meaning, and both
   themes.
5. Depth and images: check elevation consistency, borders, media frames, and
   icon alignment.
6. States and polish: check empty, loading, error, success, disabled, hover,
   focus, long content, and the removal of clutter.
