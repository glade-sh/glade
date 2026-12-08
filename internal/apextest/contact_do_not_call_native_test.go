package apextest

import (
	"fmt"
	"maps"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestContactDoNotCallNativeConformance(t *testing.T) {
	const path = "testdata/conformance/g5fix_donotcall/org.tsv"
	rows := tier2NativeRows(t, path)
	if len(rows) != 19 {
		t.Fatalf("expected a row for each API 50–68, got %d", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if len(row) != 9 || row[0] != api || row[1] != "isTest" {
			t.Fatalf("%s:%d: unexpected row %q", path, i+2, row)
		}
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE Contact.DoNotCall describe and insert internal/apextest/%s:%d %s %s", path, i+2, row[1], api)
			source := fmt.Sprintf(`@IsTest private class DncMinTest {
				@IsTest static void describeAccess() {
					Schema.DescribeFieldResult dnc = Contact.DoNotCall.getDescribe();
					Schema.DescribeFieldResult name = Contact.LastName.getDescribe();
					Schema.DescribeFieldResult created = Contact.CreatedDate.getDescribe();
					System.assertEquals(%s, dnc.isAccessible());
					System.assertEquals(%s, dnc.isCreateable());
					System.assertEquals(%s, name.isAccessible());
					System.assertEquals(%s, name.isCreateable());
					System.assertEquals(%s, created.isAccessible());
					System.assertEquals(%s, created.isCreateable());
				}
				@IsTest static void insertWithDoNotCall() {
					Contact c = new Contact(LastName = 'Min');
					c.put(Contact.DoNotCall, false);
					insert c;
					System.assertNotEquals(null, c.Id);
				}
			}`, row[2], row[3], row[4], row[5], row[6], row[7])
			index := standardObjectShapeProject(t, api, []string{}, map[string]string{"DncMinTest": source})
			run := Run(index, Options{SelectedClasses: []string{"DncMinTest"}, RuntimeRESTAPIVersion: "65.0", Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
				t.Fatalf("expected both named methods: %+v", run.Summary())
			}
			got := map[string]string{}
			for _, c := range run.Suites[0].Cases {
				outcome := string(c.Status)
				if c.Status == testreport.StatusFail && c.Problem != nil {
					outcome = c.Problem.Type + ": " + c.Problem.ResultMessage()
				}
				got[c.MethodName] = outcome
			}
			wantInsert := row[8]
			if wantInsert == "inserted" {
				wantInsert = string(testreport.StatusPass)
			}
			want := map[string]string{"describeAccess": string(testreport.StatusPass), "insertWithDoNotCall": wantInsert}
			if !maps.Equal(got, want) {
				t.Fatalf("named outcomes = %v, want %v", got, want)
			}
		})
	}
}
