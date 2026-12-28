package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Each saved method reports its list in row order. Keep the whole answer,
// including the fields on each error and the successes after a failure.
func TestDefaultWriteRoutes(t *testing.T) {
	for _, family := range []string{"default_writes", "default_access", "partner_edits", "partner_clears", "template_folders", "contact_insert_paths"} {
		t.Run(family, func(t *testing.T) { checkDefaultWriteFamily(t, family) })
	}
}

func checkDefaultWriteFamily(t *testing.T, family string) {
	base := filepath.Join("testdata", "conformance", family)
	scratch := `{"edition":"Developer"}`
	if family == "partner_edits" || family == "partner_clears" {
		definition, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
		if err != nil {
			t.Fatal(err)
		}
		scratch = string(definition)
	}
	cases := readNativeTSV(t, filepath.Join(base, "cases.tsv"))
	native := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	if len(native) == 0 || len(cases) == 0 {
		t.Fatalf("empty capture %s", family)
	}
	var gaps []map[string]string
	path := filepath.Join(base, "gaps.tsv")
	if _, err := os.Stat(path); err == nil {
		gaps = readNativeTSV(t, path)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			for _, c := range cases {
				name := c["file"]
				source := name
				if c["route"] == "istest" {
					source += ".cls"
				}
				body, err := os.ReadFile(filepath.Join(base, source))
				if err != nil {
					t.Fatal(err)
				}
				versions := strings.Fields(c["api"])
				if c["api"] == "-" {
					versions = []string{"50.0", "62.0", "67.0", "68.0"}
				}
				for _, api := range versions {
					t.Run(c["id"]+"/"+api, func(t *testing.T) {
						checkDefaultWriteCase(t, api, c, native, gaps, string(body), scratch)
					})
				}
			}
		})
	}
}

// Run partner operations on the same Communities project as the
// activation controls. Include the original saved class as a dependency.
func partnerWriteIndex(t *testing.T, api, scratch string, classes map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	dst := filepath.Join(root, "force-app/main/default")
	copyTree(t, filepath.Join(partnerAccountActivationFamily, "project"), dst, api)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratch)
	for name, body := range classes {
		file := filepath.Join(dst, "classes", name+".cls")
		writeFile(t, file, body)
		copyTree(t, filepath.Join(partnerAccountActivationFamily, "project/classes/PartnerAccountActivationTest.cls-meta.xml"), file+"-meta.xml", api)
	}
	index := loadTestIndex(t, root)
	org := orgFromIndexLazy(index)
	if !org.HasFeature("Communities") {
		t.Fatal("missing Communities feature")
	}
	return index
}

func checkDefaultWriteCase(t *testing.T, api string, c map[string]string, native, gaps []map[string]string, body, scratch string) {
	name := c["file"]
	want := map[string]string{}
	for _, row := range native {
		if row["class"] == c["id"] && row["api"] == api {
			want[row["method"]] = row["outcome"]
		}
	}
	if len(want) == 0 {
		t.Fatal("missing native row")
	}
	local := map[string]string{}
	for _, row := range gaps {
		if row["class"] == c["id"] && row["api"] == api {
			local[row["method"]] = row["glade"]
		}
	}
	classes := map[string]string{}
	if c["route"] == "istest" {
		classes[name] = body
	}
	var index typesys.Index
	if strings.Contains(scratch, `"Communities"`) {
		index = partnerWriteIndex(t, api, scratch, classes)
	} else {
		index = nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{scratchDefinition: scratch})
	}
	check := func(method, got string) {
		expected, ok := want[method]
		pinned, gap := local[method]
		switch {
		case !ok:
			t.Errorf("unexpected method %s", method)
		case gap && got == expected:
			t.Errorf("%s matches Salesforce, remove the gap", method)
		case gap && got != pinned:
			t.Errorf("%s got %q want %q (native %q)", method, got, pinned, expected)
		case !gap && got != expected:
			t.Errorf("%s got %q want %q", method, got, expected)
		}
		delete(want, method)
		delete(local, method)
	}
	if c["route"] == "anonymous" {
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		org := orgFromIndexLazy(index)
		machine := vm.New(nil)
		machine.SetOrg(&org)
		_, err = machine.Execute(program)
		var observation *vm.RuntimeError
		if !errors.As(err, &observation) || flowRefsExceptionType(observation.Type) != "System.AssertException" {
			t.Fatalf("anonymous probe did not report: %v", err)
		}
		check("anonymous", "System.AssertException: "+observation.ExceptionMessage())
	} else {
		run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
		for _, suite := range run.Suites {
			for _, result := range suite.Cases {
				got := "Pass"
				if p := result.Problem; p != nil {
					if strings.HasSuffix(p.Type, "AssertException") {
						got = strings.TrimPrefix(p.Message, "Assertion Failed: ")
					} else {
						got = "Fail System." + strings.TrimPrefix(p.Type, "System.") + ": " + p.Message
					}
				}
				// Only the temporary project root changes between runs.
				if strings.HasPrefix(got, "Fail System.CompileError: ") {
					dir := filepath.Join(index.Project.Root, "force-app/main/default/classes") + string(os.PathSeparator)
					got = strings.ReplaceAll(got, dir, "")
					got = strings.ReplaceAll(got, "\n", `\n`)
				}
				check(result.MethodName, got)
			}
		}
	}
	if len(want) > 0 {
		t.Errorf("uncompared methods %v", want)
	}
	if len(local) > 0 {
		t.Errorf("uncompared gaps %v", local)
	}
}
