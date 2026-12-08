package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestToolingAfterCommitSubscriberWriteNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/event_trigger_exceptions_c4/project"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			// The fixture is checked in at its floor. Run its Apex at each captured API.
			for _, path := range []string{"sfdx-project.json", "force-app/main/default/classes/C4Probe.cls-meta.xml", "force-app/main/default/triggers/C4EvtTrig.trigger-meta.xml"} {
				path = filepath.Join(root, path)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeServerTestFile(t, path, strings.ReplaceAll(string(data), "62.0", api))
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			org, err := apextest.OrgFromIndexWithConfiguredPermissions(index)
			if err != nil {
				t.Fatal(err)
			}
			host := New(&org)
			host.SetProjectIndex(index)
			t.Run("publish", func(t *testing.T) {
				requireRecordProbeAnonymousSuccess(t, host, api, "EventBus.publish(new List<C4Evt__e>{new C4Evt__e(Note__c='npe'),new C4Evt__e(Note__c='limit')});")
			})
			// event_trigger_exceptions_c4/anonymous.tsv: the later request finds
			// one pe_before from the throwing subscriber and no pe_after.
			requireRecordProbeAnonymousSuccess(t, host, api, `
				List<String> rows = C4Probe.dump();
				System.assertEquals(1, rows.size());
				System.assert(rows[0].startsWith('pe_before='));
				Map<String,Object> obs = (Map<String,Object>) JSON.deserializeUntyped(rows[0].substringAfter('='));
				System.assertEquals('npe', obs.get('mode'));
				System.assertEquals('AutomatedProcess', obs.get('userType'));
				System.assertEquals(0, obs.get('dml'));
				System.assertEquals(0, obs.get('queries'));
			`)
		})
	}
}
