package cliui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestWriteDiagnosticsSeveritiesPlain(t *testing.T) {
	diags := []diagnostic.Diagnostic{
		{Severity: diagnostic.Error, Code: "E1", Message: "boom", File: "a.cls", Range: &diagnostic.Range{Start: diagnostic.Position{Line: 3, Column: 7}}},
		{Severity: diagnostic.Warning, Message: "careful", File: "b.cls"},
		{Severity: diagnostic.Info, Code: "I1", Message: "fyi"},
	}
	var buf bytes.Buffer
	if err := WriteDiagnostics(&buf, NewPlainTheme(), diags); err != nil {
		t.Fatal(err)
	}
	want := "  ✗  a.cls:3:7\n     error[E1]: boom\n\n" +
		"  ⚠  b.cls:\n     warning: careful\n\n" +
		"  ·  \n     info[I1]: fyi\n"
	if buf.String() != want {
		t.Fatalf("output = %q, want %q", buf.String(), want)
	}
}

func TestWriteDiagnosticsColor(t *testing.T) {
	th := Theme{Color: true, GlyphFail: "x", GlyphWarn: "w"}
	diags := []diagnostic.Diagnostic{
		{Severity: diagnostic.Error, Code: "E1", Message: "m", File: "f"},
		{Severity: diagnostic.Warning, Message: "m", File: "f"},
		{Severity: diagnostic.Info, Message: "m", File: "f"},
	}
	var buf bytes.Buffer
	if err := WriteDiagnostics(&buf, th, diags); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{th.Red("error"), th.Yellow("warning"), th.Dim("info"), th.Magenta("[E1]")} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output missing %q: %q", want, buf.String())
		}
	}
}

type failAfterWriter struct{ n int }

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.n <= 0 {
		return 0, errors.New("write failed")
	}
	w.n--
	return len(p), nil
}

func TestWriteDiagnosticsPropagatesWriteErrors(t *testing.T) {
	diags := []diagnostic.Diagnostic{
		{Severity: diagnostic.Error, Message: "a", File: "f"},
		{Severity: diagnostic.Error, Message: "b", File: "f"},
	}
	for n := 0; n < 5; n++ {
		if err := WriteDiagnostics(&failAfterWriter{n: n}, NewPlainTheme(), diags); err == nil {
			t.Errorf("n=%d: expected write error", n)
		}
	}
}

func TestCountAndSummarizeDiagnostics(t *testing.T) {
	diags := []diagnostic.Diagnostic{
		{Severity: diagnostic.Error}, {Severity: diagnostic.Error},
		{Severity: diagnostic.Warning}, {Severity: diagnostic.Info},
	}
	errs, warns := CountDiagnosticsBySeverity(diags)
	if errs != 2 || warns != 1 {
		t.Fatalf("counts = %d, %d", errs, warns)
	}
	tests := []struct {
		total, errs, warns int
		want               string
	}{
		{0, 0, 0, "no diagnostics"},
		{1, 0, 0, "1 diagnostic"},
		{3, 0, 0, "3 diagnostics"},
		{1, 1, 0, "1 diagnostic (1 error)"},
		{4, 2, 1, "4 diagnostics (2 errors, 1 warning)"},
		{3, 0, 3, "3 diagnostics (3 warnings)"},
	}
	for _, tt := range tests {
		if got := FormatDiagnosticSummary(tt.total, tt.errs, tt.warns); got != tt.want {
			t.Errorf("FormatDiagnosticSummary(%d,%d,%d) = %q, want %q", tt.total, tt.errs, tt.warns, got, tt.want)
		}
	}
}

func TestWriteCLIError(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCLIError(&buf, nil); err != nil || buf.Len() != 0 {
		t.Fatalf("nil error wrote %q, err %v", buf.String(), err)
	}
	t.Setenv("NO_COLOR", "1")
	if err := WriteCLIError(&buf, errors.New("bad flag")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "glade: bad flag") || !strings.Contains(buf.String(), "Run glade help for usage.") {
		t.Fatalf("output = %q", buf.String())
	}
	if err := WriteCLIError(&failAfterWriter{}, errors.New("x")); err == nil {
		t.Fatal("expected first write error")
	}
	if err := WriteCLIError(&failAfterWriter{n: 1}, errors.New("x")); err == nil {
		t.Fatal("expected second write error")
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := PadVisible("ab", 5); got != "ab   " {
		t.Errorf("PadVisible = %q", got)
	}
	if got := PadVisible("abcdef", 3); got != "abcdef" {
		t.Errorf("PadVisible no-op = %q", got)
	}
	if got := FormatRow(NewPlainTheme(), "✓", " label ", ""); got != "  ✓  label" {
		t.Errorf("FormatRow empty value = %q", got)
	}
	if got := FormatRow(NewPlainTheme(), "✓", "label", " v "); got != "  ✓  label                     v" {
		t.Errorf("FormatRow = %q", got)
	}
	if got := FormatSeparator(3); got != "───" {
		t.Errorf("FormatSeparator = %q", got)
	}
	if got := FormatSeparator(0); len([]rune(got)) != defaultBoxWidth {
		t.Errorf("FormatSeparator default width = %d", len([]rune(got)))
	}
	if got := wrapVisible("   ", 20); got != nil {
		t.Errorf("wrapVisible blank = %v", got)
	}
	if got := wrapVisible("one\n\ntwo", 20); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Errorf("wrapVisible = %v", got)
	}
	if got := FormatCount(1, "file", ""); got != "1 file" {
		t.Errorf("FormatCount singular = %q", got)
	}
	if got := FormatCount(2, "file", ""); got != "2 files" {
		t.Errorf("FormatCount default plural = %q", got)
	}
	if got := FormatCount(0, "box", "boxes"); got != "0 boxes" {
		t.Errorf("FormatCount plural = %q", got)
	}
	if StatusText(true, "", "") != "passed" || StatusText(false, "", "") != "failed" ||
		StatusText(true, "ok", "") != "ok" || StatusText(false, "", "bad") != "bad" {
		t.Error("StatusText mismatch")
	}
	if got := formatCheckCount(1, "file"); got != "1 file" {
		t.Errorf("formatCheckCount = %q", got)
	}
	if got := formatCheckCount(3, "file"); got != "3 files" {
		t.Errorf("formatCheckCount = %q", got)
	}
	if got := (Theme{Color: true}).Bold("x"); got != "\x1b[1mx\x1b[0m" {
		t.Errorf("Bold = %q", got)
	}
}

