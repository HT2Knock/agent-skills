package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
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

Usage: scan-ui [options] <file-or-dir> [...]

Options:
  --changed            scan git changed and untracked files under the paths (or cwd)
  --guide <id>         run only rules for the guide or rule id (repeatable, comma-separated)
  --max-hits <n>       maximum hits printed per rule (default 25; 0 = unlimited)
  --max-per-file <n>   maximum hits kept per rule per file (default 3; 0 = unlimited)
  --max-files <n>      maximum directory files scanned (default 5000; 0 = unlimited)
  --legacy-scan        run upstream modern-web-guidance legacy-scan and print its
                       findings with keep/drop verification rubrics
  -h, --help           show this help

Each detector names the rule in references/interface-guidelines.md or Modern Web
Guidance that it checks. A hit is a candidate, not a finding: open the line, then
keep it with file:line evidence or drop it with a reason. Inventory sections list
places that a rule needs a human check for (live regions, fixed or sticky layers);
they are not violations by themselves.
`

type lineRule struct {
	id          string
	guide       string
	text        string
	rubric      string
	re          *regexp.Regexp
	match       func(string) bool
	matchWindow func(lines []string, i int) bool
	needles     []string
	fold        bool
	gate        func(path, text string) bool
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
		guide:   "deliver-optimized-decorative-images",
		text:    "Modern Web Guidance: provide standard image-set() alongside -webkit-image-set() for background, content, or mask images",
		rubric:  "keep: CSS background/content/mask uses -webkit-image-set() without standard image-set(); drop: standard image-set() also present or HTML srcset/<picture>",
		needles: []string{"-webkit-image-set"},
		match:   matchWebkitImageSet,
	},
	{
		id:      "complex-shapes",
		guide:   "complex-shapes",
		text:    "Modern Web Guidance: provide standard mask/mask-image alongside -webkit-mask* properties (skip resets and Safari workarounds)",
		rubric:  "keep: -webkit-mask* has no standard mask/mask-image in the rule; drop: standard property present, reset value, or Safari radial white/black workaround",
		needles: []string{"-webkit-mask"},
		match:   matchWebkitMask,
	},
	{
		id:      "icons",
		guide:   "icons",
		text:    "Modern Web Guidance: replace invert/sepia/saturate/hue-rotate filter chains with mask icons and currentColor",
		rubric:  "keep: filter chain recolors one icon; drop: photo/video/avatar/dark-mode inversion or rule already uses mask",
		needles: []string{"hue-rotate", "sepia"},
		fold:    true,
		match:   matchIconFilterHack,
	},
	{
		id:      "customize-scrollbar-color-and-thickness",
		guide:   "customize-scrollbar-color-and-thickness",
		text:    "Modern Web Guidance: add standard scrollbar-color and scrollbar-width (or scrollbar-width: none) alongside ::-webkit-scrollbar",
		rubric:  "keep: ::-webkit-scrollbar customizes or hides a scrollbar with no standard scrollbar property; drop: reset file, standard props present, or @supports fallback",
		needles: []string{"::-webkit-scrollbar"},
		match:   matchWebkitScrollbar,
		gate:    scrollbarRuleActive,
	},
	{
		id:          "progress",
		guide:       "progress",
		text:        "Modern Web Guidance: use native <progress value max> instead of a determinate role=\"progressbar\" element",
		rubric:      "keep: non-semantic determinate bar with role=progressbar and aria-valuenow; drop: native <progress>, SVG ring, spinner, or segmented bar",
		needles:     []string{`role="progressbar"`, `role='progressbar'`},
		matchWindow: matchProgress,
	},
	{
		id:          "switch",
		guide:       "switch",
		text:        "Modern Web Guidance: use the native switch attribute on <input type=\"checkbox\"> instead of role=\"switch\"",
		rubric:      "keep: checkbox input uses role=switch without the native switch attribute; drop: non-input widget or already native switch",
		needles:     []string{`role="switch"`, `role='switch'`},
		matchWindow: matchSwitch,
	},
	{
		id:          "validate-input-after-interaction",
		guide:       "validate-input-after-interaction",
		text:        "Modern Web Guidance: use :user-invalid instead of input:invalid or textarea:invalid for error styling",
		rubric:      "keep: input/textarea :invalid styles errors without :user-invalid; drop: stylesheet uses :user-invalid, resets only, or gated by .touched/.was-validated",
		needles:     []string{":invalid"},
		gate:        noUserInvalidGate,
		matchWindow: matchInvalidInput,
	},
	{
		id:          "select-menu-interaction",
		guide:       "select-menu-interaction",
		text:        "Modern Web Guidance: use select:user-invalid instead of select:invalid for required dropdown error styling",
		rubric:      "keep: select:invalid styles errors without :user-invalid; drop: stylesheet uses :user-invalid, resets only, custom select widget, or gated state",
		needles:     []string{":invalid"},
		gate:        noUserInvalidGate,
		matchWindow: matchInvalidSelect,
	},
	{
		id:          "flicker-free-client-side-ab-testing",
		guide:       "flicker-free-client-side-ab-testing",
		text:        "Modern Web Guidance: replace .async-hide/.ab-loading opacity:0 snippets with <script async blocking=\"render\">",
		rubric:      "keep: page-hiding .async-hide/.ab-loading rule with opacity 0 and no blocking=render; drop: guarded fallback alongside blocking=render or component loading state",
		needles:     []string{"async-hide", "ab-loading"},
		fold:        true,
		gate:        noBlockingRenderGate,
		matchWindow: matchFlicker,
	},
	{
		id:      "eyebrow-caps",
		text:    "Typography: no small uppercase eyebrow labels or tracked capitals above headings",
		needles: []string{"uppercase"},
		match:   matchEyebrowCaps,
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
	skippedDirs       = map[string]bool{
		"node_modules": true, ".next": true, ".git": true, "dist": true, "build": true, "out": true,
		"_generated": true, "coverage": true, "venv": true, "test-results": true, "playwright-report": true,
		"tmp": true, "temp": true, "gen": true, "generated": true, "snapshots": true, "extracted_snapshots": true,
		"vendor": true, "third_party": true, "third-party": true, "external": true, "bower_components": true,
		"jspm_packages": true, "bundle": true, "libs": true, "non-npm": true,
		"docs": true, "doc": true, "examples": true, "example": true, "demo": true, "demos": true,
		"test": true, "tests": true, "__tests__": true, "spec": true, "specs": true, "fixtures": true,
		"__fixtures__": true, "testing": true, "e2e": true,
	}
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
	invalidInputSel    = regexp.MustCompile(`(?i)(?:^|[^\w-])(?:input|textarea)\b[^,{]*:invalid\b`)
	invalidSelectSel   = regexp.MustCompile(`(?i)(?:^|[^\w-])select\b[^,{]*:invalid\b`)
	visualErrorStyle   = regexp.MustCompile(`(?i)(?:border(?:-color)?|background(?:-color)?|color|outline|box-shadow)\s*:`)
	blockingRender     = regexp.MustCompile(`blocking\s*=\s*["']render["']|HTMLScriptElement\.prototype`)
	circularProgress   = regexp.MustCompile(`(?i)\b(?:progress-ring|circular-progress|circle-progress|radial-progress|spinner|spinner-border|spinner-grow|loading-spinner)\b`)
	opacityZero        = regexp.MustCompile(`(?i)opacity\s*:\s*0(?:\.0+)?(?:\s*!important)?\s*;?`)
	trackedCaps        = regexp.MustCompile(`(?i)(?:text-transform\s*:\s*uppercase[^;}]*letter-spacing|letter-spacing[^;}]*text-transform\s*:\s*uppercase|\buppercase\b[^"']*\b(?:tracking-(?:wide|wider|widest)|letter-spacing)|\btracking-(?:wide|wider|widest)\b[^"']*\buppercase\b)`)
	gatedValidation    = regexp.MustCompile(`(?i)\.(?:was-validated|touched|dirty|submitted)\b`)
	customSelect       = regexp.MustCompile(`(?i)\.(?:select2|chosen-container|choices|ts-wrapper)\b`)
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

func lineAt(lines []string, i int) string {
	if i < 0 || i >= len(lines) {
		return ""
	}
	return strings.TrimSuffix(lines[i], "\r")
}

func windowText(lines []string, i, before, after int) string {
	start := max(0, i-before)
	end := min(len(lines), i+after+1)
	var b strings.Builder
	for j := start; j < end; j++ {
		b.WriteString(lineAt(lines, j))
		b.WriteByte('\n')
	}
	return b.String()
}

func matchProgress(lines []string, i int) bool {
	line := lineAt(lines, i)
	if !strings.Contains(line, `role="progressbar"`) && !strings.Contains(line, `role='progressbar'`) {
		return false
	}
	window := strings.ToLower(windowText(lines, i, 4, 8))
	if !strings.Contains(window, "aria-valuenow") {
		return false
	}
	return !strings.Contains(window, "<progress") && !strings.Contains(window, "<svg") &&
		!strings.Contains(window, "<circle") && !strings.Contains(window, "stroke-dashoffset") &&
		!circularProgress.MatchString(window)
}

func matchSwitch(lines []string, i int) bool {
	line := lineAt(lines, i)
	if !strings.Contains(line, `role="switch"`) && !strings.Contains(line, `role='switch'`) {
		return false
	}
	window := strings.ToLower(windowText(lines, i, 3, 3))
	return strings.Contains(window, `type="checkbox"`) || strings.Contains(window, `type='checkbox'`)
}

func matchInvalidInput(lines []string, i int) bool {
	line := lineAt(lines, i)
	if !invalidInputSel.MatchString(line) || invalidSelectSel.MatchString(line) {
		return false
	}
	if strings.Contains(strings.ToLower(line), ":required") || gatedValidation.MatchString(line) {
		return false
	}
	return visualErrorStyle.MatchString(windowText(lines, i, 0, 6))
}

func matchInvalidSelect(lines []string, i int) bool {
	line := lineAt(lines, i)
	if !invalidSelectSel.MatchString(line) || invalidInputSel.MatchString(line) {
		return false
	}
	if strings.Contains(strings.ToLower(line), ":required") || gatedValidation.MatchString(line) || customSelect.MatchString(line) {
		return false
	}
	return visualErrorStyle.MatchString(windowText(lines, i, 0, 6))
}

func matchEyebrowCaps(line string) bool {
	return strings.Contains(line, "uppercase") && trackedCaps.MatchString(line)
}

func matchFlicker(lines []string, i int) bool {
	line := lineAt(lines, i)
	if !strings.Contains(line, ".async-hide") && !strings.Contains(line, ".ab-loading") {
		return false
	}
	return opacityZero.MatchString(windowText(lines, i, 1, 3))
}

func noUserInvalidGate(_, text string) bool {
	return !strings.Contains(text, ":user-invalid")
}

func noBlockingRenderGate(_, text string) bool {
	return !blockingRender.MatchString(text)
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

const (
	extraTranslate = iota
	extraOverscroll
	extraHeader
	extraWrap
	extraTable
	extraLive
	extraFixed
	extraCount
)

type result struct {
	line    [][]string
	extra   [extraCount][]string
	dropped []int
	err     error
}

type options struct {
	help       bool
	changed    bool
	legacyScan bool
	guides     []string
	maxHits    int
	maxPerFile int
	maxFiles   int
}

func defaultOptions() options {
	return options{maxHits: 25, maxPerFile: 3, maxFiles: 5000}
}

func parseArgs(args []string) (options, []string, error) {
	opts := defaultOptions()
	var paths []string
	parseInt := func(name, raw string) (int, error) {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%s needs a non-negative integer, got %q", name, raw)
		}
		return n, nil
	}
	splitGuides := func(raw string) []string {
		var out []string
		for _, part := range strings.Split(raw, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
		return out
	}
	next := func(i *int, name string) (string, error) {
		*i++
		if *i >= len(args) {
			return "", fmt.Errorf("%s needs a value", name)
		}
		return args[*i], nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			paths = append(paths, args[i+1:]...)
			i = len(args)
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "--changed":
			opts.changed = true
		case arg == "--legacy-scan":
			opts.legacyScan = true
		case arg == "--guide":
			raw, err := next(&i, "--guide")
			if err != nil {
				return opts, nil, err
			}
			opts.guides = append(opts.guides, splitGuides(raw)...)
		case strings.HasPrefix(arg, "--guide="):
			opts.guides = append(opts.guides, splitGuides(strings.TrimPrefix(arg, "--guide="))...)
		case arg == "--max-hits" || arg == "--max-per-file" || arg == "--max-files":
			raw, err := next(&i, arg)
			if err != nil {
				return opts, nil, err
			}
			n, err := parseInt(arg, raw)
			if err != nil {
				return opts, nil, err
			}
			switch arg {
			case "--max-hits":
				opts.maxHits = n
			case "--max-per-file":
				opts.maxPerFile = n
			case "--max-files":
				opts.maxFiles = n
			}
		case strings.HasPrefix(arg, "--max-hits="), strings.HasPrefix(arg, "--max-per-file="), strings.HasPrefix(arg, "--max-files="):
			name, raw, _ := strings.Cut(arg, "=")
			n, err := parseInt(name, raw)
			if err != nil {
				return opts, nil, err
			}
			switch name {
			case "--max-hits":
				opts.maxHits = n
			case "--max-per-file":
				opts.maxPerFile = n
			case "--max-files":
				opts.maxFiles = n
			}
		case strings.HasPrefix(arg, "-"):
			return opts, nil, fmt.Errorf("unknown option %q", arg)
		default:
			paths = append(paths, arg)
		}
	}
	return opts, paths, nil
}

func allowedRules(opts options) []bool {
	allowed := make([]bool, len(lineRules))
	for i, rule := range lineRules {
		if len(opts.guides) == 0 {
			allowed[i] = true
			continue
		}
		guide := rule.guide
		if guide == "" {
			guide = rule.id
		}
		for _, want := range opts.guides {
			if want == rule.id || want == guide {
				allowed[i] = true
				break
			}
		}
	}
	return allowed
}

func extraAllowed(opts options, id string) bool {
	if len(opts.guides) == 0 {
		return true
	}
	return slices.Contains(opts.guides, id)
}

func location(path string, number int, line string) string {
	s := strings.TrimSpace(line)
	if utf8.RuneCountInString(s) > 160 {
		s = string([]rune(s)[:160])
	}
	return path + ":" + fmt.Sprint(number) + ": " + s
}

func scanFile(path string, allowed []bool, maxPerFile int) result {
	res := result{line: make([][]string, len(lineRules)), dropped: make([]int, len(lineRules)+extraCount)}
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
		active[ri] = allowed[ri] && (rule.gate == nil || rule.gate(path, text))
	}
	counts := make([]int, len(lineRules)+extraCount)
	add := func(target *[]string, idx int, where string) {
		if maxPerFile > 0 && counts[idx] >= maxPerFile {
			res.dropped[idx]++
			return
		}
		counts[idx]++
		*target = append(*target, where)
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
			switch {
			case rule.matchWindow != nil:
				hit = rule.matchWindow(lines, i)
			case rule.match != nil:
				hit = rule.match(line)
			default:
				hit = rule.re.MatchString(line)
			}
			if hit {
				add(&res.line[ri], ri, location(path, number, line))
			}
		}
		if isTranslate && !strings.Contains(line, "translate=") &&
			(strings.Contains(line, "{") || strings.Contains(line, "font-mono") || strings.Contains(line, "<code") || strings.Contains(line, "<kbd")) &&
			(idExpr.MatchString(line) || mono.MatchString(line)) && translateTail.MatchString(line) {
			add(&res.extra[extraTranslate], len(lineRules)+extraTranslate, location(path, number, line))
		}
		if strings.Contains(line, "max-w-") && maxWidth.MatchString(line) && isHeader(headerOpen, line, prev) {
			add(&res.extra[extraHeader], len(lineRules)+extraHeader, location(path, number, line))
		}
		if strings.Contains(line, "break-words") && unboundedWrap.MatchString(line) && !bound.MatchString(line) {
			add(&res.extra[extraWrap], len(lineRules)+extraWrap, location(path, number, line))
		}
		if noTableFixed && (strings.Contains(line, "<table") || strings.Contains(line, "<Table")) && tableRe.MatchString(line) {
			add(&res.extra[extraTable], len(lineRules)+extraTable, location(path, number, line))
		}
		if strings.Contains(line, "aria-live=") || strings.Contains(line, `role="`) {
			if live.MatchString(line) {
				add(&res.extra[extraLive], len(lineRules)+extraLive, location(path, number, line))
			}
		}
		if (strings.Contains(line, "fixed") || strings.Contains(line, "sticky")) && fixed.MatchString(line) {
			add(&res.extra[extraFixed], len(lineRules)+extraFixed, location(path, number, line))
		}
		if overlay && !hasOverscroll && strings.Contains(line, "overflow") && scroll.MatchString(line) {
			add(&res.extra[extraOverscroll], len(lineRules)+extraOverscroll, location(path, number, line))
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

func collectFiles(args []string, maxFiles int) ([]string, int, bool, error) {
	var all []string
	total := 0
	truncated := false
	budget := maxFiles
	for _, raw := range args {
		info, err := os.Stat(raw)
		if err != nil {
			return nil, 0, false, err
		}
		if !info.IsDir() {
			all = append(all, raw)
			total++
			continue
		}
		var files []string
		err = filepath.WalkDir(raw, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				name := entry.Name()
				if path != raw && (skippedDirs[name] || strings.HasPrefix(name, ".")) {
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
			return nil, 0, false, err
		}
		slices.SortFunc(files, comparePathParts)
		total += len(files)
		take := len(files)
		if maxFiles > 0 {
			if take > budget {
				take = budget
				truncated = true
			}
			budget -= take
		}
		all = append(all, files[:take]...)
	}
	return all, total, truncated, nil
}

func pathSkipped(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	dir := filepath.Dir(rel)
	if dir == "." {
		return false
	}
	for _, seg := range strings.Split(filepath.ToSlash(dir), "/") {
		if skippedDirs[seg] || strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

func changedFiles(args []string) ([]string, error) {
	rootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("--changed needs a git repository: %w", err)
	}
	root := strings.TrimSpace(string(rootOut))
	if eval, err := filepath.EvalSymlinks(root); err == nil {
		root = eval
	}
	var filters []string
	for _, arg := range args {
		abs, err := filepath.Abs(arg)
		if err != nil {
			return nil, err
		}
		if eval, err := filepath.EvalSymlinks(abs); err == nil {
			abs = eval
		}
		filters = append(filters, filepath.Clean(abs))
	}
	runGit := func(gitArgs ...string) ([]string, error) {
		cmd := exec.Command("git", append([]string{"-C", root}, gitArgs...)...)
		out, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		var files []string
		for _, rel := range strings.Split(string(out), "\x00") {
			if rel != "" {
				files = append(files, filepath.Join(root, filepath.FromSlash(rel)))
			}
		}
		return files, nil
	}
	seen := map[string]bool{}
	var changed []string
	add := func(files []string) {
		for _, file := range files {
			clean := filepath.Clean(file)
			if seen[clean] {
				continue
			}
			seen[clean] = true
			changed = append(changed, clean)
		}
	}
	diffFiles, err := runGit("diff", "--name-only", "-z", "HEAD")
	if err != nil {
		unstaged, _ := runGit("diff", "--name-only", "-z")
		staged, _ := runGit("diff", "--name-only", "-z", "--cached")
		add(unstaged)
		add(staged)
	} else {
		add(diffFiles)
	}
	if untracked, err := runGit("ls-files", "--others", "--exclude-standard", "-z"); err == nil {
		add(untracked)
	}
	slices.SortFunc(changed, comparePathParts)
	var out []string
	for _, file := range changed {
		info, err := os.Stat(file)
		if err != nil || info.IsDir() {
			continue
		}
		if !scannedSuffixes[filepath.Ext(file)] || testFile.MatchString(filepath.Base(file)) || pathSkipped(root, file) {
			continue
		}
		if len(filters) > 0 && !underAny(file, filters) {
			continue
		}
		out = append(out, file)
	}
	return out, nil
}

func underAny(path string, filters []string) bool {
	for _, filter := range filters {
		if path == filter || strings.HasPrefix(path, filter+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func scanAll(files []string, allowed []bool, maxPerFile int) []result {
	results := make([]result, len(files))
	if len(files) == 0 {
		return results
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files)) {
		wg.Go(func() {
			for i := range jobs {
				results[i] = scanFile(files[i], allowed, maxPerFile)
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

func report(w io.Writer, title, rule, rubric string, hits []string, total, maxHits int) {
	if total == 0 {
		return
	}
	fmt.Fprintf(w, "\n## %s\nrule: %s\n", title, rule)
	if rubric != "" {
		fmt.Fprintf(w, "verify: %s\n", rubric)
	}
	shown := len(hits)
	if maxHits > 0 && shown > maxHits {
		shown = maxHits
	}
	for _, hit := range hits[:shown] {
		fmt.Fprintln(w, hit)
	}
	if total > shown {
		fmt.Fprintf(w, "... %d more\n", total-shown)
	}
}

type legacyOutput struct {
	TotalFindings int    `json:"totalFindings"`
	Note          string `json:"note"`
	Guides        []struct {
		GuideID string `json:"guideId"`
		Count   int    `json:"count"`
		Rules   []struct {
			RuleID         string `json:"ruleId"`
			Summary        string `json:"summary"`
			VerifierRubric struct {
				KeepWhen []string `json:"keepWhen"`
				DropWhen []string `json:"dropWhen"`
			} `json:"verifierRubric"`
			Findings []struct {
				File        string `json:"file"`
				Line        int    `json:"line"`
				Message     string `json:"message"`
				LineContent string `json:"lineContent"`
			} `json:"findings"`
		} `json:"rules"`
	} `json:"guides"`
}

func runLegacyScan(paths, guides []string, stdout io.Writer) error {
	if len(guides) > 1 {
		return fmt.Errorf("--legacy-scan accepts one --guide id")
	}
	npxArgs := []string{"-y", "modern-web-guidance@latest", "legacy-scan"}
	npxArgs = append(npxArgs, paths...)
	npxArgs = append(npxArgs, "--json")
	if len(guides) == 1 {
		npxArgs = append(npxArgs, "--guide", guides[0])
	}
	cmd := exec.Command("npx", npxArgs...)
	cmd.Env = append(os.Environ(), "DISABLE_TELEMETRY=1")
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errBuf.String())
		if msg != "" {
			return fmt.Errorf("modern-web-guidance legacy-scan: %w: %s", err, msg)
		}
		return fmt.Errorf("modern-web-guidance legacy-scan: %w", err)
	}
	var data legacyOutput
	if err := json.Unmarshal(outBuf.Bytes(), &data); err != nil {
		return fmt.Errorf("parse legacy-scan JSON: %w", err)
	}
	out := bufio.NewWriter(stdout)
	defer out.Flush()
	fmt.Fprintf(out, "Modern Web Guidance legacy-scan: %d findings across %d guides\n", data.TotalFindings, len(data.Guides))
	if data.Note != "" {
		fmt.Fprintf(out, "note: %s\n", data.Note)
	}
	for _, guide := range data.Guides {
		for _, rule := range guide.Rules {
			fmt.Fprintf(out, "\n## %s\nrule: %s: %s\n", guide.GuideID, rule.RuleID, rule.Summary)
			if len(rule.VerifierRubric.KeepWhen) > 0 {
				fmt.Fprintf(out, "verify keep: %s\n", strings.Join(rule.VerifierRubric.KeepWhen, "; "))
			}
			if len(rule.VerifierRubric.DropWhen) > 0 {
				fmt.Fprintf(out, "verify drop: %s\n", strings.Join(rule.VerifierRubric.DropWhen, "; "))
			}
			for _, finding := range rule.Findings {
				content := strings.Join(strings.Fields(finding.LineContent), " ")
				fmt.Fprintf(out, "%s:%d: %s — %s\n", finding.File, finding.Line, content, finding.Message)
			}
		}
	}
	return nil
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, paths, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		fmt.Fprint(stdout, usage)
		return nil
	}
	if opts.legacyScan {
		if len(paths) == 0 {
			paths = []string{"."}
		}
		return runLegacyScan(paths, opts.guides, stdout)
	}
	if len(paths) == 0 {
		if opts.changed {
			paths = []string{"."}
		} else {
			return fmt.Errorf("no files or directories given")
		}
	}
	var files []string
	var total int
	var truncated bool
	if opts.changed {
		files, err = changedFiles(paths)
		if err != nil {
			return err
		}
		total = len(files)
	} else {
		files, total, truncated, err = collectFiles(paths, opts.maxFiles)
		if err != nil {
			return err
		}
	}
	allowed := allowedRules(opts)
	results := scanAll(files, allowed, opts.maxPerFile)
	lineHits := make([][]string, len(lineRules))
	extraHits := make([][]string, extraCount)
	dropped := make([]int, len(lineRules)+extraCount)
	for _, res := range results {
		if res.err != nil {
			return res.err
		}
		for i := range lineHits {
			lineHits[i] = append(lineHits[i], res.line[i]...)
		}
		for i := range extraHits {
			extraHits[i] = append(extraHits[i], res.extra[i]...)
		}
		for i := range dropped {
			dropped[i] += res.dropped[i]
		}
	}

	out := bufio.NewWriter(stdout)
	for i, rule := range lineRules {
		if !allowed[i] {
			continue
		}
		report(out, rule.id, rule.text, rule.rubric, lineHits[i], len(lineHits[i])+dropped[i], opts.maxHits)
	}
	extras := []struct {
		idx  int
		id   string
		text string
	}{
		{extraTranslate, "identifier-no-translate", `Locale & i18n: identifiers and code tokens need translate="no" (check each: IDs, SKUs, codes, tracking numbers)`},
		{extraOverscroll, "overlay-scroll-no-overscroll", "Touch & Interaction: overscroll-behavior: contain in modals/drawers/sheets (scroll container in an overlay file with no overscroll rule)"},
		{extraHeader, "header-max-width", "Content & Layout: use `min-w-*`, not `max-w-*`, on headers whose labels must stay readable"},
		{extraWrap, "unbounded-wrap", "Content & Layout: `break-words` with no line clamp, truncate, or title on the same line (check whether the text is long and repeated in rows)"},
		{extraTable, "inventory-tables-no-fixed-layout", "Content & Layout: table with no `table-fixed`; check whether text columns need set widths"},
		{extraLive, "inventory-live-regions", "Accessibility/Forms: one live announcement per event; check that the same message is not in two live regions"},
		{extraFixed, "inventory-fixed-layers", "Focus States: fixed/sticky layers must not cover focused elements or content; check padding below them at phone width"},
	}
	for _, extra := range extras {
		if !extraAllowed(opts, extra.id) {
			continue
		}
		idx := len(lineRules) + extra.idx
		report(out, extra.id, extra.text, "", extraHits[extra.idx], len(extraHits[extra.idx])+dropped[idx], opts.maxHits)
	}
	if opts.changed && len(files) == 0 {
		fmt.Fprintln(out, "note: no changed UI source files")
	}
	if truncated {
		fmt.Fprintf(out, "\nnote: scanned %d of %d files (--max-files %d)\n", len(files), total, opts.maxFiles)
	}
	return out.Flush()
}

func main() {
	opts, _, err := parseArgs(os.Args[1:])
	if err == nil && opts.help {
		fmt.Print(usage)
		return
	}
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "scan-ui: %v\n", err)
		os.Exit(1)
	}
}
