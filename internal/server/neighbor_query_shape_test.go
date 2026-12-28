package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-37 and R5G3-44 capture the response bodies at the versions below.
func TestNeighborRESTQueryShape(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	const accountID = "001000000000031AAA"
	const contactID = "003000000000031AAA"
	const taskID = "00T000000000031AAA"
	const customID = "a01000000000031AAA"
	seed := func(object string, id storage.ID, fields map[string]storage.Value) {
		storage.EnsureStandardObject(&org, object)
		state := org.Objects[object]
		state.PutRecord(id, storage.Record{ID: id, Object: object, Fields: fields,
			System: storage.SystemFields{OwnerID: storage.DefaultUserID}})
		org.Objects[object] = state
	}
	seed("Account", accountID, map[string]storage.Value{"Name": storage.StringValue("Neighbor Account"), "Industry": storage.StringValue("Technology")})
	seed("Contact", contactID, map[string]storage.Value{"LastName": storage.StringValue("Neighbor Contact"), "Name": storage.StringValue("Neighbor Contact"), "AccountId": storage.IDValue(accountID)})
	seed("Task", taskID, map[string]storage.Value{"Subject": storage.StringValue("Neighbor Task"), "WhoId": storage.IDValue(contactID), "WhatId": storage.IDValue(accountID)})
	org.Objects["Neighbor__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Neighbor__c", KeyPrefix: "a01", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}},
	}}
	seed("Neighbor__c", customID, map[string]storage.Value{"Name": storage.StringValue("Neighbor custom")})
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	for _, tc := range []struct {
		name, query, want string
		apis, routes      []string
	}{
		{"aggregate", "SELECT Industry,COUNT(Id) n FROM Account WHERE Name='Neighbor Account' GROUP BY Industry",
			`{"Industry":"Technology","attributes":{"type":"AggregateResult"},"n":1}`,
			[]string{"62.0", "63.0", "64.0"}, []string{"query"}},
		{"custom", "SELECT Name FROM Neighbor__c ORDER BY Name",
			`{"Name":"Neighbor custom","attributes":{"type":"Neighbor__c","url":"@/Neighbor__c/` + customID + `"}}`,
			[]string{"62.0", "63.0", "64.0"}, []string{"query"}},
		{"typeof", "SELECT Subject,TYPEOF Who WHEN Contact THEN LastName WHEN Lead THEN Company END FROM Task WHERE Subject='Neighbor Task'",
			`{"Subject":"Neighbor Task","Who":{"LastName":"Neighbor Contact","attributes":{"type":"Contact","url":"@/Contact/` + contactID + `"}},"attributes":{"type":"Task","url":"@/Task/` + taskID + `"}}`,
			[]string{"62.0", "63.0", "64.0"}, []string{"query"}},
		{"multihop", "SELECT LastName,Email,Account.Owner.Name FROM Contact WHERE LastName='Neighbor Contact'",
			`{"LastName":"Neighbor Contact","Email":null,"Account":{"Owner":{"Name":"OWNER_NAME","attributes":{"type":"User","url":"@/User/` + storage.DefaultUserID + `"}},"attributes":{"type":"Account","url":"@/Account/` + accountID + `"}},"attributes":{"type":"Contact","url":"@/Contact/` + contactID + `"}}`,
			[]string{"65.0", "66.0", "67.0", "68.0"}, []string{"query", "queryAll"}},
		{"polymorphic", "SELECT Subject,Who.Name,What.Name FROM Task WHERE Subject='Neighbor Task'",
			`{"Subject":"Neighbor Task","Who":{"Name":"Neighbor Contact","attributes":{"type":"Name","url":"@/Contact/` + contactID + `"}},"What":{"Name":"Neighbor Account","attributes":{"type":"Name","url":"@/Account/` + accountID + `"}},"attributes":{"type":"Task","url":"@/Task/` + taskID + `"}}`,
			[]string{"65.0", "66.0", "67.0", "68.0"}, []string{"query", "queryAll"}},
	} {
		for _, api := range tc.apis {
			for _, route := range tc.routes {
				t.Run(tc.name+"/"+api+"/"+route, func(t *testing.T) {
					base := "/services/data/v" + api
					req := httptest.NewRequest(http.MethodGet, base+"/"+route+"?q="+url.QueryEscape(tc.query), nil)
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()
					h.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						t.Fatalf("status %d: %s", rec.Code, rec.Body)
					}
					wantText := strings.NewReplacer("@", base+"/sobjects", "OWNER_NAME", userDisplayName(h.currentUser(nil, ""), "")).Replace(tc.want)
					var got, want any
					if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal([]byte(`{"totalSize":1,"done":true,"records":[`+wantText+`]}`), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("got %s, want %v", rec.Body, want)
					}
				})
			}
		}
	}
}

func TestNeighborRESTQueryProjectionNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	const accountID, contactID, blankIndustryID = "001000000000031AAA", "003000000000031AAA", "001000000000032AAA"
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Site")
	storage.EnsureStandardObject(&org, "Contact")
	accounts := org.Objects["Account"]
	accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Glade REST projection probe"), "Industry": storage.StringValue("Technology"),
	}})
	accounts.PutRecord(blankIndustryID, storage.Record{ID: blankIndustryID, Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Sample account"),
	}})
	org.Objects["Account"] = accounts
	contacts := org.Objects["Contact"]
	contacts.PutRecord(contactID, storage.Record{ID: contactID, Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Query regression"), "AccountId": storage.IDValue(accountID),
	}})
	org.Objects["Contact"] = contacts
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	queries := map[string]string{
		"count-sites":                     "SELECT COUNT() FROM Site",
		"count-site-ids":                  "SELECT COUNT(Id) FROM Site",
		"count-accounts":                  "SELECT COUNT() FROM Account WHERE Name IN ('Glade REST projection probe','Sample account')",
		"count-account-ids":               "SELECT COUNT(Id) FROM Account WHERE Name IN ('Glade REST projection probe','Sample account')",
		"count-accounts-limit":            "SELECT COUNT() FROM Account WHERE Name IN ('Glade REST projection probe','Sample account') LIMIT 1",
		"mixed-aggregate":                 "SELECT Industry, COUNT(Id) n, COUNT(Name) FROM Account GROUP BY Industry",
		"qualified-relationship-id":       "SELECT contact.Account.Id FROM Contact",
		"relationship-label-alias":        "SELECT toLabel(Account.Industry) Id FROM Contact",
		"alias-control":                   "SELECT toLabel(Account.Industry) label FROM Contact",
		"alias-id-with-name":              "SELECT Account.Name, toLabel(Account.Industry) Id FROM Contact",
		"label-expr0":                     "SELECT toLabel(Industry) expr0, COUNT(Id) n FROM Account",
		"grouped-label-expr0":             "SELECT toLabel(Industry) expr0, COUNT(Id) n FROM Account GROUP BY Industry",
		"label-expr-prefix":               "SELECT toLabel(Industry) expr0a, COUNT(Id) n FROM Account",
		"label-aggregate-alias-collision": "SELECT toLabel(Industry) n, COUNT(Id) n FROM Account",
		"relationship-attributes-alias":   "SELECT Account.Name, toLabel(Account.Industry) attributes FROM Contact",
		"relationship-attributes-control": "SELECT Account.Name, toLabel(Account.Industry) industryLabel FROM Contact",
		"automated-user-equals":           "SELECT Name, Profile.Name FROM User WHERE UserType = 'AutomatedProcess' ORDER BY Name",
		"automated-user-in":               "SELECT Name, Profile.Name FROM User WHERE UserType IN ('AutomatedProcess') ORDER BY Name",
		"automated-user-type-equals":      "SELECT Name, UserType FROM User WHERE UserType = 'AutomatedProcess' ORDER BY Name",
		"automated-user-type-in":          "SELECT Name, UserType FROM User WHERE UserType IN ('AutomatedProcess') ORDER BY Name",
		"automated-user-name-filter":      "SELECT Name, UserType FROM User WHERE Name IN ('Automated Process','Data.com Clean') ORDER BY Name",
		"automated-user-or":               "SELECT Name, UserType FROM User WHERE UserType = 'AutomatedProcess' OR Name = 'Glade probe missing user' ORDER BY Name",
		"automated-user-unfiltered":       "SELECT Name, UserType FROM User ORDER BY Name",
	}
	replacer := strings.NewReplacer("@account", accountID, "@contact", contactID,
		"@automated", "005000000000lo1", "@datacom", "005000000000lo2")
	for _, row := range readRESTQueryRegressionRows(t) {
		api, route, name, status, result := row[0], row[1], row[2], row[3], row[4]
		query, ok := queries[name]
		if !ok {
			continue
		}
		t.Run(api+"/"+route+"/"+name, func(t *testing.T) {
			path := "/services/data/v" + api + "/" + route + "?q=" + url.QueryEscape(query)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if status != fmt.Sprint(rec.Code) {
				t.Fatalf("status %d, want %s: %s", rec.Code, status, rec.Body)
			}
			var got, want any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			nativeBody := []byte(replacer.Replace(result))
			if err := json.Unmarshal(nativeBody, &want); err != nil {
				t.Fatal(err)
			}
			if name == "relationship-attributes-alias" {
				gotAttributes := restAccountAttributeMembers(t, rec.Body.Bytes())
				wantAttributes := restAccountAttributeMembers(t, nativeBody)
				if len(wantAttributes) != 2 || !reflect.DeepEqual(gotAttributes, wantAttributes) {
					t.Fatalf("Account attributes members = %v, want %v", gotAttributes, wantAttributes)
				}
			}
			if name == "mixed-aggregate" {
				// Salesforce is free to return these groups in either order.
				sortAggregateGroups := func(body any) {
					records := body.(map[string]any)["records"].([]any)
					sort.Slice(records, func(i, j int) bool {
						return fmt.Sprint(records[i].(map[string]any)["Industry"]) <
							fmt.Sprint(records[j].(map[string]any)["Industry"])
					})
				}
				sortAggregateGroups(got)
				sortAggregateGroups(want)
			}
			if name == "automated-user-unfiltered" {
				body := got.(map[string]any)
				var platformUsers []any
				for _, entry := range body["records"].([]any) {
					switch entry.(map[string]any)["Name"] {
					case "Automated Process", "Data.com Clean":
						platformUsers = append(platformUsers, entry)
					}
				}
				body["records"] = platformUsers
				body["totalSize"] = float64(len(platformUsers))
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s, want %v", rec.Body, want)
			}
		})
	}
}

