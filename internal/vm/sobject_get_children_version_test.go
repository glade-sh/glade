package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestGetSObjectsUserHistoriesAfterJSONNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/json_standard_child_type/get_sobjects/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 15 || rows[0] != "api\troute\tresult" {
		t.Fatal("incomplete User.Histories getter capture")
	}
	for _, row := range rows[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 3 {
			t.Fatalf("invalid observation %q", row)
		}
		api, route, want := cols[0], cols[1], cols[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			org := shapedLazyOrg([]string{"EinsteinVisits"})
			org.APIVersion = "68.0"
			storage.EnsureStandardObject(&org, "User")
			storage.EnsureStandardObject(&org, "ProdtAttrScopeHistory")
			machine := New(nil)
			machine.SetOrg(&org)

			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`
try { JSON.deserializeStrict('{"F22UnknownField":1}', Account.class); }
catch (JSONException expected) {}
SObject row = (SObject)JSON.deserialize('{"Histories":{"totalSize":1,"done":true,"records":[{}]}}', User.class);
System.assert(JSON.serialize(row).contains('"type":"UserHistory"'));
String result;
try { result = String.valueOf(row.getSObjects('Histories')[0].getSObjectType()); }
catch (SObjectException e) { result = e.getTypeName() + ': ' + e.getMessage(); }
System.assertEquals('%s', result);`, want), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			switch route {
			case "anonymous":
				_, err = machine.Execute(program)
			case "istest":
				machine.EnableTestContext()
				_, err = machine.ExecuteTestInClass(program, "ChildTypeProbeTest")
			default:
				t.Fatalf("unknown capture route %q", route)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
