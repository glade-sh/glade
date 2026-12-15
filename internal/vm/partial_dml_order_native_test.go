package vm

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialDMLMultifieldNativeAssignmentOrder(t *testing.T) {
	f, err := os.Open("testdata/partial_dml_multifield/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			var payload struct {
				Results []struct {
					Errors []struct {
						Fields []string `json:"getFields"`
					} `json:"errors"`
				} `json:"results"`
			}
			if err := json.Unmarshal([]byte(row[3]), &payload); err != nil {
				t.Fatal(err)
			}
			machine := recordSharingControlMachine(t, "Private")
			state := machine.Org.Objects["Widget__c"]
			for _, field := range []string{"Zeta__c", "Alpha__c", "Mid__c"} {
				state.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldString}
			}
			machine.Org.Objects["Widget__c"] = state
			machine.currentMethod = Method{APIVersion: row[1]}
			record := Object("Widget__c")
			for _, field := range []string{"Zeta__c", "Alpha__c", "Mid__c"} {
				record.Fields[field] = String("value")
				markExplicitSObjectField(&record, field)
			}
			var got []string
			if apexversion.Before(row[1], 55) {
				// Below API 55 the explicit partial insert supplies the
				// field list through its SaveResult.
				program, err := CompileAnonymousWithOptions(`
Widget__c input = new Widget__c(Name='Synthetic');
input.Zeta__c='z'; input.Alpha__c='a'; input.Mid__c='m';
Database.SaveResult[] saved = Database.insert(new List<Widget__c>{input},false,AccessLevel.USER_MODE);
System.assertEquals(false,saved[0].isSuccess());
System.debug(JSON.serialize(saved[0].getErrors()[0].getFields()));
`, CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("debug=%v err=%v", result.Debug, err)
				}
				if err := json.Unmarshal([]byte(result.Debug[0]), &got); err != nil {
					t.Fatal(err)
				}
			} else {
				var err error
				got, err = machine.userModeDMLRecordAccess("insert", record, "isCreateable", "isCreateable", "", false)
				if err != nil {
					t.Fatal(err)
				}
			}
			if want := payload.Results[0].Errors[0].Fields; !reflect.DeepEqual(got, want) {
				t.Fatalf("fields=%v, native=%v", got, want)
			}
		})
	}
}
