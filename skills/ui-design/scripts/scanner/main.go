package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

const usage = `List candidate interface-guideline violations in UI source.

Usage: scan-ui <file-or-dir> [...]

Each detector names the rule in references/interface-guidelines.md that it
checks. A hit is a candidate, not a finding: open the line, then keep it
with file:line evidence or drop it with a reason. Inventory sections list
places that a rule needs a human check for (live regions, fixed or sticky
layers); they are not violations by themselves.
`

const maxHits = 25

type lineRule struct {
	id      string
	text    string
	re      *regexp.Regexp
	match   func(string) bool
	needles []string
	fold    bool
	gate    func(path, text string) bool
}

var lineRules = []lineRule{
	{
		id:      "transition-all",
		text:    "Animation: Never `transition: all`",
		re:      regexp.MustCompile(`transition-all\b|transition:\s*all\b`),
		needles: []string{"transition-all", "transition:"},
	},
	{
		id:      "outline-none",
		text:    "Focus States: Never `outline-none` without focus replacement",
		re:      regexp.MustCompile(`outline-none|outline:\s*none`),
		needles: []string{"outline-none", "outline:"},
	},
	{
		id:      "click-on-div",
		text:    "Accessibility: `<button>` for actions, not `<div onClick>`",
		re:      regexp.MustCompile(`<(div|span)\b[^>]*\bonClick=`),
		needles: []string{"onClick="},
	},
	{
		id:      "on-paste-block",
		text:    "Forms: Never block paste",
		re:      regexp.MustCompile(`onPaste=`),
		needles: []string{"onPaste="},
	},
	{
		id:      "zoom-disabled",
		text:    "Accessibility: zoom stays enabled",
		re:      regexp.MustCompile(`user-scalable\s*=\s*no|maximum-scale\s*=\s*1\b`),
		needles: []string{"user-scalable", "maximum-scale"},
	},
	{
		id:      "three-dots",
		text:    "Typography: `…` not `...` in UI copy",
		re:      regexp.MustCompile(`["'>][^"'<>{}]*\w\.\.\.["'<]`),
		needles: []string{"..."},
	},
	{
		id:      "autofocus",
		text:    "Touch & Interaction: `autoFocus` sparingly",
		re:      regexp.MustCompile(`\bautoFocus\b|\bautofocus\b`),
		needles: []string{"autoFocus", "autofocus"},
	},
	{
		id:      "break-all",
		text:    "Content & Layout: `break-all` only for identifiers with no spaces",
		re:      regexp.MustCompile(`break-all|word-break:\s*break-all`),
		needles: []string{"break-all"},
	},
	{
		id:      "img-no-size",
		text:    "Images: <img> needs width and height",
		match:   matchImgNoSize,
		needles: []string{"<img"},
	},
	{
		id:    "emoji-icon",
		text:  "Images: icons come from the icon set; no emoji as icons",
		match: matchEmoji,
	},
	{
		id:      "filler-copy",
		text:    "Content & Copy: labels name the thing literally; no filler verbs",
		re:      regexp.MustCompile("(?i)[\"'>`][^\"'<>`]*\\b(seamless(ly)?|effortless(ly)?|supercharge[sd]?|unlock|elevate)\\b"),
		needles: []string{"seamless", "effortless", "supercharge", "unlock", "elevate"},
		fold:    true,
	},
	{
		id:      "hardcoded-date",
		text:    "Locale & i18n: use Intl.DateTimeFormat",
		re:      regexp.MustCompile(`toLocaleDateString\(\)|format\([^)]*['"](dd|DD|MM|yyyy|YYYY)[/\-.]`),
		needles: []string{"toLocaleDateString", "format("},
	},
	{
		id:      "generic-error",
		text:    "Content & Copy: error messages name the real cause and matching action",
		re:      regexp.MustCompile(`(?i)(something went wrong|\boops\b[!.,]?\s|please try again later)`),
		needles: []string{"something went wrong", "oops", "please try again later"},
		fold:    true,
	},
	{
		id:    "button-arrow",
		text:  "Content & Copy: no decorative arrows on buttons; chevrons stay on disclosure/navigation rows",
		match: func(s string) bool { return strings.ContainsAny(s, "→➜➔➝➞➡") },
	},
	{
		id:      "grid-background",
		text:    "Safe Areas & Layout: no grid or graph-paper backgrounds",
		re:      regexp.MustCompile(`repeating-linear-gradient|\bbg-grid\b|bg-\[(?:url\([^)]*grid|linear-gradient[^\]]*grid)`),
		needles: []string{"repeating-linear-gradient", "bg-grid", "bg-["},
	},
	{
		id:      "fade-in-entrance",
		text:    "Animation: content is visible without entrance animation",
		re:      regexp.MustCompile(`initial=\{\{\s*opacity:\s*0|\banimate-fade-in\b|animate-in\b[^"']*\bfade-in\b|\bopacity-0\b[^"']*animate-`),
		needles: []string{"initial=", "animate-fade-in", "animate-in", "opacity-0"},
	},
	{
		id:      "deliver-optimized-decorative-images",
		text:    "Modern Web Guidance: provide standard image-set() alongside -webkit-image-set() for background, content, or mask images",
		needles: []string{"-webkit-image-set"},
		match:   matchWebkitImageSet,
	},
	{
		id:      "complex-shapes",
		text:    "Modern Web Guidance: provide standard mask/mask-image alongside -webkit-mask* properties (skip resets and Safari workarounds)",
		needles: []string{"-webkit-mask"},
		match:   matchWebkitMask,
	},
	{
		id:      "icons",
		text:    "Modern Web Guidance: replace invert/sepia/saturate/hue-rotate filter chains with mask icons and currentColor",
		needles: []string{"hue-rotate", "sepia"},
		fold:    true,
		match:   matchIconFilterHack,
	},
	{
		id:      "customize-scrollbar-color-and-thickness",
		text:    "Modern Web Guidance: add standard scrollbar-color and scrollbar-width (or scrollbar-width: none) alongside ::-webkit-scrollbar",
		needles: []string{"::-webkit-scrollbar"},
		match:   matchWebkitScrollbar,
		gate:    scrollbarRuleActive,
	},
}

