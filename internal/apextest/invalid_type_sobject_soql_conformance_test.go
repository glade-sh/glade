package apextest

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Rule (invalid_type_sobject_soql): Glade reports the native compile error
// "Invalid type: Schema.<name>" at the opening bracket when ALL hold:
//
//	C1 the query is static SOQL (a bracket literal), not Database.query;
//	C2 the object is the statement's own FROM ("... FROM <name>" outside every
//	   parenthesised child or semi-join subquery);
//	C3 the project declares object metadata and does not declare the object;
//	C4 the name is a local custom object X__c or custom share X__Share
//	   (no namespace prefix; see semi_join_package_twin for those);
//	C5 the requested API, before Glade's 50.0 source floor, is 50.0 through 68.0.
//
// Routes: anonymous Apex, named class, @IsTest class through the runner, and
// trigger body. Every other shape keeps the merge-base result, pinned in
// TestInvalidTypeSObjectSOQLBoundaries.
//
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:2 anonymous 50.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:18 anonymous 66.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:19 anonymous 67.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:20 anonymous 68.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:38 anonymous 67.0 (List<SObject> target)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:57 anonymous 67.0 (X__Share)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:76 anonymous 67.0 (bracket on line 2, col 5)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:95 anonymous 67.0 (declared object control compiles)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/anonymous/org.tsv:103 anonymous 67.0 (dynamic SOQL stays a runtime QueryException)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:4 named-class 67.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:3 named-class 66.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:5 named-class 68.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:8 named-class 67.0 (X__Share)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:12 named-class 67.0 (declared object control compiles)
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:16 trigger 67.0
// NATIVE invalid-type-sobject-soql internal/apextest/testdata/conformance/invalid_type_sobject_soql/named/org.tsv:20 trigger 67.0 (declared object control compiles)
//
// anonymous/positions.tsv holds the line and column from each failing row's
// raw sf result (Compilation failed at Ln, Col). The Tooling route reports no
// position, so named rows check the message only.
const invalidTypeSObjectSOQLDir = "testdata/conformance/invalid_type_sobject_soql"

func invalidTypeSObjectSOQLProject(t *testing.T, api string, withObjects, withShape bool, classes, triggers map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	if withShape {
		def, err := os.ReadFile(filepath.Join(invalidTypeSObjectSOQLDir, "project-scratch-def.json"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(def))
	}
	if withObjects {
		object, err := os.ReadFile(filepath.Join(invalidTypeSObjectSOQLDir, "objects/Widget__c/Widget__c.object-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/objects/Widget__c/Widget__c.object-meta.xml"), string(object))
	}
	for name, code := range classes {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), code)
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"),
			`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	for name, code := range triggers {
		writeFile(t, filepath.Join(root, "force-app/main/default/triggers", name+".trigger"), code)
		writeFile(t, filepath.Join(root, "force-app/main/default/triggers", name+".trigger-meta.xml"),
			`<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)
	}
	return loadTestIndex(t, root)
}

