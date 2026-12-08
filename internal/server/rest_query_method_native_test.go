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
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

func restProbeRows(t *testing.T, probe string) [][]string {
	t.Helper()
	file, err := os.Open("testdata/conformance/rest_api_version_routes/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	table, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, row := range table[1:] {
		if strings.HasPrefix(row[0], probe+"_") {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		t.Fatalf("missing native observations for %s", probe)
	}
	return rows
}

func TestRESTQueryMethodsNativeConformance(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, row := range restProbeRows(t, "R3G3-16") {
		method, route, ok := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G3-16_"), "_rest"), "-")
		status, code, _ := strings.Cut(row[5], " ")
		want, err := strconv.Atoi(status)
		if !ok || err != nil || code == "" {
			t.Fatalf("invalid native observation %v", row)
		}
		t.Run(method+"/"+route+"/"+row[1], func(t *testing.T) {
			path := "/services/data/v" + row[1] + "/" + strings.ReplaceAll(route, "{locator}", "unknown-200")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("{}")))
			assertSalesforceError(t, rec, want, code, "")
		})
	}
}

func TestRESTQueryAllDeletedNativeConformance(t *testing.T) {
	org := testOrg()
	id := storage.ID("001000000000001")
	addAccountForTest(&org, id, "Fir Oracle Removed")
	object := org.Objects["Account"]
	object.Definition.Fields["IsDeleted"] = storage.Field{APIName: "IsDeleted", Type: storage.FieldBoolean}
	record := object.Records[id]
	// The system deletion state supersedes a default materialized by DML.
	record.Fields["IsDeleted"] = storage.BooleanValue(false)
	record.Fields["Description"] = storage.StringValue("recycle bin")
	record.System.IsDeleted = true
	object.Records[id] = record
	handler := New(&org)
	for _, row := range restProbeRows(t, "R3G3-14") {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			query := "SELECT Name, IsDeleted FROM Account WHERE Name LIKE 'Fir Oracle %' AND IsDeleted=true"
			if strings.Contains(row[0], "deleted-flag") {
				query = "SELECT Name, IsDeleted, Description FROM Account WHERE Name='Fir Oracle Removed'"
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/queryAll?q="+url.QueryEscape(query), nil))
			var native []json.RawMessage
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil {
				t.Fatal(err)
			}
			var status int
			if err := json.Unmarshal(native[0], &status); err != nil {
				t.Fatal(err)
			}
			var want restProbeQueryPage
			if err := json.Unmarshal(native[1], &want); err != nil {
				t.Fatal(err)
			}
			got := restProbePage(t, rec)
			if rec.Code != status || got.TotalSize != want.TotalSize || got.Done != want.Done || len(got.Records) != len(want.Records) {
				t.Fatalf("got %d %s, native %s", rec.Code, rec.Body.String(), row[5])
			}
			if attributes, ok := got.Records[0]["attributes"].(map[string]any); ok {
				attributes["url"] = strings.Replace(fmt.Sprint(attributes["url"]), string(id), "<id>", 1)
			}
			for field, value := range want.Records[0] {
				if !reflect.DeepEqual(got.Records[0][field], value) {
					t.Errorf("%s = %v, native %v", field, got.Records[0][field], value)
				}
			}
		})
	}
}

type restProbeQueryPage struct {
	TotalSize      int
	Done           bool
	Records        []map[string]any
	NextRecordsURL string
}

func restProbePage(t *testing.T, rec *httptest.ResponseRecorder) restProbeQueryPage {
	t.Helper()
	var page restProbeQueryPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("query status %d, body %s: %v", rec.Code, rec.Body.String(), err)
	}
	return page
}