var (
	focusReplacement  = regexp.MustCompile(`focus(-visible)?:(ring|outline-|border|shadow)`)
	idExpr            = regexp.MustCompile(`\{[^{}]*\b\w*(Id|ID|_id|Sku|sku|SKU|Code|code|tracking\w*|Tracking\w*|awb|AWB)\b[^{}]*\}`)
	mono              = regexp.MustCompile(`font-mono|<code\b|<kbd\b`)
	scroll            = regexp.MustCompile(`overflow-(y-)?auto|overflow-(y-)?scroll|overflow(-y)?:\s*(auto|scroll)`)
	overlayFile       = regexp.MustCompile(`(?i)dialog|modal|sheet|drawer|panel|popover|overlay`)
	overlayText       = regexp.MustCompile(`DialogContent|SheetContent|DrawerContent|<dialog\b|role="dialog"|aria-modal`)
	unboundedWrap     = regexp.MustCompile(`\bbreak-words\b`)
	bound             = regexp.MustCompile(`line-clamp|\btruncate\b|\btitle=`)
	tableRe           = regexp.MustCompile(`<(table|Table)\b`)
	headerOpen        = regexp.MustCompile(`<(th|TableHead)\b`)
	maxWidth          = regexp.MustCompile(`\bmax-w-`)
	live              = regexp.MustCompile(`role="(alert|status|log)"|aria-live=`)
	fixed             = regexp.MustCompile(`\b(fixed|sticky)\b[^"']*\b(bottom|top|inset)-|position:\s*(fixed|sticky)`)
	translateTail     = regexp.MustCompile(`>\s*\{|\{[^}]*\}\s*<|font-mono|<code|<kbd`)
	testFile          = regexp.MustCompile(`\.(test|spec|stories)\.`)
	translateSuffixes = map[string]bool{".tsx": true, ".jsx": true, ".html": true, ".vue": true, ".svelte": true}
	scannedSuffixes   = map[string]bool{".tsx": true, ".jsx": true, ".ts": true, ".js": true, ".css": true, ".scss": true, ".html": true, ".vue": true, ".svelte": true}
	skippedDirs       = map[string]bool{"node_modules": true, ".next": true, "dist": true, "build": true, "coverage": true, ".git": true}
)

