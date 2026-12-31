package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// The decimal places of a total are captured for the trigger records and queried
// records of Apex only (NATIVE apextest/testdata/conformance/total_places/org.tsv).
// REST, Bulk, groups, formulas and serialized records answer as in 0.5.5.
func TestTotalPlacesStayOutOfOtherAnswers(t *testing.T) {
	const object = `<CustomObject><label>X</label><pluralLabel>Xs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus>`
	kinds := []struct{ name, field, apex, group, csv string }{
		{"Whole", `<type>Number</type><precision>16</precision><scale>0</scale>`, "12/2/10", "12/1", "12,2,10"},
		{"Money", `<type>Currency</type><precision>16</precision><scale>0</scale>`, "12/2/10", "12/1", "12,2,10"},
		{"Cents", `<type>Currency</type><precision>16</precision><scale>2</scale>`, "12.00/2.00/10.00", "12/1", "12,2,10"},
		{"Share", `<type>Percent</type><precision>16</precision><scale>2</scale>`, "12/2/10", "12/1", "12,2,10"},
		{"Exact", `<type>Number</type><precision>16</precision><scale>2</scale>`, "12.00/2.00/10.00", "12.00/1", "12.00,2.00,10.00"},
	}
	files := map[string]string{}
	for _, kind := range kinds {
		up, down := kind.name+"Up__c", kind.name+"Row__c"
		files["objects/"+up+"/"+up+".object-meta.xml"] = object + `<sharingModel>ReadWrite</sharingModel></CustomObject>`
		files["objects/"+down+"/"+down+".object-meta.xml"] = object + `<sharingModel>ControlledByParent</sharingModel></CustomObject>`
		files["objects/"+down+"/fields/Amount__c.field-meta.xml"] = `<CustomField><fullName>Amount__c</fullName><label>Amount</label>` + kind.field + `</CustomField>`
		files["objects/"+down+"/fields/Up__c.field-meta.xml"] = `<CustomField><fullName>Up__c</fullName><label>Up</label><type>MasterDetail</type><referenceTo>` + up + `</referenceTo><relationshipName>Rows</relationshipName><relationshipOrder>0</relationshipOrder></CustomField>`
		for name, operation := range map[string]string{"Sum__c": "sum", "Low__c": "min", "High__c": "max"} {
			files["objects/"+up+"/fields/"+name+".field-meta.xml"] = `<CustomField><fullName>` + name + `</fullName><label>T</label><type>Summary</type><summarizedField>` + down + `.Amount__c</summarizedField><summaryForeignKey>` + down + `.Up__c</summaryForeignKey><summaryOperation>` + operation + `</summaryOperation></CustomField>`
		}
		files["objects/"+up+"/fields/Say__c.field-meta.xml"] = `<CustomField><fullName>Say__c</fullName><label>Say</label><type>Text</type><formula>TEXT(Sum__c) &amp; &quot;/&quot; &amp; TEXT(High__c)</formula></CustomField>`
	}
	host := newAsyncDrainHostWithFiles(t, "62.0", files)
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
	host.org.ClearRuntimeSchemaStamp()
	const base = "/services/data/v62.0"
	apex := func(source string) string {
		t.Helper()
		got := sendJSON(t, host.handler, http.MethodGet, base+"/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(source), "")
		if _, said, ok := strings.Cut(got, "Assertion Failed: "); ok {
			got, _, _ = strings.Cut(said, `","`)
		}
		return got
	}
	for _, kind := range kinds {
		t.Run(kind.name, func(t *testing.T) {
			up, down := kind.name+"Up__c", kind.name+"Row__c"
			saveRecord(t, host.handler, up, `{"Name":"u"}`)
			var id string
			for key := range host.org.Objects[up].Records {
				id = string(key)
			}
			for _, amount := range []string{"10.0", "2"} {
				saveRecord(t, host.handler, down, `{"Name":"d","Amount__c":`+amount+`,"Up__c":"`+id+`"}`)
			}
			query := "SELECT Sum__c, Low__c, High__c FROM " + up
			check := func(path, got, want string) {
				t.Helper()
				if !strings.Contains(got, want) {
					t.Errorf("%s: want %s in %.600s", path, want, got)
				}
			}
			check("Apex", apex("SObject r = [ "+query+" ]; System.assert(false, '[' + r.get('Sum__c') + '/' + r.get('Low__c') + '/' + r.get('High__c') + ']');"), "["+kind.apex+"]")
			for _, path := range []string{"/sobjects/" + up + "/" + id, "/query?q=" + url.QueryEscape(query)} {
				got := sendJSON(t, host.handler, http.MethodGet, base+path, "")
				check(path, got, `"High__c":10.0,`)
				check(path, got, `"Sum__c":12.0,`)
			}
			check("formula", sendJSON(t, host.handler, http.MethodGet, base+"/query?q="+url.QueryEscape("SELECT Say__c FROM "+up), ""), `"Say__c":"12/10"`)
			check("group", apex("List<AggregateResult> l = [SELECT Sum__c g, COUNT(Id) c FROM "+up+" GROUP BY Sum__c]; System.assert(false, '[' + l[0].get('g') + '/' + l[0].get('c') + ']');"), "["+kind.group+"]")
			numbers := strings.Split(kind.csv, ",")
			check("serialize", apex("System.assert(false, JSON.serialize([ "+query+" ]));"), `\"Sum__c\":`+numbers[0]+`,\"Low__c\":`+numbers[1]+`,\"High__c\":`+numbers[2]+`,`)
			rec := fieldServiceRouteRequest(host.handler, http.MethodPost, base+"/jobs/query", "application/json", `{"operation":"query","query":"`+query+`"}`)
			_, job, _ := strings.Cut(rec.Body.String(), `"id":"`)
			job, _, _ = strings.Cut(job, `"`)
			check("Bulk", fieldServiceRouteRequest(host.handler, http.MethodGet, base+"/jobs/query/"+job+"/results", "", "").Body.String(), `"`+strings.Join(numbers, `","`)+`"`)
		})
	}
}
