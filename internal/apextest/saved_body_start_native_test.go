package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Salesforce drops the white space before the first text of a class or trigger
// when it saves the body. Lines and columns in compile errors, getLineNumber()
// and stack traces count from the first text. Comments stay.
//
// NATIVE leading white space testdata/conformance/saved-body-start/org.tsv
func TestSavedBodyStartNative(t *testing.T) {
	const dir = "testdata/conformance/saved-body-start"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Source, Trigger string }
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	native := map[string][]string{} // id/api -> outcomes
	compiled := map[string]bool{}
	for _, row := range testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))[1:] {
		key := row[0] + "/" + row[1]
		native[key] = append(native[key], row[4])
		compiled[key] = row[3] == "true"
	}
	if len(cases) != 37 || len(native) != 74 {
		t.Fatalf("%d cases, %d native cells", len(cases), len(native))
	}
	for _, api := range []string{"50.0", "68.0"} {
		for _, c := range cases {
			t.Run(api+"/"+c.ID, func(t *testing.T) {
				key := c.ID + "/" + api
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				class := filepath.Join(root, "force-app", "main", "default", "classes", c.ID+".cls")
				writeFile(t, class, c.Source)
				writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				if c.Trigger != "" {
					trigger := filepath.Join(root, "force-app", "main", "default", "triggers", "UxT.trigger")
					writeFile(t, trigger, c.Trigger)
					writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion></ApexTrigger>")
				}
				index := loadTestIndex(t, root)
				if !compiled[key] {
					err := CheckAnonymousProjectReferences(index, "Type t = "+c.ID+".class;", nil)
					// Salesforce points at the variable, Glade at the value four
					// columns later.
					distance := 4
					if strings.HasSuffix(c.ID, "Syn") {
						err = indexCompileError(savedBodyDiagnostics(index.Diagnostics, newSavedSources(index)))
						// For a missing value Salesforce points at the ";", Glade at
						// the "=" two columns before it.
						distance = -2
					}
					for _, want := range native[key] {
						var line, column int
						if _, scanErr := fmt.Sscanf(want, "%d:%d ", &line, &column); scanErr != nil {
							t.Fatal(scanErr)
						}
						if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(".cls:%d:%d: ", line, column+distance)) {
							t.Errorf("native %q; Glade %v", want, err)
						}
					}
					return
				}
				got := ""
				for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, method := range suite.Cases {
						got += fmt.Sprintf("%s=Pass", method.MethodName)
						if method.Problem != nil {
							got = method.MethodName + "=Fail System.AssertException: " + method.Problem.Message
						}
					}
				}
				if want := strings.ReplaceAll(native[key][0], `\n`, "\n"); got != want {
					t.Errorf("native %q; Glade %q", want, got)
				}
			})
		}
	}
}

// Requests and anonymous Apex run a copy of the compiled classes and triggers,
// which must count lines the same way (row UxTrg for the trigger).
func TestSavedBodyStartInRequestRuntimes(t *testing.T) {
	index := nativeBoundaryIndexWithClassAPIs(t, "68.0", map[string]string{
		"SavedStart": "\n\n\npublic class SavedStart {\n  public static void go() {\n    Integer i = 1 / 0; } }\n",
	}, nil, nil, nativeBoundaryMetadata{triggers: map[string]string{
		"UxT": "\n\n  trigger UxT on Account (before insert) {\n  Integer i = 1 / 0; }\n",
	}})
	program, err := vm.CompileAnonymous(`String classTrace, triggerMessage; Integer line;
		try { SavedStart.go(); } catch (Exception e) { line = e.getLineNumber(); classTrace = e.getStackTraceString(); }
		try { insert new Account(Name = 'a'); } catch (Exception e) { triggerMessage = e.getMessage(); }
		System.assertEquals(3, line);
		System.assert(classTrace.contains('Class.SavedStart.go: line 3, column 1'), classTrace);
		System.assert(triggerMessage.contains('Trigger.UxT: line 2, column 1'), triggerMessage);`)
	if err != nil {
		t.Fatal(err)
	}
	for name, register := range map[string]func(*vm.VM, typesys.Index) error{
		"project":          RegisterProjectRuntime,
		"request":          RegisterProjectRuntimeForRequest,
		"uncached request": RegisterUncachedProjectRuntimeForRequest,
	} {
		t.Run(name, func(t *testing.T) {
			machine := vm.New(nil)
			org := storage.NewOrgState()
			machine.SetOrg(&org)
			if err := register(machine, index); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
