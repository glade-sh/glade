package gladecli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDAPAnonymousPaymentCheckIgnoresUnusedDependency(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"unused-library"}]}],"sourceApiVersion":"53.0"}`)
	for _, cache := range []string{"cold", "warm"} {
		t.Run(cache, func(t *testing.T) {
			launch := dap.LaunchRequest{Source: "class Local {} Local value = new Local();"}
			checkPaymentLaunch(t, root, launch, "")
			const want = "Method not added until version 54.0: void commercepayments.PostAuthorizationRequest.<init>(Double)"
			for _, arg := range []string{"amount", "amount + amount"} {
				launch.Source = "Double amount = 3.5; Object value = new commercepayments.PostAuthorizationRequest(" + arg + ");"
				checkPaymentLaunch(t, root, launch, want)
			}
		})
	}
}

func TestDAPNamedPaymentCheckUsesSelectedSnapshot(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"53.0"}`)
	classDir := filepath.Join(root, "force-app", "main", "default", "classes")
	selected := filepath.Join(classDir, "IndependentTest.cls")
	writeTestFile(t, selected, "@IsTest private class IndependentTest { @IsTest static void run() {} }")
	unrelated := filepath.Join(classDir, "Unrelated.cls")
	writeTestFile(t, unrelated, "public class Unrelated { public static Integer value() { return 1; } }")

	previous := dapStartupLoader
	t.Cleanup(func() { dapStartupLoader = previous })
	dapStartupLoader = func(ctx context.Context, root string, launch *dap.LaunchRequest) dapStartup {
		state := previous(ctx, root, launch)
		if state.err == nil {
			state.err = os.WriteFile(unrelated, []byte("public class Unrelated { public static Integer value() { return 2; } }"), 0o644)
		}
		return state
	}
	launch := dap.LaunchRequest{Source: "run();", ClassName: "IndependentTest", MethodName: "run"}
	checkPaymentLaunch(t, root, launch, "")

	writeTestFile(t, selected, "@IsTest private class IndependentTest { @IsTest static void run() { Double amount = 3.5; Object request = new commercepayments.PostAuthorizationRequest(amount); } }")
	writeTestFile(t, unrelated, "public class Unrelated { public static Integer value() { return 1; } }")
	const want = "Method not added until version 54.0: void commercepayments.PostAuthorizationRequest.<init>(Double)"
	checkPaymentLaunch(t, root, launch, want)
}

// A class outside the selected unit supplies the argument's inferred type.
const (
	reversalCall          = "Object request = new commercepayments.AuthorizationReversalRequest(amount, %s);"
	referenceTextSource   = "public class ReferenceShape { public static void supply() { Ledger__c entry = new Ledger__c(Reference__c = Date.today().format()); } }"
	referenceNumberSource = "public class ReferenceShape { public static void supply() { Ledger__c entry = new Ledger__c(Reference__c = 42); } }"
	reversalVersionError  = "Method not added until version 51.0: void commercepayments.AuthorizationReversalRequest.<init>(Double, String)"
)

func savedReversalErrors(index typesys.Index) map[string]string {
	errors := make(map[string]string)
	for _, d := range sema.Analyze(index).Diagnostics {
		if d.NativeMessage == reversalVersionError {
			errors[d.File] = d.NativeMessage
		}
	}
	return errors
}

func TestDAPReversalConstructorWithProjectField(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	fields := "Ledger__c entry = new Ledger__c(); Double amount = 3.5;"
	for _, arg := range []string{"entry.Reference__c", "true ? entry.Reference__c : 'ref'", "entry.Reference__c ?? 'ref'"} {
		fields += " { " + fmt.Sprintf(reversalCall, arg) + " }"
	}
	local := "Double amount = 3.5; String ref = 'ref'; " + fmt.Sprintf(reversalCall, "ref")
	for _, tc := range []struct {
		name, body, want string
		api              int
	}{{"project50", fields, "", 50}, {"project51", fields, "", 51}, {"local50", local, reversalVersionError, 50}} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%d.0"}`, tc.api))
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			shape := filepath.Join(classes, "ReferenceShape.cls")
			selected := filepath.Join(classes, "SelectedTest.cls")
			writeTestFile(t, selected, "@IsTest private class SelectedTest { @IsTest static void run() { "+tc.body+" } }")
			writeTestFile(t, selected+"-meta.xml", fmt.Sprintf(`<ApexClass><apiVersion>%d.0</apiVersion></ApexClass>`, tc.api))
			other := filepath.Join(classes, "UnselectedTest.cls")
			writeTestFile(t, other, "@IsTest private class UnselectedTest { @IsTest static void run() { Double amount = 3.5; Object request = new commercepayments.PostAuthorizationRequest(amount); } }")
			writeTestFile(t, other+"-meta.xml", `<ApexClass><apiVersion>53.0</apiVersion></ApexClass>`)
			writeTestFile(t, shape, referenceTextSource)
			index, err := loadDAPTestIndex(root, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := savedReversalErrors(index)[selected]; got != tc.want {
				t.Fatalf("saved-class analysis: got %q, want %q", got, tc.want)
			}
			previous := dapStartupLoader
			t.Cleanup(func() { dapStartupLoader = previous })
			for _, changed := range []bool{false, true} {
				dapStartupLoader = func(ctx context.Context, root string, launch *dap.LaunchRequest) dapStartup {
					state := previous(ctx, root, launch)
					if changed && state.err == nil {
						state.err = os.WriteFile(shape, []byte(referenceNumberSource), 0o644)
					}
					return state
				}
				for _, launch := range []dap.LaunchRequest{{Source: tc.body}, {Source: "run();", ClassName: "SelectedTest", MethodName: "run"}} {
					for range 2 { // Cold and warm launches.
						writeTestFile(t, shape, referenceTextSource)
						checkPaymentLaunch(t, root, launch, tc.want)
					}
				}
			}
		})
	}
}

