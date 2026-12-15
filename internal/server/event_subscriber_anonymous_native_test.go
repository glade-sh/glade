package server

import (
	"encoding/json"
	"io/fs"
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
			host := toolingEventSubscriberServer(t, fixture, api)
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

func toolingEventSubscriberServer(t *testing.T, fixture, api string, extraClasses ...string) *Server {
	t.Helper()
	root := t.TempDir()
	if err := filepath.WalkDir(fixture, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(fixture, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeServerTestFile(t, filepath.Join(root, relative), strings.ReplaceAll(string(data), "62.0", api))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, path := range extraClasses {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes", filepath.Base(path)), strings.ReplaceAll(string(data), "65.0", api))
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
	return host
}

func TestToolingLiveSubscriberPrincipalNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/automated_process_user_mode"
	runs := 0
	for _, file := range []string{"prod.tsv", "api65-subscriber-writes/org.tsv"} {
		data, err := os.ReadFile(filepath.Join(fixture, file))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			fields := strings.SplitN(line, "\t", 3)
			if len(fields) != 3 {
				t.Fatalf("invalid capture in %s", file)
			}
			if fields[1] == "isTest" {
				continue
			}
			api := fields[0]
			runs++
			t.Run(api, func(t *testing.T) {
				var want map[string]map[string]string
				if err := json.Unmarshal([]byte(fields[2]), &want); err != nil {
					t.Fatal(err)
				}
				live := filepath.Join(fixture, "api65-subscriber-writes", "PublishLive.cls")
				host := toolingEventSubscriberServer(t, filepath.Join(fixture, "project"), api, live, live+"-meta.xml")
				requireRecordProbeAnonymousSuccess(t, host, api, "PublishLive.run();")
				records := host.Org.Objects["Obs__c"].Records
				if len(records) != len(want) {
					t.Fatalf("got %d observations, want %d", len(records), len(want))
				}
				for _, record := range records {
					name, _ := record.GetField("Name")
					data, _ := record.GetField("Data__c")
					var fields map[string]string
					if err := json.Unmarshal([]byte(data.String), &fields); err != nil {
						t.Fatal(err)
					}
					expected, ok := want[name.String]
					if !ok {
						t.Fatalf("unexpected stage %q", name.String)
					}
					delete(want, name.String)
					for k, v := range expected {
						if fields[k] != v {
							t.Errorf("%s.%s = %q, native %q", name.String, k, fields[k], v)
						}
					}
				}
			})
		}
	}
	if runs != 5 {
		t.Fatalf("checked %d live rows, want 5", runs)
	}
}
