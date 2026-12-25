package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTTaskLeadRecordNativeConformance(t *testing.T) {
	org := testOrg()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	for _, name := range []string{"Lead", "Task"} {
		storage.EnsureStandardObject(&org, name)
		org.IDSequences[name] = 100
	}
	handler := New(&org)
	const base = "/services/data/v65.0/sobjects/"
	request := func(method, url, body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
		return rec
	}
	seed, err := os.ReadFile("testdata/conformance/rest_api_version_routes/task_lead/seed.apex")
	if err != nil {
		t.Fatal(err)
	}
	runRESTRecordAnonymous(t, handler, string(seed))
	leads := org.Objects["Lead"].Records
	if len(leads) != 1 {
		t.Fatalf("Apex seed inserted %d Leads, want 1", len(leads))
	}
	ids := map[string]string{}
	for id := range leads {
		ids["Lead"] = string(id)
	}
	task := request(http.MethodPost, base+"Task", `{"Subject":"Fir Oracle Task"}`)
	var result struct {
		ID string `json:"id"`
	}
	if task.Code != http.StatusCreated || json.Unmarshal(task.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("seed Task: HTTP %d %s", task.Code, task.Body)
	}
	ids["Task"] = result.ID

	baselineRows := 0
	seen := make(map[[2]string]bool)
	for _, row := range restTaskLeadNativeRows(t) {
		if !strings.HasPrefix(row[0], "R3G3-17_") {
			continue
		}
		baselineRows++
		key := [2]string{row[0], row[1]}
		if seen[key] {
			t.Fatalf("duplicate native baseline observation %v", key)
		}
		seen[key] = true
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			name := strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G3-17_"), "-valid_rest")
			if ids[name] == "" {
				t.Fatalf("missing seed for %s", name)
			}
			var answer []json.RawMessage
			var status int
			var want map[string]any
			if err := json.Unmarshal([]byte(row[5]), &answer); err != nil || len(answer) != 2 ||
				json.Unmarshal(answer[0], &status) != nil || json.Unmarshal(answer[1], &want) != nil {
				t.Fatalf("invalid native response %s", row[5])
			}
			recordPath := "/services/data/v" + row[1] + "/sobjects/" + name + "/" + ids[name]
			rec := request(http.MethodGet, recordPath, "")
			var got map[string]any
			if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
				t.Fatalf("HTTP %d, native %d; body %s", rec.Code, status, rec.Body.String())
			}
			for field, expected := range want {
				switch expected, _ := expected.(string); expected {
				case "<id>":
					id, ok := got[field].(string)
					if !ok || len(id) != 15 && len(id) != 18 || field == "Id" && id != ids[name] {
						t.Errorf("%s = %v, expected Salesforce ID", field, got[field])
					} else {
						got[field] = "<id>"
					}
				case "<date>":
					if value, _ := got[field].(string); !restTaskLeadDate(value) {
						t.Errorf("%s = %v, expected a timestamp", field, got[field])
					} else {
						got[field] = "<date>"
					}
				}
			}
			if got["PhotoUrl"] == "/services/images/photo/"+ids[name] {
				got["PhotoUrl"] = "/services/images/photo/<id>"
			}
			if attributes, ok := got["attributes"].(map[string]any); ok && attributes["url"] == recordPath {
				attributes["url"] = "/services/data/v" + row[1] + "/sobjects/" + name + "/<id>"
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Glade %#v\nnative %#v", got, want)
			}
		})
	}
	// v65 has stored-field observations only. Every other API has both full records.
	if baselineRows != 2*18 {
		t.Fatalf("expected 36 native baseline observations, got %d", baselineRows)
	}
	for name, id := range map[string]string{"Lead": "00Q000000000001", "Task": "00T000000000001"} {
		t.Run(name+"/missing", func(t *testing.T) {
			rec := request(http.MethodGet, base+name+"/"+id, "")
			var errors []struct {
				Code string `json:"errorCode"`
			}
			if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &errors) != nil ||
				len(errors) != 1 || errors[0].Code != "NOT_FOUND" {
				t.Fatalf("missing %s: HTTP %d %s", name, rec.Code, rec.Body.String())
			}
		})
	}
}

func restTaskLeadNativeRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("testdata/conformance/rest_api_version_routes/task_lead/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows[1:]
}

func runRESTRecordAnonymous(t *testing.T, handler http.Handler, source string) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v65.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(source), nil))
	var result struct {
		Compiled bool
		Success  bool
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !result.Compiled || !result.Success {
		t.Fatalf("executeAnonymous: HTTP %d %s", rec.Code, rec.Body)
	}
}

func TestEnterpriseLeadUnreadDescribeDefault(t *testing.T) {
	for _, storedDefault := range []string{"false", "true"} {
		t.Run(storedDefault, func(t *testing.T) {
			org := testOrg()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
			storage.EnsureStandardObject(&org, "Lead")
			fields := org.Objects["Lead"].Definition.Fields
			field := fields["IsUnreadByOwner"]
			field.DefaultValue = storedDefault
			fields["IsUnreadByOwner"] = field
			runRESTRecordAnonymous(t, New(&org), `System.assertEquals(false, Lead.IsUnreadByOwner.getDescribe().getDefaultValue());`)
		})
	}
}

func TestRESTTaskLeadFullGetPreservesStoredFields(t *testing.T) {
	rows := restTaskLeadNativeRows(t)
	plain := testOrg()
	storage.ApplyProjectOrgShape(&plain, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	for _, name := range []string{"Task", "Lead", "PermissionSet", "FieldPermissions", "PermissionSetAssignment"} {
		storage.EnsureStandardObject(&plain, name)
	}
	denied := New(&plain)
	org := plain.Clone()
	granted := New(&org)
	const set = storage.ID("0PS000000000017")
	org.Objects["PermissionSet"].Records[set] = storage.Record{ID: set, Object: "PermissionSet", Fields: map[string]storage.Value{"Name": storage.StringValue("StoredFields")}}
	org.Objects["PermissionSetAssignment"].Records["0Pa000000000017"] = storage.Record{Fields: map[string]storage.Value{
		"AssigneeId": storage.IDValue(granted.currentUser(nil, "").ID), "PermissionSetId": storage.IDValue(set),
	}}
	for _, tc := range []struct{ name, object, field, body, patch string }{
		{"Task-Type", "Task", "Type", `{"Subject":"Call follow-up","Type":"Call"}`, ""},
		{"Lead-DoNotCall", "Lead", "DoNotCall", `{"LastName":"Follow-up","Company":"Review","DoNotCall":true}`, ""},
		{"Lead-DoNotCall-patched", "Lead", "DoNotCall", `{"LastName":"Follow-up","Company":"Review"}`, `{"DoNotCall":false}`},
	} {
		if tc.patch == "" {
			id := storage.ID(fmt.Sprintf("0FP%012d", len(org.Objects["FieldPermissions"].Records)+1))
			grant := visualforceLookupPermission(string(id), set, tc.object, tc.field, true)
			grant.Fields["PermissionsEdit"] = storage.BooleanValue(true)
			grants := org.Objects["FieldPermissions"]
			grants.PutRecord(id, grant)
			org.Objects["FieldPermissions"] = grants
		}
		seen := map[string]bool{}
		for _, row := range rows {
			mode, name, _ := strings.Cut(strings.TrimPrefix(row[0], "R3G3-17-"), "_")
			if name != tc.name || mode != "stored" && mode != "denied" {
				continue
			}
			key := mode + "/" + row[1]
			if seen[key] {
				t.Fatalf("duplicate native row %s/%s", tc.name, key)
			}
			seen[key] = true
			t.Run(tc.name+"/"+key, func(t *testing.T) {
				handler := granted
				if mode == "denied" {
					handler = denied
				}
				path := "/services/data/v" + row[1] + "/sobjects/" + tc.object
				records := handler.Org.Objects[tc.object].Records
				count := len(records)
				write := nativeDateRequest(handler, http.MethodPost, path, tc.body)
				var id storage.ID
				var original storage.Record
				if tc.patch != "" || mode == "stored" {
					var result struct{ ID storage.ID }
					if write.Code != http.StatusCreated || json.Unmarshal(write.Body.Bytes(), &result) != nil || result.ID == "" {
						t.Fatalf("create: HTTP %d %s", write.Code, write.Body)
					}
					id = result.ID
					path += "/" + string(id)
				}
				if tc.patch != "" {
					original = handler.Org.Objects[tc.object].Records[id].Clone()
					write = nativeDateRequest(handler, http.MethodPatch, path, tc.patch)
				}
				if mode == "denied" {
					var answer []json.RawMessage
					var status int
					if json.Unmarshal([]byte(row[5]), &answer) != nil || len(answer) != 2 || json.Unmarshal(answer[0], &status) != nil {
						t.Fatal("invalid native denial", row)
					}
					assertFieldServiceJSON(t, write, status, string(answer[1]))
					records = handler.Org.Objects[tc.object].Records
					if tc.patch == "" && len(records) != count || tc.patch != "" && !reflect.DeepEqual(original, records[id]) {
						t.Fatal("denied write changed stored records")
					}
					return
				}
				if tc.patch != "" && write.Code != http.StatusNoContent {
					t.Fatalf("patch: HTTP %d %s", write.Code, write.Body)
				}
				get := nativeDateRequest(handler, http.MethodGet, path, "")
				var expected, got map[string]any
				if get.Code != http.StatusOK || json.Unmarshal(get.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(row[5]), &expected) != nil ||
					expected[tc.field] == nil || got[tc.field] != expected[tc.field] {
					t.Fatalf("GET %d %s, expected stored %s", get.Code, get.Body, row[5])
				}
			})
		}
		for api := 50; api <= 68; api++ {
			version := fmt.Sprintf("/%d.0", api)
			if !seen["denied"+version] || (api < 62 || api > 64) && !seen["stored"+version] {
				t.Fatalf("%s: missing native observation at API %d", tc.name, api)
			}
		}
	}
}

func restTaskLeadDate(value string) bool {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999-0700"} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	return false
}

func TestRESTLeadStatusDefaultsNativeConformance(t *testing.T) {
	describes := restProbeRows(t, "R3G3-review-lead-describe")
	inserts := restProbeRows(t, "R3G3-review-lead-insert")
	if len(describes) != 16 || len(inserts) != len(describes) {
		t.Fatal("expected matching REST describe and insert observations")
	}
	byVersion := make(map[string]string, len(inserts))
	for _, row := range inserts {
		if _, exists := byVersion[row[1]]; exists {
			t.Fatalf("duplicate Lead insert for API %s", row[1])
		}
		byVersion[row[1]] = row[5]
	}
	for _, row := range describes {
		insert, ok := byVersion[row[1]]
		if !ok {
			t.Fatalf("missing Lead insert for API %s", row[1])
		}
		delete(byVersion, row[1])
		t.Run(row[1], func(t *testing.T) {
			checkRESTLeadDefaults(t, row[1], row[5], insert)
		})
	}
}

func checkRESTLeadDefaults(t *testing.T, api, describe, insert string) {
	t.Helper()
	var wantPicklist []map[string]any
	if err := json.Unmarshal([]byte(describe), &wantPicklist); err != nil {
		t.Fatal(err)
	}
	var wantInsert map[string]any
	if err := json.Unmarshal([]byte(insert), &wantInsert); err != nil {
		t.Fatal(err)
	}
	enterprisePicklist := []storage.PicklistValue{
		{Value: "Contacted", Label: "Contacted", Active: true},
		{Value: "Open", Label: "Open", Active: true, Default: true},
		{Value: "Qualified", Label: "Qualified", Active: true},
		{Value: "Unqualified", Label: "Unqualified", Active: true},
	}
	enterpriseDescribe := make([]map[string]any, 0, len(enterprisePicklist))
	for _, entry := range enterprisePicklist {
		enterpriseDescribe = append(enterpriseDescribe, map[string]any{
			"active": entry.Active, "defaultValue": entry.Default, "label": entry.Label, "value": entry.Value,
		})
	}
	for _, tc := range []struct {
		name    string
		edition string
	}{
		{"fresh", project.StandardFieldEditionDeveloper},
		{"train-overlay", project.StandardFieldEditionDeveloper},
		{"reviewed-overlay", project.StandardFieldEditionDeveloper},
		{"unread-only-overlay", project.StandardFieldEditionDeveloper},
		{"broad-baseline", ""},
		{"enterprise", project.StandardFieldEditionEnterprise},
		{"enterprise-stale-overlay", project.StandardFieldEditionEnterprise},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			if tc.edition != "" {
				features := []string{tc.edition}
				if tc.edition == project.StandardFieldEditionDeveloper {
					features = append(features, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape)
				}
				storage.ApplyProjectOrgShape(&org, features)
			}
			storage.EnsureStandardObject(&org, "Lead")
			fields := org.Objects["Lead"].Definition.Fields
			status, unread := fields["Status"], fields["IsUnreadByOwner"]
			switch tc.name {
			case "train-overlay":
				status.PicklistValues = enterprisePicklist
				status.DefaultValue = "Open"
				unread.DefaultValue = "false"
			case "reviewed-overlay":
				status.PicklistValues = enterprisePicklist
			case "unread-only-overlay":
				unread.DefaultValue = "false"
			case "enterprise-stale-overlay":
				status.PicklistValues = make([]storage.PicklistValue, 0, len(wantPicklist))
				for _, entry := range wantPicklist {
					status.PicklistValues = append(status.PicklistValues, storage.PicklistValue{
						Value: entry["value"].(string), Label: entry["label"].(string),
						Active: entry["active"].(bool), Default: entry["defaultValue"].(bool),
					})
				}
				status.DefaultValue = wantInsert["Status"].(string)
			}
			fields["Status"], fields["IsUnreadByOwner"] = status, unread

			expectedPicklist, expectedInsert := wantPicklist, wantInsert
			if tc.edition != project.StandardFieldEditionDeveloper {
				expectedPicklist = enterpriseDescribe
				// The Enterprise catalog captures Open as the default.
				expectedInsert = map[string]any{"Status": "Open"}
			}
			handler := New(&org)
			base := "/services/data/v" + api + "/sobjects/Lead"
			request := func(method, path, body string) *httptest.ResponseRecorder {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
				return rec
			}

			describe := request(http.MethodGet, base+"/describe", "")
			var metadata struct {
				Fields []struct {
					Name           string
					PicklistValues []map[string]any
				}
			}
			if describe.Code != http.StatusOK || json.Unmarshal(describe.Body.Bytes(), &metadata) != nil {
				t.Fatalf("Lead describe: HTTP %d", describe.Code)
			}
			var gotPicklist []map[string]any
			for _, field := range metadata.Fields {
				if field.Name == "Status" {
					gotPicklist = field.PicklistValues
					break
				}
			}
			// The 62.0 and 67.0 catalog describes also carry the captured
			// null validFor, which the Lead status capture did not record.
			for _, entry := range gotPicklist {
				if value, ok := entry["validFor"]; ok && value == nil {
					delete(entry, "validFor")
				}
			}
			if !reflect.DeepEqual(gotPicklist, expectedPicklist) {
				t.Errorf("Status picklist = %v, native %v", gotPicklist, expectedPicklist)
			}

			create := request(http.MethodPost, base, `{"LastName":"R3G3 P1 Oracle","Company":"R3G3 Review"}`)
			var created struct{ ID string }
			if create.Code != http.StatusCreated || json.Unmarshal(create.Body.Bytes(), &created) != nil || created.ID == "" {
				t.Fatalf("Lead create: HTTP %d %s", create.Code, create.Body)
			}
			read := request(http.MethodGet, base+"/"+created.ID, "")
			var stored map[string]any
			if read.Code != http.StatusOK || json.Unmarshal(read.Body.Bytes(), &stored) != nil {
				t.Fatalf("Lead read: HTTP %d %s", read.Code, read.Body)
			}
			for field, want := range expectedInsert {
				if got := stored[field]; got != want {
					t.Errorf("stored %s = %v, native %v", field, got, want)
				}
			}
		})
	}
}

