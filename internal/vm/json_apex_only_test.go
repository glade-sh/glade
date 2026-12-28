package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The Owner rows (g2p_json_owner_envelopes) cover JSON.deserialize only, so an
// action parameter keeps accepting these envelopes.
func TestOwnerEnvelopeActionParameterStaysAccepted(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	for _, name := range []string{"Case", "Task", "User"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, owner := range []map[string]any{{}, {"attributes": map[string]any{"type": "Bogus__c"}}, {"Name": "Ada"}} {
		raw := map[string]any{"Owner": owner}
		if _, err := machine.lightningParameterValue("Case", raw, Method{APIVersion: "68.0"}, true, true, true); err != nil {
			t.Fatalf("%v: %v", owner, err)
		}
	}
}

// JSONParser keeps returning null for a bare null document; the captured
// rejections are JSON.deserialize rows.
func TestJSONParserReadValueAsNullTime(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
JSONParser p = JSON.createParser('null');
p.nextToken();
System.assertEquals(null, p.readValueAs(Time.class));
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}
