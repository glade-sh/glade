package server

import (
	"net/http"
	"strings"
	"testing"

	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// A project without any trigger still asks the validation rule of a parent whose
// roll-up a data API save changes, also when a workflow makes the change.
// NATIVE apextest/testdata/conformance/parent_refusal/org.tsv has the refusal by a
// rule through Apex.
func TestDetailSaveAsksTheRuleOfItsMaster(t *testing.T) {
	const object = `<CustomObject><label>X</label><pluralLabel>Xs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus>`
	host := newAsyncDrainHostWithFiles(t, "62.0", map[string]string{
		"objects/Master__c/Master__c.object-meta.xml":       object + `<sharingModel>ReadWrite</sharingModel></CustomObject>`,
		"objects/Master__c/fields/Total__c.field-meta.xml":  `<CustomField><fullName>Total__c</fullName><label>Total</label><type>Summary</type><summarizedField>Detail__c.Amount__c</summarizedField><summaryForeignKey>Detail__c.Master__c</summaryForeignKey><summaryOperation>sum</summaryOperation></CustomField>`,
		"objects/Detail__c/Detail__c.object-meta.xml":       object + `<sharingModel>ControlledByParent</sharingModel></CustomObject>`,
		"objects/Detail__c/fields/Amount__c.field-meta.xml": `<CustomField><fullName>Amount__c</fullName><label>Amount</label><type>Number</type><precision>10</precision><scale>0</scale></CustomField>`,
		"objects/Detail__c/fields/Master__c.field-meta.xml": `<CustomField><fullName>Master__c</fullName><label>Master</label><type>MasterDetail</type><referenceTo>Master__c</referenceTo><relationshipName>Details</relationshipName><relationshipOrder>0</relationshipOrder></CustomField>`,
		"objects/Free__c/Free__c.object-meta.xml":           object + `<sharingModel>ReadWrite</sharingModel></CustomObject>`,
	})
	// The host brings a trigger of its own.
	clear(host.handler.runtime.Triggers)
	schema, err := gladeschema.LoadProject(host.handler.Source.Project)
	if err != nil {
		t.Fatal(err)
	}
	for name, describe := range sobject.BuildDescribeRegistry(schema).Objects {
		if strings.HasSuffix(name, "__c") {
			host.org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: map[storage.ID]storage.Record{}}
		}
	}
	master, detail := host.org.Objects["Master__c"], host.org.Objects["Detail__c"]
	master.Definition.ValidationRules = []storage.ValidationRule{{Name: "Limit", Active: true, ErrorConditionFormula: "Total__c > 5", ErrorMessage: "over the limit"}}
	detail.Definition.WorkflowRules = []storage.WorkflowRule{{Name: "Raise", Active: true, Formula: `Name = "raise"`, FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Raise", Field: "Amount__c", LiteralValue: "10"}}}}
	host.org.Objects["Master__c"], host.org.Objects["Detail__c"] = master, detail
	host.org.ClearRuntimeSchemaStamp()

	saveRecord(t, host.handler, "Master__c", `{"Name":"M"}`)
	saveRecord(t, host.handler, "Free__c", `{"Name":"F"}`)
	var id string
	for key := range host.org.Objects["Master__c"].Records {
		id = string(key)
	}
	row := func(name, amount string) string {
		return `{"Name":"` + name + `","Amount__c":` + amount + `,"Master__c":"` + id + `"}`
	}
	check := func(want string, details int) {
		t.Helper()
		// A request's 3 is 3.0 in a field without decimal places, and a total keeps the
		// places of its amounts. NATIVE request_values/org.tsv ValueTrig__c whole_text,
		// apextest/testdata/conformance/total_places/org.tsv
		if got := host.org.Objects["Master__c"].Records[storage.ID(id)].Fields["Total__c"]; got.Decimal != want {
			t.Errorf("total %+v, want %s", got, want)
		}
		if n := len(host.org.Objects["Detail__c"].Records); n != details {
			t.Errorf("%d details, want %d", n, details)
		}
	}
	saveRecord(t, host.handler, "Detail__c", row("low", "3"))
	check("3.0", 1)
	for name, body := range map[string]string{"direct": row("high", "4"), "workflow": row("raise", "1")} {
		if got := sendJSON(t, host.handler, http.MethodPost, "/services/data/v62.0/sobjects/Detail__c/", body); !strings.Contains(got, "over the limit") {
			t.Errorf("%s: %.300s", name, got)
		}
		check("3.0", 1)
	}
	var line string
	for key := range host.org.Objects["Detail__c"].Records {
		line = string(key)
	}
	if got := sendJSON(t, host.handler, http.MethodPatch, "/services/data/v62.0/sobjects/Detail__c/"+line, `{"Name":"raise"}`); !strings.Contains(got, "over the limit") {
		t.Errorf("update: %.300s", got)
	}
	check("3.0", 1)
	collection := `{"allOrNone":false,"records":[{"attributes":{"type":"Detail__c"},"Name":"high","Amount__c":9,"Master__c":"` + id + `"},{"attributes":{"type":"Free__c"},"Name":"other"}]}`
	if got := sendJSON(t, host.handler, http.MethodPost, "/services/data/v62.0/composite/sobjects", collection); !strings.Contains(got, "over the limit") || !strings.Contains(got, `"success":true`) {
		t.Errorf("collection: %.400s", got)
	}
	check("3.0", 1)
}
