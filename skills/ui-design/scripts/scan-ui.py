#!/usr/bin/env python3
"""List candidate interface-guideline violations in UI source.

Usage: scan-ui.py <file-or-dir> [...]

Each detector names the rule in references/interface-guidelines.md that it
checks. A hit is a candidate, not a finding: open the line, then keep it
with file:line evidence or drop it with a reason. Inventory sections list
places that a rule needs a human check for (live regions, fixed or sticky
layers); they are not violations by themselves.
"""

import pathlib
import re
import sys

SUFFIXES = {".tsx", ".jsx", ".ts", ".js", ".css", ".scss", ".html", ".vue", ".svelte"}
SKIP_DIRS = {"node_modules", ".next", "dist", "build", "coverage", ".git"}
MAX_HITS = 25

LINE_RULES = [
    ("transition-all", "Animation: Never `transition: all`", r"transition-all\b|transition:\s*all\b"),
    ("outline-none", "Focus States: Never `outline-none` without focus replacement", r"outline-none|outline:\s*none"),
    ("click-on-div", "Accessibility: `<button>` for actions, not `<div onClick>`", r"<(div|span)\b[^>]*\bonClick="),
    ("on-paste-block", "Forms: Never block paste", r"onPaste="),
    ("zoom-disabled", "Accessibility: zoom stays enabled", r"user-scalable\s*=\s*no|maximum-scale\s*=\s*1\b"),
    ("three-dots", "Typography: `…` not `...` in UI copy", r"[\"'>][^\"'<>{}]*\w\.\.\.[\"'<]"),
    ("autofocus", "Touch & Interaction: `autoFocus` sparingly", r"\bautoFocus\b|\bautofocus\b"),
    ("break-all", "Content & Layout: `break-all` only for identifiers with no spaces", r"break-all|word-break:\s*break-all"),
    ("img-no-size", "Images: <img> needs width and height", r"<img\b(?![^>]*\bwidth=)[^>]*>?"),
    ("emoji-icon", "Images: icons come from the icon set; no emoji as icons", "[\U0001F300-\U0001FAFF✨]"),
    ("filler-copy", "Content & Copy: labels name the thing literally; no filler verbs", r"(?i)[\"'>`][^\"'<>`]*\b(seamless(ly)?|effortless(ly)?|supercharge[sd]?|unlock|elevate)\b"),
    ("hardcoded-date", "Locale & i18n: use Intl.DateTimeFormat", r"toLocaleDateString\(\)|format\([^)]*['\"](dd|DD|MM|yyyy|YYYY)[/\-.]"),
    ("generic-error", "Content & Copy: error messages name the real cause and matching action", r"(?i)(something went wrong|\boops\b[!.,]?\s|please try again later)"),
    ("button-arrow", "Content & Copy: no decorative arrows on buttons; chevrons stay on disclosure/navigation rows", r"[→➜➔➝➞➡]"),
    ("grid-background", "Safe Areas & Layout: no grid or graph-paper backgrounds", r"repeating-linear-gradient|\bbg-grid\b|bg-\[(?:url\([^)]*grid|linear-gradient[^\]]*grid)"),
    ("fade-in-entrance", "Animation: content is visible without entrance animation", r"initial=\{\{\s*opacity:\s*0|\banimate-fade-in\b|animate-in\b[^\"']*\bfade-in\b|\bopacity-0\b[^\"']*animate-"),
]

ID_EXPR = re.compile(r"\{[^{}]*\b\w*(Id|ID|_id|Sku|sku|SKU|Code|code|tracking\w*|Tracking\w*|awb|AWB)\b[^{}]*\}")
MONO = re.compile(r"font-mono|<code\b|<kbd\b")
SCROLL = re.compile(r"overflow-(y-)?auto|overflow-(y-)?scroll|overflow(-y)?:\s*(auto|scroll)")
OVERLAY_FILE = re.compile(r"dialog|modal|sheet|drawer|panel|popover|overlay", re.I)
OVERLAY_TEXT = re.compile(r"DialogContent|SheetContent|DrawerContent|<dialog\b|role=\"dialog\"|aria-modal")
UNBOUNDED_WRAP = re.compile(r"\bbreak-words\b")
BOUND = re.compile(r"line-clamp|\btruncate\b|\btitle=")
TABLE = re.compile(r"<(table|Table)\b")
HEADER_OPEN = re.compile(r"<(th|TableHead)\b")
MAX_WIDTH = re.compile(r"\bmax-w-")
LIVE = re.compile(r"role=\"(alert|status|log)\"|aria-live=")
FIXED = re.compile(r"\b(fixed|sticky)\b[^\"']*\b(bottom|top|inset)-|position:\s*(fixed|sticky)")