var (
	decorativeImageSet = regexp.MustCompile(`(?:background(?:-image)?|content|mask(?:-image)?|-webkit-mask(?:-image)?)\s*:[^;]*-webkit-image-set\(`)
	standardImageSet   = regexp.MustCompile(`(^|[^-\w])image-set\s*\(`)
	webkitMaskProp     = regexp.MustCompile(`-webkit-mask(?:-[a-z-]+)?\s*:`)
	standardMaskProp   = regexp.MustCompile(`(?:^|[;{\s])(?:mask|mask-image)\s*:`)
	maskResetValue     = regexp.MustCompile(`(?i)^\s*(?:none|initial|inherit|unset|revert|revert-layer)(?:\s*!important)?\s*(?:;|$)`)
	filterDecl         = regexp.MustCompile(`(?:filter|-webkit-filter)\s*:([^;}]*)`)
	saturateCall       = regexp.MustCompile(`saturate\(\s*([0-9]*\.?[0-9]+)`)
	nonIconMedia       = regexp.MustCompile(`(?i)\b(?:html|body|video|canvas|iframe|picture|photo|avatar|thumbnail|banner|hero|gallery|backdrop)\b|:host-context\(`)
	cssMaskProp        = regexp.MustCompile(`(?:-webkit-)?mask(?:-image)?\s*:`)
	standardScrollbar  = regexp.MustCompile(`(?:^|[;{\s])(?:scrollbar-width|scrollbar-color)\s*:`)
	scrollbarFallback  = regexp.MustCompile(`(?i)@supports\s+not\s*\([^)]*scrollbar-(?:width|color)`)
	scrollbarResetFile = regexp.MustCompile(`(?i)(?:^|[\\/._-])(?:reset|normalize|reboot)(?:[\\/._-]|$)`)
)

func matchWebkitImageSet(line string) bool {
	if !decorativeImageSet.MatchString(line) {
		return false
	}
	return !standardImageSet.MatchString(line)
}

func matchWebkitMask(line string) bool {
	loc := webkitMaskProp.FindStringIndex(line)
	if loc == nil || standardMaskProp.MatchString(line) {
		return false
	}
	value := line[loc[1]:]
	if end := strings.IndexByte(value, ';'); end >= 0 {
		value = value[:end]
	}
	if maskResetValue.MatchString(strings.TrimSpace(value) + ";") {
		return false
	}
	lower := strings.ToLower(value)
	if strings.Contains(lower, "radial-gradient") && strings.Contains(lower, "white") && strings.Contains(lower, "black") {
		return false
	}
	return true
}

func matchIconFilterHack(line string) bool {
	decl := filterDecl.FindStringSubmatch(line)
	if decl == nil || nonIconMedia.MatchString(line) || cssMaskProp.MatchString(line) {
		return false
	}
	value := strings.ToLower(decl[1])
	if !strings.Contains(value, "invert(") || !strings.Contains(value, "sepia(") ||
		!strings.Contains(value, "saturate(") || !strings.Contains(value, "hue-rotate(") {
		return false
	}
	sat := saturateCall.FindStringSubmatch(value)
	if sat == nil {
		return false
	}
	amount, err := strconv.ParseFloat(sat[1], 64)
	return err == nil && amount != 0
}

func scrollbarRuleActive(path, text string) bool {
	base := strings.ToLower(filepath.Base(path))
	if scrollbarResetFile.MatchString(base) || strings.HasSuffix(base, "userchrome.css") || strings.HasSuffix(base, "usercontent.css") {
		return false
	}
	if standardScrollbar.MatchString(text) || scrollbarFallback.MatchString(text) {
		return false
	}
	return true
}

func matchWebkitScrollbar(line string) bool {
	const token = "::-webkit-scrollbar"
	for offset := 0; ; {
		idx := strings.Index(line[offset:], token)
		if idx < 0 {
			return false
		}
		after := offset + idx + len(token)
		if after >= len(line) || line[after] != '-' && !isWordByte(line[after]) {
			return true
		}
		offset = after
	}
}

