package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDateValueOfExplicitStringNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/review_date_string/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 1+19*2 {
		t.Fatalf("invalid native matrix: %v", err)
	}
	for index, row := range rows[1:] {
		if len(row) != 3 {
			t.Fatalf("invalid native row: %v", row)
		}
		api := fmt.Sprintf("%d.0", 50+index/2)
		route := []string{"anonymous", "istest"}[index%2]
		if row[0] != api || row[1] != route {
			t.Fatalf("expected %s/%s, got %v", api, route, row)
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			source := fmt.Sprintf(`Datetime d = Datetime.newInstance(2022,6,15,23,45,0); System.assertEquals('%s', String.valueOf(Date.valueOf(d)));`, row[2])
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetCurrentUser(storage.Record{ID: "005-date-probe", Object: "User", Fields: map[string]storage.Value{"TimeZoneSidKey": storage.StringValue("America/Los_Angeles")}})
			if row[1] == "istest" {
				machine.EnableTestContext()
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
