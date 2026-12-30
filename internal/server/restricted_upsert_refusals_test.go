package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A refusal of a row of an upsert tells a user nothing about a record that the
// user cannot see, or whose key or master the user cannot read. The row gets
// the answer of the save itself, as a row without a fault does.
func TestRestrictedUpsertRefusalsHideRecords(t *testing.T) {
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	setup := func(t *testing.T, readable string) (f signedInFixture, part, vault storage.ID) {
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(userEvidence)); err != nil {
			t.Fatal(err)
		}
		base := filepath.Join(root, "force-app/main/default")
		field := func(name, body string) {
			writeServerTestFile(t, filepath.Join(base, "objects/Part__c/fields", name+".field-meta.xml"), `<CustomField`+ns+`><fullName>`+name+`</fullName><label>`+name+`</label>`+body+`</CustomField>`)
		}
		writeServerTestFile(t, filepath.Join(base, "objects/Part__c/Part__c.object-meta.xml"), `<CustomObject`+ns+`><label>Part</label><pluralLabel>Parts</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ControlledByParent</sharingModel></CustomObject>`)
		field("Key__c", `<type>Text</type><length>40</length><externalId>true</externalId><unique>true</unique>`)
		field("Size__c", `<type>Number</type><precision>3</precision><scale>0</scale>`)
		field("Boss__c", `<type>MasterDetail</type><referenceTo>Vault__c</referenceTo><relationshipName>Parts</relationshipName><relationshipOrder>0</relationshipOrder>`)
		profile := filepath.Join(base, "profiles/Standard.profile-meta.xml")
		body, err := os.ReadFile(profile)
		if err != nil {
			t.Fatal(err)
		}
		var access strings.Builder
		for _, name := range []string{"Key__c", "Size__c", "Boss__c"} {
			allowed := strconv.FormatBool(strings.Contains(readable, name))
			access.WriteString(`<fieldPermissions><editable>` + allowed + `</editable><field>Part__c.` + name + `</field><readable>` + allowed + `</readable></fieldPermissions>`)
		}
		for _, name := range []string{"Part__c", "Vault__c"} {
			access.WriteString(`<objectPermissions><allowCreate>true</allowCreate><allowDelete>true</allowDelete><allowEdit>true</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>` + name + `</object><viewAllRecords>false</viewAllRecords></objectPermissions>`)
		}
		writeServerTestFile(t, profile, strings.Replace(string(body), "</Profile>", access.String()+"</Profile>", 1))
		f = signedInProject(t, root, "Standard User", "68.0", 1)
		admin := f
		admin.actor = ""
		save := func(as signedInFixture, object, members string) storage.ID {
			w := as.request("POST", "sobjects/"+object, "{"+members+"}")
			var saved struct{ ID string }
			if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != 201 {
				t.Fatalf("setup %s: HTTP %d: %s", object, w.Code, w.Body)
			}
			return storage.ID(saved.ID)
		}
		vault = save(admin, "Vault__c", `"Name":"Hidden"`)
		part = save(admin, "Part__c", `"Name":"Hidden","Key__c":"hidden","Boss__c":"`+string(vault)+`"`)
		own := save(admin, "Vault__c", `"Name":"Own","OwnerId":"`+string(f.actor)+`"`)
		save(admin, "Part__c", `"Name":"Own","Key__c":"own","Boss__c":"`+string(own)+`"`)
		return f, part, vault
	}
	// ask sends one row by a route and returns the answer without the sent data.
	ask := func(t *testing.T, f signedInFixture, route, key, field, value string) string {
		t.Helper()
		send := func(method, path, contentType, body string) string {
			r := httptest.NewRequest(method, path, strings.NewReader(body))
			r.Header.Set("X-GLADE-User-Id", string(f.actor))
			r.Header.Set("Content-Type", contentType)
			w := httptest.NewRecorder()
			f.s.ServeHTTP(w, r)
			return w.Body.String()
		}
		member, sent := "", value
		if field != "" {
			if field != "Size__c" {
				value = `"` + value + `"`
			}
			member = `,"` + field + `":` + value
		}
		switch route {
		case "record":
			return f.request("PATCH", "sobjects/Part__c/Key__c/"+key, `{"Name":"Taken"`+member+`}`).Body.String()
		case "collection":
			return f.request("PATCH", "composite/sobjects/Part__c/Key__c", `{"records":[{"Key__c":"`+key+`","Name":"Taken"`+member+`}]}`).Body.String()
		}
		head, row := "Key__c,Name", key+",Taken"
		if field != "" {
			head, row = head+","+field, row+","+sent
		}
		if route == "bulk 1" {
			id := func(body string) string {
				_, rest, _ := strings.Cut(body, "<id>")
				text, _, _ := strings.Cut(rest, "</id>")
				return text
			}
			job := "/services/async/68.0/job"
			job += "/" + id(send("POST", job, "application/xml", `<jobInfo xmlns="http://www.force.com/2009/06/asyncapi/dataload"><operation>upsert</operation><object>Part__c</object><externalIdFieldName>Key__c</externalIdFieldName><contentType>CSV</contentType></jobInfo>`))
			batch := id(send("POST", job+"/batch", "text/csv", head+"\n"+row+"\n"))
			return send("GET", job+"/batch/"+batch+"/result", "", "")
		}
		var job struct{ ID string }
		body := f.request("POST", "jobs/ingest", `{"object":"Part__c","operation":"upsert","externalIdFieldName":"Key__c","contentType":"CSV","lineEnding":"LF"}`).Body.String()
		if err := json.Unmarshal([]byte(body), &job); err != nil || job.ID == "" {
			t.Fatalf("job: %s", body)
		}
		send("PUT", f.base+"jobs/ingest/"+job.ID+"/batches", "text/csv", head+"\n"+row+"\n")
		f.request("PATCH", "jobs/ingest/"+job.ID, `{"state":"UploadComplete"}`)
		body = f.request("GET", "jobs/ingest/"+job.ID+"/failedResults", "").Body.String()
		_, body, _ = strings.Cut(body, "\n")
		cells := strings.SplitN(body, `","`, 3)
		if len(cells) != 3 {
			return body
		}
		return strings.Join(cells[:2], `","`)
	}
	faults := func(route, vault string) map[string]string {
		out := map[string]string{"Size__c": "12345"}
		if route != "bulk 1" {
			out["Boss__c"] = vault
		}
		return out
	}
	routes := []string{"record", "collection", "bulk 1", "bulk 2"}
	for _, tc := range []struct{ name, readable, key string }{
		{"hidden record", "Key__c Size__c Boss__c", "hidden"},
		{"unreadable key", "Size__c Boss__c", "hidden"},
		{"unreadable key of the own record", "Size__c Boss__c", "own"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, part, vault := setup(t, tc.readable)
			other := string(vault)[:14] + "z"
			for _, route := range routes {
				if route == "record" && tc.name == "hidden record" {
					continue // TestUpsertParentsNative has the captured answers of this one.
				}
				want := ask(t, f, route, tc.key, "", "")
				// Bulk API 1.0 writes the message without its code.
				if !strings.Contains(want, "NOT_FOUND") && !(route == "bulk 1" && strings.Contains(want, "The requested resource does not exist")) {
					t.Errorf("%s: the save answers %s", route, want)
				}
				for field, value := range faults(route, other) {
					got := ask(t, f, route, tc.key, field, value)
					if got != want {
						t.Errorf("%s %s:\n got %s\nwant %s", route, field, got, want)
					}
					if strings.Contains(got, string(part)[:15]) || strings.Contains(got, string(vault)[:15]) {
						t.Errorf("%s %s names a hidden record: %s", route, field, got)
					}
				}
			}
		})
	}
	t.Run("unreadable master", func(t *testing.T) {
		f, _, vault := setup(t, "Key__c Size__c")
		for _, route := range []string{"record", "collection", "bulk 2"} {
			got := ask(t, f, route, "own", "Boss__c", string(vault))
			if !strings.Contains(got, "No such column 'Boss__c' on sobject of type Part__c") {
				t.Errorf("%s: %s", route, got)
			}
		}
	})
	t.Run("own record", func(t *testing.T) {
		f, _, vault := setup(t, "Key__c Size__c Boss__c")
		for _, route := range []string{"collection", "bulk 2"} {
			if got := ask(t, f, route, "own", "Boss__c", string(vault)); !strings.Contains(got, "current value is") {
				t.Errorf("%s: %s", route, got)
			}
		}
	})
}