def files_of(paths):
    for raw in paths:
        path = pathlib.Path(raw)
        if path.is_file():
            yield path
            continue
        for item in sorted(path.rglob("*")):
            is_test = re.search(r"\.(test|spec|stories)\.", item.name)
            if item.is_file() and item.suffix in SUFFIXES and not is_test and not (SKIP_DIRS & set(item.parts)):
                yield item


def report(title, rule, hits):
    if not hits:
        return
    print(f"\n## {title}\nrule: {rule}")
    for hit in hits[:MAX_HITS]:
        print(hit)
    if len(hits) > MAX_HITS:
        print(f"... {len(hits) - MAX_HITS} more")


def main():
    if len(sys.argv) < 2:
        raise SystemExit(__doc__)
    line_hits = {rule_id: [] for rule_id, _, _ in LINE_RULES}
    compiled = [(rule_id, re.compile(pattern)) for rule_id, _, pattern in LINE_RULES]
    translate_hits, overscroll_hits, live_hits, fixed_hits = [], [], [], []
    wrap_hits, table_hits, header_hits = [], [], []
    for path in files_of(sys.argv[1:]):
        text = path.read_text(errors="replace")
        lines = text.splitlines()
        for number, line in enumerate(lines, 1):
            where = f"{path}:{number}: {line.strip()[:160]}"
            for rule_id, rx in compiled:
                if rule_id == "outline-none" and re.search(r"focus(-visible)?:(ring|outline-|border|shadow)", line):
                    continue
                if rx.search(line):
                    line_hits[rule_id].append(where)
            if (ID_EXPR.search(line) or MONO.search(line)) and "translate=" not in line and path.suffix in {".tsx", ".jsx", ".html", ".vue", ".svelte"}:
                if re.search(r">\s*\{|\{[^}]*\}\s*<|font-mono|<code|<kbd", line):
                    translate_hits.append(where)
            if MAX_WIDTH.search(line) and any(HEADER_OPEN.search(prev) for prev in lines[max(0, number - 4):number]):
                header_hits.append(where)
            if UNBOUNDED_WRAP.search(line) and not BOUND.search(line):
                wrap_hits.append(where)
            if TABLE.search(line) and "table-fixed" not in text and "table-layout: fixed" not in text:
                table_hits.append(where)
            if LIVE.search(line):
                live_hits.append(where)
            if FIXED.search(line):
                fixed_hits.append(where)
        overlay = OVERLAY_FILE.search(path.name) or OVERLAY_TEXT.search(text)
        if overlay and "overscroll" not in text:
            for number, line in enumerate(lines, 1):
                if SCROLL.search(line):
                    overscroll_hits.append(f"{path}:{number}: {line.strip()[:160]}")

    for rule_id, rule, _ in LINE_RULES:
        report(rule_id, rule, line_hits[rule_id])
    report(
        "identifier-no-translate",
        "Locale & i18n: identifiers and code tokens need translate=\"no\" (check each: IDs, SKUs, codes, tracking numbers)",
        translate_hits,
    )
    report(
        "overlay-scroll-no-overscroll",
        "Touch & Interaction: overscroll-behavior: contain in modals/drawers/sheets (scroll container in an overlay file with no overscroll rule)",
        overscroll_hits,
    )
    report(
        "header-max-width",
        "Content & Layout: use `min-w-*`, not `max-w-*`, on headers whose labels must stay readable",
        header_hits,
    )
    report(
        "unbounded-wrap",
        "Content & Layout: `break-words` with no line clamp, truncate, or title on the same line (check whether the text is long and repeated in rows)",
        wrap_hits,
    )
    report(
        "inventory-tables-no-fixed-layout",
        "Content & Layout: table with no `table-fixed`; check whether text columns need set widths",
        table_hits,
    )
    report(
        "inventory-live-regions",
        "Accessibility/Forms: one live announcement per event; check that the same message is not in two live regions",
        live_hits,
    )
    report(
        "inventory-fixed-layers",
        "Focus States: fixed/sticky layers must not cover focused elements or content; check padding below them at phone width",
        fixed_hits,
    )


if __name__ == "__main__":
    main()
