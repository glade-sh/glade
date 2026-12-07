package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The owned API 41 Salesforce packet deploys both components unchanged and
// passes repeatedReadsInitializeOnce. Its getter reads and writes its own
// backing value without declaring a setter.
const legacyStaticGetterSource = `public class GladeB1Static41 {
    public static Integer initializations = 0;
    public static String value {
        get { if (value == null) { initializations++; value = 'ready'; } return value; }
    }
}`

// Salesforce accepts an own static getter assignment through API 41.
func TestPropertyOwnStaticGetterMutationVersionBoundary(t *testing.T) {
	for _, version := range []string{"24.0", "40.0", "41.0", "42.0", "67.0"} {
		t.Run(version, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"GladeB1Static41.cls": legacyStaticGetterSource,
			}, version)
			setterRejects, floorWarnings := 0, 0
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA019" && d.Message == "Variable is not visible: GladeB1Static41.value" {
					setterRejects++
				}
				if d.Code == "GLADEVERSION001" {
					floorWarnings++
				}
			}
			wantFloorWarnings := 0
			if version != "67.0" {
				wantFloorWarnings = 1
			}
			wantRejects := 1
			if version == "24.0" || version == "40.0" || version == "41.0" {
				wantRejects = 0
			}
			if setterRejects != wantRejects || floorWarnings != wantFloorWarnings {
				t.Fatalf("expected %d visibility diagnostics plus %d floor warnings: %#v", wantRejects, wantFloorWarnings, result.Diagnostics)
			}
		})
	}
}

func TestPropertyOwnStaticGetterUsesComponentAPIVersion(t *testing.T) {
	for _, test := range []struct {
		component, project string
	}{{"24.0", "67.0"}, {"41.0", "67.0"}, {"42.0", "41.0"}, {"67.0", "41.0"}} {
		t.Run(test.component+"_under_"+test.project, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "GladeB1Static41.cls")
			writeSemaFile(t, path, legacyStaticGetterSource)
			writeSemaFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+test.component+`</apiVersion></ApexClass>`)
			result := Analyze(typesys.Build(project.Project{
				Root: root, SourceAPIVersion: test.project, ApexFiles: []string{path},
			}, schema.Schema{}))
			setterRejects, floorWarnings := 0, 0
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA019" && d.Message == "Variable is not visible: GladeB1Static41.value" {
					setterRejects++
				}
				if d.Code == "GLADEVERSION001" {
					floorWarnings++
				}
			}
			wantFloorWarnings := 0
			if test.component != "67.0" {
				wantFloorWarnings = 1
			}
			wantRejects := 1
			if test.component == "24.0" || test.component == "41.0" {
				wantRejects = 0
			}
			if setterRejects != wantRejects || floorWarnings != wantFloorWarnings {
				t.Fatalf("expected %d visibility diagnostics plus %d floor warnings: %#v", wantRejects, wantFloorWarnings, result.Diagnostics)
			}
		})
	}
}

