package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const referenceOnlySharingFixture = "testdata/conformance/reference_only_sharing"

var referenceOnlySharingDeclarations = map[string]string{"With": "with sharing ", "Wout": "without sharing ", "Inh": "inherited sharing ", "Omit": ""}

func referenceOnlySharingIndex(t *testing.T, api string, classes map[string][2]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	var files []string
	for _, name := range sortedKeys(classes) {
		path := filepath.Join(root, name+".cls")
		writeFile(t, path, classes[name][1])
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+classes[name][0]+"</apiVersion></ApexClass>")
		files = append(files, path)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("native compiled; Glade diagnostics=%v", analysis.Diagnostics)
	}
	return index
}

// referenceOnlyOutcomes returns "Type: message" of every test method.
func referenceOnlyOutcomes(t *testing.T, index typesys.Index, classes ...string) map[string]string {
	t.Helper()
	got := make(map[string]string)
	for _, suite := range Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1}).Suites {
		for _, result := range suite.Cases {
			if result.Problem == nil {
				got[result.MethodName] = "passed"
				continue
			}
			kind, message := result.Problem.Type, result.Problem.Message
			if !strings.Contains(kind, ".") {
				kind = "System." + kind
			}
			if i := strings.LastIndex(message, " (context: "); i >= 0 && strings.HasSuffix(message, ")") {
				message = message[:i]
			}
			got[result.MethodName] = kind + ": " + message
		}
	}
	return got
}

// org.tsv: a probe class is called from an @IsTest class or from anonymous
// Apex, with each sharing declaration on both sides and at API 62 and 67. The
// "own" and "run_as" rows run the same probes inside the test class itself. The
// reference object is visible exactly where the code runs without sharing.
func TestReferenceOnlySharingNativeConformance(t *testing.T) {
	rows := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "org.tsv"), 7)[1:]
	source, err := os.ReadFile(filepath.Join(referenceOnlySharingFixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	const user = "Profile p = [select Id from Profile where Name = 'Standard User' limit 1]; User u = new User(Alias = 'x21u', Email = 'x21@example.com', EmailEncodingKey = 'UTF-8', LastName = 'X', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', Username = 'x21refonly@example.com'); "
	type key struct{ api, route, entry, helper, helperAPI string }
	native := make(map[key]map[string]string)
	for _, row := range rows {
		k := key{row[0], row[1], row[2], row[3], row[4]}
		if native[k] == nil {
			native[k] = make(map[string]string)
		}
		// The anonymous rows of equal APIs were captured twice.
		if prior := native[k][row[5]]; prior != "" && prior != row[6] || row[6] == "" {
			t.Fatalf("invalid native row: %v", row)
		}
		native[k][row[5]] = row[6]
	}
	if len(rows) != 1035 || len(native) != 96 {
		t.Fatalf("native rows=%d groups=%d", len(rows), len(native))
	}
	compare := func(t *testing.T, k key, outcome string) {
		t.Helper()
		text := strings.TrimPrefix(outcome, "System.AssertException: Assertion Failed: OBS|")
		if text == outcome {
			t.Errorf("%v: %s", k, outcome)
			return
		}
		got := make(map[string]string)
		for _, part := range strings.Split(text, ";") {
			if id, value, ok := strings.Cut(part, "="); ok {
				got[id] = value
			}
		}
		for _, probe := range sortedKeys(native[k]) {
			if want := native[k][probe]; got[probe] != want {
				t.Errorf("%v %s native=%q; Glade=%q", k, probe, want, got[probe])
			}
		}
	}
	helperClass := func(helper, api string) string { return "Share" + helper + strings.TrimSuffix(api, ".0") }
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			classes := make(map[string][2]string)
			for name, declaration := range referenceOnlySharingDeclarations {
				for _, helperAPI := range []string{"62.0", "67.0"} {
					class := helperClass(name, helperAPI)
					classes[class] = [2]string{helperAPI, "public " + declaration + "class " + class + " {\n" + string(source) + "}"}
				}
			}
			keys := make(map[string]key)
			var tests []string
			for name, declaration := range referenceOnlySharingDeclarations {
				class := "ShareTest" + name
				tests = append(tests, class)
				var methods strings.Builder
				for k := range native {
					if k.api != api || k.route != "isTest" || k.entry != name {
						continue
					}
					method := "m" + name + k.helper + strings.TrimSuffix(k.helperAPI, ".0")
					body := "String o = run(); "
					switch k.helper {
					case "own":
						method = "own" + name
					case "run_as":
						method = "runAs" + name
						body = "String o; " + user + "System.runAs(u) { o = run(); } "
					default:
						body = "String o = " + helperClass(k.helper, k.helperAPI) + ".run(); "
					}
					keys[method] = k
					fmt.Fprintf(&methods, "@IsTest static void %s() { %sSystem.assert(false, 'OBS|' + o); }\n", method, body)
				}
				classes[class] = [2]string{api, "@IsTest private " + declaration + "class " + class + " {\n" + string(source) + methods.String() + "}"}
			}
			slices.Sort(tests)
			index := referenceOnlySharingIndex(t, api, classes)
			got := referenceOnlyOutcomes(t, index, tests...)
			if len(got) != len(keys) || len(keys) != 40 {
				t.Fatalf("named results=%d want=%d", len(got), len(keys))
			}
			for _, method := range sortedKeys(keys) {
				compare(t, keys[method], got[method])
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			anonymous := 0
			for k := range native {
				if k.api != api || k.route != "anonymous" {
					continue
				}
				anonymous++
				program, err := vm.CompileAnonymousWithOptions("String o = "+helperClass(k.helper, k.helperAPI)+".run(); System.assert(false, 'OBS|' + o);", vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) {
					t.Fatalf("%v: %v", k, err)
				}
				compare(t, k, "System."+strings.TrimPrefix(fault.Type, "System.")+": "+fault.ExceptionMessage())
			}
			if anonymous != 8 {
				t.Fatalf("anonymous groups=%d", anonymous)
			}
		})
	}
}

