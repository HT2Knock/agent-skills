# Interface guidelines

Code-level rules for HTML, CSS, and client-side UI. Apply them when writing or
reviewing source.

## Rules

### Accessibility

- Icon-only buttons need `aria-label`
- Form controls need `<label>` or `aria-label`
- Interactive elements need keyboard handlers (`onKeyDown`/`onKeyUp`)
- `<button>` for actions, `<a>`/`<Link>` for navigation (not `<div onClick>`)
- Images need `alt` (or `alt=""` if decorative)
- Decorative icons need `aria-hidden="true"`
- Async updates (toasts, validation) need `aria-live="polite"`
- Use semantic HTML (`<button>`, `<a>`, `<label>`, `<table>`) before ARIA
- Headings hierarchical `<h1>`–`<h6>`; include skip link for main content
- `scroll-margin-top` on heading anchors
- Meaningful media needs captions, transcripts, or descriptions as applicable
- Media controls need keyboard support; decorative media needs assistive-tech hiding
- No keyboard traps; every control is reachable and operable without a pointer
- Restore focus after a dialog, menu, or overlay closes; move focus to the first error after a failed submit
- Interactive targets are at least 24×24 CSS pixels; use 44×44 for frequent, touch-primary, or risky actions when space allows
- Zoom stays enabled: no `user-scalable=no` or `maximum-scale=1`
- Every `<dd>` has its `<dt>`; use an `sr-only` term when the label is visual only

### Focus States

- Interactive elements need visible focus: `focus-visible:ring-*` or equivalent
- Never `outline-none` / `outline: none` without focus replacement
- Use `:focus-visible` over `:focus` (avoid focus ring on click)
- Group focus with `:focus-within` for compound controls
- Sticky headers/footers/overlays must not cover the focused element

### Forms

- Inputs need `autocomplete` and meaningful `name`
- Use correct `type` (`email`, `tel`, `url`, `number`) and `inputmode`
- Never block paste (`onPaste` + `preventDefault`)
- Labels clickable (`htmlFor` or wrapping control)
- Disable spellcheck on emails, codes, usernames (`spellCheck={false}`)
- Checkboxes/radios: label + control share single hit target (no dead zones)
- Settings of the same kind use the same control (all switches, not a mix of switch, checkbox, and select)
- Submit button stays enabled until request starts; show busy state and prevent duplicate submit during the request
- Errors inline next to fields; focus first error on submit; link the error with `aria-describedby` and set `aria-invalid`
- Labels stay visible; a placeholder is an example, not a label
- One label per input; add no sublabel except an error
- Group related fields under one heading or fieldset; use more space between groups than between fields
- Use a select or menu instead of a segmented control that squeezes labels into a narrow row
- Placeholders end with `…` and show example pattern
- `autocomplete="off"` on non-auth fields to avoid password manager triggers
- Warn before navigation with unsaved changes (`beforeunload` or router guard)
- Announce async status and errors with `aria-live` or `role="status"`; set `aria-busy` while loading

### Animation

- Honor `prefers-reduced-motion` (provide reduced variant or disable)
- Animate `transform`/`opacity` only (compositor-friendly)
- Never `transition: all`—list properties explicitly
- Set correct `transform-origin`
- SVG: transforms on `<g>` wrapper with `transform-box: fill-box; transform-origin: center`
- Animations interruptible—respond to user input mid-animation
- Content is visible without entrance animation: no `opacity-0` + fade-in on sections, tables, or cards at page load
- Autoplay motion >5 seconds alongside other content needs pause, stop, or hide controls
- Muted decorative loops must stop under `prefers-reduced-motion`

### Typography

- `…` not `...`
- Curly quotes `“` `”` not straight `"`
- Non-breaking spaces: `10&nbsp;MB`, `⌘&nbsp;K`, brand names
- Loading states end with `…`: `"Loading…"`, `"Saving…"`
- `font-variant-numeric: tabular-nums` and right alignment for number columns/comparisons
- Use `text-wrap: balance` or `text-pretty` on headings (prevents widows)
- Monospace only for literal machine text (code, commands, IDs); menus use the body font
- Join words with layout and spacing, not `·` or `|` separator characters

