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