func TestPropertyStaticGetterAssignmentContextControls(t *testing.T) {
	for _, test := range []struct {
		name       string
		source     string
		wantReject bool
	}{
		{
			name: "ordinary method cannot write read-only property",
			source: `public class Probe {
    public static String value { get { return 'ready'; } }
    public static void change() { value = 'changed'; }
}`,
			wantReject: true,
		},
		{
			name: "getter cannot write a different read-only property",
			source: `public class Probe {
    public static String other { get { return 'ready'; } }
    public static String value { get { other = 'changed'; return other; } }
}`,
			wantReject: true,
		},
		{
			name: "local shadows property",
			source: `public class Probe {
    public static String value { get { String value = 'local'; value = 'changed'; return value; } }
}`,
		},
		{
			name: "setter present",
			source: `public class Probe {
    public static String value { get { value = 'ready'; return value; } set; }
}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": test.source}, "41.0")
			if test.wantReject {
				// The 41.0 source runs at the floor's behavior (SCOPE amendment
				// 2026-11-23), so its rejection arrives with exactly one floor
				// warning naming the requested version.
				setterRejects, floorWarnings := 0, 0
				for _, d := range result.Diagnostics {
					if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
						setterRejects++
					}
					if d.Code == "GLADEVERSION001" {
						floorWarnings++
					}
				}
				if setterRejects != 1 || floorWarnings != 1 {
					t.Fatalf("expected the missing-setter diagnostic plus one floor warning: %#v", result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("assignment rejection = %v, want %v: %#v", result.HasErrors(), test.wantReject, result.Diagnostics)
			}
		})
	}
}

// Exact source rejected by Salesforce, including unchanged unexecuted test classes.
func TestPropertyQualifiedThisGetterRequiresSetter(t *testing.T) {
	t.Run("41", func(t *testing.T) {
		files := map[string]string{
			"GladeB1This41.cls":     "public class GladeB1This41 {\n    public Integer initializations = 0;\n    public String value { get { if (this.value == null) { initializations++; this.value = 'ready'; } return this.value; } }\n}\n",
			"GladeB1This41Test.cls": "@IsTest private class GladeB1This41Test {\n    @IsTest static void repeatedReadsInitializeOnce() {\n        GladeB1This41 a = new GladeB1This41(); GladeB1This41 b = new GladeB1This41();\n        System.assertEquals('ready', a.value); System.assertEquals('ready', a.value);\n        System.assertEquals(1, a.initializations); System.assertEquals(0, b.initializations);\n        System.assertEquals('ready', b.value); System.assertEquals(1, b.initializations);\n    }\n}\n",
		}
		result := analyzeDeclarationProjectWithAPIVersion(t, files, "41.0")
		found := false
		for _, d := range result.Diagnostics {
			if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
				found = true
			}
		}
		if !found {
			t.Fatalf("qualified getter assignment accepted: %#v", result.Diagnostics)
		}
	})
	t.Run("42", func(t *testing.T) {
		files := map[string]string{
			"GladeB1This42.cls": "public class GladeB1This42 {\n    public Integer initializations = 0;\n    public String value { get { if (this.value == null) { initializations++; this.value = 'ready'; } return this.value; } }\n}\n",
		}
		result := analyzeDeclarationProjectWithAPIVersion(t, files, "42.0")
		found := false
		for _, d := range result.Diagnostics {
			if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
				found = true
			}
		}
		if !found {
			t.Fatalf("qualified getter assignment accepted: %#v", result.Diagnostics)
		}
	})
	t.Run("67", func(t *testing.T) {
		files := map[string]string{
			"GladeB1This67.cls": "public class GladeB1This67 {\n    public Integer initializations = 0;\n    public String value { get { if (this.value == null) { initializations++; this.value = 'ready'; } return this.value; } }\n}\n",
		}
		result := analyzeDeclarationProjectWithAPIVersion(t, files, "67.0")
		found := false
		for _, d := range result.Diagnostics {
			if d.Code == "GLADESEMA019" && strings.Contains(d.Message, "property has no setter") {
				found = true
			}
		}
		if !found {
			t.Fatalf("qualified getter assignment accepted: %#v", result.Diagnostics)
		}
	})
}

// The saved rows ran their observer through execute anonymous at API 67.
// The anonymous declaration rows submit the class itself at the recorded API.
func TestHistoricalOwnGetterNativeConformance(t *testing.T) {
	for _, row := range readLegacyGetterRows(t, "historical_static_own_getter") {
		shape, api, route, want := row[0], row[1], row[2], row[3]
		if want == "unsupported-api" {
			continue // Salesforce no longer exposes the anonymous API 24 transport.
		}
		t.Run(shape+"/"+api+"/"+route, func(t *testing.T) {
			source := legacyStaticGetterSource
			if shape == "debug" {
				source = strings.Replace(source, "return value;", "System.debug(value); return value;", 1)
			}
			if route == "isTest" {
				source = strings.Replace(source, "public class", "@IsTest private class", 1)
				source = strings.TrimSuffix(source, "}") + `
	@IsTest static void verify() {
		System.assertEquals('ready', GladeB1Static41.value);
		System.assertEquals('ready', GladeB1Static41.value);
		System.assertEquals(1, GladeB1Static41.initializations);
	}
}`
			}
			root := t.TempDir()
			path := filepath.Join(root, "GladeB1Static41.cls")
			writeSemaFile(t, path, source)
			index := typesys.Build(project.Project{Root: root, ApexFiles: []string{path}, SourceAPIVersion: api}, schema.Schema{})
			if route == "anonymous" {
				result := AnalyzeAnonymousDeclarations(WithAnonymousDeclarationContext(index))
				if len(result.Diagnostics) == 0 || !strings.Contains(result.Diagnostics[0].Message, "static can only be used on fields of a top level type") {
					t.Fatalf("expected the anonymous static declaration error: %#v", result.Diagnostics)
				}
				return
			}
			result := Analyze(index)
			var errors, warnings int
			for _, d := range result.Diagnostics {
				if d.Code == "GLADEVERSION001" {
					warnings++
				}
				if d.Severity == diagnostic.Error {
					errors++
					if d.Code != "GLADESEMA019" || d.Message != "Variable is not visible: GladeB1Static41.value" {
						t.Fatalf("unexpected diagnostic: %#v", d)
					}
				}
			}
			if warnings != 1 || (want == "pass" && errors != 0) || (want != "pass" && errors != 1) {
				t.Fatalf("native compile = %q, expected one floor warning: %#v", want, result.Diagnostics)
			}
		})
	}
}

func readLegacyGetterRows(t *testing.T, family string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read %s native rows: count=%d, error=%v", family, len(rows), err)
	}
	return rows[1:]
}
