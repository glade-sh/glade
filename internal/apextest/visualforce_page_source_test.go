package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// visualforcePageSourceDependencies are the two dependencies captured in
// testdata/visualforce_page_source/org.tsv. Each page is rejected at
// deployment until its dependency exists.
var visualforcePageSourceDependencies = []struct {
	name, markup, path, body string
}{
	{
		name:   "Apex controller",
		markup: `<apex:page controller="NativeF21Controller">{!greeting}</apex:page>`,
		path:   "classes/NativeF21Controller.cls",
		body:   `public class NativeF21Controller { public String getGreeting() { return 'probe'; } }`,
	},
	{
		name:   "custom object",
		markup: `<apex:page standardController="NativeF21Object__c"/>`,
		path:   "objects/NativeF21Object__c/NativeF21Object__c.object-meta.xml",
		body: `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
  <label>Native F21 Object</label><pluralLabel>Native F21 Objects</pluralLabel>
  <nameField><label>Name</label><type>Text</type></nameField>
  <deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>
</CustomObject>`,
	},
}

func copyVisualforcePageSourceProject(t *testing.T, markup string) (root, base string) {
	t.Helper()
	root = t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/visualforce_page_source")); err != nil {
		t.Fatal(err)
	}
	base = filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "pages/ProbeScreen.page"), markup)
	return root, base
}

func visualforcePageSourceProblems(run testreport.Run) string {
	var problems []string
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Problem != nil {
				problems = append(problems, testCase.MethodName+": "+testCase.Problem.Message)
			}
		}
	}
	return strings.Join(problems, "\n")
}

// The rejected page is the project's only page, so validation accepts no page
// at all. The named token must stay unknown until the dependency arrives.
func TestRejectedOnlyVisualforcePageIsUnknownByName(t *testing.T) {
	for _, dependency := range visualforcePageSourceDependencies {
		t.Run(dependency.name, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			root, base := copyVisualforcePageSourceProject(t, dependency.markup)

			rejected := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			problems := visualforcePageSourceProblems(rejected)
			if got := rejected.Summary(); got.Total != 2 || got.Passed != 1 ||
				!strings.Contains(problems, "namedPage: ") || !strings.Contains(problems, "unknown Visualforce page Page.ProbeScreen") {
				t.Fatalf("before dependency: summary = %#v; %s", got, problems)
			}

			// org.tsv: after dependency, @IsTest, 2 passed.
			writeFile(t, filepath.Join(base, dependency.path), dependency.body)
			accepted := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if got := accepted.Summary(); got.Total != 2 || got.Passed != 2 {
				t.Fatalf("after dependency: summary = %#v; %s", got, visualforcePageSourceProblems(accepted))
			}
		})
	}
}

func TestDynamicLabelInVisualforceRepeatKeepsPageAvailable(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/commons/localization")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"66.0"}`)
	writeFile(t, filepath.Join(base, "LabelList.page"), `<apex:page controller="LabelListController">
  <apex:outputPanel><apex:repeat var="val" value="{!labels}">"{!$Label[val]}"</apex:repeat></apex:outputPanel>
</apex:page>`)
	writeFile(t, filepath.Join(base, "LabelList.page-meta.xml"), `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata">
  <apiVersion>54.0</apiVersion><label>Label List</label>
</ApexPage>`)
	writeFile(t, filepath.Join(base, "LabelListController.cls"), `public class LabelListController {
  public List<String> getLabels() { return new List<String>{'Greeting'}; }
  public static PageReference getLabelPage() { return Page.LabelList; }
}`)
	writeFile(t, filepath.Join(base, "LabelListTest.cls"), `@IsTest
private class LabelListTest {
  @IsTest static void resolvesPage() {
    System.assertEquals('/apex/labellist', LabelListController.getLabelPage().getUrl());
  }
}`)

	index := loadTestIndex(t, root)
	run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		t.Fatalf("summary = %#v; %s", got, visualforcePageSourceProblems(run))
	}
}