func TestApexLeadStatusDefaultsNativeConformance(t *testing.T) {
	rows := restProbeRows(t, "R3G3-review-profile-lead")
	observations := 0
	for _, row := range rows {
		if row[2] != "anonymous" {
			continue
		}
		var want struct {
			Status, DefaultStatus string
			IsUnreadByOwner       bool
		}
		if err := json.Unmarshal([]byte(row[5]), &want); err != nil || want.Status == "" || want.DefaultStatus == "" {
			t.Fatalf("invalid Lead defaults observation: %s", row[5])
		}
		observations++
		for _, shape := range []string{"fresh", "persisted"} {
			t.Run(row[1]+"/"+shape, func(t *testing.T) {
				org := testOrg()
				storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
				storage.EnsureStandardObject(&org, "Lead")
				if shape == "persisted" {
					fields := org.Objects["Lead"].Definition.Fields
					status := fields["Status"]
					status.PicklistValues = []storage.PicklistValue{
						{Value: "Contacted", Label: "Contacted", Active: true},
						{Value: "Open", Label: "Open", Active: true, Default: true},
						{Value: "Qualified", Label: "Qualified", Active: true},
						{Value: "Unqualified", Label: "Unqualified", Active: true},
					}
					status.DefaultValue = "Open"
					fields["Status"] = status
					unread := fields["IsUnreadByOwner"]
					unread.DefaultValue = "false"
					fields["IsUnreadByOwner"] = unread
				}
				requireRecordProbeAnonymousSuccess(t, New(&org), row[1], fmt.Sprintf(`
Lead item = new Lead(LastName='Probe', Company='Probe');
insert item;
Lead stored = [SELECT Status, IsUnreadByOwner FROM Lead WHERE Id = :item.Id];
System.assertEquals('%s', stored.Status);
System.assertEquals(%t, stored.IsUnreadByOwner);
String defaultStatus;
for (Schema.PicklistEntry entry : Lead.Status.getDescribe().getPicklistValues()) {
    if (entry.isDefaultValue()) defaultStatus = entry.getValue();
}
System.assertEquals('%s', defaultStatus);
`, want.Status, want.IsUnreadByOwner, want.DefaultStatus))
			})
		}
	}
	if observations != 16 {
		t.Fatalf("got %d native anonymous Lead defaults observations, want 16", observations)
	}
}

