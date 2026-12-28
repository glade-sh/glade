package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Each project is one new refusal that has no row below API 50. Code saved at
// 41.0 keeps being accepted; the same code saved at 50.0 is refused. The
// refusals with rows below 50 are in testdata/old_class_versions.
func TestNewRefusalsStartAtTheFloor(t *testing.T) {
	body := func(statements string) map[string]string {
		return map[string]string{"Probe.cls": "public class Probe { public static void run() { " + statements + " } }"}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"write behind a safe call", map[string]string{"Node.cls": "public class Node { public Integer v; public Node get() { return this; } }",
			"Probe.cls": "public class Probe { public static void run(Node a) { a?.get().v = 1; } }"}},
		{"static field through a value", map[string]string{"Holder.cls": "public class Holder { public static String title = 't'; }",
			"Probe.cls": "public class Probe { public static void run() { Holder h = new Holder(); String s = h.title; } }"}},
		{"exception super with a message", map[string]string{"ProbeException.cls": "public class ProbeException extends Exception { public ProbeException(Integer n) { super('m'); } }"}},
		{"list added as a set", body("List<String> a = new List<String>(); Set<Id> b; a.addAll(b);")},
		{"payment decimal amount", body("Decimal n = 1; Object r = new commercepayments.SaleRequest(n);")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if result := analyzeDeclarationProjectWithAPIVersion(t, tc.files, "41.0"); result.HasErrors() {
				t.Errorf("41.0: %+v", result.Diagnostics)
			}
			if result := analyzeDeclarationProjectWithAPIVersion(t, tc.files, "50.0"); !result.HasErrors() {
				t.Errorf("50.0 accepted")
			}
		})
	}
}

// A static setter is checked unless both classes are older than 45.0; an
// instance setter at every version.
func TestRestrictedSetterVersions(t *testing.T) {
	const holder = "public class Holder { public static Holder instance { get; private set; } public Integer n { get; private set; } }"
	for _, tc := range []struct {
		statement, user, owner string
		refused                bool
	}{
		{"Holder.instance = null;", "24.0", "41.0", false},
		{"Holder.instance = null;", "44.0", "44.0", false},
		{"Holder.instance = null;", "45.0", "30.0", true},
		{"Holder.instance = null;", "30.0", "62.0", true},
		{"Holder h = new Holder(); h.n = 1;", "24.0", "24.0", true},
	} {
		root := t.TempDir()
		var paths []string
		for name, source := range map[string]string{
			"Holder.cls": holder,
			"Probe.cls":  "public class Probe { public static void run() { " + tc.statement + " } }",
		} {
			path := filepath.Join(root, name)
			writeSemaFile(t, path, source)
			version := tc.user
			if name == "Holder.cls" {
				version = tc.owner
			}
			writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
			paths = append(paths, path)
		}
		result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: paths}, schema.Schema{}))
		if result.HasErrors() != tc.refused {
			t.Errorf("%s user %s, owner %s: %+v", tc.statement, tc.user, tc.owner, result.Diagnostics)
		}
	}
}