// trigger-helper-org.tsv: a before-insert trigger calls the probe of each
// sharing declaration. "own" is Type.forName, the field count and the
// empty-namespace Type.forName of the trigger body itself.
func TestReferenceOnlySharingTriggerHelperNativeConformance(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(referenceOnlySharingFixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "trigger-helper-org.tsv"), 4)[1:]
	if len(rows) != 132 {
		t.Fatalf("native rows=%d", len(rows))
	}
	for _, api := range []string{"62.0", "66.0", "67.0"} {
		for _, helper := range sortedKeys(referenceOnlySharingDeclarations) {
			t.Run(api+"/"+helper, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				put := func(rel, kind, src string) {
					path := filepath.Join(root, "force-app/main/default", rel)
					writeFile(t, path, src)
					writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
				}
				put("classes/ShareHelper.cls", "ApexClass", "public "+referenceOnlySharingDeclarations[helper]+"class ShareHelper {\n"+string(source)+"}")
				put("classes/ShareTriggerTest.cls", "ApexClass", "@IsTest private class ShareTriggerTest { @IsTest static void m() { insert new Account(Name='r'); } }")
				put("triggers/ShareTrigger.trigger", "ApexTrigger", "trigger ShareTrigger on Account (before insert) { String o = ShareHelper.run(); o += 'own=' + String.valueOf(Type.forName('FieldServiceMobileExtension') == null) + '/' + String.valueOf(FieldServiceMobileExtension.SObjectType.getDescribe().fields.getMap().size()) + '/' + String.valueOf(Type.forName('', 'FieldServiceMobileExtension') == null) + ';'; System.assert(false, 'OBS|' + o); }")
				index := loadTestIndex(t, root)
				if analysis := sema.Analyze(index); analysis.HasErrors() {
					t.Fatalf("native compiled; Glade diagnostics=%v", analysis.Diagnostics)
				}
				outcome := referenceOnlyOutcomes(t, index, "ShareTriggerTest")["m"]
				_, text, ok := strings.Cut(outcome, "OBS|")
				if !ok {
					t.Fatal(outcome)
				}
				got := make(map[string]string)
				for _, part := range strings.Split(text, ";") {
					if id, value, ok := strings.Cut(part, "="); ok {
						got[id] = value
					}
				}
				compared := 0
				for _, row := range rows {
					if row[0] != api || row[1] != helper {
						continue
					}
					compared++
					if want := strings.ReplaceAll(row[3], ";", "/"); got[row[2]] != want {
						t.Errorf("%s native=%q; Glade=%q", row[2], want, got[row[2]])
					}
				}
				if compared != 11 {
					t.Fatalf("compared=%d", compared)
				}
			})
		}
	}
}

