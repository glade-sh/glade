package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// delete_filter/org.tsv rejects the saved-class type at every API
// version from 50.0 to 68.0.
func TestDatabaseDeleteFilterAvailability(t *testing.T) {
	for _, tc := range []struct {
		version     string
		unavailable bool
	}{
		{"19.0", true}, {"50.0", true}, {"62.0", true}, {"63.0", true}, {"64.0", true},
		{"65.0", true}, {"66.0", true}, {"67.0", true}, {"68.0", true},
	} {
		t.Run(tc.version, func(t *testing.T) {
			if got := semaPlatformTypeUnavailable(tc.version, "Database.DeleteFilter"); got != tc.unavailable {
				t.Fatalf("unavailable = %v, want %v", got, tc.unavailable)
			}
			if semaPlatformTypeUnavailable(tc.version, "Database.UnknownNeighbor") {
				t.Fatal("unrelated unknown type availability changed")
			}
		})
	}
}

func TestDatabaseDeleteFilterReferences(t *testing.T) {
	const invalid, missing = "Invalid type: Database.DeleteFilter", "Variable does not exist: Database.DeleteFilter"
	// ^ marks the native column (delete_filter/rows.tsv).
	for _, tc := range []struct {
		name, source, native string
	}{
		{"field", "public class Probe { ^Database.DeleteFilter value; }", invalid},
		{"local", "public class Probe { public void run() { ^Database.DeleteFilter value; } }", invalid},
		{"local with a value", "public class Probe { public void run() { ^Database.DeleteFilter f = Database.DeleteFilter.NO_FILTER; } }", invalid},
		{"return", "public class Probe { public Database.DeleteFilter ^run() { return null; } }", invalid},
		{"parameter", "public class Probe { public void run(Database.DeleteFilter ^value) {} }", invalid},
		{"list", "public class Probe { public void run() { ^List<Database.DeleteFilter> choices = new List<Database.DeleteFilter>(); } }", invalid},
		{"constant", "public class Probe { public void run() { Object a = ^Database.DeleteFilter.NO_FILTER; } }", missing},
		{"values", "public class Probe { public void run() { Object a = ^Database.DeleteFilter.values(); } }", missing},
		{"valueOf", "public class Probe { public void run() { Object a = ^Database.DeleteFilter.valueOf('NO_FILTER'); } }", missing},
		{"literal", "public class Probe { public void run() { Object a = ^Database.DeleteFilter.class; } }", invalid},
		{"literal receiver", "public class Probe { public void run() { String a = ^Database.DeleteFilter.class.getName(); } }", invalid},
		{"list literal", "public class Probe { public void run() { Object a = ^List<Database.DeleteFilter>.class; } }", invalid},
		{"System field", "public class Probe { ^System.Database.DeleteFilter value; }", "Invalid type: System.Database.DeleteFilter"},
		{"System values", "public class Probe { public void run() { Object a = ^System.Database.DeleteFilter.values(); } }", "Variable does not exist: System.Database.DeleteFilter"},
		{"System constant", "public class Probe { public void run() { Object a = ^System.Database.DeleteFilter.NO_FILTER; Object b = System.Database.DeleteFilter.class; } }", "Variable does not exist: System.Database.DeleteFilter"},
		{"callback", "public class Probe { public void run() { Object a = ^Database.DmlAsyncCallback.foo(); } }", "Variable does not exist: Database.DmlAsyncCallback"},
		{"System callback", "public class Probe { public void run() { Object a = ^System.Database.DmlAsyncCallback.foo(); Object b = System.Database.DmlAsyncCallback.class; } }", "Variable does not exist: System.Database.DmlAsyncCallback"},
		{"System literal receiver", "public class Probe { public void run() { Object a = ^Database.DeleteFilter.class; String b = System.Database.DeleteFilter.class.getName(); } }", invalid},
		{"literal argument", "public class Probe { public void take(Type a, Type b) {} public void run() { take(Integer.class, ^Database.DeleteFilter.class); } }", invalid},
		{"System cast", "public class Probe { public void run(Object p) { Object a = ^(System.Database.DeleteFilter) p; } }", "Invalid type: System.Database.DeleteFilter"},
		{"System new", "public class Probe { public void run() { Object a = ^new System.Database.DeleteFilter(); } }", "Invalid type: System.Database.DeleteFilter"},
		{"System list literal", "public class Probe { public void run() { Object a = ^List<System.Database.DeleteFilter>.class; } }", "Invalid type: System.Database.DeleteFilter"},
	} {
		want := strings.IndexByte(tc.source, '^')
		source := strings.Replace(tc.source, "^", "", 1)
		for _, api := range []string{"50.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
			for route, result := range declarationProjectRoutes(t, map[string]string{"Probe.cls": source}, api) {
				t.Run(tc.name+"@"+api+" "+route, func(t *testing.T) {
					if len(result.Diagnostics) != 1 {
						t.Fatalf("want one error, got %v", result.Diagnostics)
					}
					d := result.Diagnostics[0]
					if d.Message != tc.native && d.NativeMessage != tc.native {
						t.Fatalf("message = %q (native %q), want %q", d.Message, d.NativeMessage, tc.native)
					}
					if d.Range == nil || d.Range.Start.Offset != want {
						t.Fatalf("range = %+v, want offset %d", d.Range, want)
					}
				})
			}
		}
	}
}

func TestProjectDatabaseDeleteFilter(t *testing.T) {
	const probe = "public class Probe { Database.DeleteFilter value = Database.DeleteFilter.NO_FILTER; public void run() { Object a = Database.DeleteFilter.values(); Type b = Database.DeleteFilter.class; Type c = List<Database.DeleteFilter>.class; } }"
	for name, files := range map[string]map[string]string{
		"top level": {"Database.cls": "public class Database { public enum DeleteFilter { NO_FILTER } }", "Probe.cls": probe},
		// The error of another file starts the absent type pass.
		"beside an absent type": {"Database.cls": "public class Database { public enum DeleteFilter { NO_FILTER } }", "Probe.cls": probe,
			"Other.cls": "public class Other { NoSuchType value; Database.DeleteFilter filter; }"},
		"callback": {"Database.cls": "public class Database { public class DmlAsyncCallback { } }",
			"Probe.cls": "public class Probe { Database.DmlAsyncCallback value; Type literal = Database.DmlAsyncCallback.class; }"},
	} {
		for _, api := range []string{"50.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
			for route, result := range declarationProjectRoutes(t, files, api) {
				t.Run(name+"@"+api+" "+route, func(t *testing.T) {
					for _, d := range result.Diagnostics {
						if d.Severity == diagnostic.Error && !strings.Contains(d.Message, "NoSuchType") {
							t.Errorf("project enum rejected: %v", d)
						}
					}
				})
			}
		}
	}
}

// declarationProjectRoutes analyzes the classes as the test gate and as a
// deployment do.
func declarationProjectRoutes(t *testing.T, files map[string]string, api string) map[string]Result {
	t.Helper()
	root := t.TempDir()
	var paths []string
	for name, contents := range files {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, contents)
		paths = append(paths, path)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: paths}, schema.Schema{})
	deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
	return map[string]Result{"plain": Analyze(index), "deploy": deployed}
}