func requireRecordProbeAnonymousSuccess(t *testing.T, handler http.Handler, api, source string) {
	t.Helper()
	rec := httptest.NewRecorder()
	path := "/services/data/v" + api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(source)
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var result struct{ Compiled, Success bool }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !result.Compiled || !result.Success {
		t.Fatalf("executeAnonymous: HTTP %d %s", rec.Code, rec.Body)
	}
}

func TestLeadInsertPreservesConfiguredUnreadDefault(t *testing.T) {
	newOrg := func() storage.OrgState {
		org := testOrg()
		storage.EnsureStandardObject(&org, "Lead")
		fields := org.Objects["Lead"].Definition.Fields
		unread := fields["IsUnreadByOwner"]
		unread.DefaultValue = "false"
		unread.DefaultValueFromMetadata = true
		fields["IsUnreadByOwner"] = unread
		return org
	}
	t.Run("REST", func(t *testing.T) {
		org := newOrg()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/services/data/v65.0/sobjects/Lead",
			strings.NewReader(`{"LastName":"Probe","Company":"Probe"}`))
		New(&org).ServeHTTP(rec, req)
		var result struct{ ID storage.ID }
		if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.ID == "" {
			t.Fatalf("insert Lead: HTTP %d", rec.Code)
		}
		if got := org.Objects["Lead"].Records[result.ID].Fields["IsUnreadByOwner"]; got.Kind != storage.ValueBoolean || got.Boolean {
			t.Fatalf("stored IsUnreadByOwner = %+v, want false", got)
		}
	})
	t.Run("Apex", func(t *testing.T) {
		org := newOrg()
		requireRecordProbeAnonymousSuccess(t, New(&org), "65.0", `
Lead lead = new Lead(LastName='Probe', Company='Probe');
insert lead;
Lead stored = [SELECT IsUnreadByOwner FROM Lead WHERE Id = :lead.Id];
System.assertEquals(false, stored.IsUnreadByOwner);
`)
	})
}
