package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthProviderHistoricalDirectNativeConformance(t *testing.T) {
	checkHistoricalAuthProviderNativeRows(t, "auth_flow_default_direct_fields")
}

func TestAuthProviderHistoricalQueryNativeConformance(t *testing.T) {
	checkHistoricalAuthProviderNativeRows(t, "auth_flow_default_static_fields")
}

func checkHistoricalAuthProviderNativeRows(t *testing.T, family string) {
	t.Helper()
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	dir := filepath.Join("..", "apextest", "testdata", "conformance", family, "historical")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("historical AuthProvider rows: %v", err)
	}
	releaseStaleRuntimeCaches(t)
	for _, row := range rows[1:] {
		shape, api, route, operation, want := row[0], row[1], row[2], row[3], row[4]
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			// The exec cases own their project and logs. The test command
			// changes process-wide memory settings, so run that route serially.
			if route != "istest" {
				t.Parallel()
			}
			body, err := os.ReadFile(filepath.Join(dir, operation+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			switch shape {
			case "developer":
				writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			case "enterprise-quotes":
				scratch, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "auth_flow_default_direct_fields", "historical", "enterprise-scratch-def.json"))
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(scratch))
			default:
				t.Fatalf("unknown org shape %q", shape)
			}
			invocation := string(body)
			execArgs := []string{"--project", root, "--json"}
			logPath := filepath.Join(root, "execution.log")
			checkCompilePhase := route == "saved class" && strings.HasPrefix(want, "No such column ")
			if checkCompilePhase {
				execArgs = append(execArgs, "--debug-log", logPath)
			}
			switch route {
			case "istest":
				path := filepath.Join(root, "force-app/main/default/classes/HistoricalFieldProbe.cls")
				writeTestFile(t, path, "@IsTest private class HistoricalFieldProbe { @IsTest static void observe() {\n"+invocation+"\n} }")
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				var stdout, stderr bytes.Buffer
				code := Run(context.Background(), []string{"test", "--project", root, "--class", "HistoricalFieldProbe", "--read-only", "--no-cache", "--json"}, &stdout, &stderr)
				if code == 0 || !strings.Contains(stdout.String()+stderr.String(), want) {
					t.Fatalf("Glade stdout %s stderr %s, native %q", &stdout, &stderr, want)
				}
				return
			case "saved class":
				path := filepath.Join(root, "force-app/main/default/classes/HistoricalFieldProbe.cls")
				writeTestFile(t, path, "public class HistoricalFieldProbe { public static void observe() {\n"+invocation+"\n} }")
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				invocation = "HistoricalFieldProbe.observe();"
			case "trigger":
				path := filepath.Join(root, "force-app/main/default/triggers/HistoricalFieldProbe.trigger")
				writeTestFile(t, path, "trigger HistoricalFieldProbe on Account (before insert) {\n"+invocation+"\n}")
				writeTestFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
				invocation = "insert new Account(Name='Historical field probe');"
			}
			err = runExec(context.Background(), append(execArgs, invocation), io.Discard)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("Glade %v, native compile diagnostic %q", err, want)
			}
			if checkCompilePhase {
				// Exec writes the debug log after VM execution, including when
				// the probe catches a runtime exception and echoes its text.
				if _, statErr := os.Stat(logPath); !os.IsNotExist(statErr) {
					t.Fatalf("expected no execution log for native compile diagnostic %q, stat %v, Glade error %v", want, statErr, err)
				}
			}
		})
	}
}

func TestExecSkipsUnreferencedHistoricalFieldDiagnostics(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	path := filepath.Join(root, "force-app", "main", "default", "classes", "HistoricalFieldProbe.cls")
	writeTestFile(t, path, "public class HistoricalFieldProbe { public static Id observe(AuthProvider provider) { return provider.FlowDefaultAccountId; } }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
	var stdout bytes.Buffer
	if err := runExec(context.Background(), []string{"--project", root, "--json", "System.debug('ok');"}, &stdout); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "ok") {
		t.Fatalf("missing debug output: %s", &stdout)
	}
	if err := runExec(context.Background(), []string{"--project", root, "--json", "HistoricalFieldProbe.observe(null);"}, io.Discard); err == nil || !strings.Contains(err.Error(), "Variable does not exist: FlowDefaultAccountId") {
		t.Fatalf("referenced historical class: %v", err)
	}
}

