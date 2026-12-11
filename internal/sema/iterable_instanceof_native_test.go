package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

const iterableInstanceofFixture = "testdata/conformance/iterable_instanceof"

func TestTriggerIterableInstanceofNativeConformance(t *testing.T) {
	for _, row := range iterableInstanceofRows(t, "14") {
		t.Run(row[0], func(t *testing.T) {
			shape := "direct"
			triggerName := "G2DirectIterable"
			if strings.Contains(row[0], "_compound_") {
				shape = "compound"
				triggerName = "G2CompoundIterable"
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"G2Family.cls":           readIterableInstanceofSource(t, "shared-types.cls"),
				triggerName + ".trigger": readIterableInstanceofSource(t, "14-"+shape+".trigger"),
			}, row[1])
			requireIterableInstanceofOutcome(t, result.Diagnostics, row)
		})
	}
}

func iterableInstanceofRows(t *testing.T, probe string) [][]string {
	t.Helper()
	data := readIterableInstanceofSource(t, "org.tsv")
	reader := csv.NewReader(strings.NewReader(data))
	reader.Comma = '	'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var selected [][]string
	for _, row := range rows[1:] {
		if strings.HasPrefix(row[0], "neighbor_g2_"+probe+"_") {
			selected = append(selected, row)
		}
	}
	if len(selected) == 0 {
		t.Fatalf("no native observations for G2-%s", probe)
	}
	return selected
}

func readIterableInstanceofSource(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(iterableInstanceofFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func requireIterableInstanceofOutcome(t *testing.T, diagnostics []diagnostic.Diagnostic, row []string) {
	t.Helper()
	var errors []string
	for _, item := range diagnostics {
		if item.Severity != diagnostic.Error {
			continue
		}
		message := item.NativeMessage
		if message == "" {
			message = item.Message
		}
		if item.Range != nil {
			message = fmt.Sprintf("%d:%d %s", item.Range.Start.Line, item.Range.Start.Column, message)
		}
		errors = append(errors, message)
	}
	got := "ok"
	if len(errors) != 0 {
		got = "compile error: " + strings.Join(errors, " | ")
	}
	compiled := fmt.Sprint(len(errors) == 0)
	if compiled != row[3] || compiled != row[4] || got != row[5] {
		t.Fatalf("compiled=%s, outcome=%q, want compiled=%s, success=%s, outcome=%q", compiled, got, row[3], row[4], row[5])
	}
}

func TestQualifiedIterableInstanceof(t *testing.T) {
	b, err := os.ReadFile("testdata/conformance/iterable-instanceof-diagnostic/neighbor-same-named/DiagProbe.cls")
	if err != nil {
		t.Fatal(err)
	}
	for _, spelling := range []string{"Iterable<", "System.Iterable<"} {
		source := strings.Replace(string(b), "instanceof Iterable<", "instanceof "+spelling, 1)
		r := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"DiagProbe.cls": source}, "62.0")
		const want = "Operation instanceof is always true since an instance of List<DiagProbe.BaseClass> is always an instance of System.Iterable<DiagProbe.BaseClass>"
		if len(r.Diagnostics) != 1 || r.Diagnostics[0].NativeMessage != want {
			t.Errorf("%s: %v", spelling, r.Diagnostics)
		}
	}
	shadow := strings.Replace(string(b), "public virtual class BaseClass", "public class Iterable {}\n    public virtual class BaseClass", 1)
	for _, spelling := range []string{"Iterable<", "System.Iterable<"} {
		source := strings.Replace(shadow, "instanceof Iterable<", "instanceof "+spelling, 1)
		r := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"DiagProbe.cls": source}, "62.0")
		always := false
		for _, d := range r.Diagnostics {
			if strings.Contains(d.NativeMessage, "Operation instanceof is always true") {
				always = true
			}
		}
		if always != (spelling == "System.Iterable<") {
			t.Errorf("nested Iterable, target %s: %v", spelling, r.Diagnostics)
		}
	}
}
