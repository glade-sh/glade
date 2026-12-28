package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// restReviewProject serves a custom object with lookups to Account and Case,
// roll-ups, formulas and a metadata relationship.
func restReviewProject(t *testing.T) func(method, path, body string) map[string]any {
	t.Helper()
	root := t.TempDir()
	objects := filepath.Join(root, "force-app/main/default/objects")
	const head = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	object := func(name string) {
		writeServerTestFile(t, filepath.Join(objects, name, name+".object-meta.xml"), `<CustomObject`+head+`<label>`+name+`</label><pluralLabel>`+name+`</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	}
	field := func(object, name, body string) {
		writeServerTestFile(t, filepath.Join(objects, object, "fields", name+".field-meta.xml"), `<CustomField`+head+`<fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label>`+body+`</CustomField>`)
	}
	object("Dx__c")
	object("DxChild__c")
	lookup := func(target, children string) string {
		return `<type>Lookup</type><referenceTo>` + target + `</referenceTo><relationshipName>` + children + `</relationshipName>`
	}
	field("Dx__c", "Account__c", lookup("Account", "DxA"))
	field("Dx__c", "Case__c", lookup("Case", "DxC"))
	field("DxChild__c", "Parent__c", `<type>MasterDetail</type><referenceTo>Dx__c</referenceTo><relationshipName>Children</relationshipName>`)
	field("DxChild__c", "Money__c", `<type>Currency</type><precision>10</precision><scale>2</scale>`)
	field("DxChild__c", "Amount__c", `<type>Number</type><precision>10</precision><scale>0</scale>`)
	field("DxChild__c", "Day__c", `<type>Date</type>`)
	rollup := func(name, operation, of string) {
		summarized := ""
		if of != "" {
			summarized = `<summarizedField>DxChild__c.` + of + `</summarizedField>`
		}
		field("Dx__c", name, `<type>Summary</type><summaryForeignKey>DxChild__c.Parent__c</summaryForeignKey><summaryOperation>`+operation+`</summaryOperation>`+summarized)
	}
	rollup("Count__c", "count", "")
	rollup("Total__c", "sum", "Amount__c")
	rollup("Paid__c", "sum", "Money__c")
	rollup("First__c", "min", "Day__c")
	field("Dx__c", "Twice__c", `<type>Number</type><precision>10</precision><scale>0</scale><formula>2</formula>`)
	field("Dx__c", "Flag__c", `<type>Checkbox</type><formula>true</formula>`)
	writeServerTestFile(t, filepath.Join(objects, "Dx__c/listViews/Parents.listView-meta.xml"), `<ListView`+head+`<fullName>Parents</fullName><columns>NAME</columns><columns>Account__c</columns><columns>Case__c</columns><filterScope>Everything</filterScope><label>Parents</label></ListView>`)
	object("DxSetting__mdt")
	field("DxSetting__mdt", "Entity__c", `<type>MetadataRelationship</type><referenceTo>EntityDefinition</referenceTo><relationshipName>Settings</relationshipName>`)
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(typesys.Build(p, sch))
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewWithSource(&org, source)
	return func(method, path, body string) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/services/data/v67.0/"+path, strings.NewReader(body)))
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); rec.Code >= http.StatusMultipleChoices || err != nil {
			t.Fatalf("%s %s status=%d err=%v body=%s", method, path, rec.Code, err, rec.Body.String())
		}
		return out
	}
}

func restFieldsByName(t *testing.T, payload map[string]any) map[string]map[string]any {
	t.Helper()
	fields := map[string]map[string]any{}
	for _, entry := range payload["fields"].([]any) {
		field := entry.(map[string]any)
		fields[field["name"].(string)] = field
	}
	return fields
}

// A lookup column shows the name field of its target, and the results hold it.
func TestRESTListViewLookupColumns(t *testing.T) {
	call := restReviewProject(t)
	account := call(http.MethodPost, "sobjects/Account", `{"Name":"Acme"}`)["id"].(string)
	call(http.MethodPost, "sobjects/Dx__c", `{"Name":"one","Account__c":"`+account+`"}`)
	var paths []string
	for _, column := range call(http.MethodGet, "sobjects/Dx__c/listviews/Parents/describe", "")["columns"].([]any) {
		paths = append(paths, column.(map[string]any)["fieldNameOrPath"].(string))
	}
	all := " " + strings.Join(paths, " ") + " "
	for _, want := range []string{"Account__r.Name", "Case__r.CaseNumber", "Account__c", "Case__c"} {
		if !strings.Contains(all, " "+want+" ") {
			t.Errorf("columns %v lack %s", paths, want)
		}
	}
	records := call(http.MethodGet, "sobjects/Dx__c/listviews/Parents/results", "")["records"].([]any)
	record := records[0].(map[string]any)
	parent, _ := record["Account__r"].(map[string]any)
	if record["Name"] != "one" || record["Account__c"] != account || parent["Name"] != "Acme" {
		t.Errorf("record = %v", record)
	}
	if value, present := record["Case__r"]; !present || value != nil {
		t.Errorf("record without a case = %v", record)
	}
}

// NATIVE cmdt_describe_flags/org.tsv: a metadata relationship is a STRING of
// length 255.
func TestRESTDescribeMetadataRelationship(t *testing.T) {
	call := restReviewProject(t)
	field := restFieldsByName(t, call(http.MethodGet, "sobjects/DxSetting__mdt/describe", ""))["Entity__c"]
	if field["type"] != "string" || field["length"] != float64(255) || field["byteLength"] != float64(765) {
		t.Errorf("Entity__c = %v %v %v", field["type"], field["length"], field["byteLength"])
	}
}

// A roll-up and a formula have the type of their result.
func TestRESTDescribeResultTypes(t *testing.T) {
	call := restReviewProject(t)
	fields := restFieldsByName(t, call(http.MethodGet, "sobjects/Dx__c/describe", ""))
	for name, want := range map[string]string{
		"Count__c": "double", "Total__c": "double", "Paid__c": "currency", "First__c": "date",
		"Twice__c": "double", "Flag__c": "boolean",
	} {
		field := fields[name]
		if field["type"] != want || field["length"] != float64(0) {
			t.Errorf("%s = %v length %v, want %s", name, field["type"], field["length"], want)
		}
	}
}

// Unsupported filters retain the previous metadata response. In particular,
// never return a partial whereCondition for a malformed booleanFilter.
func TestRESTListViewUnrenderedFilters(t *testing.T) {
	org := testOrg()
	s := New(&org)
	def := org.Objects["Account"].Definition
	for _, logic := range []string{"1 AND", "0", "2", "1 OR (1", "1)", "1 1", "1 XOR 1"} {
		view := listViewMetadata{Columns: []string{"Name"}, FilterLogic: logic, Filters: []listViewFilterXML{{Field: "Name", Operation: "equals", Value: "plain"}}}
		got := s.listViewDescribePayload(def, "v67.0", view)
		if got["query"] != "SELECT Name FROM Account" || got["whereCondition"] != nil {
			t.Errorf("logic %q: %v", logic, got)
		}
	}
}
