package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Synthetic captures in an org with no namespace ("namespace": "" in each
// project/sfdx-project.json). The rule they show, at every captured API from
// 50.0 to 68.0, on the @IsTest and anonymous routes:
//
//	a type reference whose first segment is a qualifier
//	AND that qualifier is not a namespace the org knows
//	AND the reference sits in a type position (local declaration, new,
//	    class literal, implements, field, constructor parameter, return type)
//	=> the compile fails with "Invalid type: <reference as written>",
//	   whatever the rest names: a public, global or private inner type, a
//	   top-level class, an enum or an interface.
//
// The same types without the qualifier compile and run (ITP_ctl_unqualified,
// ITPA_ctl_unqualified). A qualifier the project or a loaded sub-project
// declares resolves instead (TestOwnNamespaceInnerTypeResolvesOnEveryRoute,
// subproject_namespace_runtime/org.tsv:2-3,5-6).
//
// Rows, each cited by compareRouteRows as
// NATIVE absent_namespace_qualified_types <dir>/org.tsv:<line> <route> <api>:
//
//	public inner          absent_namespace_qualified_types/org.tsv:2-5    istest 50,66,67,68
//	global inner          absent_namespace_qualified_types/org.tsv:6-9    istest
//	global outer, public  absent_namespace_qualified_types/org.tsv:10-13  istest
//	private inner         absent_namespace_qualified_types/org.tsv:14-17  istest
//	top-level class       absent_namespace_qualified_types/org.tsv:18-21  istest
//	enum                  absent_namespace_qualified_types/org.tsv:22-25  istest
//	spelling as written   absent_namespace_qualified_types/org.tsv:26-29  istest
//	class literal         absent_namespace_qualified_types/org.tsv:30-33  istest
//	new expression only   absent_namespace_qualified_types/org.tsv:34-37  istest
//	inner implements      absent_namespace_qualified_types/org.tsv:38-41  istest
//	unqualified control   absent_namespace_qualified_types/org.tsv:42-45  istest
//	anonymous twins       absent_namespace_qualified_types/org.tsv:46-61  anonymous
//	member positions      absent_namespace_qualified_types_matrix/org.tsv:2-5   istest
//	with sharing          absent_namespace_qualified_types_matrix/org.tsv:6-9   istest
//	runAs block           absent_namespace_qualified_types_matrix/org.tsv:10-13 istest
func TestAbsentNamespaceQualifiedTypeNativeRoutes(t *testing.T) {
	compareRouteRows(t, "absent_namespace_qualified_types", []string{"50.0", "66.0", "67.0", "68.0"})
}

// The dynamic twin is a runtime lookup, not this compile rule. It is pinned so
// the compile rule cannot leak into it:
//
//	Type.forName('ns.Outer.Inner')     null at 50-68            matrix/org.tsv:14-17 istest, 26-29 anonymous
//	Type.forName('ns', 'Outer.Inner')  the local type at 50.0,
//	                                   null at 66.0-68.0        matrix/org.tsv:18-21 istest, 30-33 anonymous
//	Type.forName('Outer.Inner')        the local type at 50-68  matrix/org.tsv:22-25 istest
func TestAbsentNamespaceQualifiedTypeMatrixNativeRoutes(t *testing.T) {
	compareRouteRows(t, "absent_namespace_qualified_types_matrix", []string{"66.0", "67.0", "68.0"})
}

// absentNamespaceRenamedCopy matches a class name with the capture's
// per-version copy suffix. RUN-FACTS.txt: "rename mode: every class ran as a
// per-version copy", so at 50.0 the org printed ITPOuter as ITPOuter_50.
var absentNamespaceRenamedCopy = regexp.MustCompile(`\b(ITP[A-Za-z]*)_50\b`)

// At 50.0 the two-argument lookup names a renamed copy. The rows are compared
// with that suffix removed; nothing else in the outcome changes.
func TestAbsentNamespaceQualifiedTypeMatrixNativeRoutesAPI50(t *testing.T) {
	const behavior, api = "absent_namespace_qualified_types_matrix", "50.0"
	dir := filepath.Join("testdata", "conformance", behavior)
	rows := readRouteRows(t, dir)
	f := newRouteRowsFixture(t, dir, api)
	if errs := f.projectErrors(); len(errs) > 0 {
		t.Fatalf("native saved the project: %v", errs)
	}
	seen := 0
	for _, c := range readNativeTSV(t, filepath.Join(dir, "cases.tsv")) {
		row := routeRowFor(t, rows, c["id"], api)
		want := absentNamespaceRenamedCopy.ReplaceAllString(row.fields["outcome"], "$1")
		cite := row.cite(behavior, dir)
		seen++
		t.Run(c["id"], func(t *testing.T) {
			if name, body, ok := routeRowsSavedSource(t, dir, c); ok {
				errs := routeRowsSavedErrors(t, dir, api, name, body)
				if len(errs) == 0 {
					t.Fatalf("%s\nGlade saved %s\nnative %q", cite, name, want)
				}
				if got := name + ": " + compileGateProblems(errs)[0].Message; got != want {
					t.Errorf("%s\nGlade %q\nnative %q", cite, got, want)
				}
				return
			}
			if c["route"] == "anonymous" {
				compiled, got := f.anonymous(c["file"])
				if compiled && got == "" {
					got = "ok"
				}
				if wantCompiled := row.fields["compiled"] == "True"; compiled != wantCompiled || got != want {
					t.Errorf("%s\nGlade compiled=%v %q\nnative compiled=%v %q", cite, compiled, got, wantCompiled, want)
				}
				return
			}
			got := f.istest(c["file"])
			native := nativeTestMethods(want)
			if len(native) == 0 || len(got) != len(native) {
				t.Fatalf("%s: Glade ran %d methods, native %d: %v", cite, len(got), len(native), got)
			}
			for method, answer := range native {
				if got[method] != answer {
					t.Errorf("%s %s\nGlade %q\nnative %q", cite, method, got[method], answer)
				}
			}
		})
	}
	if seen != 8 {
		t.Fatalf("compared %d cases at %s, want 8", seen, api)
	}
	if strings.Contains(routeRowFor(t, rows, "ITP_forname_two_arg", api).fields["outcome"], "ITPOuter_50.Pn") == false {
		t.Fatal("the API 50 row no longer names the renamed copy; drop the normalization")
	}
}
