package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestJSONSerializeAddressClassLiteralKeepsCompoundTargetPrivate(t *testing.T) {
	org := testDataOrg()
	org.APIVersion = "67.0"
	storage.EnsureStandardObject(&org, "Address")
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`
Type literal = Address.class;
String encoded = JSON.serialize(literal);
Address compound = (Address) JSON.deserialize('{"city":"Brackenford"}', literal);
System.assertEquals('Brackenford', compound.city);
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if encoded := result.Vars["encoded"].Text; strings.Contains(encoded, "__gladeJSONCompoundAddressClassLiteral") {
		t.Fatalf("Address.class JSON contains VM metadata: %s", encoded)
	}
}