func TestExecHistoricalFieldGateUsesCapturedSource(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	probe := filepath.Join(dir, "HistoricalFieldProbe.cls")
	caller := filepath.Join(dir, "HistoricalFieldCaller.cls")
	source := "public class HistoricalFieldProbe { public static Id observe(AuthProvider provider) { return provider.FlowDefaultAccountId; } }"
	reference := "public class HistoricalFieldCaller { public static Id observe(AuthProvider provider) { return HistoricalFieldProbe.observe(provider); } }"
	writeTestFile(t, probe, source)
	writeTestFile(t, probe+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
	writeTestFile(t, caller, reference)
	loaded := loadExecProject(root, true)
	if loaded.err != nil || loaded.orgErr != nil {
		t.Fatalf("load project: %v, load org: %v", loaded.err, loaded.orgErr)
	}
	writeTestFile(t, probe, strings.Replace(source, "provider.FlowDefaultAccountId", "provider.Id", 1))
	writeTestFile(t, caller, strings.Replace(reference, "HistoricalFieldProbe.observe(provider)", "provider.Id", 1))

	const problem = "Variable does not exist: FlowDefaultAccountId"
	for _, tc := range []struct {
		className string
		want      string
	}{
		{"HistoricalFieldProbe", problem},
		{"HistoricalFieldCaller", "Dependent class is invalid and needs recompilation:\n Class HistoricalFieldProbe : " + problem},
	} {
		t.Run(tc.className, func(t *testing.T) {
			body := tc.className + ".observe(null);"
			err := runExecWithProjectLoader(context.Background(), []string{"--project", root, "--json", body}, io.Discard, io.Discard,
				func(string, bool) execProjectLoad { return loaded })
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("exec from captured source returned %v, want %q", err, tc.want)
			}
		})
	}
}

func TestExecHistoricalFieldGateIgnoresNewDiskDiagnostic(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	probe := filepath.Join(root, "force-app", "main", "default", "classes", "HistoricalFieldProbe.cls")
	const hiddenField = "FlowDefaultAccountId"
	paddedID := "Id" + strings.Repeat(" ", len(hiddenField)-len("Id"))
	source := "public class HistoricalFieldProbe { public static Id observe(AuthProvider provider) { return provider == null ? null : provider." + paddedID + "; } }"
	writeTestFile(t, probe, source)
	writeTestFile(t, probe+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
	loaded := loadExecProject(root, true)
	if loaded.err != nil || loaded.orgErr != nil {
		t.Fatalf("load project: %v, load org: %v", loaded.err, loaded.orgErr)
	}
	writeTestFile(t, probe, strings.Replace(source, paddedID, hiddenField, 1))

	body := "System.assertEquals(null, HistoricalFieldProbe.observe(null));"
	err := runExecWithProjectLoader(context.Background(), []string{"--project", root, "--json", body}, io.Discard, io.Discard,
		func(string, bool) execProjectLoad { return loaded })
	if err != nil {
		t.Fatalf("exec from valid captured source failed: %v", err)
	}
}

func TestExecIgnoresHistoricalTriggerWithSameNameAsClass(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	source := filepath.Join(root, "force-app", "main", "default")
	class := filepath.Join(source, "classes", "SameComponentName.cls")
	writeTestFile(t, class, "public class SameComponentName { public static String observe() { return 'class ran'; } }")
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	caller := filepath.Join(source, "classes", "HistoricalFieldCaller.cls")
	writeTestFile(t, caller, "public class HistoricalFieldCaller { public static String observe() { return SameComponentName.observe(); } }")
	trigger := filepath.Join(source, "triggers", "SameComponentName.trigger")
	writeTestFile(t, trigger, "trigger SameComponentName on Account (before insert) { AuthProvider provider = new AuthProvider(); Id value = provider.FlowDefaultAccountId; }")
	writeTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>61.0</apiVersion><status>Active</status></ApexTrigger>")

	for _, className := range []string{"SameComponentName", "HistoricalFieldCaller"} {
		t.Run(className, func(t *testing.T) {
			var stdout bytes.Buffer
			invocation := "System.debug(" + className + ".observe());"
			if err := runExec(context.Background(), []string{"--project", root, "--json", invocation}, &stdout); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stdout.String(), "class ran") {
				t.Fatalf("missing class output: %s", &stdout)
			}
		})
	}
	if err := runExec(context.Background(), []string{"--project", root, "--json", "insert new Account(Name='Historical field probe');"}, io.Discard); err == nil || !strings.Contains(err.Error(), "Variable does not exist: FlowDefaultAccountId") {
		t.Fatalf("matching trigger: %v", err)
	}
}