func readInvalidTypeSObjectTSV(t *testing.T, rel string, header string) [][]string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(invalidTypeSObjectSOQLDir, rel))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	if lines[0] != header {
		t.Fatalf("%s header %q", rel, lines[0])
	}
	var rows [][]string
	for _, line := range lines[1:] {
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

func invalidTypeSchemaErrorAt(ds []diagnostic.Diagnostic, want string) (diagnostic.Diagnostic, bool) {
	for _, d := range ds {
		if d.Severity == diagnostic.Error && nativeDiagnosticText(d) == want {
			return d, true
		}
	}
	return diagnostic.Diagnostic{}, false
}

func TestInvalidTypeSObjectSOQLAnonymousNativeConformance(t *testing.T) {
	const orgHeader = "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue"
	rows := readInvalidTypeSObjectTSV(t, "anonymous/org.tsv", orgHeader)
	if len(rows) != 5*19+2*4 {
		t.Fatalf("anonymous org.tsv rows=%d", len(rows))
	}
	positions := map[string][2]int{}
	for _, p := range readInvalidTypeSObjectTSV(t, "anonymous/positions.tsv", "id\tapi\tline\tcolumn\tcompile_problem") {
		var line, column int
		fmt.Sscan(p[2], &line)
		fmt.Sscan(p[3], &column)
		positions[p[0]+"@"+p[1]] = [2]int{line, column}
	}
	indexes := map[string]typesys.Index{}
	for _, row := range rows {
		id, api, compiled, outcome := row[0], row[1], row[3], html.UnescapeString(row[5])
		source, err := os.ReadFile(filepath.Join(invalidTypeSObjectSOQLDir, "anonymous", id+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		index, ok := indexes[api]
		if !ok {
			index = invalidTypeSObjectSOQLProject(t, api, true, true, nil, nil)
			indexes[api] = index
		}
		diagnostics := sema.AnalyzeAnonymous(index, string(source), api).Diagnostics
		switch {
		case id == "schema_token_boundary":
			// Native: "Variable does not exist: Schema.Ghost__c" (a separate
			// behavior). This branch adds no Invalid type diagnostic for it.
			if _, found := invalidTypeSchemaErrorAt(diagnostics, "Invalid type: Schema.Ghost__c"); found {
				t.Errorf("%s %s: Schema token gained the SOQL rule", id, api)
			}
		case compiled == "False":
			d, found := invalidTypeSchemaErrorAt(diagnostics, outcome)
			if !found {
				t.Errorf("%s %s: Glade %q; native %q", id, api, subscriberErrors(diagnostics), outcome)
				continue
			}
			pos := positions[id+"@"+api]
			if d.NativePosition == nil || d.NativePosition.Line != pos[0] || d.NativePosition.Column != pos[1] {
				t.Errorf("%s %s: Glade native position %v; native line %d col %d", id, api, d.NativePosition, pos[0], pos[1])
			}
		default:
			if errs := subscriberErrors(diagnostics); len(errs) > 0 {
				t.Errorf("%s %s: Glade rejects %q; native compiles", id, api, errs)
				continue
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Errorf("%s %s: %v", id, api, err)
				continue
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			result, runErr := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program)
			if runErr != nil {
				t.Errorf("%s %s: execution error %v", id, api, runErr)
				continue
			}
			want := outcome
			if id == "dynamic_soql_boundary" {
				// The native outcome is truncated by the capture; compare its stable prefix.
				want = "OBS|dynamic|System.QueryException:sObject type 'Ghost__c' is not supported."
			}
			found := false
			for _, line := range result.Debug {
				found = found || strings.Contains(line, want)
			}
			if !found {
				t.Errorf("%s %s: debug %q lacks %q", id, api, result.Debug, want)
			}
		}
	}
}

func TestInvalidTypeSObjectSOQLNamedNativeConformance(t *testing.T) {
	const orgHeader = "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue"
	rows := readInvalidTypeSObjectTSV(t, "named/org.tsv", orgHeader)
	if len(rows) != 20 {
		t.Fatalf("named org.tsv rows=%d", len(rows))
	}
	for _, row := range rows {
		id, api, success := row[0], row[1], row[4]
		outcome := strings.ReplaceAll(row[5], `\n`, "\n")
		var request struct {
			Request struct {
				Path string `json:"path"`
				Body struct {
					Body          string `json:"Body"`
					TableEnumOrID string `json:"TableEnumOrId"`
				} `json:"body"`
			} `json:"request"`
		}
		raw, err := os.ReadFile(filepath.Join(invalidTypeSObjectSOQLDir, "named", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &request); err != nil {
			t.Fatal(err)
		}
		body := request.Request.Body.Body
		name := strings.Fields(strings.SplitN(body, "{", 2)[0])
		classes, triggers := map[string]string{}, map[string]string{}
		route := "class"
		if strings.HasSuffix(request.Request.Path, "/ApexTrigger") {
			route = "trigger"
			triggers[name[1]] = body
		} else {
			classes[name[2]] = body
		}
		for _, withShape := range []bool{true, false} {
			got := subscriberErrors(sema.Analyze(invalidTypeSObjectSOQLProject(t, api, true, withShape, classes, triggers)).Diagnostics)
			if success == "true" {
				if len(got) > 0 {
					t.Errorf("%s %s %s shape=%v: Glade rejects %q; native compiles", id, route, api, withShape, got)
				}
				continue
			}
			var native []struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(strings.TrimPrefix(outcome, "HTTP 400\n")), &native); err != nil || len(native) != 1 {
				t.Fatalf("%s: native outcome %q: %v", id, outcome, err)
			}
			if len(got) != 1 || got[0] != native[0].Message {
				t.Errorf("%s %s %s shape=%v: Glade %q; native %q", id, route, api, withShape, got, native[0].Message)
			}
		}
	}
}

// The @IsTest route: the runner excludes the class and reports the native text.
func TestInvalidTypeSObjectSOQLIsTestRunnerRoute(t *testing.T) {
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := invalidTypeSObjectSOQLProject(t, api, true, true, map[string]string{
				"GhostProbeTest":  "@IsTest\nprivate class GhostProbeTest {\n    @IsTest static void count() {\n        Integer n = [SELECT COUNT() FROM Ghost__c];\n        System.assertEquals(0, n);\n    }\n}\n",
				"WidgetProbeTest": "@IsTest\nprivate class WidgetProbeTest {\n    @IsTest static void count() {\n        System.assertEquals(0, [SELECT COUNT() FROM Widget__c]);\n    }\n}\n",
			}, nil)
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			s := run.Summary()
			if s.CompileErrors != 1 || s.Passed != 1 || !strings.Contains(firstRunProblem(run), "Invalid type: Schema.Ghost__c") {
				t.Fatalf("summary=%+v problem=%s", s, firstRunProblem(run))
			}
		})
	}
}

