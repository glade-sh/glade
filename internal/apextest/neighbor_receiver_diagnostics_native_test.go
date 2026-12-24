package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

var receiverAPIs = []string{"50.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}
var receiverMiddleAPIs = []string{"63.0", "64.0", "65.0", "66.0"}

func TestNeighborSecondObjectCallPositionNativeConformance(t *testing.T) {
	for _, route := range []string{"anonymous", "istest", "named"} {
		checkReceiverDiagnostics(t, "R3G3-8_two-calls_"+route, "08/two-calls."+route+".apex", route, "GLADESEMA008", receiverAPIs)
	}
	checkReceiverDiagnostics(t, "R3G3-5_string-key_istest", "05/string-key.anonymous.apex", "istest", "GLADESEMA023", []string{"62.0", "65.0"})

	for _, shape := range []string{"chained", "standalone"} {
		checkReceiverDiagnostics(t, "R3G3-7_"+shape+"_anonymous", "07/"+shape+".anonymous.apex", "anonymous", "GLADESEMA008", receiverAPIs)
		checkReceiverDiagnostics(t, "R3G3-7_"+shape+"_named", "07/"+shape+".named.apex", "named", "GLADESEMA008", receiverMiddleAPIs)
	}

	checkReceiverDiagnostics(t, "R3G3-9_chained-field_anonymous", "09/chained-field.anonymous.apex", "anonymous", "GLADESEMA027", receiverMiddleAPIs)

	for _, shape := range []string{"read", "safe", "write"} {
		checkReceiverDiagnostics(t, "R3G3-10_"+shape+"_anonymous", "10/"+shape+".anonymous.apex", "anonymous", "GLADESEMA027", receiverAPIs)
	}
}

func checkReceiverDiagnostics(t *testing.T, id, bodyFile, route, code string, versions []string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, bodyFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range testutil.ReceiverRows(t, id, route, false, versions...) {
		t.Run(id+"/"+row.API, func(t *testing.T) {
			t.Log(row.Citation)
			var result sema.Result
			if route == "anonymous" {
				result = sema.AnalyzeAnonymous(typesys.Index{}, string(body), row.API)
			} else {
				index := receiverClassIndex(t, row, string(body))
				result = sema.Analyze(index)
				if route == "istest" {
					excluded := Run(index, Options{NoDiskCache: true}).ExcludedClasses
					if len(excluded) != 1 || excluded[0].ClassName != receiverClass ||
						excluded[0].Line != row.Line || excluded[0].Column != row.Column || excluded[0].Message != row.Problem {
						t.Errorf("want excluded %s at %d:%d with %q, got %+v", receiverClass, row.Line, row.Column, row.Problem, excluded)
					}
				}
			}
			if len(result.Diagnostics) != 1 {
				t.Fatalf("want one compile error, got %+v", result.Diagnostics)
			}
			d := result.Diagnostics[0]
			if d.Severity != diagnostic.Error || d.Code != code || d.NativeMessage != row.Problem ||
				d.Range == nil || d.Range.Start.Line != row.Line || d.Range.Start.Column != row.Column {
				t.Fatalf("want %s at %d:%d with %q, got %+v (%+v)", code, row.Line, row.Column, row.Problem, d, d.Range)
			}
		})
	}
}

const receiverClass = "NeighborReceiverProbe"

func receiverClassIndex(t *testing.T, row testutil.ReceiverDiagnosticRow, body string) typesys.Index {
	t.Helper()
	proj := project.Project{Root: t.TempDir(), SourceAPIVersion: row.API}
	header := "public class " + receiverClass + " {\n    public static void runProbe() {\n"
	if row.Route == "istest" {
		header = "@IsTest private class " + receiverClass + " {\n    @IsTest static void runProbe() {\n"
	}
	if row.ID == "R3G3-5_string-key_istest" {
		const enum = "NeighborG3EnumInput.cls"
		b, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, "05", enum))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(proj.Root, enum)
		writeFile(t, path, string(b))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>65.0</apiVersion></ApexClass>")
		proj.ApexFiles = append(proj.ApexFiles, path)
		// The enum capture placed the test method on line three.
		header = "@IsTest\nprivate class " + receiverClass + " {\n    @IsTest static void runProbe() {\n"
	}
	path := filepath.Join(proj.Root, receiverClass+".cls")
	indented := "        " + strings.ReplaceAll(strings.TrimSuffix(body, "\n"), "\n", "\n        ")
	writeFile(t, path, header+indented+"\n    }\n}\n")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row.ClassAPI+"</apiVersion></ApexClass>")
	proj.ApexFiles = append(proj.ApexFiles, path)
	index := typesys.Build(proj, schema.Schema{})
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	return index
}

// Stamp is also a standard object, which the variable stamp hides.
//
// NATIVE a missing method of an Object value testdata/conformance/g2p_object_diagnostics/org.tsv void addDays(Integer) from the type Object
// NATIVE a missing method of an Integer value testdata/conformance/source_syntax_boundary.json C071
func TestSavedObjectCallKeepsAdjacentUnknownMethod(t *testing.T) {
	const body = `Integer i = 1;
Date valid = Date.today();
Object stamp = valid;
List<Object> parts = new List<Object>{valid.addDays(2),
    stamp.addDays(2)}; i.noSuchSyntaxMethod();`
	index := receiverClassIndex(t, testutil.ReceiverDiagnosticRow{Route: "istest", API: "62.0", ClassAPI: "62.0"}, body)
	got := sema.Analyze(index).Diagnostics
	if len(got) != 2 || got[0].Range == nil || got[1].Range == nil ||
		got[0].Range.Start.Line != 7 || got[0].Range.Start.Column != 19 || got[1].Range.Start.Line != 7 || got[1].Range.Start.Column != 32 ||
		got[0].NativeMessage != "Method does not exist or incorrect signature: void addDays(Integer) from the type Object" ||
		got[1].NativeMessage != "Method does not exist or incorrect signature: void noSuchSyntaxMethod() from the type Integer" {
		t.Fatalf("want Object.addDays at 7:19 and the separate Integer.noSuchSyntaxMethod error, got %+v", got)
	}
}