func TestRESTQueryOptionsNativeConformance(t *testing.T) {
	org := testOrg()
	for i := 0; i < 207; i++ {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		addAccountForTest(&org, id, fmt.Sprintf("Fir Oracle Page %03d", i))
		if i >= 205 {
			account := org.Objects["Account"]
			record := account.Records[id]
			record.System.IsDeleted = true
			account.Records[id] = record
		}
	}
	handler := New(&org)
	for _, row := range restProbeRows(t, "R3G3-15") {
		route, shape, _ := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G3-15_"), "_rest"), "-")
		t.Run(route+"/"+shape+"/"+row[1], func(t *testing.T) {
			version := row[1]
			issuedVersion := version
			issueAPI, continuation := strings.CutPrefix(shape, "continuation-v")
			if continuation {
				issuedVersion = issueAPI + ".0"
			}
			path := "/services/data/v" + issuedVersion + "/" + route + "?q=" + url.QueryEscape("SELECT Name FROM Account WHERE Name LIKE 'Fir Oracle Page %' ORDER BY Name")
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Sforce-Query-Options", "batchSize=200")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			page := restProbePage(t, rec)
			nextPrefix := "/services/data/v" + issuedVersion + "/query/"
			if rec.Code != http.StatusOK || !strings.HasPrefix(page.NextRecordsURL, nextPrefix) {
				t.Fatalf("issuing API %s: status %d, nextRecordsUrl %q, want HTTP 200 and %q prefix",
					issuedVersion, rec.Code, page.NextRecordsURL, nextPrefix)
			}
			if continuation {
				next := strings.Replace(page.NextRecordsURL, "/v"+issuedVersion+"/", "/v"+version+"/", 1)
				rec = httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, next, nil))
				page = restProbePage(t, rec)
			}
			var want []any
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			got := []any{float64(rec.Code), float64(page.TotalSize), page.Done, float64(len(page.Records)), page.NextRecordsURL != ""}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, native %v", got, want)
			}
		})
	}
}

func TestRESTQueryProjectionNativeConformance(t *testing.T) {
	org := testOrg()
	accountID := storage.ID("001000000000001")
	contactID := storage.ID("003000000000002")
	addAccountForTest(&org, accountID, "Fir Oracle Parent")
	contact := storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Contact",
			Fields: map[string]storage.Field{
				"LastName":  {APIName: "LastName", Type: storage.FieldString},
				"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
			},
		},
		Records: map[storage.ID]storage.Record{
			contactID: {ID: contactID, Object: "Contact", Fields: map[string]storage.Value{
				"LastName":  storage.StringValue("Fir Oracle Child"),
				"AccountId": storage.IDValue(accountID),
			}},
		},
	}
	org.Objects["Contact"] = contact
	handler := New(&org)
	for _, row := range restProbeRows(t, "R3G3-13") {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			query := "SELECT Name, Description FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE LastName='Fir Oracle Child')"
			if strings.Contains(row[0], "relationship") {
				query = "SELECT LastName, Account.Name FROM Contact WHERE LastName='Fir Oracle Child'"
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/query?q="+url.QueryEscape(query), nil))
			var native []json.RawMessage
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil {
				t.Fatal(err)
			}
			var want, got map[string]any
			if err := json.Unmarshal(native[1], &want); err != nil {
				t.Fatal(err)
			}
			normalized := strings.NewReplacer(string(accountID), "<id>", string(contactID), "<id>").Replace(rec.Body.String())
			if err := json.Unmarshal([]byte(normalized), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %d %s, native %s", rec.Code, normalized, row[5])
			}
			if strings.Contains(row[0], "relationship") {
				record := restProbePage(t, rec).Records[0]
				base := "/services/data/v" + row[1]
				followRESTQueryLink(t, handler, record, base, "Contact")
				followRESTQueryLink(t, handler, record["Account"].(map[string]any), base, "Account")
			}
		})
	}
}

