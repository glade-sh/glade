package server

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

const standardDescribeCaptures = "../apextest/testdata/conformance/standard_describe_profiles"

func TestRESTDescribeInstalledFieldFacetsNativeConformance(t *testing.T) {
	// NATIVE testdata/rest_describe_install/org.tsv:2-5 projects the field
	// facets from ../apextest/testdata/conformance/standard_describe_profiles/P0/api{62,67}/default/describes.json.gz:1.
	rows := validationRows(t, "testdata/rest_describe_install", "org.tsv", "api\tobject\tfield\tfacet\tobserved")
	if len(rows) != 4 {
		t.Fatalf("got %d native rows, want 4", len(rows))
	}
	for _, row := range rows {
		api, object, name, facet, want := row[0], row[1], row[2], row[3], row[4]
		t.Run(api+"/"+object, func(t *testing.T) {
			var expected any = want
			if facet == "groupable" {
				value, err := strconv.ParseBool(want)
				if err != nil {
					t.Fatal(err)
				}
				expected = value
			}
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(standardDescribeCaptures, "profiles", "P0.json")))
			h := New(&org)
			defer h.Close()
			for _, state := range []string{"cold", "installed"} {
				if state == "installed" {
					storage.EnsureStandardObject(&org, object)
					if object == "Organization" {
						// An installed definition with saved field metadata
						// takes precedence over the catalog declaration.
						saved := org.Objects[object]
						definition := storage.ObjectDefinition{APIName: object, Fields: map[string]storage.Field{
							name: saved.Definition.Fields[name],
						}}
						storage.EnsureStandardObjectFieldsForFeatures(&definition, org.ResolvedFeaturesReadOnly())
						saved.Definition = definition
						org.Objects[object] = saved
					}
				}
				describe := readInstallRESTDescribe(t, h, api, object)
				index := slices.IndexFunc(describe.Fields, func(field map[string]any) bool { return field["name"] == name })
				if index < 0 {
					t.Fatalf("%s: missing field %s", state, name)
				}
				if value := describe.Fields[index][facet]; value != expected {
					t.Errorf("%s: %s.%s = %v, want %v", state, name, facet, value, expected)
				}
			}
		})
	}
}

func TestPUOpportunityDescribeAssignedGrantNativeConformance(t *testing.T) {
	// NATIVE ../apextest/testdata/conformance/standard_describe_profiles/PU/fls-delta.tsv:143,151,308,316
	// NATIVE ../apextest/testdata/conformance/standard_describe_profiles/PU/api{62,67}/granted/describes.json.gz:1
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(standardDescribeCaptures, "profiles", "PU.json")))
	storage.EnsureStandardObject(&org, "Opportunity")
	storage.EnsureStandardObject(&org, "Order")
	storage.EnsureStandardObject(&org, "User")
	// The PU shape seeds a site guest. Add the administrator who received
	// the native StandardDescribeAccess assignment.
	org.Objects["User"].Records[storage.DefaultUserID] = storage.Record{ID: storage.DefaultUserID, Object: "User"}
	apextest.ApplyProjectPermissionSets(&org, project.Project{PermissionSetFiles: []string{
		filepath.Join(standardDescribeCaptures, "PU", "setup", "StandardDescribeAccess.permissionset-meta.xml"),
	}})
	var set storage.ID
	for id, record := range org.Objects["PermissionSet"].Records {
		if record.Fields["Name"].String == "StandardDescribeAccess" {
			set = id
			break
		}
	}
	if set == "" {
		t.Fatal("StandardDescribeAccess was not installed")
	}
	h := New(&org)
	defer h.Close()
	isContract := func(row map[string]any) bool { return row["name"] == "ContractId" }
	isOrders := func(row map[string]any) bool {
		return row["childSObject"] == "Order" && row["field"] == "OpportunityId"
	}
	for _, api := range []string{"62", "67"} {
		t.Run(api+".0", func(t *testing.T) {
			var native installRESTDescribe
			capture := capturedRESTDescriptions(t, "PU", api, "granted")
			if err := json.Unmarshal(capture["Opportunity"], &native); err != nil {
				t.Fatal(err)
			}
			contract := slices.IndexFunc(native.Fields, isContract)
			orders := slices.IndexFunc(native.ChildRelationships, isOrders)
			if contract < 0 || orders < 0 {
				t.Fatal("capture omitted ContractId or Orders")
			}
			for _, assigned := range []bool{false, true, false} {
				if assigned {
					org.Objects["PermissionSetAssignment"] = storage.ObjectState{Records: map[storage.ID]storage.Record{
						"assignment": {Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(storage.DefaultUserID), "PermissionSetId": storage.IDValue(set)}},
					}}
				} else {
					delete(org.Objects, "PermissionSetAssignment")
				}
				got := readInstallRESTDescribe(t, h, api+".0", "Opportunity")
				for _, row := range []struct {
					rows  []map[string]any
					match func(map[string]any) bool
					want  map[string]any
				}{{got.Fields, isContract, native.Fields[contract]}, {got.ChildRelationships, isOrders, native.ChildRelationships[orders]}} {
					rows := slices.DeleteFunc(row.rows, func(got map[string]any) bool { return !row.match(got) })
					if len(rows) > 1 || (len(rows) == 1) != assigned {
						t.Errorf("assigned %t: got %d rows for %v", assigned, len(rows), row.want)
					} else if assigned && !reflect.DeepEqual(rows[0], row.want) {
						t.Errorf("granted row = %v, want %v", rows[0], row.want)
					}
				}
			}
		})
	}
}

type installRESTDescribe struct {
	Fields             []map[string]any
	ChildRelationships []map[string]any
}

func readInstallRESTDescribe(t *testing.T, h *Server, api, object string) installRESTDescribe {
	t.Helper()
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/services/data/v"+api+"/sobjects/"+object+"/describe", nil))
	if res.Code != 200 {
		t.Fatalf("API %s %s describe returned %d", api, object, res.Code)
	}
	var describe installRESTDescribe
	if err := json.Unmarshal(res.Body.Bytes(), &describe); err != nil {
		t.Fatal(err)
	}
	return describe
}
