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
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod.APIVersion = api
			for _, route := range []string{"first", "cached"} {
				var got []string
				for _, value := range machine.describeChildRelationships(parentName) {
					rel := value.Fields
					got = append(got, fmt.Sprintf("%s|%s|%s|%t|%t", rel["relationshipName"].Text, rel["childSObject"].Fields["object"].Text, rel["field"].Fields["field"].Text, rel["cascadeDelete"].Bool, rel["restrictedDelete"].Bool))
				}
				sort.Strings(got)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s describe returned %v, want %v", route, got, want)
				}
			}
		})
	}
}
