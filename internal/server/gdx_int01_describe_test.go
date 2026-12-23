package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// TestGDXInt01RESTDescribeTypeAndListViewHidden reproduces glade-dx scenario
// INT-01 at API 67. The REST describe type vocabulary is lowercase in the
// native REST rows (standard_describe_api68_drift/*/api68-*.json,
// standard_industries_schema/67.0-AccountContactRelation-Roles.json). The
// list view describe hidden:false value comes from the glade-dx native answer;
// docs/capture-requests/gdx-int01.md asks for a capture of the full column shape.
func TestGDXInt01RESTDescribeTypeAndListViewHidden(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	obj := filepath.Join(base, "objects/DxWorkItem__c")
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(base, "globalValueSets/DxWorkStages.globalValueSet-meta.xml"), `<GlobalValueSet xmlns="http://soap.sforce.com/2006/04/metadata"><customValue><fullName>Open</fullName><default>true</default><label>Open</label></customValue><customValue><fullName>Closed</fullName><default>false</default><label>Closed</label></customValue><masterLabel>DxWorkStages</masterLabel><sorted>false</sorted></GlobalValueSet>`)
	writeServerTestFile(t, filepath.Join(obj, "DxWorkItem__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Dx Work Item</label><pluralLabel>Dx Work Items</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeServerTestFile(t, filepath.Join(obj, "fields/DxWorkStage__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DxWorkStage__c</fullName><label>Stage</label><required>true</required><type>Picklist</type><valueSet><restricted>true</restricted><valueSetName>DxWorkStages</valueSetName></valueSet></CustomField>`)
	writeServerTestFile(t, filepath.Join(obj, "fields/DxWorkResolution__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DxWorkResolution__c</fullName><label>Resolution</label><length>255</length><type>Text</type></CustomField>`)
	writeServerTestFile(t, filepath.Join(obj, "listViews/DxWorkOpen.listView-meta.xml"), `<ListView xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DxWorkOpen</fullName><columns>NAME</columns><columns>DxWorkStage__c</columns><filterScope>Everything</filterScope><filters><field>DxWorkStage__c</field><operation>equals</operation><value>Open</value></filters><label>Open Work Items</label></ListView>`)
	writeServerTestFile(t, filepath.Join(obj, "validationRules/DxWorkRequireResolution.validationRule-meta.xml"), `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DxWorkRequireResolution</fullName><active>true</active><errorConditionFormula>AND(ISPICKVAL(DxWorkStage__c, "Closed"), ISBLANK(DxWorkResolution__c))</errorConditionFormula><errorMessage>Resolution is required to close.</errorMessage></ValidationRule>`)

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
	get := func(path string, out any) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("GET %s: %v body=%s", path, err, rec.Body.String())
		}
	}
	const data = "/services/data/v67.0/sobjects/DxWorkItem__c"

	var describe struct {
		Fields []struct {
			Name           string `json:"name"`
			Type           string `json:"type"`
			PicklistValues []struct {
				Value  string `json:"value"`
				Active bool   `json:"active"`
			} `json:"picklistValues"`
		} `json:"fields"`
	}
	get(data+"/describe", &describe)
	found := false
	for _, field := range describe.Fields {
		if field.Name != "DxWorkStage__c" {
			continue
		}
		found = true
		if field.Type != "picklist" {
			t.Errorf("DxWorkStage__c type = %q, want native REST %q", field.Type, "picklist")
		}
		var active []string
		for _, value := range field.PicklistValues {
			if value.Active {
				active = append(active, value.Value)
			}
		}
		slices.Sort(active)
		if !slices.Equal(active, []string{"Closed", "Open"}) {
			t.Errorf("DxWorkStage__c active values = %v, want [Closed Open]", active)
		}
	}
	if !found {
		t.Fatal("DxWorkStage__c missing from describe")
	}

	var views struct {
		Listviews []struct {
			ID            string `json:"id"`
			DeveloperName string `json:"developerName"`
		} `json:"listviews"`
	}
	get(data+"/listviews", &views)
	if len(views.Listviews) != 1 || views.Listviews[0].DeveloperName != "DxWorkOpen" {
		t.Fatalf("listviews = %#v, want exactly DxWorkOpen", views.Listviews)
	}

	var viewDescribe struct {
		Columns []map[string]any `json:"columns"`
	}
	get(data+"/listviews/"+views.Listviews[0].ID+"/describe", &viewDescribe)
	var visible []string
	for _, column := range viewDescribe.Columns {
		if hidden, ok := column["hidden"].(bool); ok && !hidden {
			name, _ := column["fieldNameOrPath"].(string)
			visible = append(visible, strings.ToLower(name))
		}
	}
	if !slices.Equal(visible, []string{"name", "dxworkstage__c"}) {
		t.Fatalf("visible list view describe columns = %v (columns %v), want [Name DxWorkStage__c] with hidden:false", visible, viewDescribe.Columns)
	}
}
