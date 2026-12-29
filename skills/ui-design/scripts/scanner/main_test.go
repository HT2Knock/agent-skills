package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReportsPartFourRules(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Card.tsx")
	source := `export function Card() {
	return (
		<div className="bg-grid p-4 rounded-2xl">
			<p>Oops! Something went wrong. Please try again later.</p>
			<button className="opacity-0 animate-fade-in">Book now →</button>
		</div>
	);
}
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"## generic-error",
		"## button-arrow",
		"## grid-background",
		"## fade-in-entrance",
		"Card.tsx:4: <p>Oops! Something went wrong. Please try again later.</p>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunSkipsCleanFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Clean.tsx")
	source := `export function Clean() {
	return <button className="rounded-lg px-4">Save changes</button>;
}
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("expected no findings, got:\n%s", out.String())
	}
}

func TestRunReportsModernWebGuidanceCssRules(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "styles.css")
	source := `.a { background-image: -webkit-image-set(url(a.png) 1x); }
.b { -webkit-mask-image: linear-gradient(black, transparent); }
.c { filter: invert(1) sepia(1) saturate(5) hue-rotate(180deg); }
.d::-webkit-scrollbar { display: none; }
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"## deliver-optimized-decorative-images",
		"## complex-shapes",
		"## icons",
		"## customize-scrollbar-color-and-thickness",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunSkipsModernWebGuidanceFallbacks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fallbacks.css")
	source := `.a { background-image: -webkit-image-set(url(a.png) 1x); background-image: image-set(url(a.png) 1x); }
.b { -webkit-mask: url(m.svg); mask: url(m.svg); }
.c { -webkit-mask-image: -webkit-radial-gradient(white, black); }
.d { filter: invert(1) sepia(1) saturate(0) hue-rotate(180deg); }
.e { scrollbar-width: none; }
.e::-webkit-scrollbar { display: none; }
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("expected no findings, got:\n%s", out.String())
	}
}

func TestRunReportsWindowAndCssGuideRules(t *testing.T) {
	dir := t.TempDir()
	tsx := filepath.Join(dir, "Progress.tsx")
	source := `export function Progress() {
	return (
		<div
			role="progressbar"
			aria-valuenow={10}
			aria-valuemin={0}
			aria-valuemax={100}
		/>
	);
}
export function Toggle() {
	return <input type="checkbox" role="switch" />;
}
`
	if err := os.WriteFile(tsx, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	css := filepath.Join(dir, "form.css")
	cssSource := `input:invalid { border-color: red; }
.async-hide { opacity: 0 !important; }
`
	if err := os.WriteFile(css, []byte(cssSource), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"## progress", "## switch", "## validate-input-after-interaction", "## flicker-free-client-side-ab-testing"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunGuideFilterAndCaps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Bad.tsx")
	source := `<button>Go →</button>
<p>Go →</p>
<p>Go →</p>
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"--guide", "button-arrow", "--max-per-file", "1", dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "## button-arrow") || strings.Contains(got, "## generic-error") {
		t.Errorf("guide filter failed:\n%s", got)
	}
	if strings.Count(got, "Bad.tsx:") != 1 || !strings.Contains(got, "... 2 more") {
		t.Errorf("per-file cap failed:\n%s", got)
	}
}

func TestRunSkipsDocsAndHonorsMaxFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.tsx", "b.tsx"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("<p>Go →</p>\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	docs := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docs, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "demo.tsx"), []byte("<p>Go →</p>\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"--max-files", "1", dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if strings.Contains(got, "demo.tsx") {
		t.Errorf("docs dir was scanned:\n%s", got)
	}
	if !strings.Contains(got, "note: scanned 1 of 2 files") {
		t.Errorf("max-files note missing:\n%s", got)
	}
}

func TestRunReportsEyebrowCaps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Header.tsx")
	source := `<span className="uppercase tracking-widest">Orders</span>
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{dir}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "## eyebrow-caps") {
		t.Errorf("expected eyebrow-caps hit, got:\n%s", out.String())
	}
}
