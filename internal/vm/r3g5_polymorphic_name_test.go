package vm

import (
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestR3G5PolymorphicNameNativeConformance(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/namespaced_standard_field_soql/r3g5-43/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{
		"R3G5-43_what-account-field_anonymous": "What.BillingCity",
		"R3G5-43_what-missing_anonymous":       "What.g5reed__Missing__c",
		"R3G5-43_who-contact-field_anonymous":  "Who.Department",
		"R3G5-43_who-missing_anonymous":        "Who.g5reed__Missing__c",
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		field, ok := paths[row[0]]
		if !ok {
			t.Fatalf("unrecognized native row %q", row[0])
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = row[1]
			for _, object := range []string{"Account", "Contact", "Lead", "Task"} {
				storage.EnsureStandardObject(&org, object)
			}
			org.Metadata.PackageFieldsNarrow = true
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(
				"Database.query('SELECT What.Name, Who.Name FROM Task'); Database.query('SELECT "+field+" FROM Task');",
				CompileOptions{APIVersion: row[1]},
			)
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			want := strings.TrimPrefix(row[5], "runtime ")
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("runtime = %v, want %q", err, want)
			}
		})
	}
}