### Content & Layout from Source

Without a render, read the layout from class names and styles. For each table,
list, card, and flex row, ask what the longest real value does at the narrowest
supported width.

- Text containers bound long content: `truncate` + `title` for one line, `line-clamp-*` + `title` for several lines; `break-words` alone gives rows of any height
- `break-words` for prose; `break-all` only for identifiers with no spaces (IDs, hashes, URLs)
- Flex and grid children that hold text need `min-w-0`; chips and badges that hold long values need `max-w-full`
- Tables with several text columns: `table-fixed` with set column widths (`<colgroup>` or a width per header), so one long cell cannot squeeze the others
- Column widths fit typical real values: a narrow fixed width on a name or description column wraps every row; use `min-w-*`, not `max-w-*`, on headers whose labels must stay readable
- Numbers with units, dates, amounts, status badges, and row actions use `whitespace-nowrap`
- Rows of badges, chips, or tags sit in a `flex flex-wrap gap-*` container, not inline elements with margins
- A list that can grow without limit inside a card, panel, or cell has a height cap with scroll (`max-h-*` + `overflow-y-auto`), pagination, or "show more"
- Horizontal scroll areas show an edge cue (shadow, fade) only when more content exists in that direction
- Status color follows the value: alert colors only when the value is an alert; zero, empty, and normal values use the neutral color
- Badges, live dots, and pulse animations mark exceptions or real live state; normal rows carry none
- Pages in one section share the same content max-width and horizontal padding
- Empty or unavailable data says so ("Not available", "No results"); no broken UI, blank cell, or bare dash with no meaning
- User-generated content: anticipate short, average, and very long inputs

### Images

- `<img>` needs explicit `width` and `height` (prevents CLS)
- Below-fold images: `loading="lazy"`
- Above-fold critical images: `priority` or `fetchpriority="high"`
- Icons come from the project's one icon set; no emoji as icons
- Use the brand, dependency, or integration logo instead of a repeated word label; keep an accessible name

### Performance

- Large lists (>50 items): virtualize (`virtua`, `content-visibility: auto`)
- No layout reads in render (`getBoundingClientRect`, `offsetHeight`, `offsetWidth`, `scrollTop`)
- Batch DOM reads/writes; avoid interleaving
- Prefer uncontrolled inputs; controlled inputs must be cheap per keystroke
- Add `<link rel="preconnect">` for CDN/asset domains
- Critical fonts: `<link rel="preload" as="font">` with `font-display: swap`
- Prefer `<video autoplay muted loop playsinline>` over animated GIF; provide a still alternative
- Short non-essential loops: Safari H.264 MP4 `<picture>` source, `prefers-reduced-motion` media condition, and still fallback

### Navigation & State

- URL reflects state—filters, tabs, pagination, expanded panels in query params
- Links use `<a>`/`<Link>` (Cmd/Ctrl+click, middle-click support)
- Deep-link all stateful UI (if uses `useState`, consider URL sync via nuqs or similar)
- Destructive actions need confirmation modal or undo window—never immediate
- A dialog does not open another dialog; put the sub-step inline in the same dialog (a destructive confirm is the one exception)

### Touch & Interaction

- `touch-action: manipulation` (prevents double-tap zoom delay)
- `-webkit-tap-highlight-color` set intentionally
- `overscroll-behavior: contain` in modals/drawers/sheets
- Page rubber-band suppression: `overscroll-behavior: none` on `<html>` inside `@media (pointer: fine)`; keep coarse-pointer page defaults for pull-to-refresh. Test hybrid touch devices: `pointer` describes the primary input, and `none` also disables scroll chaining and native swipe navigation
- During drag: disable text selection, `inert` on dragged elements
- Drag/swipe/pinch/path gestures need tap/click and keyboard alternatives unless essential
- `autoFocus` sparingly—desktop only, single primary input; avoid on mobile

