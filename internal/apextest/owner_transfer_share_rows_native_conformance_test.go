package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestOwnerTransferShareRowsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/owner_transfer_share_rows"
	const shareCapture = "testdata/conformance/api68_native/sharing-off/src"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 152 {
		t.Fatalf("expected 152 owner-transfer observations, got %d", len(rows))
	}
	seen := make(map[string]bool)
	for _, row := range rows {
		api, route, setting, probe := row["api"], row["route"], row["keepManualShares"], row["probe"]
		name := probe + "/" + setting + "/" + api + "/" + route
		if seen[name] {
			t.Fatalf("repeated observation %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for _, object := range []string{"Account", "Case", "Opportunity"} {
				file := object + ".object-meta.xml"
				copyTreePlain(t, filepath.Join(shareCapture, "vbase68/force-app/main/default/objects", file), filepath.Join(dir, "objects", object, file))
			}
			const groupFile = "groups/CapShareGroup.group-meta.xml"
			copyTreePlain(t, filepath.Join(shareCapture, "vbase68/force-app/main/default", groupFile), filepath.Join(dir, groupFile))
			const settingsFile = "settings/Sharing.settings-meta.xml"
			copyTreePlain(t, filepath.Join(shareCapture, "vset"+setting, "force-app/main/default", settingsFile), filepath.Join(dir, settingsFile))
			copyTreePlain(t, filepath.Join(fixture, "objects"), filepath.Join(dir, "objects"))
			body, err := os.ReadFile(filepath.Join(fixture, probe+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			class := "TransferProbe" + strings.TrimSuffix(api, ".0")
			marker := "OWNER_TRANSFER|"
			if probe == "case" {
				class = "Case" + class
				marker = "CASE_TRANSFER|"
			}
			if route == "isTest" {
				source := "@IsTest(SeeAllData=true) private class " + class + " {\n    @IsTest static void observe() {\n" + string(body) + "    }\n}\n"
				writeFile(t, filepath.Join(dir, "classes", class+".cls"), source)
				writeFile(t, filepath.Join(dir, "classes", class+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			if org.Metadata.KeepManualSharesOnTransfer != (setting == "on") {
				t.Fatal("probe SharingSettings did not load")
			}
			machine := vm.New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			seed, err := os.ReadFile(filepath.Join(fixture, "seed.apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(seed), vm.CompileOptions{APIVersion: "68.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatalf("seed transfer actor: %v", err)
			}

			var executionError error
			switch route {
			case "anonymous":
				if analysis := sema.AnalyzeAnonymous(index, string(body), api); analysis.HasErrors() {
					t.Fatalf("anonymous diagnostics: %v", analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, executionError = machine.Execute(program)
			case "isTest":
				if analysis := sema.Analyze(index); analysis.HasErrors() {
					t.Fatalf("named diagnostics: %v", analysis.Diagnostics)
				}
				cases := Discover(index, Options{SelectedClasses: []string{class}})
				if len(cases) != 1 {
					t.Fatalf("discovered %d probe methods", len(cases))
				}
				programs, compileErrors := compileTestInvokePrograms(cases)
				key := testCaseKey(cases[0])
				if err := compileErrors[key]; err != nil {
					t.Fatal(err)
				}
				methods, methodErrors := compileTestMethods(cases)
				if err := methodErrors[key]; err != nil {
					t.Fatal(err)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: machine.Org})
				testMachine := runner.newMachine()
				if err := testMachine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				testMachine.EnableTestContext()
				_, executionError = testMachine.ExecuteInClass(programs[key], class)
			default:
				t.Fatalf("unknown probe route %s", route)
			}
			var runtimeErr *vm.RuntimeError
			if !errors.As(executionError, &runtimeErr) || runtimeErr.Type != "System.AssertException" {
				t.Fatalf("expected native observation assertion, got %v", executionError)
			}
			_, payload, _ := strings.Cut(runtimeErr.ExceptionMessage(), marker)
			if got, _, _ := strings.Cut(payload, "|END"); got != row["outcome"] {
				t.Errorf("share rows = %q, Salesforce = %q", got, row["outcome"])
			}
		})
	}
}
