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
	baselineRows := 0
	for _, row := range rows[1:] {
		if !strings.HasPrefix(row[0], "R3G3-17_") {
			continue
		}
		baselineRows++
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
	if baselineRows != 6 {
		t.Fatalf("expected six native baseline observations, got %d", baselineRows)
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
	answers, err := os.Open("testdata/conformance/rest_api_version_routes/task_lead/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer answers.Close()
	reader := csv.NewReader(answers)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := make(map[string]map[string]any)
	for _, row := range rows[1:] {
		if name, ok := strings.CutPrefix(row[0], "R3G3-17-stored_"); ok && row[1] == "65.0" {
			var value map[string]any
			if err := json.Unmarshal([]byte(row[5]), &value); err != nil {
				t.Fatal(err)
			}
			want[name] = value
		}
	}
	org := testOrg()
	handler := New(&org)
	for _, tc := range []struct {
		name   string
		object string
		body   string
		patch  string
		field  string
	}{
		{"Task-Type", "Task", `{"Subject":"Call follow-up","Type":"Call"}`, "", "Type"},
		{"Lead-DoNotCall", "Lead", `{"LastName":"Follow-up","Company":"Review","DoNotCall":true}`, "", "DoNotCall"},
		{"Lead-DoNotCall-patched", "Lead", `{"LastName":"Follow-up","Company":"Review"}`, `{"DoNotCall":false}`, "DoNotCall"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected, ok := want[tc.name][tc.field]
			if !ok {
				t.Fatal("missing v65.0 native observation")
			}
			storage.EnsureStandardObject(&org, tc.object)
			path := "/services/data/v65.0/sobjects/" + tc.object
			create := httptest.NewRecorder()
			handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, path, strings.NewReader(tc.body)))
			var result struct {
				ID string `json:"id"`
			}
			if create.Code != http.StatusCreated || json.Unmarshal(create.Body.Bytes(), &result) != nil || result.ID == "" {
				t.Fatalf("create: HTTP %d %s", create.Code, create.Body)
			}
			path += "/" + result.ID
			if tc.patch != "" {
				patch := httptest.NewRecorder()
				handler.ServeHTTP(patch, httptest.NewRequest(http.MethodPatch, path, strings.NewReader(tc.patch)))
				if patch.Code != http.StatusNoContent {
					t.Fatalf("patch: HTTP %d %s", patch.Code, patch.Body)
				}
			}
			get := httptest.NewRecorder()
			handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, path, nil))
			var payload map[string]any
			if get.Code != http.StatusOK || json.Unmarshal(get.Body.Bytes(), &payload) != nil {
				t.Fatalf("get: HTTP %d %s", get.Code, get.Body)
			}
			if got := payload[tc.field]; got != expected {
				t.Fatalf("%s = %v, native %v", tc.field, got, expected)
			}
		})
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
	if len(describes) != 1 || len(inserts) != 1 || describes[0][1] != inserts[0][1] {
		t.Fatal("expected matching REST describe and insert observations")
	}
	var wantPicklist []map[string]any
	if err := json.Unmarshal([]byte(describes[0][5]), &wantPicklist); err != nil {
		t.Fatal(err)
	}
	var wantInsert map[string]any
	if err := json.Unmarshal([]byte(inserts[0][5]), &wantInsert); err != nil {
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
			base := "/services/data/v" + describes[0][1] + "/sobjects/Lead"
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
	for _, row := range rows {
		if row[2] != "anonymous" {
			continue
		}
		var want struct {
			Status          string
			IsUnreadByOwner bool
		}
		if err := json.Unmarshal([]byte(row[5]), &want); err != nil || want.Status == "" {
			t.Fatalf("invalid Lead defaults observation: %s", row[5])
		}
		for _, shape := range []string{"fresh", "persisted"} {
			t.Run(shape, func(t *testing.T) {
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
Lead lead = new Lead(LastName='Probe', Company='Probe');
insert lead;
Lead stored = [SELECT Status, IsUnreadByOwner FROM Lead WHERE Id = :lead.Id];
System.assertEquals('%s', stored.Status);
System.assertEquals(%t, stored.IsUnreadByOwner);
`, want.Status, want.IsUnreadByOwner))
			})
		}
		return
	}
	t.Fatal("missing native anonymous Lead defaults observation")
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
