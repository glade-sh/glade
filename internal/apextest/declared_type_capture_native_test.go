package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// declaredTypeCaptures are the captures that ask which method, variable or
// type a name stands for when the declared type of a value and the value
// itself differ, or when several scopes declare the name.
var declaredTypeCaptures = []string{
	"overload_declared_type",
	"overload_inherited_set",
	"overload_static_alias",
	"overload_nested_scope",
	"overload_collection_alias",
	"member_receiver_ternary",
	"lexical_inner_name",
	"equals_own_type_only",
	"static_property_class_name",
	"cross_version_list_alias",
	"collection_conversions",
	"set_element_classes",
}

// declaredTypeHeapCheck is the check of package tests that the running heap
// figure is the one of a full walk. A second copy of a list that Salesforce
// has once fails it, with other figures each time.
var declaredTypeHeapCheck = regexp.MustCompile(`incremental heap size \d+ != full walk \d+`)

// TestDeclaredTypeCapturesKeepExactGaps compares Glade with every row of the
// captures. Where Glade answers otherwise, gaps.tsv of the capture holds the
// exact answer: the test fails when that answer changes, and also when Glade
// answers as Salesforce does, so that the line has to go. An answer that
// depends on the order of a Go map, or on what ran before in the same project,
// has one line for each.
func TestDeclaredTypeCapturesKeepExactGaps(t *testing.T) {
	compareWithExactGaps(t, declaredTypeCaptures)
}

// TestChildRowsRunAsAndCopiesKeepExactGaps does the same for the names of child
// relationships, for what a System.runAs block keeps of its first describe,
// and for copies of a collection seen through a wider type.
func TestChildRowsRunAsAndCopiesKeepExactGaps(t *testing.T) {
	compareWithExactGaps(t, []string{
		"child_rows_by_name",
		"child_rows_by_name_notes",
		"unnamed_child_relationship",
		"runas_other_changes",
		"widened_collection_copies",
	})
}

func compareWithExactGaps(t *testing.T, captures []string) {
	t.Helper()
	// The gaps are the interpreter's. TestBoundTierAnswersTheCaptures has the
	// answers of the bound tier.
	defer vm.SetBoundTier(false)()
	for _, behavior := range captures {
		t.Run(behavior, func(capture *testing.T) {
			t := capture
			dir := filepath.Join("testdata", "conformance", behavior)
			files := make(map[string]string)
			for _, c := range readNativeTSV(t, filepath.Join(dir, "cases.tsv")) {
				files[c["id"]] = c["file"]
			}
			gaps, used := make(map[string][]string), make(map[string]bool)
			if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
				for _, gap := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
					for _, api := range strings.Fields(gap["api"]) {
						key := gap["id"] + "/" + api
						gaps[key] = append(gaps[key], gap["glade"])
					}
				}
			}
			check := func(t *testing.T, cite, id, api, got, native string) {
				t.Helper()
				key := id + "/" + api
				got = strings.ReplaceAll(got, "\n", `\n`)
				got = declaredTypeHeapCheck.ReplaceAllString(got, "incremental heap size != full walk")
				native = strings.ReplaceAll(native, "\n", `\n`)
				known := gaps[key]
				used[key] = true
				switch {
				case len(known) == 0 && got != native:
					t.Errorf("%s\nGAP\t%s\t%s\t%s\nnative %q", cite, id, api, got, native)
				case len(known) == 1 && got == native:
					t.Errorf("%s\nGlade answers as Salesforce now: remove %s from gaps.tsv", cite, key)
				case len(known) > 0 && got != native && !slices.Contains(known, got):
					t.Errorf("%s\nGlade %q\ngaps.tsv %q\nnative %q", cite, got, known, native)
				}
			}
			fixtures := make(map[string]*routeRowsFixture)
			for _, row := range readRouteRows(t, dir) {
				id, api, native := row.fields["id"], row.fields["api"], row.fields["outcome"]
				t.Run(id+"/"+api, func(t *testing.T) {
					cite := row.cite(behavior, dir)
					if row.fields["route"] == "istest" && !strings.EqualFold(row.fields["compiled"], "true") {
						check(t, cite, id, api, declaredTypeRefusal(t, dir, api, id), native)
						return
					}
					if row.fields["route"] == "saved" {
						check(t, cite, id, api, declaredTypeSaved(t, dir, api, id, files[id]), native)
						return
					}
					f := fixtures[api]
					if f == nil {
						// The project outlives the row that loads it.
						f = newRouteRowsFixture(capture, dir, api)
						fixtures[api] = f
					}
					if row.fields["route"] == "istest" {
						declaredTypeMethods(t, f, cite, id, api, native, check)
						return
					}
					check(t, cite, id, api, declaredTypeAnonymous(f, files[id]), native)
				})
			}
			for key := range gaps {
				if !used[key] {
					t.Errorf("gaps.tsv names %s, which has no row", key)
				}
			}
		})
	}
}

