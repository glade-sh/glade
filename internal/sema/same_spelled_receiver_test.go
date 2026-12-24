package sema

import (
	"slices"
	"strings"
	"testing"
)

// A parameter or field spelled Contact is the receiver of Contact.SObjectType,
// as a local is, and a record has no such member. Static code does not see the
// field.
//
// NATIVE SameParam SameField StatInstTok ../apextest/testdata/conformance/variable-over-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestSameSpelledParameterAndFieldHideSObjectTypeToken(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `public class Probe {
  public Contact Contact;
  public static Schema.SObjectType fromParameter(Contact Contact) {
    Schema.SObjectType token = Contact.SObjectType;
    return token;
  }
  public Schema.SObjectType fromField() {
    Schema.SObjectType token = Contact.SObjectType;
    return token;
  }
  public static Schema.SObjectType fromType() {
    Schema.SObjectType token = Contact.SObjectType;
    return token;
  }
}`,
	}, "67.0")
	var lines []int
	for _, d := range result.Diagnostics {
		if d.NativeMessage != "Variable does not exist: SObjectType" || d.Range == nil {
			t.Fatalf("unexpected diagnostic: %#v", d)
		}
		lines = append(lines, d.Range.Start.Line)
	}
	if !slices.Equal(lines, []int{4, 8}) {
		t.Fatalf("missing token reported on lines %v, want 4 and 8", lines)
	}
}

// A parameter spelled like its SObject type in another case is the receiver
// of Account.Name, so the element is the String field value, not the field
// token (native M1 S05: read(Contact contact) { return Contact.Email; } returns
// the parameter's Email at 62.0 and 67.0). Without that binding Account.Name
// stays the token (M1 S14).
func TestSameSpelledParameterIsFieldValueInTokenInitializer(t *testing.T) {
	shadowed := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `public class Probe {
  public static void run(Account account) {
    List<SObjectField> fields = new List<SObjectField>{ Account.Name };
  }
}`,
	}, "67.0")
	if !shadowed.HasErrors() {
		t.Fatal("Account.Name through the account parameter is the String value; the SObjectField initializer must be rejected")
	}
	plain := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `public class Probe {
  public static void run(Account acct) {
    List<SObjectField> fields = new List<SObjectField>{ Account.Name };
  }
}`,
	}, "67.0")
	if plain.HasErrors() {
		t.Fatalf("Account.Name with no account binding is the field token: %#v", plain.Diagnostics)
	}
}

// The IR "Variable does not exist: SObjectType" rejection is the only error
// on the rejected expression (M1 S109 keeps one native error), but errors on
// other expressions of the same line survive: a GLADESEMA018 on another
// initializer and the GLADESEMA019 for a value returned from a void method.
// No capture backs dropping them.
func TestSameSpelledSObjectTypeRejectionKeepsSameLineErrors(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `public class Probe {
  public static void run() {
    Contact contact = new Contact(LastName = 'x');
    Integer t = Contact.SObjectType; Integer n = 'x'; return 1;
  }
}`,
	}, "67.0")
	rejections, otherAssignments, voidReturns := 0, 0, 0
	for _, d := range result.Diagnostics {
		text := d.Message + " " + d.NativeMessage
		switch {
		case strings.Contains(text, "Variable does not exist: SObjectType"):
			rejections++
		case strings.Contains(text, "Schema.SObjectType"):
			t.Fatalf("second error on the rejected Contact.SObjectType expression: %#v", d)
		case d.Code == "GLADESEMA018":
			otherAssignments++
		case d.Code == "GLADESEMA019":
			voidReturns++
		}
	}
	if rejections != 1 || otherAssignments == 0 || voidReturns == 0 {
		t.Fatalf("want one SObjectType rejection plus the same-line GLADESEMA018 and GLADESEMA019: %#v", result.Diagnostics)
	}
}

// The rejection's range covers the written expression even when whitespace,
// a line break or a comment separates the parts, so the text-path type error
// on the same initializer is still dropped and only native's one error stays
// (M1 S109 shape). Unrelated same-line errors survive.
func TestSameSpelledSObjectTypeRejectionSpansSpacedExpression(t *testing.T) {
	for _, read := range []string{"Contact .SObjectType", "Contact\n    .SObjectType", "Contact /*c*/ .SObjectType"} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Probe.cls": "public class Probe {\n  public static void run() {\n    Contact contact = new Contact(LastName = 'x');\n    Integer descriptiveTokenName = " + read + "; Integer n = 'x'; return 1;\n  }\n}",
		}, "67.0")
		rejections, otherAssignments, voidReturns := 0, 0, 0
		for _, d := range result.Diagnostics {
			text := d.Message + " " + d.NativeMessage
			switch {
			case strings.Contains(text, "Variable does not exist: SObjectType"):
				rejections++
			case strings.Contains(text, "Schema.SObjectType"):
				t.Fatalf("%q: second error on the rejected expression: %#v", read, d)
			case d.Code == "GLADESEMA018":
				otherAssignments++
			case d.Code == "GLADESEMA019":
				voidReturns++
			}
		}
		if rejections != 1 || otherAssignments == 0 || voidReturns == 0 {
			t.Fatalf("%q: want one SObjectType rejection plus the same-line GLADESEMA018 and GLADESEMA019: %#v", read, result.Diagnostics)
		}
	}
}

// A record with the name of its object keeps every path that the object has: a
// child relationship named Fields, and a parent whose name is also a class of
// the project. A variable whose name is no type is not looked at.
func TestSameSpelledRecordKeepsItsPaths(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"User.cls": `public class User { public String other; }`,
		"Probe.cls": `public class Probe {
  public static Object read(EntityDefinition entityDefinition, EntityDefinition row, ApexClass apexClass) {
    Integer size = entityDefinition.Fields.size() + row.Fields.size();
    return apexClass.CreatedBy.Username;
  }
  public static Object parent(ServiceAppointment serviceAppointment) {
    return serviceAppointment.WorkType.Name;
  }
}`,
	}, "67.0")
	for _, d := range result.Diagnostics {
		if strings.Contains(d.NativeMessage, "Variable does not exist: ") {
			t.Errorf("record path refused: %s", d.NativeMessage)
		}
	}
}
