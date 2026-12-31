package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

const statusValueSetEmailService = `<EmailServicesFunction xmlns="http://soap.sforce.com/2006/04/metadata"><apexClass>StageMail</apexClass><attachmentOption>All</attachmentOption><authenticationFailureAction>Discard</authenticationFailureAction><authorizationFailureAction>Bounce</authorizationFailureAction><functionInactiveAction>Discard</functionInactiveAction><functionName>StageMail</functionName><isActive>true</isActive><isAuthenticationRequired>false</isAuthenticationRequired><isErrorRoutingEnabled>false</isErrorRoutingEnabled><isTextAttachmentsAsBinary>false</isTextAttachmentsAsBinary><isTlsRequired>false</isTlsRequired><overLimitAction>Discard</overLimitAction></EmailServicesFunction>`

const statusValueSetEmailClass = `global class StageMail implements Messaging.InboundEmailHandler { global Messaging.InboundEmailResult handleInboundEmail(Messaging.InboundEmail e, Messaging.InboundEnvelope v) { return null; } }`

// The value sets that decide IsClosed and IsWon belong to the captured generation of a
// project on disk: a cold, a warm and a restored runtime read them, and a changed file
// never meets a cache of the old one. With an email service in the project a file that is
// not captured stops every test; without one the project's metadata is lost.
func TestStatusValueSetSnapshotRoutes(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)
	value := func(name, flags string) string {
		return "<StandardValueSet><sorted>false</sorted><standardValue><fullName>" + name + "</fullName><default>false</default><label>" + name + "</label>" + flags + "</standardValue></StandardValueSet>"
	}
	const open, closed, won = "<closed>false</closed>", "<closed>true</closed>", "<closed>true</closed><won>true</won>"
	sets := []struct{ name, value, before, after string }{
		{"OpportunityStage", "Signed", won, closed},
		{"TaskStatus", "Parked", closed, open},
		{"CaseStatus", "Resolved", closed, open},
	}
	check := func(name, stage, task, kase string) string {
		return "@IsTest static void " + name + `() {
    Opportunity o = new Opportunity(Name = 'o', StageName = 'Signed', CloseDate = Date.today());
    Task t = new Task(Subject = 't', Status = 'Parked');
    Case c = new Case(Status = 'Resolved');
    insert o; insert t; insert c;
    o = [SELECT IsClosed, IsWon FROM Opportunity WHERE Id = :o.Id];
    System.assertEquals('` + stage + `', o.IsClosed + ' ' + o.IsWon);
    System.assertEquals(` + task + `, [SELECT IsClosed FROM Task WHERE Id = :t.Id].IsClosed);
    System.assertEquals(` + kase + `, [SELECT IsClosed FROM Case WHERE Id = :c.Id].IsClosed);
    System.assertEquals('Kept', Label.Kept);
  }
`
	}
	for _, suffix := range []string{".standardValueSet-meta.xml", ".standardValueSet"} {
		for _, service := range []bool{false, true} {
			name := "source format"
			if !strings.HasSuffix(suffix, "xml") {
				name = "metadata format"
			}
			if service {
				name += " with email service"
			}
			t.Run(name, func(t *testing.T) {
				InvalidateRuntimeCaches()
				root := t.TempDir()
				base := filepath.Join(root, "force-app/main/default")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(base, "labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>Kept</fullName><language>en_US</language><protected>false</protected><shortDescription>Kept</shortDescription><value>Kept</value></labels></CustomLabels>`)
				for name, source := range map[string]string{
					"StageMail": statusValueSetEmailClass,
					"StageTest": "@IsTest private class StageTest {\n  " + check("before", "true true", "true", "true") + "  " + check("after", "true false", "false", "false") + "}",
				} {
					writeFile(t, filepath.Join(base, "classes", name+".cls"), source)
					writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"), "<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
				}
				if service {
					writeFile(t, filepath.Join(base, "emailservices/StageMail.xml"), statusValueSetEmailService)
				}
				path := func(set string) string { return filepath.Join(base, "standardValueSets", set+suffix) }
				for _, set := range sets {
					writeFile(t, path(set.name), value(set.value, set.before))
				}
				run := func(route, method string) {
					t.Helper()
					index := loadTestIndex(t, root)
					ResetPerfCounters()
					got := Run(index, Options{SelectedClasses: []string{"StageTest"}, SelectedMethod: method, Parallelism: 1, PerfCounters: true})
					if s := got.Summary(); s.Total != 1 || s.Passed != 1 {
						t.Fatalf("%s: summary=%+v problem=%s", route, s, firstRunProblem(got))
					}
					phases := SnapshotPerfCounters().Phases
					if route == "restored" && (phases.DiskCacheHits != 1 || phases.CacheMisses != 0) {
						t.Fatalf("runtime was not restored from disk: %#v", phases)
					}
				}
				run("cold", "before")
				run("warm", "before")
				InvalidateRuntimeCaches()
				run("restored", "before")
				old := runtimeKey(loadTestIndex(t, root))
				for _, set := range sets {
					writeFile(t, path(set.name), value(set.value, set.after))
					key := runtimeKey(loadTestIndex(t, root))
					if key == old {
						t.Errorf("a changed %s kept the runtime key", set.name)
					}
					old = key
				}
				run("changed", "after")
				InvalidateRuntimeCaches()
				run("restored", "after")
			})
		}
	}
}