func assertProbeScreenUnknown(t *testing.T, route string, entry runtimeCacheEntry) {
	t.Helper()
	if len(entry.PageNames) != 0 {
		t.Fatalf("%s: registered pages = %v, want none", route, entry.PageNames)
	}
	program, err := vm.CompileAnonymous(`PageReference ref = Page.ProbeScreen;`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = entry.restored.CloneMachine(nil).Execute(program)
	if err == nil || !strings.Contains(err.Error(), "unknown Visualforce page Page.ProbeScreen") {
		t.Errorf("%s: Page.ProbeScreen error = %v, want an unknown page", route, err)
	}
}

func TestRejectedOnlyVisualforcePageStaysUnknownAcrossRuntimeRoutes(t *testing.T) {
	const markup = `<apex:page controller="NativeF21Controller">{!greeting}</apex:page>`

	t.Run("startup cache restore", func(t *testing.T) {
		t.Cleanup(EnableDiskCacheForTesting())
		for _, perf := range []bool{false, true} {
			InvalidateRuntimeCaches()
			t.Cleanup(InvalidateRuntimeCaches)
			root, _ := copyVisualforcePageSourceProject(t, markup)
			index := loadTestIndex(t, root)
			var key runtimeCacheKey
			var built, restored runtimeCacheEntry
			var err error
			var ok bool
			if perf {
				key, built, err = runtimeFromIndexWithSourceDigestsAndPerf(index, nil, newSourceCache(), true, &runPerfCounters{})
			} else {
				key, built, err = runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), true)
			}
			if err != nil {
				t.Fatal(err)
			}
			assertProbeScreenUnknown(t, "built", built)
			if perf {
				restored, ok = tryLoadDiskRuntimeWithPerf(index, nil, key, &runPerfCounters{})
			} else {
				restored, ok = tryLoadDiskRuntimeWithSourceDigests(index, nil, key)
			}
			if !ok {
				t.Fatalf("perf=%t: startup cache did not restore the runtime", perf)
			}
			assertProbeScreenUnknown(t, "restored", restored)
		}
	})

	t.Run("runtime patch", func(t *testing.T) {
		InvalidateRuntimeCaches()
		t.Cleanup(InvalidateRuntimeCaches)
		fixture := newRuntimeTransitionFixture(t)
		writeFile(t, filepath.Join(fixture.root, "force-app/main/default/pages/ProbeScreen.page"), markup)
		previous, digests := fixture.fullIndex(t)
		if _, built, err := runtimeFromIndexWithSourceDigests(previous, digests, newSourceCache(), false); err != nil {
			t.Fatal(err)
		} else {
			assertProbeScreenUnknown(t, "built", built)
		}

		writeFile(t, fixture.changed, `public class ChangedOwner { public static Integer value() { return 2; } }`)
		current := fixture.incrementalIndex(t, previous, []string{fixture.changed}, nil)
		affected, _ := runtimePatchOneModifiedOwner(previous, current)
		_, patched, outcome, err := runtimeFromIndexTransition(previous, current, nil, newSourceCache(), false, nil, affected)
		if err != nil {
			t.Fatal(err)
		}
		if !outcome.Applied {
			t.Fatalf("transition did not apply a runtime patch: %#v", outcome)
		}
		assertProbeScreenUnknown(t, "patched", patched)
	})

	t.Run("compiled request runtime", func(t *testing.T) {
		t.Cleanup(InvalidateRuntimeCaches)
		root, _ := copyVisualforcePageSourceProject(t, markup)
		program, err := vm.CompileAnonymous(`PageReference ref = Page.ProbeScreen;`)
		if err != nil {
			t.Fatal(err)
		}
		index := loadTestIndex(t, root)
		for name, register := range map[string]func(*vm.VM, typesys.Index) error{
			"project": RegisterProjectRuntime,
			"request": func(machine *vm.VM, index typesys.Index) error {
				return RegisterProjectRuntimeForRequestWithSourceDigests(machine, index, nil)
			},
		} {
			machine := vm.New(nil)
			if err := register(machine, index); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "unknown Visualforce page Page.ProbeScreen") {
				t.Errorf("%s: Page.ProbeScreen error = %v, want an unknown page", name, err)
			}
		}
	})
}