func TestFlagHelpNamesAndDisplay(t *testing.T) {
	f := FlagHelp{Name: "--json", Aliases: []string{"-j"}, Value: "<f>"}
	if got := f.Names(); len(got) != 2 || got[0] != "--json" || got[1] != "-j" {
		t.Errorf("Names = %v", got)
	}
	if got := f.Display(); got != "--json, -j <f>" {
		t.Errorf("Display = %q", got)
	}
	if got := (FlagHelp{Name: "--x"}).Display(); got != "--x" {
		t.Errorf("Display = %q", got)
	}
}

func TestCommandReferenceLookup(t *testing.T) {
	refs := CommandReferences()
	names := CommandNames()
	if len(refs) == 0 || len(refs) != len(names) {
		t.Fatalf("refs=%d names=%d", len(refs), len(names))
	}
	refs[0].Name = "mutated"
	if CommandReferences()[0].Name == "mutated" {
		t.Fatal("CommandReferences must return a copy")
	}
	ref, ok := FindCommandHelp(names[0])
	if !ok || ref.Name != names[0] {
		t.Fatalf("FindCommandHelp(%q) = %v, %v", names[0], ref, ok)
	}
	if _, ok := FindCommandHelp("no-such-command"); ok {
		t.Fatal("unexpected command")
	}
	if text := GovernorHelpText(); !strings.HasPrefix(text, "Governor options:") {
		t.Fatalf("GovernorHelpText = %q", text[:20])
	}
}

func TestWriteHelpTopics(t *testing.T) {
	writers := map[string]struct {
		fn   func(*bytes.Buffer) error
		want string
	}{
		"help":      {func(b *bytes.Buffer) error { return WriteHelp(b) }, "Start here:"},
		"commands":  {func(b *bytes.Buffer) error { return WriteCommandsHelp(b) }, "Glade commands"},
		"workflows": {func(b *bytes.Buffer) error { return WriteWorkflowsHelp(b) }, "Local check loop:"},
		"support":   {func(b *bytes.Buffer) error { return WriteSupportHelp(b) }, "Glade support"},
		"exit":      {func(b *bytes.Buffer) error { return WriteExitCodesHelp(b) }, "Exit codes"},
		"test":      {func(b *bytes.Buffer) error { return WriteTestHelp(b) }, "glade test"},
		"nocmd":     {func(b *bytes.Buffer) error { return WriteCommandHelp(b, nil) }, "Start here:"},
		"unknown":   {func(b *bytes.Buffer) error { return WriteCommandHelp(b, []string{"zzz"}) }, "Start here:"},
	}
	for name, tt := range writers {
		var buf bytes.Buffer
		if err := tt.fn(&buf); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if !strings.Contains(buf.String(), tt.want) {
			t.Errorf("%s output missing %q", name, tt.want)
		}
	}
}

func TestWriteHelpPropagatesWriteErrors(t *testing.T) {
	fns := map[string]func(*failAfterWriter) error{
		"help":     func(w *failAfterWriter) error { return WriteHelp(w) },
		"commands": func(w *failAfterWriter) error { return WriteCommandsHelp(w) },
		"errcode":  func(w *failAfterWriter) error { return WriteErrorCodeHelp(w, "GLADEPARSE000") },
		"cmd":      func(w *failAfterWriter) error { return WriteCommandHelp(w, []string{"completion"}) },
	}
	for name, fn := range fns {
		if err := fn(&failAfterWriter{}); err == nil {
			t.Errorf("%s: expected error on first write", name)
		}
		// Every prefix of successful writes must eventually surface the failure.
		for n := 1; n < 80; n++ {
			if err := fn(&failAfterWriter{n: n}); err == nil {
				break
			}
		}
	}
}

func TestWriteErrorCodeHelp(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteErrorCodeHelp(&buf, " gladeparse000 "); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"GLADEPARSE000 — Apex parse failed", "Why:", "Try:", "https://glade.sh/guide/errors#gladeparse000"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("missing %q in %q", want, buf.String())
		}
	}
	if err := WriteErrorCodeHelp(&buf, "NOPE"); err == nil || !strings.Contains(err.Error(), `unknown error code "NOPE"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteCommandHelpSections(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var buf bytes.Buffer
	if err := WriteCommandHelp(&buf, []string{"completion"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "glade completion") || !strings.Contains(buf.String(), "Install:") ||
		!strings.Contains(buf.String(), "Usage:") {
		t.Fatalf("output = %q", buf.String())
	}
	for _, ref := range CommandReferences() {
		var b bytes.Buffer
		if err := WriteCommandHelp(&b, []string{ref.Name}); err != nil {
			t.Fatalf("%s: %v", ref.Name, err)
		}
		if !strings.Contains(b.String(), "glade "+ref.Name) {
			t.Errorf("%s: header missing", ref.Name)
		}
	}
}
