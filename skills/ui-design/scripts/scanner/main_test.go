package main

import (
	"bytes"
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
	if err := run([]string{dir}, &out); err != nil {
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
	if err := run([]string{dir}, &out); err != nil {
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
	if err := run([]string{dir}, &out); err != nil {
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
	if err := run([]string{dir}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("expected no findings, got:\n%s", out.String())
	}
}
