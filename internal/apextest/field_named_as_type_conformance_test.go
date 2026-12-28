package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// A field with the name of a type hides the type, so `Stage stage = Stage.OPEN;`
// does not compile, and neither does Stage.OPEN in a method or a call of a static
// method of the type. A type name, a longer name and a local variable in its own
// initializer are allowed. gaps.tsv lists the answers that still differ. A gap
// fails the test when Glade's answer changes, so that it leaves the list.
//
// NATIVE a field with the name of a type testdata/conformance/field-named-as-type/org.tsv
func TestFieldNamedAsTypeNativeConformance(t *testing.T) {
	checkSavedClasses(t, "field-named-as-type", "Fwd", 1155, 5)
}

// Any variable in scope hides a type of its name, and the names behind it are
// members of the type of the variable: parameters and locals, inherited fields,
// static fields of an enclosing class, and a static field beside a nested type.
//
// NATIVE a variable with the name of a type testdata/conformance/variable-over-type/org.tsv
func TestVariableOverTypeNativeConformance(t *testing.T) {
	checkSavedClasses(t, "variable-over-type", "Fwn", 916, 4)
}

// NATIVE inherited static names testdata/conformance/inherited-static-names-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestInheritedStaticTypeNativeConformance(t *testing.T) {
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			checkSavedClasses(t, "inherited-static-names-type", "Fwn", 228, 4)
		})
	}
}

// Static variables get their values in the order of their declarations, among
// the static blocks. Before that a variable is null, except a static final
// String with a string literal. Static code that throws does not run again. A
// superclass runs its static code at its own first use.
//
// NATIVE static initializer order testdata/conformance/static-initializer-order/org.tsv
func TestStaticInitializerOrderNativeConformance(t *testing.T) {
	checkSavedClasses(t, "static-initializer-order", "Fos", 572, 4)
}

// checkSavedClasses saves every class of cases.json at every API of org.tsv. It
// compares the first error of a refused class, and the value of out() of an
// accepted one.
func checkSavedClasses(t *testing.T, folder, prefix string, wantRows, wantAPIs int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", folder)
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Source string
		Helper     bool // a class other cases use; it has no rows
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	table := func(name string) [][]string {
		text, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var rows [][]string
		for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n")[1:] {
			rows = append(rows, strings.Split(line, "\t"))
		}
		return rows
	}
	native := map[string]map[string][]string{}
	rows := table("org.tsv")
	for _, row := range rows {
		if native[row[1]] == nil {
			native[row[1]] = map[string][]string{}
		}
		native[row[1]][row[0]] = row
	}
	if len(rows) != wantRows || len(native) != wantAPIs {
		t.Fatalf("got %d native rows at %d API versions, want %d at %d", len(rows), len(native), wantRows, wantAPIs)
	}
	gaps := map[string]string{}
	var declaredGaps [][]string
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		declaredGaps = table("gaps.tsv")
	}
	for _, row := range declaredGaps {
		gaps[row[0]] = row[1]
		if native["68.0"][row[0]] == nil {
			t.Errorf("gap %s has no native row", row[0])
		}
	}
	for api, want := range native {
		t.Run(api, func(t *testing.T) {
			accepted, rejected := t.TempDir(), t.TempDir()
			save := func(root, name, source string) {
				if strings.HasPrefix(source, "trigger ") {
					trigger := filepath.Join(root, "force-app", "main", "default", "triggers", name+".trigger")
					writeFile(t, trigger, source)
					writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
					return
				}
				class := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeFile(t, class, source)
				writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			for _, root := range []string{accepted, rejected} {
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			}
			for _, c := range cases {
				if c.Helper {
					save(accepted, c.ID, c.Source)
					save(rejected, c.ID, c.Source)
					continue
				}
				row := want[c.ID]
				if row == nil {
					t.Fatalf("%s: no native row", c.ID)
				}
				if row[3] == "false" {
					save(rejected, prefix+c.ID, c.Source)
					continue
				}
				save(accepted, prefix+c.ID, c.Source)
				save(accepted, "Run"+c.ID, "@IsTest private class Run"+c.ID+" { @IsTest static void run() { System.assertEquals('"+strings.ReplaceAll(row[5], "'", `\'`)+"', '' + "+prefix+c.ID+".out()); } }")
			}
			firstError := func(root string) map[string]string {
				got := map[string]string{}
				for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if id := strings.TrimPrefix(strings.TrimSuffix(filepath.Base(d.File), ".cls"), prefix); got[id] == "" {
						got[id] = d.Message
						if d.NativeMessage != "" {
							got[id] = d.NativeMessage
						}
					}
				}
				return got
			}
			refused, broken := firstError(rejected), firstError(accepted)
			ran := map[string]string{}
			for _, suite := range Run(loadTestIndex(t, accepted), Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					id := strings.TrimPrefix(c.ClassName, "Run")
					ran[id] = "Pass"
					if c.Problem != nil {
						ran[id] = c.Problem.Message
					}
				}
			}
			for id, row := range want {
				message, got := strings.TrimPrefix(row[5], prefix+id+": "), refused[id]
				if got == "" {
					got = "accepted"
				}
				if row[3] != "false" {
					message, got = "Pass", ran[id]
					if strings.EqualFold(row[4], "false") {
						// The class compiles and out() throws.
						_, message, _ = strings.Cut(row[5], ": ")
					}
					if broken[id] != "" {
						got = broken[id]
					}
				}
				gap, declared := gaps[id]
				switch {
				case declared && got == message:
					t.Errorf("%s: Glade now matches the native answer %q; remove it from gaps.tsv", id, message)
				case declared && got != gap:
					t.Errorf("%s: gaps.tsv says %q; Glade reports %q", id, gap, got)
				case !declared && got != message:
					t.Errorf("%s: native %q; Glade %q", id, row[5], got)
				}
			}
		})
	}
}
