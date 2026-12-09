package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PTriggerDescribeFieldMap(t *testing.T) {
	const topic = "g2p_trigger_describe"
	const project = "testdata/conformance/" + topic + "/project"
	template, err := os.ReadFile(filepath.Join(project, "trigger.in"))
	if err != nil {
		t.Fatal(err)
	}
	rows := g2pTopicRows(t, topic)
	if len(rows) != 19 {
		t.Fatalf("want 19 trigger versions, got %d", len(rows))
	}
	root := g2pProject(t, topic, "68.0")
	for _, row := range rows {
		major := strings.TrimSuffix(row["api"], ".0")
		path := filepath.Join(root, "force-app/main/default/triggers", "G2p013Describe"+major+".trigger")
		writeFile(t, path, strings.ReplaceAll(string(template), "__MAJOR__", major))
		writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+row["api"]+"</apiVersion><status>Active</status></ApexTrigger>")
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	triggers, failures := compileProjectTriggers(index)
	if len(failures) != 0 || len(triggers) != len(rows) {
		t.Fatalf("compiled %d triggers, failures %v", len(triggers), failures)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	source := `Map<String,String> result = G2p013DescribeCollector.collect();
for (String key : result.keySet()) { System.debug(key+'|'+result.get(key)); }`
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, message := range result.Debug {
		api, answer, ok := strings.Cut(message, "|")
		if ok {
			got[api+".0"] = answer
		}
	}
	for line, row := range rows {
		if value, exists := got[row["api"]]; !exists || value != row["observation"] {
			t.Errorf("NATIVE direct trigger field map testdata/conformance/%s/org.tsv:%d trigger %s\nglade %q\nnative %q", topic, line+2, row["api"], value, row["observation"])
		}
	}
}

func TestG2PMixedVersionGlobalDescribe(t *testing.T) {
	classes := map[string]string{
		"Describe58": `public class Describe58 {
			public static Map<String, Schema.SObjectType> build() { return Schema.getGlobalDescribe(); }
		}`,
		"Describe67Test": `@IsTest private class Describe67Test {
			static void check(Map<String, Schema.SObjectType> objects, Boolean present) {
				for (String key : new List<String>{'PrivacyRTBFRequest', 'DynamicDataCapture'}) {
					System.assertEquals(present, objects.keySet().contains(key.toLowerCase()), 'keys '+key);
					System.assertEquals(present, objects.containsKey(key), 'contains '+key);
					System.assertEquals(present, objects.get(key) != null, 'get '+key);
				}
			}
			@IsTest static void historical() { check(Describe58.build(), false); }
			@IsTest static void current() { check(Schema.getGlobalDescribe(), true); }
		}`,
	}
	index := nativeBoundaryIndexWithClassAPIs(t, "67.0", classes, nil, map[string]string{"Describe58": "58.0"},
		nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
	run := Run(index, Options{SelectedClasses: []string{"Describe67Test"}, NoDiskCache: true})
	if summary := run.Summary(); summary.Passed != 2 {
		t.Fatalf("%+v: %s", summary, firstRunProblem(run))
	}
}