func TestExecHistoricalFieldGateUsesCapturedDependencyChain(t *testing.T) {
	for _, change := range []string{"field", "caller", "valid captured field"} {
		t.Run(change, func(t *testing.T) {
			t.Setenv("GLADE_HOME", t.TempDir())
			t.Setenv("GLADE_ROOT", "")
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			probe := filepath.Join(classes, "HistoricalFieldProbe.cls")
			caller := filepath.Join(classes, "HistoricalFieldCaller.cls")
			const fieldRead = "provider.FlowDefaultAccountId"
			validRead := "provider.Id" + strings.Repeat(" ", len(fieldRead)-len("provider.Id"))
			const call = "HistoricalFieldProbe.observe(new AuthProvider())"
			probeSource := "public class HistoricalFieldProbe { public static Id observe(AuthProvider provider) { return " + fieldRead + "; } }"
			callerSource := "public class HistoricalFieldCaller { public static Id observe() { return " + call + "; } }"
			initial := probeSource
			if change == "valid captured field" {
				initial = strings.Replace(probeSource, fieldRead, validRead, 1)
			}
			writeTestFile(t, probe, initial)
			writeTestFile(t, probe+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
			writeTestFile(t, caller, callerSource)
			loaded := loadExecProject(root, true)
			if loaded.err != nil || loaded.orgErr != nil {
				t.Fatalf("load failed: %v, %v", loaded.err, loaded.orgErr)
			}
			switch change {
			case "valid captured field":
				writeTestFile(t, probe, probeSource)
			case "field":
				writeTestFile(t, probe, strings.Replace(probeSource, fieldRead, validRead, 1))
			case "caller":
				writeTestFile(t, caller, strings.Replace(callerSource, call, "null"+strings.Repeat(" ", len(call)-len("null")), 1))
			}
			loader := func(string, bool) execProjectLoad { return loaded }
			args := []string{"--project", root, "--json", "HistoricalFieldCaller.observe();"}
			err := runExecWithProjectLoader(context.Background(), args, io.Discard, io.Discard, loader)
			if change == "valid captured field" {
				if err != nil {
					t.Fatalf("captured legal field read rejected: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "Variable does not exist: FlowDefaultAccountId") {
				t.Fatalf("expected captured historical field error, got %v", err)
			}
		})
	}
}

func TestExecHistoricalFieldGateUsesLoadedSource(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"61.0"}`)
	class := filepath.Join(root, "force-app/main/default/classes/Probe.cls")
	const invalid = "public class Probe { public static Id read(AuthProvider provider) { return provider.FlowDefaultAccountId; } }"
	// Keep source offsets identical across the edit.
	valid := strings.Replace(invalid, "FlowDefaultAccountId", "Id"+strings.Repeat(" ", len("FlowDefaultAccountId")-2), 1)
	writeTestFile(t, class, invalid)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
	caller := filepath.Join(filepath.Dir(class), "Caller.cls")
	writeTestFile(t, caller, "public class Caller { public static Id run() { return Probe.read(new AuthProvider()); } }")
	load := loadExecProject(root, true)
	writeTestFile(t, class, valid)
	writeTestFile(t, caller, "public class Caller { public static Id run() { return null; } }")
	for _, body := range []string{"Probe.read(new AuthProvider());", "Caller.run();"} {
		_, err := execJSONData(t, root, body, func(string, bool) execProjectLoad { return load })
		if err == nil || !strings.Contains(err.Error(), "Variable does not exist: FlowDefaultAccountId") {
			t.Errorf("%s: captured class rejection: %v", body, err)
		}
	}
	validLoad := loadExecProject(root, true)
	writeTestFile(t, class, invalid)
	// A syntactic reference reaches the compile gate even in a dead branch.
	_, err := execJSONData(t, root, "if (false) { Probe.read(null); }", func(string, bool) execProjectLoad { return validLoad })
	if err != nil {
		t.Fatalf("captured valid read: %v", err)
	}
}

func TestRunExecShowsNativeAuthProviderQueryCaret(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "auth_flow_default_positions")
	source, err := os.ReadFile(filepath.Join(dir, "anonymous", "fd_anon_select.apex"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
	// The fd_anon_select row records the Apex coordinate and the SOQL excerpt.
	const want = `1:27
SELECT Id, FlowDefaultAccountId FROM AuthProvider
           ^
ERROR at Row:1:Column:12
No such column 'FlowDefaultAccountId' on entity 'AuthProvider'.`
	if code == 0 || !strings.Contains(stderr.String(), want) {
		t.Fatalf("code = %d stdout=%q stderr=%q, want %q", code, &stdout, &stderr, want)
	}
}

func TestRunExecShowsCapturedBodyDiagnostics(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	for _, tc := range []struct{ api, family, id, want string }{
		{"62.0", "auth_flow_default_positions", "fd_anon_account_read", "2:19 Variable does not exist: FlowDefaultAccountId"},
		{"62.0", "auth_flow_default_positions", "fd_anon_profile_write", "2:8 Variable does not exist: FlowDefaultProfileId"},
		{"62.0", "instanceof_iterable_erasure", "iter_raw", "line 12, column 20: No type arguments provided for a parameterized type: System.Iterable"},
		{"62.0", "instanceof_iterable_erasure", "iter_typed_strings", "line 2, column 41: Operation instanceof is always true since an instance of IterStrings is always an instance of System.Iterable<String>"},
		{"62.0", "call_stack_depth_routes", "depth_trigger_5", "GLADESEMA027: 1:8 Field does not exist: Level__c on DepthProbe__c"},
		{"67.0", "call_stack_depth_routes", "depth_trigger_5", "GLADESEMA027: 1:8 Field does not exist: Level__c on DepthProbe__c"},
	} {
		t.Run(tc.api+"/"+tc.id, func(t *testing.T) {
			fixture := filepath.Join("..", "apextest", "testdata", "conformance", tc.family)
			root := copyLocalDependencyFixture(t, filepath.Join(fixture, "project"))
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+tc.api+`"}`)
			source, err := os.ReadFile(filepath.Join(fixture, "anonymous", tc.id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
			if code != 1 || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("exit %d, stderr %q, want %q", code, &stderr, tc.want)
			}
		})
	}
}

func TestRunExecPreservesUnrelatedFieldDiagnostic(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	const source = "List<Account> l=[SELECT Id FROM Account LIMIT 1]; if(!l.isEmpty()){ Object v=l[0].NoSuchField; }"
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), `GLADESEMA027: method "execute" accesses field`) || !strings.Contains(stderr.String(), "Variable does not exist: NoSuchField") {
		t.Fatalf("exit %d, stderr %q", code, &stderr)
	}
}