// names-org.tsv: Type.forName, global describe and queries in an @IsTest class
// without a sharing declaration at API 50, 57, 58, 62, 66, 67 and 68. The
// all_forname and all_gd cases go through every reference-only name: only
// FieldServiceMobileExtension is ever found.
func TestReferenceOnlySharingNamesNativeConformance(t *testing.T) {
	bodies := make(map[string]string)
	for _, row := range readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "names-cases.tsv"), 2)[1:] {
		bodies[row[0]] = row[1]
	}
	rows := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "names-org.tsv"), 5)[1:]
	if len(bodies) != 40 || len(rows) != 280 {
		t.Fatalf("cases=%d rows=%d", len(bodies), len(rows))
	}
	for _, api := range []string{"50.0", "57.0", "58.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			expected := make(map[string]string)
			var methods strings.Builder
			for _, row := range rows {
				if row[0] == api {
					expected[row[2]] = row[4]
					fmt.Fprintf(&methods, "@IsTest static void %s() { %s }\n", row[2], bodies[row[2]])
				}
			}
			index := referenceOnlySharingIndex(t, api, map[string][2]string{"ShareNamesTest": {api, "@IsTest private class ShareNamesTest {\n" + methods.String() + "}"}})
			got := referenceOnlyOutcomes(t, index, "ShareNamesTest")
			for _, id := range sortedKeys(expected) {
				if strings.TrimSpace(got[id]) != expected[id] {
					t.Errorf("%s native=%q; Glade=%q", id, expected[id], got[id])
				}
			}
			if len(got) != len(expected) || len(expected) != 40 {
				t.Fatalf("results=%d want=%d", len(got), len(expected))
			}
		})
	}
}

// fields-org.tsv and queries-org.tsv: the field describes and further dynamic
// queries of a without sharing test class.
func TestReferenceOnlySharingFieldsNativeConformance(t *testing.T) {
	fields := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "fields-org.tsv"), 42)
	queries := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "queries-org.tsv"), 3)[1:]
	if len(fields) != 76 || len(queries) != 45 {
		t.Fatalf("fields=%d queries=%d", len(fields)-1, len(queries))
	}
	const object = "FieldServiceMobileExtension"
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			var source strings.Builder
			source.WriteString("@IsTest private without sharing class ShareFieldsTest {\n@IsTest static void fields() { String o = ''; Map<String, Schema.SObjectField> m = " + object + ".SObjectType.getDescribe().fields.getMap(); for (String k : m.keySet()) { Schema.DescribeFieldResult d = m.get(k).getDescribe(); o += '~' + k")
			for _, method := range fields[0][2:] {
				source.WriteString(" + '|' + d." + method + "()")
			}
			source.WriteString("; } System.assert(false, 'OBS|' + o); }\n")
			var wantFields []string
			for _, row := range fields[1:] {
				if row[0] == api {
					wantFields = append(wantFields, strings.Join(row[1:], "|"))
				}
			}
			want := make(map[string]string)
			for i, row := range queries {
				if row[0] != api {
					continue
				}
				method := fmt.Sprintf("q%d", i)
				body := "String o; try { o = String.valueOf(Database.query('" + row[1] + "').size()); } catch (Exception e) { o = e.getTypeName() + ': ' + e.getMessage(); }"
				if row[1] == "language" {
					body = "String o = ''; for (Schema.PicklistEntry e : " + object + ".SObjectType.getDescribe().fields.getMap().get('language').getDescribe().getPicklistValues()) { o += e.getValue() + ':' + e.getLabel() + ':' + e.isActive() + ':' + e.isDefaultValue() + ','; }"
				}
				want[method] = "System.AssertException: Assertion Failed: OBS|" + row[2]
				fmt.Fprintf(&source, "@IsTest static void %s() { %s System.assert(false, 'OBS|' + o); }\n", method, body)
			}
			source.WriteString("}")
			index := referenceOnlySharingIndex(t, api, map[string][2]string{"ShareFieldsTest": {api, source.String()}})
			got := referenceOnlyOutcomes(t, index, "ShareFieldsTest")
			for _, method := range sortedKeys(want) {
				if got[method] != want[method] {
					t.Errorf("%s native=%q; Glade=%q", method, want[method], got[method])
				}
			}
			gotFields := strings.Split(got["fields"], "~")[1:]
			if len(gotFields) != len(wantFields) {
				t.Fatalf("fields=%d want=%d: %s", len(gotFields), len(wantFields), got["fields"])
			}
			for i, line := range wantFields {
				if gotFields[i] == line {
					continue
				}
				native, glade := strings.Split(line, "|"), strings.Split(gotFields[i], "|")
				for j := range native {
					if j < len(glade) && native[j] != glade[j] {
						t.Errorf("%s %s native=%q; Glade=%q", native[0], fields[0][j+1], native[j], glade[j])
					}
				}
			}
		})
	}
}