func restQueryMetadataParentHandler(t *testing.T) *Server {
	t.Helper()
	sch := schema.Schema{
		Objects: []schema.Object{
			{Name: "Membership__c"},
			{
				Name: "TriggerStep__mdt",
				Fields: []schema.Field{
					{Name: "Object__c", Type: "MetadataRelationship", ReferenceTo: []string{"EntityDefinition"}},
				},
			},
		},
		CustomMetadataRecords: []schema.CustomMetadataRecord{
			{
				FullName: "TriggerStep.MembershipUpdateAccountStep", ObjectName: "TriggerStep__mdt",
				DeveloperName: "MembershipUpdateAccountStep",
				Values:        []schema.CustomMetadataValue{{Field: "Object__c", Value: "Membership__c"}},
			},
		},
	}
	org := testOrg()
	for name, describe := range sobject.BuildDescribeRegistry(sch).Objects {
		org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: make(map[storage.ID]storage.Record)}
	}
	if err := storage.ApplyCustomMetadataRecords(&org, sch.CustomMetadataRecords); err != nil {
		t.Fatal(err)
	}
	return New(&org)
}

func TestRESTQueryMetadataParentNativeConformance(t *testing.T) {
	handler := restQueryMetadataParentHandler(t)
	const query = "SELECT DeveloperName, Object__r.QualifiedApiName FROM TriggerStep__mdt"
	for _, row := range restProbeRows(t, "R3G3-13-metadata-parent") {
		t.Run(row[1], func(t *testing.T) {
			rec := httptest.NewRecorder()
			base := "/services/data/v" + row[1]
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"/query?q="+url.QueryEscape(query), nil))
			var got struct {
				Records []map[string]any `json:"records"`
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Records) != 1 {
				t.Fatalf("query: HTTP %d %s", rec.Code, rec.Body)
			}
			record := followRESTQueryLink(t, handler, got.Records[0], base, "TriggerStep__mdt")
			if _, stored := handler.Org.Objects["TriggerStep__mdt"].Records[storage.ID(record["Id"].(string))]; !stored || record["DeveloperName"] != "MembershipUpdateAccountStep" {
				t.Fatalf("GET returned metadata record %v", record)
			}
			var want map[string]any
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			parent, ok := got.Records[0]["Object__r"].(map[string]any)
			if !ok {
				t.Fatalf("missing virtual parent: %s", rec.Body)
			}
			attrs, _ := parent["attributes"].(map[string]any)
			if attrs["url"] == base+"/sobjects/EntityDefinition/Membership__c" {
				// Native emits an org-specific ID. Local virtual entity IDs use API names.
				attrs["url"] = base + "/sobjects/EntityDefinition/<id>"
			}
			if !reflect.DeepEqual(parent, want) {
				t.Fatalf("Glade parent %#v, native %#v", parent, want)
			}
		})
	}
}

func TestRESTQueryComputedMetadataAccess(t *testing.T) {
	handler := restQueryMetadataParentHandler(t)
	const query = "SELECT Object__r.RunningUserEntityAccess.IsAccessible FROM TriggerStep__mdt"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v65.0/query?q="+url.QueryEscape(query), nil))
	var got struct {
		Records []struct {
			Object *struct {
				Access *struct {
					IsAccessible bool
				} `json:"RunningUserEntityAccess"`
			} `json:"Object__r"`
		}
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Records) != 1 {
		t.Fatalf("query: HTTP %d %s", rec.Code, rec.Body)
	}
	parent := got.Records[0].Object
	if parent == nil || parent.Access == nil || !parent.Access.IsAccessible {
		t.Fatalf("missing computed access: %s", rec.Body)
	}
}

func followRESTQueryLink(t *testing.T, handler http.Handler, row map[string]any, base, object string) map[string]any {
	t.Helper()
	attrs, _ := row["attributes"].(map[string]any)
	path, _ := attrs["url"].(string)
	id, ok := strings.CutPrefix(path, base+"/sobjects/"+object+"/")
	if !ok || id == "" || attrs["type"] != object {
		t.Fatalf("invalid %s record link: %v", object, attrs)
	}
	rec := nativeDateRequest(handler, http.MethodGet, path, "")
	var record map[string]any
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &record) != nil {
		t.Fatalf("GET %s: HTTP %d %s", path, rec.Code, rec.Body)
	}
	assertQueryRecordShape(t, record, object, id, path)
	return record
}

