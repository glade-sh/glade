package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSetTraversalMutationSourceVersionNativeConformance(t *testing.T) {
	// The native test captures allow scalar Set mutations through 61.0,
	// including aliases of an ordinary set and a map's key set.
	for _, api := range []string{"50.0", "53.0", "61.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/SetTraversalProbe.cls")
			writeFile(t, path, `
@IsTest private class SetTraversalProbe {
    @IsTest static void addWhileIterating() {
        Set<String> values = new Set<String>{'seed'};
        Integer visits = 0;
        for (String value : values) { visits++; values.add('other'); }
        System.assertEquals(1, visits);
        System.assertEquals(2, values.size());
    }
    @IsTest static void removeViaAlias() {
        Set<Integer> original = new Set<Integer>{1,2};
        Set<Integer> derived = original;
        Integer visited = 0;
        for (Integer value : original) { visited++; derived.remove(value); }
        System.assertEquals(2, visited);
        System.assertEquals(0, original.size());
        System.assertEquals(0, derived.size());
    }
    @IsTest static void removeMapKeysViaAlias() {
        Map<Integer,String> owner = new Map<Integer,String>{1=>'one',2=>'two'};
        Set<Integer> original = owner.keySet();
        Set<Integer> derived = original;
        Integer visited = 0;
        for (Integer value : original) { visited++; derived.remove(value); }
        System.assertEquals(2, visited);
        System.assertEquals(0, original.size());
        System.assertEquals(0, derived.size());
    }
    @IsTest static void listStillFails() {
        List<Integer> values = new List<Integer>{1,2};
        for (Integer value : values) { values.clear(); }
    }
}
`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"SetTraversalProbe"}, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 4 {
				t.Fatalf("expected four test methods, got %+v", run.Summary())
			}
			legacy := api == "50.0" || api == "53.0" || api == "61.0"
			for _, suite := range run.Suites {
				for _, row := range suite.Cases {
					if legacy && row.MethodName != "listStillFails" {
						if row.Status != testreport.StatusPass {
							t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
						}
					} else if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.FinalException" ||
						row.Problem.Message != "Cannot modify a collection while it is being iterated." {
						t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
					}
				}
			}
		})
	}
}

func TestLegacySetLoopWithExplicitIterator(t *testing.T) {
	const api = "61.0"
	index := flowRefsIndex(t, api, map[string]string{"SetProbe": `public class SetProbe {
		public static void recordVisits() {
			Set<String> values = new Set<String>{'seed'};
			List<String> visited = new List<String>();
			for (String value : values) { visited.add(value); values.add('other'); }
			System.assertEquals(new List<String>{'seed'}, visited);
			System.assertEquals(new Set<String>{'seed', 'other'}, values);
		}
		public static Iterator<String> visit() {
			Set<String> values = new Set<String>{'seed'};
			Iterator<String> pending = values.iterator();
			for (String value : values) { values.add('other'); }
			System.assertEquals(new Set<String>{'seed', 'other'}, values);
			return pending;
		}
	}`}, nil)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
	if _, err := runSOSLAnonymous(t, runner.newMachine(), index, api, "SetProbe.recordVisits(); SetProbe.visit();"); err != nil {
		t.Fatal(err)
	}
	_, err := runSOSLAnonymous(t, runner.newMachine(), index, api, "SetProbe.visit().next();")
	var failure *vm.RuntimeError
	if !errors.As(err, &failure) || failure.Type != "System.FinalException" || failure.ExceptionMessage() != "Cannot modify a collection while it is being iterated." {
		t.Fatalf("resuming the iterator returned %v", err)
	}
}
