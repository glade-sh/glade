package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAnonymousHistoricalFieldGateUsesCapturedSource(t *testing.T) {
	const bad = "public class Historical { public static Id readField(AuthProvider provider) { return provider.FlowDefaultAccountId; } }"
	const good = "public class Historical { public static Id readField(AuthProvider provider) { return provider.Id                  ; } }"
	const caller = "public class Caller { public static Id readField() { return Historical.readField(null); } }"
	for _, tc := range []struct {
		name, captured, replacement, invocation, want string
	}{
		{"captured-invalid", bad, good, "Historical.readField(null);", "Variable does not exist: FlowDefaultAccountId"},
		{"captured-valid", good, bad, "Historical.readField(null);", ""},
		{"captured-dependency", bad, bad, "Caller.readField();", "Dependent class"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			historical := filepath.Join(root, "Historical.cls")
			dependent := filepath.Join(root, "Caller.cls")
			write := func(file, source string) {
				t.Helper()
				if err := os.WriteFile(file, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(historical, tc.captured)
			write(historical+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion></ApexClass>")
			write(dependent, caller)
			index, artifacts := typesys.BuildWithArtifacts(project.Project{
				Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{historical, dependent},
			}, schema.Schema{})
			if artifacts.SourceDigests == nil {
				t.Fatal("build did not capture source digests")
			}
			write(historical, tc.replacement)
			write(dependent, strings.Replace(caller, "Historical.readField(null)", "null", 1))
			err := CheckAnonymousProjectCompilation(vm.New(nil), index, &artifacts, tc.invocation, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("captured valid source was rejected: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("gate error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestAnonymousHistoricalUnrelatedUnitsSkipAnalysis(t *testing.T) {
	for _, trigger := range []bool{false, true} {
		t.Run(fmt.Sprintf("trigger=%t", trigger), func(t *testing.T) {
			root := t.TempDir()
			p := project.Project{Root: root, SourceAPIVersion: "68.0"}
			path := filepath.Join(root, "Unrelated.cls")
			source := "public class Unrelated { public static void touch() {} }"
			tag := "ApexClass"
			if trigger {
				path = filepath.Join(root, "Unrelated.trigger")
				source = "trigger Unrelated on Account (before insert) { System.debug('trigger'); }"
				tag = "ApexTrigger"
			}
			p.ApexFiles = []string{path}
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<"+tag+"><apiVersion>61.0</apiVersion></"+tag+">")
			index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
			const body = "System.debug('ok');"
			calls := 0
			analyze := func(historicalOnly bool) []diagnostic.Diagnostic {
				calls++
				return nil
			}
			if err := checkAnonymousProjectCompilation(vm.New(nil), index, &artifacts, body, nil, analyze); err != nil {
				t.Fatal(err)
			}
			if calls != 0 || anonymousCanFireTrigger(body, "68.0") {
				t.Fatalf("unrelated class or trigger caused analysis: calls=%d", calls)
			}
		})
	}
}

func TestAnonymousMetadataAndMethodErrorUseOneAnalysis(t *testing.T) {
	root := t.TempDir()
	p := project.Project{Root: root, SourceAPIVersion: "61.0"}
	for name, src := range map[string]string{"Old": "public class Old { public static void run() {} }", "Dep": "public class Dep { public static Integer count(Integer i) { return i; } }", "Used": "public class Used { public static Integer run() { return Dep.count(); } }"} {
		path := filepath.Join(root, name+".cls")
		writeFile(t, path, src)
		version := "61.0"
		if name == "Old" {
			version = "99.0"
		}
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
		p.ApexFiles = append(p.ApexFiles, path)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	const body = "Old.run(); Used.run();"
	want := CheckAnonymousProjectReferences(index, body, nil)
	if want == nil || !strings.Contains(want.Error(), "Invalid api version:99.0") || !strings.Contains(want.Error(), "Method does not exist or incorrect signature") {
		t.Fatalf("saved diagnostics = %v", want)
	}
	calls := 0
	methodRanges := false
	analyze := func(historicalOnly bool) []diagnostic.Diagnostic {
		if historicalOnly {
			t.Fatal("reached saved method must use the full diagnostics")
		}
		calls++
		ds := anonymousSavedDiagnostics(index, &artifacts)
		for _, d := range ds {
			if d.Code == "GLADESEMA009" && d.Range != nil && d.SavedCallRange != nil && d.HasNativeTokenRange && d.Range.Start.Column > d.SavedCallRange.Start.Column {
				methodRanges = true
			}
		}
		return ds
	}
	got := checkAnonymousProjectCompilation(vm.New(nil), index, &artifacts, body, nil, analyze)
	if got == nil || got.Error() != want.Error() || calls != 1 || !methodRanges {
		t.Fatalf("one analysis must preserve call and method positions: calls=%d ranges=%t got %v want %v", calls, methodRanges, got, want)
	}
}

func TestAnonymousInvalidSidecarAndHistoricalQueryNativePosition(t *testing.T) {
	const source = "public class HistoricalFieldProbe { public static List<AuthProvider> query() { return [SELECT FlowDefaultAccountId FROM AuthProvider]; } }"
	root := t.TempDir()
	file := filepath.Join(root, "HistoricalFieldProbe.cls")
	writeFile(t, file, source)
	writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>99.0</apiVersion></ApexClass>")
	index, artifacts := typesys.BuildWithArtifacts(project.Project{Root: root, SourceAPIVersion: "61.0", ApexFiles: []string{file}}, schema.Schema{})
	var messages []string
	for _, row := range readReleaseGateTSV(t, "testdata/conformance/auth_flow_default_static_fields/org.tsv", "api,route,field,result,observation") {
		if row[0] == "62.0" && row[1] == "named" && row[2] == "FlowDefaultAccountId" && row[3] == "rejected" {
			if err := json.Unmarshal([]byte(row[4]), &messages); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(messages) != 1 {
		t.Fatalf("expected one native query rejection, got %v", messages)
	}
	want := file + ":1:1: GLADESEMA_VERSION: Invalid api version:99.0\n" + file + ":1:95: GLADESEMA_QUERY_FIELD: " + messages[0]
	const body = "HistoricalFieldProbe.query();"
	check := func(err error) {
		t.Helper()
		if err == nil || err.Error() != want {
			t.Fatalf("got %v, want %q", err, want)
		}
	}
	onePass := testing.AllocsPerRun(3, func() { check(CheckAnonymousProjectReferences(index, body, nil)) })
	machine := vm.New(nil)
	gate := testing.AllocsPerRun(3, func() { check(CheckAnonymousProjectCompilation(machine, index, &artifacts, body, nil)) })
	if gate > 1.5*onePass {
		t.Fatalf("compilation gate allocated %.0f times, one project analysis %.0f", gate, onePass)
	}
}