func TestDAPReversalRejectsCapturedNumericProjectField(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"51.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/ReferenceShape.cls"), referenceNumberSource)
	body := "Ledger__c entry = new Ledger__c(); Double amount = 3.5; " + fmt.Sprintf(reversalCall, "entry.Reference__c")
	for range 2 {
		err := handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), dap.LaunchRequest{Source: body}, root, "", false)
		if err == nil || !strings.Contains(err.Error(), "no matching commercepayments.AuthorizationReversalRequest constructor") {
			t.Fatalf("numeric project field must reject the String overload, got %v", err)
		}
	}
}

func TestDAPNamedReversalAfterProjectMarkerChange(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"50.0"}`)
	app := filepath.Join(root, "force-app")
	for file, src := range map[string]string{
		"a/Base":           "public virtual class Base {}",
		"b/Base":           "public virtual class Base extends AccountOwner {}",
		"b/AccountOwner":   "public virtual class AccountOwner { public class Account { public Integer Name; } public class Date {} }",
		"a/Shell":          "public virtual class Shell extends PrimaryOuter { public virtual class Base extends Branch {} }",
		"b/Shell":          "public virtual class Shell extends AlternateOuter { public virtual class Base extends Branch {} }",
		"a/LexicalShell":   "public virtual class LexicalShell extends AlternateOuter { public virtual class Branch {} public virtual class Base extends Branch {} }",
		"a/HopShell":       "public virtual class HopShell extends MiddleOuter { public virtual class Base extends Branch {} }",
		"a/MiddleOuter":    "public virtual class MiddleOuter extends PrimaryOuter {}",
		"b/MiddleOuter":    "public virtual class MiddleOuter extends AlternateOuter {}",
		"a/PrimaryOuter":   "public virtual class PrimaryOuter { public virtual class Branch {} }",
		"b/AlternateOuter": "public virtual class AlternateOuter { public virtual class Branch extends AccountOwner {} }",
	} {
		writeTestFile(t, filepath.Join(app, file+".cls"), src)
	}
	tests := []struct{ class, parent, operand, want string }{
		{"FieldTest", "Base", "false ? acct.Name : 'ref'", ""},
		{"CallTest", "Base", "false ? Date.today().format() : 'ref'", ""},
		{"SelectedTest", "Shell.Base", "false ? acct.Name : 'ref'", ""},
		{"IndirectTest", "HopShell.Base", "false ? acct.Name : 'ref'", ""},
		{"LexicalTest", "LexicalShell.Base", "false ? acct.Name : 'ref'", reversalVersionError},
		{"LocalTest", "Shell.Base", "ref", reversalVersionError},
	}
	for _, tc := range tests {
		path := filepath.Join(app, "a", tc.class+".cls")
		body := "Double amount = 3.5; Account acct = null; String ref = 'ref'; " + fmt.Sprintf(reversalCall, tc.operand)
		writeTestFile(t, path, "@IsTest private class "+tc.class+" extends "+tc.parent+" { @IsTest static void run() { "+body+" } }")
		writeTestFile(t, path+"-meta.xml", `<ApexClass><apiVersion>50.0</apiVersion></ApexClass>`)
	}

	previous := dapStartupLoader
	states := make(map[string]dapStartup)
	for _, tc := range tests {
		state := previous(t.Context(), root, &dap.LaunchRequest{ClassName: tc.class, MethodName: "run"})
		if state.err != nil {
			t.Fatal(state.err)
		}
		states[tc.class] = state
	}
	t.Cleanup(func() { dapStartupLoader = previous })
	dapStartupLoader = func(_ context.Context, _ string, launch *dap.LaunchRequest) dapStartup {
		return states[launch.ClassName]
	}
	for _, marker := range []bool{false, true} {
		if marker {
			writeTestFile(t, filepath.Join(app, "a/sfdx-project.json"), `{"packageDirectories":[{"path":".","default":true}]}`)
		}
		for _, tc := range tests {
			t.Run(fmt.Sprintf("%s/marker=%t", tc.class, marker), func(t *testing.T) {
				path := filepath.Join(app, "a", tc.class+".cls")
				if got := savedReversalErrors(states[tc.class].index.Index)[path]; got != tc.want {
					t.Errorf("saved-class analysis: got %q, want %q", got, tc.want)
				}
				checkPaymentLaunch(t, root, dap.LaunchRequest{Source: "run();", ClassName: tc.class, MethodName: "run"}, tc.want)
			})
		}
	}
}

func TestDAPNestedSuperclassPaymentOwnership(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"50.0"}`)
	app := filepath.Join(root, "force-app")
	files := map[string]string{
		"a/HopShell":       "public virtual class HopShell extends MiddleOuter { public virtual class Base extends Branch {} }",
		"a/MiddleOuter":    "public virtual class MiddleOuter extends PrimaryOuter {}",
		"b/MiddleOuter":    "public virtual class MiddleOuter extends AlternateOuter { public virtual class Branch extends AlternateOuter.Middle {} }",
		"a/PrimaryOuter":   "public virtual class PrimaryOuter { public virtual class Branch {} }",
		"b/AlternateOuter": "public virtual class AlternateOuter { public virtual class Middle extends Branch {} public virtual class Branch extends AccountOwner {} }",
		"b/AccountOwner":   "public virtual class AccountOwner { public class Account { public Integer Name; } }",
		"a/IndirectTest":   "@IsTest private class IndirectTest extends HopShell.Base { @IsTest static void run() { Double amount = 3.5; Account acct = null; " + fmt.Sprintf(reversalCall, "false ? acct.Name : 'ref'") + " } }",
	}
	for file, source := range files {
		writeTestFile(t, filepath.Join(app, file+".cls"), source)
	}
	path := filepath.Join(app, "a", "IndirectTest.cls")
	writeTestFile(t, path+"-meta.xml", `<ApexClass><apiVersion>50.0</apiVersion></ApexClass>`)
	load := dapStartupLoader
	state := load(t.Context(), root, &dap.LaunchRequest{ClassName: "IndirectTest", MethodName: "run"})
	if state.err != nil || state.index == nil {
		t.Fatalf("load accepted project: %v", state.err)
	}
	t.Cleanup(func() { dapStartupLoader = load })
	dapStartupLoader = func(context.Context, string, *dap.LaunchRequest) dapStartup { return state }
	for _, marker := range []bool{false, true} {
		t.Run(fmt.Sprintf("marker=%t", marker), func(t *testing.T) {
			if marker {
				writeTestFile(t, filepath.Join(app, "a/sfdx-project.json"), `{"packageDirectories":[{"path":".","default":true}]}`)
			}
			if message := savedReversalErrors(state.index.Index)[path]; message != "" {
				t.Errorf("saved analysis: %s", message)
			}
			checkPaymentLaunch(t, root, dap.LaunchRequest{Source: "run();", ClassName: "IndirectTest", MethodName: "run"}, "")
		})
	}
}

func TestDAPWarmIndexWithUnrelatedDuplicateDeclaration(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	for _, api := range []string{"50.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeTestFile(t, filepath.Join(root, "force-app/IndependentTest.cls"), "@IsTest private class IndependentTest { @IsTest static void run() {} }")
			writeTestFile(t, filepath.Join(root, "force-app/Other.cls"), "public class Other { public class Spare {} public class Spare {} }")
			for _, named := range []bool{true, false} {
				launch := dap.LaunchRequest{Source: "System.debug(1);"}
				if named {
					launch = dap.LaunchRequest{Source: "run();", ClassName: "IndependentTest", MethodName: "run"}
				}
				checkPaymentLaunch(t, root, launch, "")
				cold := 0
				_, _, _, index, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, dapLoadSeams{beforeCompileRuntime: func(int) { cold++ }}, &dap.LaunchRequest{})
				if err != nil || index == nil || cold != 0 {
					t.Fatalf("warm index present=%t cold builds=%d error=%v", index != nil, cold, err)
				}
				found := false
				for _, problem := range index.Diagnostics {
					if problem.Code == "GLADETYPE001" {
						found = true
					}
				}
				if !found {
					t.Fatal("missing unrelated duplicate declaration")
				}
			}
		})
	}
}
