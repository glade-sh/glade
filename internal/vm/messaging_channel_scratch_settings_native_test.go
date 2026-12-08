package vm

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingChannelScratchSettingsNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/messaging_channel_dml/scratch-org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("incomplete MessagingChannel observations: %d rows, %v", len(rows), err)
	}

	for _, row := range rows[1:] {
		api, shape, status, message, field := row[0], row[1], row[2], row[3], row[4]
		t.Run(api+"/"+shape, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			if shape == "enabled" {
				// Feed the native scratch shape through the same settings
				// loader that prepares a local project org.
				root := t.TempDir()
				config := filepath.Join(root, "config")
				if err := os.Mkdir(config, 0700); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile("../apextest/testdata/conformance/nulls_order_messaging_lookup/scratch-def.json")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(config, "project-scratch-def.json"), data, 0600); err != nil {
					t.Fatal(err)
				}
				storage.ApplyOrgShape(&org, project.OrgShapeFeatures(root))
			}
			storage.EnsureStandardObject(&org, "MessagingChannel")
			machine := New(nil)
			machine.SetOrg(&org)
			source := `
MessagingChannel channel = new MessagingChannel(DeveloperName='Synthetic', MasterLabel='Synthetic',
    MessageType='Text', MessagingPlatformKey='Synthetic');
Database.SaveResult saved = Database.insert(channel, false, AccessLevel.SYSTEM_MODE);
`
			if status == "OK" {
				source += "System.assertEquals(true, saved.isSuccess());"
			} else {
				source += `
System.assertEquals(false, saved.isSuccess());
System.assertEquals(null, saved.getId());
System.assertEquals(1, saved.getErrors().size());
Database.Error failure = saved.getErrors()[0];
System.assertEquals(` + apexStringLiteral(status) + `, String.valueOf(failure.getStatusCode()));
System.assertEquals(` + apexStringLiteral(message) + `, failure.getMessage());
System.assertEquals(1, failure.getFields().size());
System.assertEquals(` + apexStringLiteral(field) + `, failure.getFields()[0]);
`
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(program, "MessagingDMLProbe"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