func matchImgNoSize(line string) bool {
	for offset := 0; ; {
		idx := strings.Index(line[offset:], "<img")
		if idx < 0 {
			return false
		}
		start := offset + idx
		after := start + 4
		if after < len(line) && isWordByte(line[after]) {
			offset = after
			continue
		}
		rest := line[after:]
		tag := rest
		if end := strings.IndexByte(rest, '>'); end >= 0 {
			tag = rest[:end]
		}
		if !strings.Contains(tag, "width=") {
			return true
		}
		offset = after
	}
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z'
}

func matchEmoji(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] < 0xE2 {
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		if r == '✨' || r >= 0x1F300 && r <= 0x1FAFF {
			return true
		}
		i += size - 1
	}
	return false
}

type result struct {
	line       [][]string
	translate  []string
	overscroll []string
	header     []string
	wrap       []string
	table      []string
	live       []string
	fixed      []string
	err        error
}

func location(path string, number int, line string) string {
	s := strings.TrimSpace(line)
	if utf8.RuneCountInString(s) > 160 {
		s = string([]rune(s)[:160])
	}
	return path + ":" + fmt.Sprint(number) + ": " + s
}

func scanFile(path string) result {
	res := result{line: make([][]string, len(lineRules))}
	data, err := os.ReadFile(path)
	if err != nil {
		res.err = err
		return res
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	suffix := filepath.Ext(path)
	isTranslate := translateSuffixes[suffix]
	overlay := overlayFile.MatchString(filepath.Base(path)) || overlayText.MatchString(text)
	hasOverscroll := strings.Contains(text, "overscroll")
	noTableFixed := !strings.Contains(text, "table-fixed") && !strings.Contains(text, "table-layout: fixed")

	active := make([]bool, len(lineRules))
	for ri, rule := range lineRules {
		active[ri] = rule.gate == nil || rule.gate(path, text)
	}

	var prev []string
	for i, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		number := i + 1
		lower := ""
		lowerDone := false
		for ri, rule := range lineRules {
			if !active[ri] {
				continue
			}
			if len(rule.needles) > 0 {
				hay := line
				if rule.fold {
					if !lowerDone {
						lower = strings.ToLower(line)
						lowerDone = true
					}
					hay = lower
				}
				needed := false
				for _, needle := range rule.needles {
					if strings.Contains(hay, needle) {
						needed = true
						break
					}
				}
				if !needed {
					continue
				}
			}
			if rule.id == "outline-none" && focusReplacement.MatchString(line) {
				continue
			}
			hit := false
			if rule.match != nil {
				hit = rule.match(line)
			} else {
				hit = rule.re.MatchString(line)
			}
			if hit {
				res.line[ri] = append(res.line[ri], location(path, number, line))
			}
		}
		if isTranslate && !strings.Contains(line, "translate=") &&
			(strings.Contains(line, "{") || strings.Contains(line, "font-mono") || strings.Contains(line, "<code") || strings.Contains(line, "<kbd")) &&
			(idExpr.MatchString(line) || mono.MatchString(line)) && translateTail.MatchString(line) {
			res.translate = append(res.translate, location(path, number, line))
		}
		if strings.Contains(line, "max-w-") && maxWidth.MatchString(line) && isHeader(headerOpen, line, prev) {
			res.header = append(res.header, location(path, number, line))
		}
		if strings.Contains(line, "break-words") && unboundedWrap.MatchString(line) && !bound.MatchString(line) {
			res.wrap = append(res.wrap, location(path, number, line))
		}
		if noTableFixed && (strings.Contains(line, "<table") || strings.Contains(line, "<Table")) && tableRe.MatchString(line) {
			res.table = append(res.table, location(path, number, line))
		}
		if strings.Contains(line, "aria-live=") || strings.Contains(line, `role="`) {
			if live.MatchString(line) {
				res.live = append(res.live, location(path, number, line))
			}
		}
		if (strings.Contains(line, "fixed") || strings.Contains(line, "sticky")) && fixed.MatchString(line) {
			res.fixed = append(res.fixed, location(path, number, line))
		}
		if overlay && !hasOverscroll && strings.Contains(line, "overflow") && scroll.MatchString(line) {
			res.overscroll = append(res.overscroll, location(path, number, line))
		}
		prev = append(prev, line)
		if len(prev) > 3 {
			prev = prev[1:]
		}
	}
	return res
}

