package gladecli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestDAPSavedTestDependencyGate(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/BadClass.cls"), `public class BadClass { public static void refused() { insert new AuthProvider(); } }`)
	writeTestFile(t, filepath.Join(root, "force-app/main/triggers/BadTrigger.trigger"), `trigger BadTrigger on Account (before insert) { BadClass.refused(); }`)
	for name, body := range map[string]string{
		"GoodTest":      `System.assertEquals(null, Type.forName('BadClass')); insert new Account(Name='valid');`,
		"BadTest":       "Integer value = 'wrong';",
		"DependentTest": "BadTest.probe();",
	} {
		writeTestFile(t, filepath.Join(root, "force-app/main/classes", name+".cls"), "@IsTest public class "+name+" { @IsTest public static void probe() { "+body+" } }")
	}
	for _, tc := range []struct {
		class  string
		status testreport.Status
	}{
		{"GoodTest", testreport.StatusPass},
		{"BadTest", testreport.StatusCompileError},
		{"DependentTest", testreport.StatusCompileError},
	} {
		t.Run(tc.class, func(t *testing.T) {
			// BadTest is excluded from the project even when the selected case passes.
			control := runSemaNativeTest(t, root, tc.class, 1)
			if control.Status != tc.status {
				t.Fatalf("runner status = %s, want %s", control.Status, tc.status)
			}
			launch := dap.LaunchRequest{ClassName: tc.class, MethodName: "probe", AnonymousBody: tc.class + ".probe();"}
			_, err := runDAPLaunchForTest(t, root, launch)
			if control.Problem == nil {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || err.Error() != control.Problem.ResultMessage() {
				t.Fatalf("launch error = %v, runner diagnostic = %q", err, control.Problem.ResultMessage())
			}
		})
	}
	t.Run("unloaded dependency trigger", func(t *testing.T) {
		t.Setenv("GLADE_SIBLING_DEPENDENCIES", "1")
		launch := dap.LaunchRequest{ClassName: "GoodTest", MethodName: "probe", AnonymousBody: "GoodTest.probe();"}
		for _, tc := range []struct {
			declared bool
			call     string
		}{{false, "CedarLibrary67.apply(row)"}, {false, "Schema.Account.absentMember()"}, {true, "CedarLibrary67.apply(row)"}, {true, "Schema.Account.absentMember()"}} {
			if tc.declared {
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"cedar-library"}]}],"sourceApiVersion":"67.0"}`)
			}
			writeTestFile(t, filepath.Join(root, "force-app/main/triggers/CedarGate.trigger"), `trigger CedarGate on Account (before insert) {
				for (Account row : Trigger.new) {
					if (row.Name == 'missing') { `+tc.call+`; }
					System.debug('CedarGate executed');
				}
			}`)
			out, err := runDAPLaunchForTest(t, root, launch)
			if err != nil || !strings.Contains(strings.Join(out, ""), "CedarGate executed") {
				t.Errorf("declared=%t call=%s: trigger output = %v, error = %v", tc.declared, tc.call, out, err)
			}
		}
	})
}