func declaredTypeMethods(t *testing.T, f *routeRowsFixture, cite, id, api, native string, check func(t *testing.T, cite, id, api, got, native string)) {
	t.Helper()
	methods, got := nativeTestMethods(native), f.istest(id)
	if len(methods) == 0 || len(got) != len(methods) {
		t.Fatalf("%s: Glade ran %d methods, native %d: %v", cite, len(got), len(methods), got)
	}
	for method, answer := range methods {
		check(t, cite+" "+method, id+"."+method, api, strings.ReplaceAll(got[method], f.root+string(filepath.Separator), ""), answer)
	}
}

// declaredTypeAnonymous answers one anonymous case as sf apex run prints it.
func declaredTypeAnonymous(f *routeRowsFixture, file string) string {
	f.t.Helper()
	prepared, err := PrepareAnonymousSource(f.anonymousSource(file), f.index, f.api)
	if refusal := (*AnonymousDeclarationAnalysisError)(nil); errors.As(err, &refusal) {
		return routeRowsDiagnosticText(refusal.Diagnostic)
	}
	if err != nil {
		return err.Error()
	}
	defer prepared.Close()
	for _, d := range sema.AnalyzeAnonymous(prepared.Index, prepared.Body, prepared.APIVersion).Diagnostics {
		if d.Severity == diagnostic.Error {
			return routeRowsDiagnosticText(d)
		}
	}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: prepared.APIVersion})
	if err != nil {
		return err.Error()
	}
	machine, release := f.rowMachine()
	defer release()
	if err := prepared.RegisterRuntime(machine); err != nil {
		f.t.Fatal(err)
	}
	machine.SetSOAPExecuteAnonymous(true)
	result, err := machine.Execute(program)
	if err != nil {
		return api68RuntimeErrorText(err)
	}
	return strings.Join(result.Debug, ";")
}

// declaredTypeSaved saves saved/<id>.cls and answers "Class: message", or
// what the anonymous file prints that uses the class.
func declaredTypeSaved(t *testing.T, dir, api, id, file string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, "saved", id+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	f := newRouteRowsFixture(t, dir, api, func(root string) {
		path := filepath.Join(root, "force-app", "main", "default", "classes", id+".cls")
		writeFile(t, path, string(body))
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	})
	if errs := f.projectErrors(); len(errs) > 0 {
		return id + ": " + routeRowsDiagnosticText(errs[0])
	}
	return declaredTypeAnonymous(f, file)
}

// declaredTypeAdd puts one refused test class and the class it is named after
// into the project.
func declaredTypeAdd(t *testing.T, dir, api, class string) func(root string) {
	t.Helper()
	return func(root string) {
		for _, name := range []string{class, strings.TrimSuffix(class, "Test")} {
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				body, err := os.ReadFile(filepath.Join(dir, "refused", name+suffix))
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", name+suffix), strings.ReplaceAll(string(body), "67.0", api))
			}
		}
	}
}

// declaredTypeRefusal answers "Class: message" for the first error of a class
// Salesforce refuses, or what the test says when Glade accepts the class.
func declaredTypeRefusal(t *testing.T, dir, api, class string) string {
	t.Helper()
	f := newRouteRowsFixture(t, dir, api, declaredTypeAdd(t, dir, api, class))
	// The class before its test: the test only repeats the error of the class.
	for _, name := range []string{strings.TrimSuffix(class, "Test"), class} {
		var errs []diagnostic.Diagnostic
		for _, d := range f.projectErrors() {
			if strings.HasSuffix(filepath.ToSlash(d.File), "/"+name+".cls") {
				errs = append(errs, d)
			}
		}
		if len(errs) > 0 {
			return name + ": " + routeRowsDiagnosticText(errs[0])
		}
	}
	var answers []string
	for method, answer := range f.istest(class) {
		answers = append(answers, method+"="+answer)
	}
	slices.Sort(answers)
	return "runs: " + strings.Join(answers, "; ")
}