### Safe Areas & Layout

- Full-bleed layouts need `env(safe-area-inset-*)` for notches
- Avoid unwanted scrollbars: `overflow-x-hidden` on containers, fix content overflow
- Flex/grid over JS measurement for layout
- Content reflows at 320 CSS pixels and survives 200% zoom without clipping or lost controls
- Nested rounded boxes keep corners concentric: inner radius = outer radius − padding (square when padding > radius)
- No grid or graph-paper backgrounds behind content; do not draw repeating-line background patterns
- Use the project's shared page container; add no extra max-width to text inside it
- Keep inner list scrollbars quiet: `scrollbar-width: thin`, `scrollbar-gutter: stable`

### Dark Mode & Theming

- `color-scheme: dark` on `<html>` for dark themes (fixes scrollbar, inputs)
- `<meta name="theme-color">` matches page background
- Native `<select>`: explicit `background-color` and `color` (Windows dark mode)

### Locale & i18n

- Dates/times: use `Intl.DateTimeFormat` not hardcoded formats
- Numbers/currency: use `Intl.NumberFormat` not hardcoded formats
- One date format and one number/currency format per screen, from one shared formatter
- Detect language via `Accept-Language` / `navigator.languages`, not IP
- Brand names, code tokens, identifiers: wrap with `translate="no"` to prevent garbled auto-translation

### Hydration Safety

- Inputs with `value` need `onChange` (or use `defaultValue` for uncontrolled)
- Date/time rendering: guard against hydration mismatch (server vs client)
- `suppressHydrationWarning` only where truly needed

### Hover & Interactive States

- Buttons/links need `hover:` state (visual feedback)
- Interactive states increase contrast: hover/active/focus more prominent than rest
- A row that opens a detail is one link target with a visible cue before hover and a row hover state, not a small "View" button repeated per row

### Content & Copy

- Active voice: "Install the CLI" not "The CLI will be installed"
- Title Case for headings/buttons (Chicago style)
- Numerals for counts: "8 deployments" not "eight"
- Specific button labels: "Save API Key" not "Continue"; no decorative `→` glyphs on buttons (chevrons stay on disclosure and navigation rows, external-link marks on external links)
- Error messages name the real cause and the matching action ("Your card expired in November" + "Change card"); no "Something went wrong", "Oops", or "Try again later"
- No success toast when the control already shows the new state; use a toast only for async or background results and undo
- Labels name the thing literally ("Files", "Backups") in the user's domain words, not internal names or codes; no slogans, "X, not Y" phrasing, or filler verbs (seamlessly, unlock, supercharge, elevate)
- Show each fact once per page; put secondary explanations in a tooltip or detail view
- Numbers only for a real order: process steps, ranked lists, quantities; no 01/02/03 markers on unordered feature lists
- Same term, case, and shared component for the same control on every screen
- Shown metrics and names come from data; no placeholder stats or sample people in shipped UI
- Second person; avoid first person
- `&` over "and" where space-constrained

## Output

1. Findings, grouped by file, one line each: `file:line - issue → fix`. Give
   the exact line of the class or element, not the line of the component.
2. A coverage table, one row per section under "Rules": the flagged rules with
   their `file:line`, and the count of rules marked clear and not applicable.

```text
## src/Button.tsx

src/Button.tsx:42 - icon button missing aria-label
src/Button.tsx:67 - transition: all → list properties

## src/Modal.tsx

src/Modal.tsx:12 - scroll area missing overscroll-behavior: contain

| Section | Flagged | Clear | N/A |
| --- | --- | --- | --- |
| Accessibility | icon button name (Button.tsx:42) | 12 | 3 |
```

State the issue and location. Explain only a fix that is not obvious.