func isHeader(headerOpenRe *regexp.Regexp, line string, prev []string) bool {
	if headerOpenRe.MatchString(line) {
		return true
	}
	for j := len(prev) - 1; j >= 0; j-- {
		if headerOpenRe.MatchString(prev[j]) {
			return true
		}
	}
	return false
}

func comparePathParts(a, b string) int {
	ap := strings.Split(a, string(os.PathSeparator))
	bp := strings.Split(b, string(os.PathSeparator))
	for i := range min(len(ap), len(bp)) {
		if c := cmp.Compare(ap[i], bp[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(ap), len(bp))
}

func collectFiles(args []string) ([]string, error) {
	var all []string
	for _, raw := range args {
		info, err := os.Stat(raw)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			all = append(all, raw)
			continue
		}
		var files []string
		err = filepath.WalkDir(raw, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if path != raw && skippedDirs[entry.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if !scannedSuffixes[filepath.Ext(path)] || testFile.MatchString(entry.Name()) {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			return nil, err
		}
		slices.SortFunc(files, comparePathParts)
		all = append(all, files...)
	}
	return all, nil
}

func scanAll(files []string) []result {
	results := make([]result, len(files))
	if len(files) == 0 {
		return results
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files)) {
		wg.Go(func() {
			for i := range jobs {
				results[i] = scanFile(files[i])
			}
		})
	}
	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func report(w io.Writer, title, rule string, hits []string) {
	if len(hits) == 0 {
		return
	}
	fmt.Fprintf(w, "\n## %s\nrule: %s\n", title, rule)
	for _, hit := range hits[:min(len(hits), maxHits)] {
		fmt.Fprintln(w, hit)
	}
	if len(hits) > maxHits {
		fmt.Fprintf(w, "... %d more\n", len(hits)-maxHits)
	}
}

func run(args []string, stdout io.Writer) error {
	files, err := collectFiles(args)
	if err != nil {
		return err
	}
	results := scanAll(files)
	lineHits := make([][]string, len(lineRules))
	var translate, overscroll, header, wrap, table, liveHits, fixedHits []string
	for _, res := range results {
		if res.err != nil {
			return res.err
		}
		for i := range lineHits {
			lineHits[i] = append(lineHits[i], res.line[i]...)
		}
		translate = append(translate, res.translate...)
		overscroll = append(overscroll, res.overscroll...)
		header = append(header, res.header...)
		wrap = append(wrap, res.wrap...)
		table = append(table, res.table...)
		liveHits = append(liveHits, res.live...)
		fixedHits = append(fixedHits, res.fixed...)
	}

	out := bufio.NewWriter(stdout)
	for i, rule := range lineRules {
		report(out, rule.id, rule.text, lineHits[i])
	}
	report(out, "identifier-no-translate", `Locale & i18n: identifiers and code tokens need translate="no" (check each: IDs, SKUs, codes, tracking numbers)`, translate)
	report(out, "overlay-scroll-no-overscroll", "Touch & Interaction: overscroll-behavior: contain in modals/drawers/sheets (scroll container in an overlay file with no overscroll rule)", overscroll)
	report(out, "header-max-width", "Content & Layout: use `min-w-*`, not `max-w-*`, on headers whose labels must stay readable", header)
	report(out, "unbounded-wrap", "Content & Layout: `break-words` with no line clamp, truncate, or title on the same line (check whether the text is long and repeated in rows)", wrap)
	report(out, "inventory-tables-no-fixed-layout", "Content & Layout: table with no `table-fixed`; check whether text columns need set widths", table)
	report(out, "inventory-live-regions", "Accessibility/Forms: one live announcement per event; check that the same message is not in two live regions", liveHits)
	report(out, "inventory-fixed-layers", "Focus States: fixed/sticky layers must not cover focused elements or content; check padding below them at phone width", fixedHits)
	return out.Flush()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "scan-ui: %v\n", err)
		os.Exit(1)
	}
}
