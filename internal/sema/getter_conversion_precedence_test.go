package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestGetterConversionKeepsSObjectTypeReadPrecedence(t *testing.T) {
	const source = `public class ProbeGetter {
    public Integer pickedValue {
        get {
            Contact contact = new Contact(LastName = 'x');
            return Contact.SObjectType;
        }
    }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"ProbeGetter.cls": source}, "67.0")
	var errors []diagnostic.Diagnostic
	for _, d := range result.Diagnostics {
		if d.Severity == diagnostic.Error {
			errors = append(errors, d)
		}
	}
	if len(errors) != 1 || errors[0].NativeMessage != "Variable does not exist: SObjectType" {
		t.Fatalf("expected one SObjectType access error, got %+v", errors)
	}
	const token = "Contact.SObjectType"
	start := strings.Index(source, token)
	want := semaRange(source, start, start+len(token))
	if r := errors[0].Range; r == nil || *r != *want {
		t.Fatalf("expected error range %v, got %v", want, r)
	}
	if pos := errors[0].NativePosition; pos == nil || pos.Line != 5 || pos.Column != 28 {
		t.Fatalf("expected native caret at 5:28, got %v", pos)
	}
}
