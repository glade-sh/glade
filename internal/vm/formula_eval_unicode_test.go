package vm

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFormulaEvalPreservesUnicodeAtASCIICap(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	instance := Object("FormulaEval.FormulaInstance")
	instance.Fields["returnType"] = String("STRING")
	want := strings.Repeat("a", 1299) + "é"
	got, ok, err := machine.evaluateFormulaInstanceValue(instance, Object("Account"), "\""+want+"\"")
	if err != nil || !ok {
		t.Fatalf("formula evaluation: ok=%t, err=%v", ok, err)
	}
	if !utf8.ValidString(got.Text) || got.Text != want {
		t.Fatalf("formula result changed: got %d bytes (valid UTF-8: %t), want %d bytes", len(got.Text), utf8.ValidString(got.Text), len(want))
	}
}

func TestFormulaEvalCapsMixedText(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod.APIVersion = "62.0"
	instance := Object("FormulaEval.FormulaInstance")
	instance.Fields["returnType"] = String("STRING")
	for _, prefix := range []string{strings.Repeat("a", 1300), "é" + strings.Repeat("a", 1299)} {
		got, ok, err := machine.evaluateFormulaInstanceValue(instance, Object("Account"), `"`+prefix+"é"+`"`)
		if err != nil || !ok || got.Text != prefix {
			t.Errorf("capped formula result has %d bytes, want %d; ok=%t err=%v", len(got.Text), len(prefix), ok, err)
		}
	}
}