// Decode the Account object without folding duplicate attributes into one key.
func restAccountAttributeMembers(t *testing.T, body []byte) []any {
	t.Helper()
	var response struct {
		Records []struct{ Account json.RawMessage }
	}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Records) != 1 {
		t.Fatalf("expected one record, got %s", body)
	}
	decoder := json.NewDecoder(bytes.NewReader(response.Records[0].Account))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		t.Fatalf("expected an Account object, got %s", response.Records[0].Account)
	}
	var attributes []any
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			t.Fatal(err)
		}
		if key == "attributes" {
			attributes = append(attributes, value)
		}
	}
	return attributes
}

func TestRESTQueryReservedAggregateAliases(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	accounts := org.Objects["Account"]
	const accountID = "001000000000031AAA"
	accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Aggregate alias"),
	}})
	org.Objects["Account"] = accounts
	h := New(&org)
	t.Cleanup(func() { h.Close() })

	for _, tc := range []struct {
		projection string
		want       map[string]float64
	}{
		// NATIVE g2p_rest_query org.tsv aggalias-attributes rest 62.0-68.0.
		// The aggalias-id rows are replayed by the conformance test.
		{"COUNT(Id) attributes", map[string]float64{"attributes": 1}},
		{"COUNT(Id) n, COUNT(Industry) attributes, COUNT(Name)", map[string]float64{
			"n": 1, "attributes": 0, "expr0": 1,
		}},
	} {
		t.Run(tc.projection, func(t *testing.T) {
			query := "SELECT " + tc.projection + " FROM Account"
			req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/query?q="+url.QueryEscape(query), nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}
			var got struct {
				Records []map[string]any
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Records) != 1 {
				t.Fatalf("expected one aggregate result, got %s", rec.Body)
			}
			for key, want := range tc.want {
				if got.Records[0][key] != want {
					t.Errorf("%s = %v, want %v in %s", key, got.Records[0][key], want, rec.Body)
				}
			}
		})
	}
}

func readRESTQueryRegressionRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("testdata/conformance/rest-query-projection/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 585 {
		t.Fatalf("expected 584 native observations, got %d rows including header", len(rows))
	}
	return rows[1:]
}

func TestNeighborRESTQueryLocator(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	const objectName = "Neighbor__c"
	object := storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: objectName, KeyPrefix: "a01",
		Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}},
	}}
	for i := 0; i <= 2000; i++ {
		id := storage.ID(fmt.Sprintf("a01%012d", i))
		object.PutRecord(id, storage.Record{Object: objectName, ID: id,
			Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprintf("Record %04d", i))}})
	}
	org.Objects[objectName] = object
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	type page struct {
		TotalSize      int
		Done           bool
		Records        []struct{ Name string }
		NextRecordsURL string
	}
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	getPage := func(t *testing.T, path string) page {
		t.Helper()
		rec := get(path)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		var result page
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	nativePages := map[string]map[string]string{}
	for _, row := range readRESTQueryRegressionRows(t) {
		if row[2] != "custom-locator" {
			continue
		}
		if row[3] != "200" {
			t.Fatalf("native locator returned status %s", row[3])
		}
		if nativePages[row[0]] == nil {
			nativePages[row[0]] = map[string]string{}
		}
		nativePages[row[0]][row[1]] = row[4]
	}
	for _, api := range []string{"62.0", "63.0", "64.0"} {
		t.Run(api, func(t *testing.T) {
			base := "/services/data/v" + api
			first := getPage(t, base+"/query?q="+url.QueryEscape("SELECT Name FROM Neighbor__c ORDER BY Name"))
			if first.Done || first.TotalSize != 2001 || len(first.Records) != 2000 || !strings.HasPrefix(first.NextRecordsURL, base+"/query/") {
				t.Fatalf("first page: done=%v total=%d records=%d next=%q", first.Done, first.TotalSize, len(first.Records), first.NextRecordsURL)
			}
			compare := func(route string, got map[string]any) {
				t.Helper()
				var want map[string]any
				if err := json.Unmarshal([]byte(nativePages[api][route]), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s got %v, want %v", route, got, want)
				}
			}
			compare("query", map[string]any{"totalSize": float64(first.TotalSize), "done": first.Done,
				"count": float64(len(first.Records)), "hasNext": first.NextRecordsURL != ""})
			second := getPage(t, first.NextRecordsURL)
			if !second.Done || second.TotalSize != 2001 || len(second.Records) != 1 || second.Records[0].Name != "Record 2000" || second.NextRecordsURL != "" {
				t.Fatalf("final page: %+v", second)
			}
			compare("queryMore", map[string]any{"totalSize": float64(second.TotalSize), "done": second.Done,
				"count": float64(len(second.Records)), "name": second.Records[0].Name})
		})
	}
	current := getPage(t, "/services/data/v68.0/query?q="+url.QueryEscape("SELECT Name FROM Neighbor__c ORDER BY Name"))
	unsupported := get(strings.Replace(current.NextRecordsURL, "/v68.0/", "/v69.0/", 1))
	assertSalesforceError(t, unsupported, http.StatusNotFound, "NOT_FOUND", nativeRESTResourceNotFoundMessage)

	if rec := getPage(t, strings.Replace(current.NextRecordsURL, "/v68.0/", "/v64.0/", 1)); !rec.Done || rec.TotalSize != 2001 || len(rec.Records) != 1 || rec.Records[0].Name != "Record 2000" {
		t.Fatalf("cross-version continuation: %+v", rec)
	}
	continued := getPage(t, current.NextRecordsURL)
	if !continued.Done || continued.TotalSize != 2001 || len(continued.Records) != 1 || continued.Records[0].Name != "Record 2000" || continued.NextRecordsURL != "" {
		t.Fatalf("final page after cross-version request: %+v", continued)
	}
}
