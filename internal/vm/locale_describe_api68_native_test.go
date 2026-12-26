package vm

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

type localeNativeEntry struct {
	Value   string `json:"value"`
	Label   string `json:"label"`
	Active  bool   `json:"active"`
	Default bool   `json:"defaultValue"`
}

type localeNativeDescribe struct {
	Restricted bool                `json:"restricted"`
	Entries    []localeNativeEntry `json:"entries"`
}

func localeNativeDescribeRows(t *testing.T) map[string]localeNativeDescribe {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "dml", "testdata", "locale_sid_key", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	out := map[string]localeNativeDescribe{}
	for scanner.Scan() {
		row := strings.SplitN(scanner.Text(), "\t", 3)
		if row[0] == "source_api" {
			continue
		}
		if len(row) != 3 || row[1] != "anonymous" {
			t.Fatal("invalid native locale row")
		}
		if _, duplicate := out[row[0]]; duplicate {
			t.Fatalf("duplicate locale row for API %s", row[0])
		}
		var payload localeNativeDescribe
		if err := json.Unmarshal([]byte(row[2]), &payload); err != nil {
			t.Fatal(err)
		}
		out[row[0]] = payload
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Each anonymous row in ../dml/testdata/locale_sid_key/org.tsv uses matching source and transport APIs.
func TestNativeLocaleDescribeVersioned(t *testing.T) {
	want := localeNativeDescribeRows(t)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		native, found := want[api]
		if !found || len(native.Entries) == 0 {
			t.Fatalf("missing native locale describe at API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			program, err := CompileAnonymousWithOptions(`Schema.DescribeFieldResult d = User.LocaleSidKey.getDescribe();
List<Schema.PicklistEntry> entries = d.getPicklistValues();
Boolean restricted = d.isRestrictedPicklist();`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got []localeNativeEntry
			for _, e := range result.Vars["entries"].Coll.GetList() {
				got = append(got, localeNativeEntry{Value: e.Fields["value"].Text, Label: e.Fields["label"].Text, Active: e.Fields["active"].Bool, Default: e.Fields["defaultValue"].Bool})
			}
			if gotRestricted := result.Vars["restricted"].Bool; gotRestricted != native.Restricted {
				t.Errorf("API %s restricted=%t, native %t", api, gotRestricted, native.Restricted)
			}
			if !reflect.DeepEqual(got, native.Entries) {
				t.Fatalf("API %s locale describe differs: got %d entries, native %d", api, len(got), len(native.Entries))
			}
		})
	}
}

func TestNativeLocaleDescribeFirstVersionRetained(t *testing.T) {
	want := localeNativeDescribeRows(t)
	for _, first := range []string{"62.0", "68.0"} {
		t.Run(first, func(t *testing.T) {
			org := storage.NewOrgState()
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: first, SourceContextBound: true}
			firstDesc, err := machine.describeFieldValue("User", "LocaleSidKey")
			if err != nil {
				t.Fatal(err)
			}
			other := "62.0"
			if first == other {
				other = "68.0"
			}
			machine.currentMethod = Method{APIVersion: other, SourceContextBound: true}
			secondDesc, err := machine.describeFieldValue("User", "LocaleSidKey")
			if err != nil {
				t.Fatal(err)
			}
			if len(firstDesc.Fields["picklistValues"].Coll.GetList()) != len(want[first].Entries) || len(secondDesc.Fields["picklistValues"].Coll.GetList()) != len(want[first].Entries) {
				t.Fatalf("first source %s: first=%d second=%d native=%d", first, len(firstDesc.Fields["picklistValues"].Coll.GetList()), len(secondDesc.Fields["picklistValues"].Coll.GetList()), len(want[first].Entries))
			}
		})
	}
}

// Local scope control: explicitly supplied project picklists must remain intact.
func TestNativeLocaleDescribePreservesExplicitPicklist(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["User"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "User", Fields: map[string]storage.Field{
			"LocaleSidKey": {APIName: "LocaleSidKey", Type: storage.FieldPicklist, RestrictedPicklist: true, PicklistValuesConfigured: true,
				PicklistValues: []storage.PicklistValue{{Value: "custom", Label: "Custom", Active: true}}},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "68.0", SourceContextBound: true}
	desc, err := machine.describeFieldValue("User", "LocaleSidKey")
	if err != nil {
		t.Fatal(err)
	}
	values := desc.Fields["picklistValues"].Coll.GetList()
	if len(values) != 1 || values[0].Fields["value"].Text != "custom" {
		t.Fatalf("explicit User locale list changed: %#v", values)
	}
}

// A describe must not mutate the catalog or the org used by DML.
func TestNativeLocaleDescribeDoesNotMutateSchema(t *testing.T) {
	before, ok := storage.StandardObjectDefinition("User")
	if !ok {
		t.Fatal("missing User catalog")
	}
	expected := append([]storage.PicklistValue(nil), before.Fields["LocaleSidKey"].PicklistValues...)
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "User")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "62.0", SourceContextBound: true}
	if _, err := machine.describeFieldValue("User", "LocaleSidKey"); err != nil {
		t.Fatal(err)
	}
	after, _ := storage.StandardObjectDefinition("User")
	if !reflect.DeepEqual(after.Fields["LocaleSidKey"].PicklistValues, expected) {
		t.Fatal("describe mutated standard catalog")
	}
	if user := org.Objects["User"]; !reflect.DeepEqual(user.Definition.Fields["LocaleSidKey"].PicklistValues, expected) {
		t.Fatal("describe mutated org schema")
	}
	engine := dml.NewEngine(&org)
	for _, locale := range []string{"en_BR", "en_MX", "en_SA"} {
		result := engine.Update([]storage.Record{{ID: storage.DefaultUserID, Object: "User", Fields: map[string]storage.Value{"LocaleSidKey": storage.StringValue(locale)}}})
		if len(result) != 1 || !result[0].Success {
			t.Fatalf("DML after API 62 describe for %s: %#v", locale, result)
		}
	}
}
