package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Synthetic captures in an org with no namespace. QcsFlat is an unnamespaced
// source class with a public inner class Pn and a static method x(). The rule
// for the two-part class literal, at 50.0, 66.0, 67.0 and 68.0:
//
//	a class literal Q.T.class
//	AND Q names no namespace the org knows, no project source namespace and
//	    no type
//	AND T names an unnamespaced source class
//	=> the compile fails with "Invalid type: Q.T" on the @IsTest and anonymous
//	   routes.
//
// Rows, each cited by compareRouteRows as
// NATIVE absent_namespace_type_positions <dir>/org.tsv:<line> <route> <api>:
//
//	literal receiver      absent_namespace_type_positions/org.tsv:2-5    istest 50,66,67,68
//	literal assigned      absent_namespace_type_positions/org.tsv:6-9    istest
//	instanceof            absent_namespace_type_positions/org.tsv:10-13  istest
//	cast                  absent_namespace_type_positions/org.tsv:14-17  istest
//	generic argument      absent_namespace_type_positions/org.tsv:18-21  istest
//	extends               absent_namespace_type_positions/org.tsv:22-25  istest
//	static receiver       absent_namespace_type_positions/org.tsv:26-29  istest ("Variable does not exist")
//	literal receiver      absent_namespace_type_positions/org.tsv:30-33  anonymous
//	literal compared      absent_namespace_type_positions/org.tsv:34-37  anonymous
//	instanceof            absent_namespace_type_positions/org.tsv:38-41  anonymous
func TestAbsentNamespaceTypePositionsNativeRoutes(t *testing.T) {
	compareRouteRows(t, "absent_namespace_type_positions", []string{"50.0", "66.0", "67.0", "68.0"})
}

// Boundaries of the same rule, captured in the same kind of org:
//
//	Outer.Inner.class resolves     absent_namespace_type_position_boundaries/org.tsv:2-5   istest 50,66,67,68
//	non-test class rejects         absent_namespace_type_position_boundaries/org.tsv:6-9   istest (QcfPlainUse fails to save)
//	Outer.Inner.class resolves     absent_namespace_type_position_boundaries/org.tsv:10-13 anonymous
//
// The anonymous cases ran against per-version copies (RUN-FACTS.txt "rename
// mode"), so the org printed QcsFlat_<api>.Pn. That suffix is removed before
// comparing; nothing else in the outcome changes.
func TestAbsentNamespaceTypePositionBoundariesNativeRoutes(t *testing.T) {
	const behavior = "absent_namespace_type_position_boundaries"
	dir := filepath.Join("testdata", "conformance", behavior)
	rows := readRouteRows(t, dir)
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api)
			if errs := f.projectErrors(); len(errs) > 0 {
				t.Fatalf("native saved the project: %v", errs)
			}
			copySuffix := regexp.MustCompile(`\bQcsFlat_` + strings.TrimSuffix(api, ".0") + `\b`)
			for _, c := range cases {
				row := routeRowFor(t, rows, c["id"], api)
				want := copySuffix.ReplaceAllString(row.fields["outcome"], "QcsFlat")
				cite := row.cite(behavior, dir)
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
						compiled, got := absentNamespaceAnonymousObserved(t, f, c["file"])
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
		})
	}
}

// absentNamespaceAnonymousObserved runs one anonymous probe the way
// routeRowsFixture.anonymous does, but answers the probe's "OBS " debug line,
// which is what this capture's outcome column records.
func absentNamespaceAnonymousObserved(t *testing.T, f *routeRowsFixture, file string) (bool, string) {
	t.Helper()
	source := f.anonymousSource(file)
	if errs := f.anonymousDiagnostics(source); len(errs) > 0 {
		return false, routeRowsDiagnosticText(errs[0])
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api})
	if err != nil {
		return false, err.Error()
	}
	machine := f.machine()
	machine.SetSOAPExecuteAnonymous(true)
	result, err := machine.Execute(program)
	if err != nil {
		return true, api68RuntimeErrorText(err)
	}
	var lines []string
	for _, line := range result.Debug {
		if at := strings.Index(line, "OBS "); at >= 0 {
			lines = append(lines, line[at:])
		}
	}
	return true, strings.Join(lines, "\n")
}