// Shapes no row covers keep the merge-base result.
func TestInvalidTypeSObjectSOQLBoundaries(t *testing.T) {
	const ghostMessage = "Invalid type: Schema."
	for _, tc := range []struct {
		name        string
		api         string
		withObjects bool
		source      string
		// wantErrors is the merge-base error count; no error may carry the
		// "Invalid type: Schema." native text.
		wantErrors int
	}{
		{"C3 project without object metadata", "67.0", false, "Integer n = [SELECT COUNT() FROM Ghost__c];", 1},
		{"C4 platform event suffix", "67.0", true, "List<SObject> n = [SELECT Id FROM Ghost__e];", 1},
		{"C4 unsuffixed unknown name", "67.0", true, "List<SObject> n = [SELECT Id FROM Ghostly];", 2},
		{"C2 semi-join subquery", "67.0", true, "List<Widget__c> n = [SELECT Id FROM Widget__c WHERE Id IN (SELECT ParentId FROM Ghost__Share)];", 1},
		{"C2 FROM after a line break has no row", "67.0", true, "Integer n = [SELECT COUNT()\nFROM Ghost__c];", 1},
		{"C5 API below the rows", "49.0", true, "Integer n = [SELECT COUNT() FROM Ghost__c];", 1},
		{"typed List<X__c> target keeps the declaration error", "67.0", true, "List<Ghost__c> n = [SELECT Id FROM Ghost__c];", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := invalidTypeSObjectSOQLProject(t, tc.api, tc.withObjects, true, nil, nil)
			errs := subscriberErrors(sema.AnalyzeAnonymous(index, tc.source, tc.api).Diagnostics)
			if len(errs) != tc.wantErrors {
				t.Fatalf("errors %q, want %d", errs, tc.wantErrors)
			}
			for _, e := range errs {
				if strings.HasPrefix(e, ghostMessage) {
					t.Fatalf("boundary gained the native SOQL text: %q", errs)
				}
			}
		})
	}
	// A custom object of a package the org lacks has a row of its own.
	// NATIVE semi_join_package_twin/org.tsv aRoot anonymous 67.0
	t.Run("namespaced custom object", func(t *testing.T) {
		index := invalidTypeSObjectSOQLProject(t, "67.0", true, true, nil, nil)
		errs := subscriberErrors(sema.AnalyzeAnonymous(index, "Integer n = [SELECT COUNT() FROM gns__Ghost__c];", "67.0").Diagnostics)
		if len(errs) != 1 || errs[0] != "Invalid type: Schema.gns__Ghost__c" {
			t.Fatalf("errors %q", errs)
		}
	})
	// C5 on the named routes: Glade runs 49.0 source at the 50.0 floor, but
	// the rows start at 50.0, so a 49.0 class or trigger keeps merge-base.
	t.Run("C5 named class and trigger at 49.0", func(t *testing.T) {
		index := invalidTypeSObjectSOQLProject(t, "49.0", true, true,
			map[string]string{"GhostAt49": "public class GhostAt49 {\n    public static Integer n() {\n        return [SELECT COUNT() FROM Ghost__c];\n    }\n}\n"},
			map[string]string{"GhostAt49Trigger": "trigger GhostAt49Trigger on Widget__c (before insert) {\n    Integer n = [SELECT COUNT() FROM Ghost__c];\n}\n"})
		errs := subscriberErrors(sema.Analyze(index).Diagnostics)
		if len(errs) != 2 {
			t.Fatalf("errors %q, want 2", errs)
		}
		for _, e := range errs {
			if strings.HasPrefix(e, ghostMessage) {
				t.Fatalf("boundary gained the native SOQL text: %q", errs)
			}
		}
	})
}
