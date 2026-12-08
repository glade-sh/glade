package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingDMLNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/messaging_dml/org.tsv")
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
	if len(rows) < 2 || strings.Join(rows[0], ",") != "api,object,status,message,fields" {
		t.Fatalf("missing native Messaging observations: %v", rows)
	}
	for _, row := range rows[1:] {
		api, object, status, message := row[0], row[1], row[2], row[3]
		t.Run(object+"/"+api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, object)
			machine := New(nil)
			machine.SetOrg(&org)
			var source strings.Builder
			fmt.Fprintf(&source, "SObject row = new %s();\n", object)
			args := "row, false, AccessLevel.SYSTEM_MODE"
			if api == "50.0" {
				args = "row, false"
			}
			if object == "MessagingSession" && (api == "62.0" || api == "67.0") {
				// The two-field native rows supply Status. Check the empty constructor
				// separately against the system-mode capture before replaying those rows.
				source.WriteString(`Database.SaveResult empty = Database.insert(row, false, AccessLevel.SYSTEM_MODE);
System.assertEquals(false, empty.isSuccess());
System.assertEquals(null, empty.getId());
System.assertEquals(1, empty.getErrors().size());
Database.Error missing = empty.getErrors()[0];
System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(missing.getStatusCode()));
System.assertEquals('Required fields are missing: [MessagingChannelId, MessagingEndUserId, Status]', missing.getMessage());
System.assertEquals('MessagingChannelId,MessagingEndUserId,Status', String.join(missing.getFields(), ','));
row.put('Status', 'Waiting');
`)
			}
			fmt.Fprintf(&source, "Database.SaveResult saved = Database.insert(%s);\n", args)
			source.WriteString("System.assertEquals(false, saved.isSuccess());\n")
			source.WriteString("System.assertEquals(null, saved.getId());\n")
			if status != "-" {
				fields := strings.Split(row[4], ",")
				source.WriteString("System.assertEquals(1, saved.getErrors().size());\n")
				source.WriteString("Database.Error failure = saved.getErrors()[0];\n")
				fmt.Fprintf(&source, "System.assertEquals(%s, String.valueOf(failure.getStatusCode()));\n", apexStringLiteral(status))
				fmt.Fprintf(&source, "System.assertEquals(%s, failure.getMessage());\n", apexStringLiteral(message))
				fmt.Fprintf(&source, "System.assertEquals(%d, failure.getFields().size());\n", len(fields))
				for i, field := range fields {
					fmt.Fprintf(&source, "System.assertEquals(%s, failure.getFields()[%d]);\n", apexStringLiteral(field), i)
				}
			}
			program, err := CompileAnonymousWithOptions(source.String(), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(program, "MessagingDMLProbe"); err != nil {
				t.Fatal(err)
			}
			if len(org.Objects[object].Records) != 0 {
				t.Fatal("failed insert saved a record")
			}
		})
	}
}
