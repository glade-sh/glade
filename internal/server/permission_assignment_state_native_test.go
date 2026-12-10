package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestPermissionAssignmentStateNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_assignment_state/"
	rows := testutil.ReadCaptureTSV(t, dir+"org.tsv")
	if strings.Join(rows[0], ",") != "api,probe,http,outcome" {
		t.Fatal("invalid assignment capture header")
	}
	sources := map[string]string{"anonymous-insert": "anonymous.apex", "anonymous-readback-update": "readback-update.apex"}
	nativeErrors := map[string]string{
		"INVALID_FIELD":                   `[{"errorCode":"INVALID_FIELD","message":"No such column 'IsActive' on sobject of type PermissionSetAssignment"}]`,
		"INVALID_FIELD_FOR_INSERT_UPDATE": `[{"errorCode":"INVALID_FIELD_FOR_INSERT_UPDATE","message":"Unable to create/update fields: IsActive. Please check the security settings of this field and verify that it is read/write for your profile or permission set.","fields":["IsActive"]}]`,
		"INVALID_TYPE":                    `[{"errorCode":"INVALID_TYPE","message":"sObject type 'PermissionSetAssignment' is not supported."}]`,
	}
	template := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&template)
	setup := New(&template)
	setID := assignmentCreatedID(t, neighborJSONRequest(t, setup, http.MethodPost, "/services/data/v67.0/sobjects/PermissionSet",
		map[string]string{"Name": "DirectAssignmentStateProbe", "Label": "Direct Assignment State Probe"}))
	setup.Close()
	assignment := map[string]any{"AssigneeId": storage.DefaultUserID, "PermissionSetId": setID}
	expected := map[string]bool{"52.0/anonymous-readback-update": true, "68.0/anonymous-readback-update": true}
	for _, api := range testutil.ApexCaptureAPIs()[1:] {
		for _, probe := range strings.Fields(`rest-describe tooling-describe rest-profile-Id tooling-profile-Id
			rest-profile-IsActive tooling-profile-IsActive anonymous-insert rest-insert-omitted rest-inserted-IsActive
			rest-insert-false rest-insert-true rest-insert-null rest-update-false rest-update-true rest-update-null`) {
			expected[api+"/"+probe] = true
		}
	}
	for _, row := range rows[1:] {
		api, probe := row[0], row[1]
		name := api + "/" + probe
		if !expected[name] {
			t.Fatalf("unexpected or duplicate assignment capture: %s", name)
		}
		delete(expected, name)
		t.Run(name, func(t *testing.T) {
			org := template.CloneCopyOnWrite()
			handler := New(&org)
			base := "/services/data/v" + api + "/"
			object := base + "sobjects/PermissionSetAssignment"
			create := func() string {
				return assignmentCreatedID(t, neighborJSONRequest(t, handler, http.MethodPost, object, assignment))
			}
			route, operation, _ := strings.Cut(probe, "-")
			op, field, _ := strings.Cut(operation, "-")
			queryBase := base
			if route == "tooling" {
				queryBase += "tooling/"
			}
			var rec *httptest.ResponseRecorder
			var outcome string
			switch {
			case sources[probe] != "":
				body, err := os.ReadFile(dir + sources[probe])
				if err != nil {
					t.Fatal(err)
				}
				rec = restLocatorRequest(handler, http.MethodGet, base+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape(string(body)), "")
				if rec.Code == http.StatusOK {
					var result anonymousErrorAnswer
					if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || !result.Compiled || result.Success || result.ExceptionMessage == nil {
						t.Fatalf("anonymous assignment: %s", rec.Body)
					}
					outcome = strings.TrimPrefix(*result.ExceptionMessage, "System.AssertException: Assertion Failed: DIRECT_ASSIGNMENT|")
				}
			case op == "describe":
				rec = restLocatorRequest(handler, http.MethodGet, queryBase+"sobjects/PermissionSetAssignment/describe", "")
				if rec.Code == http.StatusOK {
					outcome = "absent"
					fields := assignmentDescribeFields(t, rec.Body.Bytes())
					if route == "rest" && (api == "62.0" || api == "67.0") {
						native := assignmentDescribeFields(t, capturedRESTDescriptions(t, "P0", strings.TrimSuffix(api, ".0"), "default")["PermissionSetAssignment"])
						for _, name := range []string{"ExpirationDate", "IsActive", "IsRevoked"} {
							if len(native[name]) != 57 {
								t.Fatalf("%s capture contains %d properties, want 57", name, len(native[name]))
							}
							for key, want := range native[name] {
								if got, present := fields[name][key]; !present || !reflect.DeepEqual(got, want) {
									t.Errorf("%s.%s = %#v (present %t), want %#v", name, key, got, present, want)
								}
							}
						}
					}
					if f := fields["IsActive"]; f != nil {
						outcome = fmt.Sprintf("%s,%t,%t,%t,%t,%t", f["type"], f["createable"], f["updateable"], f["nillable"], f["defaultedOnCreate"], f["defaultValue"])
					}
				}
			case op == "profile", probe == "rest-inserted-IsActive":
				where := "AssigneeId='" + string(storage.DefaultUserID) + "' AND PermissionSet.IsOwnedByProfile=true"
				if op == "inserted" {
					where = "Id='" + create() + "'"
				}
				path := queryBase + "query?q=" + url.QueryEscape("SELECT "+field+" FROM PermissionSetAssignment WHERE "+where)
				rec = restLocatorRequest(handler, http.MethodGet, path, "")
				if rec.Code == http.StatusOK {
					data := restProbePage(t, rec)
					if len(data.Records) != 1 {
						t.Fatalf("assignment query: %s", rec.Body)
					}
					if op == "profile" && field == "IsActive" {
						legacy := org.Clone()
						for _, seed := range legacy.Objects["PermissionSetAssignment"].Records {
							delete(seed.Fields, "IsActive")
						}
						old := restLocatorRequest(New(&legacy), http.MethodGet, path, "")
						if old.Code != rec.Code || old.Body.String() != rec.Body.String() {
							t.Fatal("legacy profile assignment differs from the captured value")
						}
					}
					value := data.Records[0][field]
					outcome = fmt.Sprintf("%t", value)
					if id, ok := value.(string); field == "Id" && ok && storage.ValidateID(storage.ID(id)) == nil {
						outcome = "present"
					}
				}
			case route == "rest" && (op == "insert" || op == "update"):
				method, path, body := http.MethodPost, object, maps.Clone(assignment)
				if op == "update" {
					method, path, body = http.MethodPatch, object+"/"+create(), map[string]any{}
				}
				if field != "omitted" {
					body["IsActive"] = json.RawMessage(field)
				}
				rec = neighborJSONRequest(t, handler, method, path, body)
				if rec.Code == http.StatusCreated {
					assignmentCreatedID(t, rec)
					outcome = "created"
				}
			default:
				t.Fatalf("unknown probe %s", probe)
			}
			wantStatus, _ := strconv.Atoi(row[2])
			if rec.Code >= 400 {
				assertSalesforceError(t, rec, wantStatus, row[3], "")
				if route == "rest" && (op == "insert" || op == "update") || probe == "tooling-profile-Id" && row[3] == "INVALID_TYPE" {
					checkRESTQueryNativeError(t, rec, row[2], nativeErrors[row[3]])
				}
				return
			}
			if rec.Code != wantStatus || outcome != row[3] {
				t.Errorf("HTTP %d %q, want HTTP %s %q", rec.Code, outcome, row[2], row[3])
			}
		})
	}
	if len(expected) != 0 {
		t.Fatalf("missing assignment captures: %v", expected)
	}
}

func assignmentDescribeFields(t *testing.T, body []byte) map[string]map[string]any {
	t.Helper()
	var describe struct{ Fields []map[string]any }
	if err := json.Unmarshal(body, &describe); err != nil {
		t.Fatal(err)
	}
	fields := make(map[string]map[string]any, len(describe.Fields))
	for _, field := range describe.Fields {
		fields[field["name"].(string)] = field
	}
	return fields
}

func assignmentCreatedID(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var result dml.Result
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !result.Success || storage.ValidateID(result.ID) != nil {
		t.Fatalf("assignment insert: HTTP %d %s", rec.Code, rec.Body)
	}
	return string(result.ID)
}