// Sema-level twins on the named class, @IsTest class, test runner and
// anonymous routes. "absent qualifier" mirrors org.tsv:2-9,30-37 above and
// boundaries/org.tsv:6-9; "local inner" mirrors boundaries/org.tsv:2-5,10-13.
// The namespace cases have no row (the capture org has no namespace) and
// keep merge-base behavior.
func TestAbsentNamespaceTwoPartLiteralBoundaries(t *testing.T) {
	const flat = `public virtual class QcsFlat {
    public class Pn { public Pn() {} }
    public static Integer x() { return 1; }
}`
	cases := []struct {
		name, namespace, literal, getName string
		rejected                          bool
	}{
		// The capture's shape, as a sema twin of org.tsv:2-9,30-37.
		{"absent qualifier", "", "qcsAbsentNs.QcsFlat", "", true},
		// Outer.Inner names a local inner type: merge base resolves it.
		{"local inner", "", "QcsFlat.Pn", "QcsFlat.Pn", false},
		// The project's own namespace resolves its own class.
		{"own namespace", "qcsOwnNs", "qcsOwnNs.QcsFlat", "qcsOwnNs.QcsFlat", false},
		{"own namespace case", "qcsOwnNs", "QCSOWNNS.QcsFlat", "qcsOwnNs.QcsFlat", false},
		// No row covers a foreign qualifier in a namespaced project: the
		// source class carries the project namespace, so merge base stands.
		{"namespaced project", "qcsOwnNs", "qcsAbsentNs.QcsFlat", "", false},
	}
	for _, api := range []string{"50.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"`+tc.namespace+`","sourceApiVersion":"`+api+`"}`)
				meta := "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
				write := func(name, source string) {
					path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
					writeFile(t, path, source)
					writeFile(t, path+"-meta.xml", meta)
				}
				write("QcsFlat", flat)
				write("QcsLiteralUse", `public class QcsLiteralUse {
    public static Type kind() { return `+tc.literal+`.class; }
}`)
				assertion := `System.assertNotEquals(null, ` + tc.literal + `.class.getName());`
				if tc.getName != "" {
					assertion = `System.assertEquals('` + tc.getName + `', ` + tc.literal + `.class.getName());`
				}
				write("QcsLiteralTest", `@IsTest private class QcsLiteralTest {
    @IsTest static void run() {
        `+assertion+`
    }
}`)
				proj, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(proj, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				want := "Invalid type: " + tc.literal
				classErrors := map[string]bool{}
				for _, d := range sema.Analyze(index).Diagnostics {
					if d.NativeMessage == want {
						classErrors[filepath.Base(d.File)] = true
					}
				}
				anonymous := false
				for _, d := range sema.AnalyzeAnonymous(index, `System.debug(`+tc.literal+`.class.getName());`, api).Diagnostics {
					anonymous = anonymous || d.NativeMessage == want
				}
				run := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"QcsLiteralTest"}})
				s := run.Summary()
				if tc.rejected {
					if !classErrors["QcsLiteralUse.cls"] || !classErrors["QcsLiteralTest.cls"] || !anonymous {
						t.Fatalf("want %q on every route: classes=%v anonymous=%v", want, classErrors, anonymous)
					}
					if s.Passed != 0 {
						t.Fatalf("runner passed a class that does not compile: %+v", s)
					}
					return
				}
				if len(classErrors) != 0 || anonymous {
					t.Fatalf("merge base resolves %s: classes=%v anonymous=%v", tc.literal, classErrors, anonymous)
				}
				if s.Total != 1 || s.Passed != 1 {
					t.Fatalf("summary=%+v problem=%s", s, firstRunProblem(run))
				}
			})
		}
	}
}