func TestRESTQueryAutomatedProcessRecordLinks(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "User")
	handler := New(&org)
	const query = "SELECT ProfileId, Profile.Name FROM User WHERE UserType = 'AutomatedProcess'"
	for _, row := range restProbeRows(t, "R3G3-review-profile") {
		route := strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G3-review-profile_"), "_rest")
		t.Run(route+"/"+row[1], func(t *testing.T) {
			base := "/services/data/v" + row[1]
			rows := neighborRESTQueryRows(t, handler, base, route, query)
			seen := map[string]bool{}
			for _, row := range rows {
				user := followRESTQueryLink(t, handler, row, base, "User")
				if user["ProfileId"] != row["ProfileId"] {
					t.Errorf("linked User ProfileId = %v, query returned %v", user["ProfileId"], row["ProfileId"])
				}
				seen[user["Id"].(string)] = true
			}
			if len(rows) != 2 || len(seen) != 2 {
				t.Fatalf("got %d users and %d distinct record links", len(rows), len(seen))
			}
		})
	}
}

func TestRESTQueryAutomatedProcessProfileNativeConformance(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Profile")
	const profileID = storage.ID("00e000000000005")
	org.Objects["Profile"].Records[profileID] = storage.Record{
		ID: profileID, Object: "Profile",
		Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")},
	}
	for _, user := range []struct {
		id   storage.ID
		name string
	}{
		{"005000000000002", "Automated Process"},
		{"005000000000003", "Data.com Clean"},
	} {
		id := user.id
		org.Objects["User"].Records[id] = storage.Record{
			ID: id, Object: "User",
			Fields: map[string]storage.Value{
				"Name":      storage.StringValue(user.name),
				"UserType":  storage.StringValue("AutomatedProcess"),
				"ProfileId": storage.IDValue(profileID),
			},
		}
	}

	check := func(name, api, route, query, nativeBody string) {
		t.Run(name, func(t *testing.T) {
			path := "/services/data/v" + api + "/" + route + "?q=" + url.QueryEscape(query)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			var want, got struct {
				TotalSize int
				Done      bool
				Records   []map[string]any
			}
			nativeBody = strings.NewReplacer("@automated", "005000000000002", "@datacom", "005000000000003").Replace(nativeBody)
			if err := json.Unmarshal([]byte(nativeBody), &want); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
				t.Fatalf("query: HTTP %d %s", rec.Code, rec.Body)
			}
			seen := map[string]bool{}
			for i, record := range got.Records {
				user := followRESTQueryLink(t, handler, record, "/services/data/v"+api, "User")
				seen[user["Id"].(string)] = true
				if record["ProfileId"] == string(profileID) {
					record["ProfileId"] = "<id>"
				}
				if i < len(want.Records) && want.Records[i]["attributes"] == nil {
					delete(record, "attributes")
				}
			}
			if !seen["005000000000002"] || !seen["005000000000003"] {
				t.Fatalf("stored User links returned IDs %v", seen)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Glade %#v, native %#v", got, want)
			}
		})
	}

	const profileIDQuery = "SELECT ProfileId, Profile.Name FROM User WHERE UserType = 'AutomatedProcess'"
	for _, row := range restProbeRows(t, "R3G3-review-profile") {
		route := strings.TrimSuffix(strings.TrimPrefix(row[0], "R3G3-review-profile_"), "_rest")
		check(row[0]+"/"+row[1], row[1], route, profileIDQuery, row[5])
	}

	// Replay the captured query and queryAll projections with stored users whose
	// ProfileId resolves, so an incorrect nested projection can materialize.
	const profileNameQuery = "SELECT Name, Profile.Name FROM User WHERE UserType = 'AutomatedProcess' ORDER BY Name"
	for _, row := range readRESTQueryRegressionRows(t) {
		api, route, probe, nativeBody := row[0], row[1], row[2], row[4]
		if probe == "automated-user-equals" {
			check(api+"/"+route, api, route, profileNameQuery, nativeBody)
		}
	}
}