// tooling-org.tsv: a class of each sharing declaration at API 62, 66, 67 and 68.
func TestReferenceOnlySharingToolingNativeConformance(t *testing.T) {
	declarations := map[string]string{"with": "with sharing ", "without": "without sharing ", "none": ""}
	rows := readReferenceOnlyNativeTable(t, filepath.Join(referenceOnlySharingFixture, "tooling-org.tsv"), 3)[1:]
	if len(rows) != 12 {
		t.Fatalf("native rows=%d", len(rows))
	}
	for _, row := range rows {
		source := "@IsTest private " + declarations[row[1]] + "class ShareToolingTest { @IsTest static void m() { String o = 'tf=' + String.valueOf(Type.forName('FieldServiceMobileExtension') == null) + ';fields=' + FieldServiceMobileExtension.SObjectType.getDescribe().fields.getMap().size(); " +
			"try { o += ';q=' + [select Id from FieldServiceMobileExtension].size(); } catch (Exception e) { o += ';q=' + e.getTypeName(); } System.assert(false, 'OBS|' + o); } }"
		index := referenceOnlySharingIndex(t, row[0], map[string][2]string{"ShareToolingTest": {row[0], source}})
		want := "System.AssertException: Assertion Failed: OBS|" + row[2]
		if got := referenceOnlyOutcomes(t, index, "ShareToolingTest")["m"]; got != want {
			t.Errorf("%s %s native=%q; Glade=%q", row[0], row[1], want, got)
		}
	}
}

// Every earlier capture agrees with the rows that the tests expect
// (RUN-FACTS.txt, EARLIER ROWS).
func TestReferenceOnlySharingEarlierCaptures(t *testing.T) {
	const surfaces = "testdata/conformance/reference_only_surfaces/"
	const names = "testdata/conformance/reference_only_names/"
	outcomes := func(path string, columns int) [][2]string {
		var out [][2]string
		for _, row := range readReferenceOnlyNativeTable(t, path, columns)[1:] {
			out = append(out, [2]string{strings.Join(row[:3], "/"), row[3] + " " + strings.Join(strings.Fields(row[4]), " ")})
		}
		return out
	}
	full := surfaces + "org-v50-68-20261207.tsv"
	current := referenceOnlySharingFixture + "/names-org.tsv"
	for _, capture := range []struct {
		file     string
		columns  int
		expected string
		cases    map[string]string // case_id in expected, when it has another name
		compared int
	}{
		{surfaces + "org.tsv", 5, full, nil, 276},
		{surfaces + "org-winter27-20261103.tsv", 6, full, nil, 648},
		{surfaces + "org-winter27-20261104.tsv", 6, full, nil, 51},
		{surfaces + "org-winter27-20261105.tsv", 5, full, nil, 51},
		{names + "org-winter27-controls.tsv", 5, current, map[string]string{"target": "fsme_bare", "missing": "none_bare", "available": "acc_bare"}, 3},
		{names + "org-winter27-warm-recheck.tsv", 5, full, map[string]string{
			"reflection_bare": "construct_type_forName", "reflection_schema": "construct_type_forName_schema",
			"soql": "query_static_list", "soql_count": "query_static_count",
		}, 4},
	} {
		expected := make(map[string]string)
		for _, row := range outcomes(capture.expected, 5) {
			expected[row[0]] = row[1]
		}
		compared := 0
		for _, row := range outcomes(capture.file, capture.columns) {
			key := row[0]
			if capture.cases != nil {
				part := strings.Split(key, "/")
				if capture.cases[part[2]] == "" {
					continue
				}
				key = part[0] + "/" + part[1] + "/" + capture.cases[part[2]]
			}
			want, ok := expected[key]
			if !ok {
				t.Fatalf("%s: no current row for %s", capture.file, key)
			}
			compared++
			if row[1] != want {
				t.Errorf("%s %s: %q, current %q", capture.file, key, row[1], want)
			}
		}
		if compared != capture.compared {
			t.Errorf("%s: compared=%d want=%d", capture.file, compared, capture.compared)
		}
	}
}
