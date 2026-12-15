package gladecli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/startupcache"
)

func TestRebuildStartupCachesMissingWorkflowAndDataWeaveMetadata(t *testing.T) {
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, route := range []struct {
		name          string
		subdir        string
		legacyVersion int
	}{
		{"test", startupcache.SubdirTest, 17},
		{"debug", startupcache.SubdirDAP, 28},
	} {
		t.Run(route.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			md := filepath.Join(root, "force-app/main/default")
			writeTestFile(t, filepath.Join(md, "objects/Widget__c/Widget__c.object-meta.xml"), `<CustomObject><label>Widget</label><pluralLabel>Widgets</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			writeTestFile(t, filepath.Join(md, "workflows/Widget__c.workflow-meta.xml"), `<Workflow>
<rules><fullName>FollowUpRule</fullName><active>true</active>
<criteriaItems><field>Widget__c.Name</field><operation>equals</operation><value>Example</value></criteriaItems>
<actions><name>FollowUp</name><type>Task</type></actions></rules>
<tasks><fullName>FollowUp</fullName><subject>Follow up</subject><status>Not Started</status><priority>Normal</priority></tasks></Workflow>`)
			script := filepath.Join(md, "dw/Echo.dwl")
			writeTestFile(t, script, "%dw 2.0\noutput application/json\n---\n1")
			writeTestFile(t, script+"-meta.xml", `<DataWeaveResource><apiVersion>67.0</apiVersion><isGlobal>true</isGlobal></DataWeaveResource>`)
			load := func() *startupcache.Entry {
				t.Helper()
				apextest.InvalidateRuntimeCaches()
				if route.subdir == startupcache.SubdirTest {
					var out bytes.Buffer
					if code := Run(t.Context(), []string{"test", "--project", root, "--no-serve", "--parallelism", "1"}, &out, &out); code != 0 {
						t.Fatalf("glade test failed: %s", out.String())
					}
				} else if _, _, _, err := loadDAPStartupState(root); err != nil {
					t.Fatal(err)
				}
				entry, err := startupcache.Read(root, route.subdir)
				if err != nil || entry == nil {
					t.Fatalf("read cache: present=%t err=%v", entry != nil, err)
				}
				rules := entry.Org.Objects["Widget__c"].Definition.WorkflowRules
				if len(rules) != 1 || len(rules[0].Tasks) != 1 || rules[0].Tasks[0].Subject != "Follow up" {
					t.Fatalf("cached workflow rules = %+v", rules)
				}
				scripts := entry.Org.Metadata.DataWeaveResources
				if len(scripts) != 1 || scripts[0].Name != "Echo" || !scripts[0].IsGlobal {
					t.Fatalf("cached scripts = %+v", scripts)
				}
				return entry
			}
			entry := load()
			entry.Version = route.legacyVersion
			entry.Org.Objects["Widget__c"].Definition.WorkflowRules[0].Tasks = nil
			entry.Org.Metadata.DataWeaveResources[0].IsGlobal = false
			if err := startupcache.Write(entry, route.subdir); err != nil {
				t.Fatal(err)
			}
			load()
		})
	}
}
