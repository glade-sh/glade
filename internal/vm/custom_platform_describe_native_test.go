package vm

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func customPlatformDescribeNativeRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("../apextest/testdata/conformance/custom_platform_describe/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows[1:]
}

func TestCustomPlatformDescribeNativeRowsLoadedCatalog(t *testing.T) {
	rows := customPlatformDescribeNativeRows(t)
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api+"/describeGetter", func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			org.Objects["LinkProbe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "LinkProbe__c"}}
			var want []string
			for _, row := range rows {
				if row[0] != api || row[1] != "anonymous" || row[2] != "describe" {
					continue
				}
				storage.EnsureStandardObject(&org, row[4])
				want = append(want, strings.Join(row[3:8], "|"))
			}
			if len(want) != 28 {
				t.Fatal("incomplete native describe cell")
			}
			sort.Strings(want)
			machine := New(nil)
			machine.SetOrg(&org)
			for _, route := range []string{"first", "cached"} {
				t.Run(route, func(t *testing.T) {
					var got []string
					for _, value := range machine.describeChildRelationships("LinkProbe__c") {
						// The native probe projects only named relationships.
						if value.Fields["relationshipName"].Kind == ValueNull {
							continue
						}
						got = append(got, fmt.Sprintf("%s|%s|%s|%t|%t", value.Fields["relationshipName"].Text,
							value.Fields["childSObject"].Fields["object"].Text, value.Fields["field"].Fields["field"].Text,
							value.Fields["cascadeDelete"].Bool, value.Fields["restrictedDelete"].Bool))
					}
					sort.Strings(got)
					if !reflect.DeepEqual(want, got) {
						t.Fatalf("native describe (%d entries)=%v; Glade (%d entries)=%v", len(want), want, len(got), got)
					}
				})
			}
		})
	}
}

func TestCustomPlatformNativeQueriedEmptyChildAccessor(t *testing.T) {
	rows := customPlatformDescribeNativeRows(t)
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api+"/getSObjects", func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			org.Objects["LinkProbe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "LinkProbe__c"}}
			for _, row := range rows {
				if row[0] == api && row[1] == "anonymous" && row[2] == "describe" {
					storage.EnsureStandardObject(&org, row[4])
				}
			}
			machine := New(nil)
			machine.SetOrg(&org)
			for _, row := range rows {
				if row[0] != api || row[1] != "anonymous" || row[2] != "query" {
					continue
				}
				if row[8] != "reject" || row[9] != "System.NullPointerException" {
					t.Fatal("native empty accessor observation changed")
				}
				t.Run(row[3], func(t *testing.T) {
					parent := Object("LinkProbe__c")
					parent.Fields[row[3]] = List()
					parent.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(parent.Type, map[string]bool{strings.ToLower(row[3]): true})
					value, handled, err := machine.callSObjectMember(parent, "getSObjects", []Value{String(row[3])})
					if err != nil || !handled || value.Kind != ValueNull {
						t.Fatalf("native queried empty child accessor returns null; Glade kind=%s handled=%t err=%v", value.Kind, handled, err)
					}
				})
			}
		})
	}
}

func TestCustomPlatformDescribeVersionedNativeGrid(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/custom_platform_describe/versioned-describe.tsv"
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 20 {
		t.Fatal("expected native observations for 19 API versions")
	}
	// Load the newest catalog at every version to exercise visibility independently
	// of whether a newer platform object has already been materialized.
	catalog := customPlatformDescribeNativeRows(t)
	for i, line := range lines[1:] {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			cells := strings.SplitN(line, "\t", 3)
			if len(cells) != 3 || cells[0] != api || cells[1] != "Pass" {
				t.Fatal("incomplete native describe observation")
			}
			var want []string
			if err := json.Unmarshal([]byte(cells[2]), &want); err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = "68.0"
			const parentName = "LinkProbe__c"
			org.Objects[parentName] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: parentName}}
			for _, row := range catalog {
				if row[0] == "67.0" && row[1] == "anonymous" && row[2] == "describe" {
					storage.EnsureStandardObject(&org, row[4])
				}
			}
			// All unnamed edges in this sparse catalog are change events. Match the
			// captured children of loaded types and both deletion flags.
			const events = "../apextest/testdata/conformance/change_event_describe/native/anonymous-versioned.tsv"
			rows := testutil.VersionedTSV(t, events, api)
			_, parcelRow, _ := strings.Cut(rows, "\nparcel\tanonymous\t")
			payload, _, _ := strings.Cut(parcelRow, "\n")
			var parcel struct{ Children []string }
			if err := json.Unmarshal([]byte(payload), &parcel); err != nil || len(parcel.Children) == 0 {
				t.Fatalf("invalid native Parcel__c row at %s: %v", api, err)
			}
			for _, edge := range parcel.Children {
				child, _, _ := strings.Cut(edge, ".")
				base, event := strings.CutSuffix(child, "ChangeEvent")
				if _, loaded := org.Objects[base]; event && loaded {
					want = append(want, edge+"|false|false")
				}
			}
			sort.Strings(want)
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod.APIVersion = api
			for _, route := range []string{"first", "cached"} {
				var got []string
				for _, value := range machine.describeChildRelationships(parentName) {
					rel := value.Fields
					child, field := rel["childSObject"].Fields["object"].Text, rel["field"].Fields["field"].Text
					key := rel["relationshipName"].Text + "|" + child + "|" + field
					if rel["relationshipName"].Kind == ValueNull {
						key = child + "." + field + ":null"
					}
					got = append(got, fmt.Sprintf("%s|%t|%t", key, rel["cascadeDelete"].Bool, rel["restrictedDelete"].Bool))
				}
				sort.Strings(got)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s describe returned %v, want %v", route, got, want)
				}
			}
		})
	}
}

func TestCustomPlatformChildRelationshipSourceVersions(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/custom_platform_describe/"
	org := storage.NewOrgState()
	org.Objects["LinkProbe__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "LinkProbe__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Id":   {APIName: "Id", Type: storage.FieldID},
			"Name": {APIName: "Name", Type: storage.FieldString},
		}},
	}
	for _, row := range customPlatformDescribeNativeRows(t) {
		if row[0] == "62.0" && row[1] == "istest" && row[2] == "describe" {
			storage.EnsureStandardObject(&org, row[4])
		}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	setup, err := CompileAnonymous(readFixture(t, fixture+"setup.apex"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(setup); err != nil {
		t.Fatal(err)
	}
	capture := strings.Split(strings.TrimSpace(readFixture(t, fixture+"source_versions/org.tsv")), "\n")
	if len(capture) != 1+19*3 {
		t.Fatal("incomplete source version matrix")
	}
	for i, line := range capture[1:] {
		api := fmt.Sprintf("%d.0", 50+i/3)
		method := []string{"describeRows", "queryRows", "directRows"}[i%3]
		row := strings.SplitN(line, "\t", 3)
		if len(row) != 3 || row[0] != api || row[1] != method {
			t.Fatalf("unexpected capture row %d", i+2)
		}
		t.Run(api+"/"+method, func(t *testing.T) {
			file := method + ".apex"
			if method == "directRows" {
				file = "source_versions/" + file
			}
			program, err := CompileAnonymousWithOptions(readFixture(t, fixture+file), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(result.Debug, []string{row[2]}) {
				t.Errorf("%ssource_versions/org.tsv:%d wants %s, got %v", fixture, i+2, row[2], result.Debug)
			}
		})
	}
}
