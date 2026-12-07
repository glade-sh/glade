package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

var recordTypeInstalledPhases = map[string][]string{
	"inst":    nil,
	"extra":   {"extra"},
	"profile": {"extra", "profile"},
	// depprofile adds an Admin profile to the dependency project (phases/depprofile).
	"depprofile": {"extra", "profile"},
}

// Native observations: testdata/conformance/record_type_installed (ORG-RUN.txt).
// Profile grants in the dependency and consuming project both contribute to
// the administrator's visibility of deployed record types.
func TestRecordTypeInstalledNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "record_type_installed")
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 17 || lines[0] != "source_api\tphase\troute\tobservation" {
		t.Fatal("incomplete native installed record type observations")
	}
	copyTree := func(t *testing.T, source, target string) {
		t.Helper()
		err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			name, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			writeFile(t, filepath.Join(target, name), string(body))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range lines[1:] {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || (row[0] != "62.0" && row[0] != "67.0") {
			t.Fatalf("invalid row %q", line)
		}
		api, phase, route := row[0], row[1], row[2]
		overlays, ok := recordTypeInstalledPhases[phase]
		if !ok {
			t.Fatalf("unknown phase %s", phase)
		}
		t.Run(api+"/"+phase+"/"+route, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			base := t.TempDir()
			root := filepath.Join(base, "consumer")
			copyTree(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
			copyTree(t, filepath.Join(dir, "project"), root)
			for _, overlay := range overlays {
				copyTree(t, filepath.Join(dir, "phases", overlay), root)
			}
			if phase == "depprofile" {
				copyTree(t, filepath.Join(dir, "phases", "depprofile"), filepath.Join(base, "dep"))
			}
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
			index := loadTestIndex(t, root)
			var got map[string]any
			observe := func(message string) {
				_, observed, ok := strings.Cut(message, "OBS|")
				if !ok {
					return
				}
				got = map[string]any{}
				if err := json.Unmarshal([]byte(observed), &got); err != nil {
					t.Fatalf("invalid observation %q", observed)
				}
			}
			if route == "isTest" {
				class := "RtInst" + strings.TrimSuffix(api, ".0") + "Test"
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				observe(run.Suites[0].Cases[0].Problem.Message)
			} else {
				source := readTestFile(t, filepath.Join(dir, "anon", "inst.apex"))
				if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
					t.Fatal(analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, message := range result.Debug {
					observe(message)
				}
			}
			if got == nil {
				t.Fatal("no observation")
			}
			for key, value := range want {
				if !reflect.DeepEqual(got[key], value) {
					t.Errorf("%s: native=%v; Glade=%v", key, value, got[key])
				}
			}
			if len(got) != len(want) {
				t.Errorf("observation keys: native %d; Glade %d", len(want), len(got))
			}
		})
	}
}

func TestConfiguredPermissionSetDefaultForInstalledRecordType(t *testing.T) {
	for _, tc := range []struct {
		name   string
		grants []string
	}{
		{"qualified", []string{"gladens004__Cash"}},
		{"two spellings", []string{"Cash", "gladens004__Cash"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := installedRecordTypeProject(t)
			assertCashGrantDefault(t, root, tc.grants...)
		})
	}
}

func TestConfiguredPermissionSetDefaultForRemappedRecordType(t *testing.T) {
	root := installedRecordTypeProject(t)
	writeFile(t, filepath.Join(root, "../dep/sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"originalpkg","sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  namespaceRemaps: [\"originalpkg:gladens004\"]\n  managedPackageDependencies: [\"gladens004:../dep\"]\ntest:\n  permissionSets: [CashAccess]\n")
	assertCashGrantDefault(t, root, "originalpkg__Cash")
}

func installedRecordTypeProject(t *testing.T) string {
	t.Helper()
	const fixture = "testdata/conformance/record_type_installed"
	base := t.TempDir()
	root := filepath.Join(base, "consumer")
	for _, dir := range []string{"dep", "project"} {
		target := filepath.Join(base, dir)
		if dir == "project" {
			target = root
		}
		if err := os.CopyFS(target, os.DirFS(filepath.Join(fixture, dir))); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\ntest:\n  permissionSets: [CashAccess]\n")
	return root
}

func TestConfiguredPermissionSetDefaultForPinnedRecordType(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	const snapshot = `{"objects":[{"name":"gladens004__V035Env__c","recordTypes":[
		{"developerName":"Cash","label":"Cash","active":true},
		{"developerName":"Check","label":"Check","active":true}
	]}]}`
	writeFile(t, filepath.Join(root, "snapshot.json"), snapshot)
	writeFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\ntest:\n  permissionSets: [CashAccess]\n", sha256.Sum256([]byte(snapshot))))
	assertCashGrantDefault(t, root, "gladens004__Cash")
}

func assertCashGrantDefault(t *testing.T, root string, grants ...string) {
	t.Helper()
	var visibilities strings.Builder
	for _, grant := range grants {
		fmt.Fprintf(&visibilities, `<recordTypeVisibilities><recordType>gladens004__V035Env__c.%s</recordType><visible>true</visible></recordTypeVisibilities>`, grant)
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/CashAccess.permissionset-meta.xml"),
		`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Cash Access</label>`+visibilities.String()+`</PermissionSet>`)
	const class = "CashDefaultTest"
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/"+class+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/"+class+".cls"), `@IsTest private class CashDefaultTest {
		@IsTest static void defaults() {
			Map<String, Schema.RecordTypeInfo> infos = gladens004__V035Env__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
			System.assertEquals(true, infos.get('Cash').isAvailable(), 'Cash visibility');
			System.assertEquals(true, infos.get('Cash').isDefaultRecordTypeMapping(), 'Cash default');
			System.assertEquals(false, infos.get('Check').isDefaultRecordTypeMapping(), 'Check default');
		}
	}`)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test case: %+v", run.Summary())
	}
	if problem := run.Suites[0].Cases[0].Problem; problem != nil {
		t.Fatal(problem.Message)
	}
}
