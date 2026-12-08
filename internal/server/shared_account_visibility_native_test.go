package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const flowPermissionsFixture = "../apextest/testdata/conformance/g2p_flow_action_permissions"
const visibilityFixture = "../apextest/testdata/conformance/g2p_signed_in_visibility"

func signedInVisibilityServer(t *testing.T, version string, extraFiles ...string) *Server {
	t.Helper()
	proj := filepath.Join(visibilityFixture, "project")
	root := t.TempDir()
	if err := filepath.WalkDir(proj, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, err := filepath.Rel(proj, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		body := strings.ReplaceAll(string(b), "62", version)
		if filepath.Base(rel) == "VisibilityReader.permissionset-meta.xml" {
			body = strings.Replace(body, "</PermissionSet>", "<classAccesses><apexClass>CrossFlow50</apexClass><enabled>true</enabled></classAccesses><classAccesses><apexClass>CrossFlow62</apexClass><enabled>true</enabled></classAccesses></PermissionSet>", 1)
		}
		writeServerTestFile(t, filepath.Join(root, strings.ReplaceAll(rel, "62", version)), body)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sources := filepath.Join(visibilityFixture, "..", "g2p_flow_version_context", "classes")
	files, err := os.ReadDir(sources)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(sources, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes", f.Name()), string(b))
	}
	for _, rel := range extraFiles {
		data, err := os.ReadFile(filepath.Join(flowPermissionsFixture, "field", rel))
		if err != nil {
			t.Fatal(err)
		}
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default", rel), string(data))
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	if a := sema.Analyze(idx); a.HasErrors() || idx.HasErrors() {
		t.Fatal(idx.Diagnostics, a.Diagnostics)
	}
	org := apextest.OrgFromIndexForRequests(idx)
	lookup := func(kind, name string) storage.ID {
		for _, r := range org.Objects[kind].Records {
			if r.Fields["Name"].String == name {
				return r.ID
			}
		}
		t.Fatalf("missing fixture %s %s", kind, name)
		return ""
	}
	const reader storage.ID = "005000000000912"
	addVisualforceHTMLAccessUser(&org, reader, lookup("Profile", "Minimum Access - Salesforce"), "VisibilityReader")
	putVisibilityRecord(&org, storage.Record{ID: "0Pa000000000912", Object: "PermissionSetAssignment", Fields: map[string]storage.Value{
		"AssigneeId": storage.IDValue(reader), "PermissionSetId": storage.IDValue(lookup("PermissionSet", "VisibilityReader")),
	}})
	for i, tag := range []string{"Visible", "Hidden"} {
		accountID := storage.ID(fmt.Sprintf("00100000000091%d", i))
		contactID := storage.ID(fmt.Sprintf("00300000000091%d", i))
		putVisibilityRecord(&org, storage.Record{Object: "Account", ID: accountID, System: storage.SystemFields{OwnerID: storage.DefaultUserID}, Fields: map[string]storage.Value{"Name": storage.StringValue("Gate " + tag + " Parent")}})
		putVisibilityRecord(&org, storage.Record{Object: "Contact", ID: contactID, System: storage.SystemFields{OwnerID: storage.DefaultUserID}, Fields: map[string]storage.Value{"LastName": storage.StringValue("Gate " + tag + " Child"), "AccountId": storage.IDValue(accountID)}})
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	host := NewWithSource(&org, source)
	host.SetProjectIndex(idx)
	return host
}

func putVisibilityRecord(org *storage.OrgState, r storage.Record) {
	storage.EnsureStandardObject(org, r.Object)
	o := org.Objects[r.Object]
	o.PutRecord(r.ID, r)
	org.Objects[r.Object] = o
}

func TestSignedInAccountVisibilityNative(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(visibilityFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 96 || rows[0] != "source_api\tstage\tapex\tflow_account\tflow_contact\tinterview_account\tinterview_contact" {
		t.Fatal("incomplete signed-in observations")
	}
	auraData, err := os.ReadFile(filepath.Join(visibilityFixture, "..", "g2p_signed_in_aura", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	auraRows := strings.Split(strings.TrimSpace(string(auraData)), "\n")
	if len(auraRows) != 96 || auraRows[0] != "source_api\tstage\tcounts" {
		t.Fatal("incomplete Aura observations")
	}
	crossData, err := os.ReadFile(filepath.Join(visibilityFixture, "..", "g2p_flow_version_context", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	crossRows := strings.Split(strings.TrimSpace(string(crossData)), "\n")
	if len(crossRows) != 96 || crossRows[0] != "flow_api\tstage\tapi50_account\tapi50_contact\tapi62_account\tapi62_contact" {
		t.Fatal("incomplete crossed Flow source observations")
	}
	for api := 50; api <= 68; api++ {
		v := strconv.Itoa(api)
		t.Run(v, func(t *testing.T) {
			host := signedInVisibilityServer(t, v)
			reader := storage.ID("005000000000912")
			for step, stage := range []string{"owner", "unshared", "Read", "Edit", "revoked"} {
				col := strings.Split(rows[1+(api-50)*5+step], "\t")
				if len(col) != 7 || col[0] != v+".0" || col[1] != stage {
					t.Fatal("missing stage", stage)
				}
				actor := reader
				if stage == "owner" {
					actor = storage.DefaultUserID
				}
				if stage == "Read" || stage == "Edit" || stage == "revoked" {
					putVisibilityRecord(host.Org, storage.Record{Object: "AccountShare", ID: "00r000000000910", System: storage.SystemFields{IsDeleted: stage == "revoked"}, Fields: map[string]storage.Value{"AccountId": storage.IDValue("001000000000910"), "UserOrGroupId": storage.IDValue(reader), "AccountAccessLevel": storage.StringValue(stage), "RowCause": storage.StringValue("Manual")}})
				}
				request := func(method, endpoint, body string) string {
					req := httptest.NewRequest(method, endpoint, strings.NewReader(body))
					req.Header.Set("X-GLADE-User-Id", string(actor))
					req.Header.Set("Content-Type", "application/json")
					w := httptest.NewRecorder()
					host.ServeHTTP(w, req)
					if w.Code != 200 {
						t.Fatalf("stage %s HTTP %d %s", stage, w.Code, w.Body.String())
					}
					return strings.TrimSpace(w.Body.String())
				}
				var got, want []int
				body := request(http.MethodGet, "/services/apexrest/gatevisibility"+v+"/", "")
				if json.Unmarshal([]byte(body), &got) != nil || json.Unmarshal([]byte(col[2]), &want) != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("%s counts %s, native %s", stage, body, col[2])
				}
				aura := strings.Split(auraRows[1+(api-50)*5+step], "\t")
				if len(aura) != 3 || aura[0] != col[0] || aura[1] != stage {
					t.Fatal("missing Aura observation", stage)
				}
				req := httptest.NewRequest(http.MethodPost, "/lightning/apex/VisibilityEntry"+v+"/counts", strings.NewReader("{}"))
				req.Header.Set("X-GLADE-User-Id", string(actor))
				w := httptest.NewRecorder()
				host.ServeHTTP(w, req)
				var action struct {
					Data  []int
					Error json.RawMessage
				}
				var expected []int
				if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &action) != nil || len(action.Error) != 0 && string(action.Error) != "null" || json.Unmarshal([]byte(aura[2]), &expected) != nil || !reflect.DeepEqual(action.Data, expected) {
					t.Errorf("%s Aura action HTTP %d %s, native %s", stage, w.Code, w.Body.String(), aura[2])
				}
				for j, kind := range []string{"Account", "Contact"} {
					prefix := []string{"001", "003"}[j]
					input := fmt.Sprintf(`{"kind":%q,"targets":["%s000000000910","%s000000000911"]}`, kind, prefix, prefix)
					out := request(http.MethodPost, "/services/apexrest/gatevisibility"+v+"/", input)
					var values, interview []bool
					var flow []string
					if json.Unmarshal([]byte(out), &values) != nil || json.Unmarshal([]byte(col[5+j]), &interview) != nil || json.Unmarshal([]byte(col[3+j]), &flow) != nil || len(values) != 2 || len(flow) != 2 || !reflect.DeepEqual(values, interview) {
						t.Errorf("%s %s interview %s, native %s", stage, kind, out, col[5+j])
						continue
					}
					cross := strings.Split(crossRows[1+(api-50)*5+step], "\t")
					if len(cross) != 6 || cross[0] != col[0] || cross[1] != stage {
						t.Fatal("missing crossed version row")
					}
					for driverIndex, driver := range []string{"50", "62"} {
						input := fmt.Sprintf(`{"kind":%q,"version":%q,"targets":["%s000000000910","%s000000000911"]}`, kind, v, prefix, prefix)
						out := request(http.MethodPost, "/services/apexrest/crossvisibility"+driver+"/", input)
						var found, want []bool
						if json.Unmarshal([]byte(out), &found) != nil || json.Unmarshal([]byte(cross[2+driverIndex*2+j]), &want) != nil || len(found) != 2 || !reflect.DeepEqual(found, want) {
							t.Errorf("%s API %s caller, %s lookup %s, native %v", stage, driver, kind, out, want)
							continue
						}
						if driver == "62" {
							for index, visible := range found {
								if (flow[index] != "found" && flow[index] != "absent") || visible != (flow[index] == "found") {
									t.Errorf("%s %s user-context Get Records %d=%v, native %s", stage, kind, index, visible, flow[index])
								}
							}
						}
					}
					name := "Visible" + kind + v
					body := fmt.Sprintf(`{"inputs":[{"targetId":"%s000000000910"},{"targetId":"%s000000000911"}]}`, prefix, prefix)
					out = request(http.MethodPost, "/services/data/v67.0/actions/custom/flow/"+name, body)
					var results []struct {
						ActionName   string
						IsSuccess    bool
						OutputValues map[string]any
					}
					if err := json.Unmarshal([]byte(out), &results); err != nil || len(results) != len(flow) {
						t.Fatalf("invalid Flow action results %s", out)
					}
					for i, result := range results {
						value, present := result.OutputValues["outcome"]
						if !result.IsSuccess || result.ActionName != name || !present || (value != nil) != (flow[i] == "found") {
							t.Errorf("%s %s action result %d = %+v, native %s", stage, kind, i, result, flow[i])
						}
					}
				}
			}
		})
	}
}

// NATIVE deny Run Flows DefaultMode 400 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:2 FlowActionsREST 67.0
// NATIVE deny Run Flows SystemModeWithSharing 400 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:3 FlowActionsREST 67.0
// NATIVE deny Run Flows SystemModeWithoutSharing 400 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:4 FlowActionsREST 67.0
// NATIVE grant Run Flows DefaultMode 400 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:5 FlowActionsREST 67.0
// NATIVE grant Run Flows SystemModeWithSharing 200 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:6 FlowActionsREST 67.0
// NATIVE grant Run Flows SystemModeWithoutSharing 200 internal/apextest/testdata/conformance/g2p_flow_action_permissions/org.tsv:7 FlowActionsREST 67.0
func TestFlowActionPermissionsNativeConformance(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(flowPermissionsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	host := signedInVisibilityServer(t, "62")
	const reader storage.ID = "005000000000912"
	account := host.Org.Objects["Account"].Records["001000000000910"]
	account.System.OwnerID = reader
	putVisibilityRecord(host.Org, account)
	sets := host.Org.Objects["PermissionSetAssignment"]
	sets.DeleteRecord("0Pa000000000912")
	host.Org.Objects["PermissionSetAssignment"] = sets
	putVisibilityRecord(host.Org, storage.Record{Object: "PermissionSet", ID: "0PS000000000917", Fields: map[string]storage.Value{"Name": storage.StringValue("RunFlows"), "PermissionsRunFlow": storage.BooleanValue(true)}})
	var lookup storage.FlowRule
	for _, rule := range host.Org.Metadata.Flows {
		if rule.Name == "VisibleAccount62" {
			lookup = rule
		}
	}
	if !lookup.Active {
		t.Fatal("missing lookup Flow")
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 7 {
		t.Fatal("incomplete action permission observations")
	}
	for _, line := range lines[1:] {
		col := strings.Split(line, "\t")
		if len(col) != 6 {
			t.Fatal(line)
		}
		t.Run(col[0]+"/"+col[1], func(t *testing.T) {
			lookup.Name = "Access" + col[0] + col[1]
			lookup.RunInMode = col[1]
			host.Org.Metadata.Flows = append(host.Org.Metadata.Flows, lookup)
			if col[0] == "grant" {
				putVisibilityRecord(host.Org, storage.Record{Object: "PermissionSetAssignment", ID: "0Pa000000000918", Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(reader), "PermissionSetId": storage.IDValue("0PS000000000917")}})
			}
			req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/actions/custom/flow/"+lookup.Name, strings.NewReader(`{"inputs":[{"targetId":"001000000000910"}]}`))
			req.Header.Set("X-GLADE-User-Id", string(reader))
			w := httptest.NewRecorder()
			host.ServeHTTP(w, req)
			var results []struct {
				IsSuccess    bool
				Errors       []struct{ StatusCode string }
				OutputValues map[string]any
			}
			if strconv.Itoa(w.Code) != col[2] || json.Unmarshal(w.Body.Bytes(), &results) != nil || len(results) != 1 {
				t.Fatalf("HTTP %d %s, native %s", w.Code, w.Body.String(), line)
			}
			result := results[0]
			code := "-"
			if len(result.Errors) > 0 {
				code = result.Errors[0].StatusCode
			}
			if result.IsSuccess != (col[3] == "true") || code != col[4] || (result.OutputValues["outcome"] != nil) != (col[5] == "found") {
				t.Fatalf("got %s, native %s", w.Body.String(), line)
			}
		})
	}
}

// NATIVE unreadable lookup field INVALID_FIELD internal/apextest/testdata/conformance/g2p_flow_action_permissions/field/org.tsv:2 FlowActionsREST 67.0
func TestFlowActionUnreadableFieldNativeConformance(t *testing.T) {
	host := signedInVisibilityServer(t, "62", "flows/AccessNote62.flow-meta.xml", "objects/Account/fields/PrivateNote__c.field-meta.xml")
	req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/actions/custom/flow/AccessNote62", strings.NewReader(`{"inputs":[{"targetId":"001000000000910"}]}`))
	req.Header.Set("X-GLADE-User-Id", "005000000000912")
	account := host.Org.Objects["Account"].Records["001000000000910"]
	account.System.OwnerID = "005000000000912"
	putVisibilityRecord(host.Org, account)
	w := httptest.NewRecorder()
	host.ServeHTTP(w, req)
	raw, err := os.ReadFile(filepath.Join(flowPermissionsFixture, "field/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	row := strings.Split(strings.TrimSpace(strings.SplitN(string(raw), "\n", 2)[1]), "\t")
	var results []struct {
		IsSuccess bool
		Errors    []struct{ StatusCode string }
	}
	if len(row) != 5 || strconv.Itoa(w.Code) != row[3] || json.Unmarshal(w.Body.Bytes(), &results) != nil || len(results) != 1 || results[0].IsSuccess || len(results[0].Errors) != 1 || results[0].Errors[0].StatusCode != row[4] {
		t.Fatalf("HTTP %d %s, native %v", w.Code, w.Body.String(), row)
	}
}

func TestRESTFlowInterviewGUIDs(t *testing.T) {
	host := signedInVisibilityServer(t, "62", "flows/AccessNote62.flow-meta.xml", "objects/Account/fields/PrivateNote__c.field-meta.xml")
	seen := make(map[string]bool)
	for _, tc := range []struct {
		flow   string
		status int
	}{
		{"VisibleAccount62", http.StatusOK},
		{"AccessNote62", http.StatusBadRequest},
	} {
		t.Run(tc.flow, func(t *testing.T) {
			for range 2 {
				req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/actions/custom/flow/"+tc.flow,
					strings.NewReader(`{"inputs":[{"targetId":"001000000000910"},{"targetId":"001000000000911"}]}`))
				req.Header.Set("X-GLADE-User-Id", "005000000000912")
				w := httptest.NewRecorder()
				host.ServeHTTP(w, req)
				var results []struct {
					OutputValues struct {
						GUID string `json:"Flow__InterviewGuid"`
					}
				}
				if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &results) != nil || len(results) != 2 {
					t.Fatalf("HTTP %d %s", w.Code, w.Body.String())
				}
				for _, result := range results {
					guid := result.OutputValues.GUID
					if guid == "" || seen[guid] {
						t.Errorf("missing or reused interview GUID %q", guid)
					}
					seen[guid] = true
				}
			}
		})
	}
}

func TestRESTFlowPermissionFaultPrecedence(t *testing.T) {
	host := signedInVisibilityServer(t, "62", "flows/AccessNote62.flow-meta.xml", "objects/Account/fields/PrivateNote__c.field-meta.xml")
	for i := range host.Org.Metadata.Flows {
		rule := &host.Org.Metadata.Flows[i]
		if rule.Name == "AccessNote62" {
			rule.Steps = append(rule.Steps, storage.FlowStep{
				Kind: "recordLookup",
				RecordLookup: storage.FlowRecordLookup{
					Name: "FindOpportunity", ObjectName: "Opportunity", QueriedFields: []string{"Name"},
					GetFirstRecordOnly: true, StoreOutputAutomatically: true,
				},
			})
			break
		}
	}
	faults := make(map[string]int)
	for range 48 {
		req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/actions/custom/flow/AccessNote62",
			strings.NewReader(`{"inputs":[{"targetId":"001000000000910"}]}`))
		req.Header.Set("X-GLADE-User-Id", "005000000000912")
		w := httptest.NewRecorder()
		host.ServeHTTP(w, req)
		var results []struct {
			IsSuccess bool
			Errors    []struct{ StatusCode string }
		}
		if w.Code != http.StatusBadRequest || json.Unmarshal(w.Body.Bytes(), &results) != nil ||
			len(results) != 1 || results[0].IsSuccess || len(results[0].Errors) != 1 {
			t.Fatalf("HTTP %d %s", w.Code, w.Body.String())
		}
		faults[results[0].Errors[0].StatusCode]++
	}
	if faults["INVALID_TYPE"] != 48 {
		t.Fatalf("expected object permission faults to take precedence, got %v", faults)
	}
}

// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:2 ApexREST/Flow 50.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:3 ApexREST/Flow 50.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:4 ApexREST/Flow 50.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:5 ApexREST/Flow 50.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:6 ApexREST/Flow 50.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:7 ApexREST/Flow 51.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:8 ApexREST/Flow 51.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:9 ApexREST/Flow 51.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:10 ApexREST/Flow 51.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:11 ApexREST/Flow 51.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:12 ApexREST/Flow 52.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:13 ApexREST/Flow 52.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:14 ApexREST/Flow 52.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:15 ApexREST/Flow 52.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:16 ApexREST/Flow 52.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:17 ApexREST/Flow 53.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:18 ApexREST/Flow 53.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:19 ApexREST/Flow 53.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:20 ApexREST/Flow 53.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:21 ApexREST/Flow 53.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:22 ApexREST/Flow 54.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:23 ApexREST/Flow 54.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:24 ApexREST/Flow 54.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:25 ApexREST/Flow 54.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:26 ApexREST/Flow 54.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:27 ApexREST/Flow 55.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:28 ApexREST/Flow 55.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:29 ApexREST/Flow 55.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:30 ApexREST/Flow 55.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:31 ApexREST/Flow 55.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:32 ApexREST/Flow 56.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:33 ApexREST/Flow 56.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:34 ApexREST/Flow 56.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:35 ApexREST/Flow 56.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:36 ApexREST/Flow 56.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:37 ApexREST/Flow 57.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:38 ApexREST/Flow 57.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:39 ApexREST/Flow 57.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:40 ApexREST/Flow 57.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:41 ApexREST/Flow 57.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:42 ApexREST/Flow 58.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:43 ApexREST/Flow 58.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:44 ApexREST/Flow 58.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:45 ApexREST/Flow 58.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:46 ApexREST/Flow 58.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:47 ApexREST/Flow 59.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:48 ApexREST/Flow 59.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:49 ApexREST/Flow 59.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:50 ApexREST/Flow 59.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:51 ApexREST/Flow 59.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:52 ApexREST/Flow 60.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:53 ApexREST/Flow 60.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:54 ApexREST/Flow 60.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:55 ApexREST/Flow 60.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:56 ApexREST/Flow 60.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:57 ApexREST/Flow 61.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:58 ApexREST/Flow 61.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:59 ApexREST/Flow 61.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:60 ApexREST/Flow 61.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:61 ApexREST/Flow 61.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:62 ApexREST/Flow 62.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:63 ApexREST/Flow 62.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:64 ApexREST/Flow 62.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:65 ApexREST/Flow 62.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:66 ApexREST/Flow 62.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:67 ApexREST/Flow 63.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:68 ApexREST/Flow 63.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:69 ApexREST/Flow 63.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:70 ApexREST/Flow 63.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:71 ApexREST/Flow 63.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:72 ApexREST/Flow 64.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:73 ApexREST/Flow 64.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:74 ApexREST/Flow 64.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:75 ApexREST/Flow 64.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:76 ApexREST/Flow 64.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:77 ApexREST/Flow 65.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:78 ApexREST/Flow 65.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:79 ApexREST/Flow 65.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:80 ApexREST/Flow 65.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:81 ApexREST/Flow 65.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:82 ApexREST/Flow 66.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:83 ApexREST/Flow 66.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:84 ApexREST/Flow 66.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:85 ApexREST/Flow 66.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:86 ApexREST/Flow 66.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:87 ApexREST/Flow 67.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:88 ApexREST/Flow 67.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:89 ApexREST/Flow 67.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:90 ApexREST/Flow 67.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:91 ApexREST/Flow 67.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:92 ApexREST/Flow 68.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:93 ApexREST/Flow 68.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:94 ApexREST/Flow 68.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:95 ApexREST/Flow 68.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_visibility/org.tsv:96 ApexREST/Flow 68.0

// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:2 Aura 50.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:3 Aura 50.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:4 Aura 50.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:5 Aura 50.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:6 Aura 50.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:7 Aura 51.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:8 Aura 51.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:9 Aura 51.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:10 Aura 51.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:11 Aura 51.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:12 Aura 52.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:13 Aura 52.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:14 Aura 52.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:15 Aura 52.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:16 Aura 52.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:17 Aura 53.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:18 Aura 53.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:19 Aura 53.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:20 Aura 53.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:21 Aura 53.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:22 Aura 54.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:23 Aura 54.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:24 Aura 54.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:25 Aura 54.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:26 Aura 54.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:27 Aura 55.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:28 Aura 55.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:29 Aura 55.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:30 Aura 55.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:31 Aura 55.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:32 Aura 56.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:33 Aura 56.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:34 Aura 56.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:35 Aura 56.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:36 Aura 56.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:37 Aura 57.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:38 Aura 57.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:39 Aura 57.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:40 Aura 57.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:41 Aura 57.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:42 Aura 58.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:43 Aura 58.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:44 Aura 58.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:45 Aura 58.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:46 Aura 58.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:47 Aura 59.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:48 Aura 59.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:49 Aura 59.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:50 Aura 59.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:51 Aura 59.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:52 Aura 60.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:53 Aura 60.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:54 Aura 60.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:55 Aura 60.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:56 Aura 60.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:57 Aura 61.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:58 Aura 61.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:59 Aura 61.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:60 Aura 61.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:61 Aura 61.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:62 Aura 62.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:63 Aura 62.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:64 Aura 62.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:65 Aura 62.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:66 Aura 62.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:67 Aura 63.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:68 Aura 63.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:69 Aura 63.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:70 Aura 63.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:71 Aura 63.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:72 Aura 64.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:73 Aura 64.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:74 Aura 64.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:75 Aura 64.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:76 Aura 64.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:77 Aura 65.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:78 Aura 65.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:79 Aura 65.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:80 Aura 65.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:81 Aura 65.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:82 Aura 66.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:83 Aura 66.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:84 Aura 66.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:85 Aura 66.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:86 Aura 66.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:87 Aura 67.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:88 Aura 67.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:89 Aura 67.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:90 Aura 67.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:91 Aura 67.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:92 Aura 68.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:93 Aura 68.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:94 Aura 68.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:95 Aura 68.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_signed_in_aura/org.tsv:96 Aura 68.0

// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:2 ApexREST/Flow 50.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:3 ApexREST/Flow 50.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:4 ApexREST/Flow 50.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:5 ApexREST/Flow 50.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:6 ApexREST/Flow 50.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:7 ApexREST/Flow 51.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:8 ApexREST/Flow 51.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:9 ApexREST/Flow 51.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:10 ApexREST/Flow 51.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:11 ApexREST/Flow 51.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:12 ApexREST/Flow 52.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:13 ApexREST/Flow 52.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:14 ApexREST/Flow 52.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:15 ApexREST/Flow 52.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:16 ApexREST/Flow 52.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:17 ApexREST/Flow 53.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:18 ApexREST/Flow 53.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:19 ApexREST/Flow 53.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:20 ApexREST/Flow 53.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:21 ApexREST/Flow 53.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:22 ApexREST/Flow 54.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:23 ApexREST/Flow 54.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:24 ApexREST/Flow 54.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:25 ApexREST/Flow 54.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:26 ApexREST/Flow 54.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:27 ApexREST/Flow 55.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:28 ApexREST/Flow 55.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:29 ApexREST/Flow 55.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:30 ApexREST/Flow 55.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:31 ApexREST/Flow 55.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:32 ApexREST/Flow 56.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:33 ApexREST/Flow 56.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:34 ApexREST/Flow 56.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:35 ApexREST/Flow 56.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:36 ApexREST/Flow 56.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:37 ApexREST/Flow 57.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:38 ApexREST/Flow 57.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:39 ApexREST/Flow 57.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:40 ApexREST/Flow 57.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:41 ApexREST/Flow 57.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:42 ApexREST/Flow 58.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:43 ApexREST/Flow 58.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:44 ApexREST/Flow 58.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:45 ApexREST/Flow 58.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:46 ApexREST/Flow 58.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:47 ApexREST/Flow 59.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:48 ApexREST/Flow 59.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:49 ApexREST/Flow 59.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:50 ApexREST/Flow 59.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:51 ApexREST/Flow 59.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:52 ApexREST/Flow 60.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:53 ApexREST/Flow 60.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:54 ApexREST/Flow 60.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:55 ApexREST/Flow 60.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:56 ApexREST/Flow 60.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:57 ApexREST/Flow 61.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:58 ApexREST/Flow 61.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:59 ApexREST/Flow 61.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:60 ApexREST/Flow 61.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:61 ApexREST/Flow 61.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:62 ApexREST/Flow 62.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:63 ApexREST/Flow 62.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:64 ApexREST/Flow 62.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:65 ApexREST/Flow 62.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:66 ApexREST/Flow 62.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:67 ApexREST/Flow 63.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:68 ApexREST/Flow 63.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:69 ApexREST/Flow 63.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:70 ApexREST/Flow 63.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:71 ApexREST/Flow 63.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:72 ApexREST/Flow 64.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:73 ApexREST/Flow 64.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:74 ApexREST/Flow 64.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:75 ApexREST/Flow 64.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:76 ApexREST/Flow 64.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:77 ApexREST/Flow 65.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:78 ApexREST/Flow 65.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:79 ApexREST/Flow 65.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:80 ApexREST/Flow 65.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:81 ApexREST/Flow 65.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:82 ApexREST/Flow 66.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:83 ApexREST/Flow 66.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:84 ApexREST/Flow 66.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:85 ApexREST/Flow 66.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:86 ApexREST/Flow 66.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:87 ApexREST/Flow 67.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:88 ApexREST/Flow 67.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:89 ApexREST/Flow 67.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:90 ApexREST/Flow 67.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:91 ApexREST/Flow 67.0
// NATIVE owner internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:92 ApexREST/Flow 68.0
// NATIVE unshared internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:93 ApexREST/Flow 68.0
// NATIVE Read internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:94 ApexREST/Flow 68.0
// NATIVE Edit internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:95 ApexREST/Flow 68.0
// NATIVE revoked internal/apextest/testdata/conformance/g2p_flow_version_context/org.tsv:96 ApexREST/Flow 68.0
