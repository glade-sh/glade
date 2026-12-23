package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// A field with the name of a type hides the type, so `Stage stage = Stage.OPEN;`
// does not compile. A type name, a longer name and a local variable are allowed.
// gaps.tsv lists the refusals that Glade does not report yet, and one value that
// differs. A gap fails the test when Glade's answer changes, so that it leaves
// the list.
//
// NATIVE a field with the name of a type testdata/conformance/field-named-as-type/org.tsv
func TestFieldNamedAsTypeNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "field-named-as-type")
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
	if len(rows) != 1155 || len(native) != 5 {
		t.Fatalf("got %d native rows at %d API versions, want 1155 at 5", len(rows), len(native))
	}
	gaps := map[string]string{}
	for _, row := range table("gaps.tsv") {
		gaps[row[0]] = row[1]
		if native["68.0"][row[0]] == nil {
			t.Errorf("gap %s has no native row", row[0])
		}
	}
	for api, want := range native {
		t.Run(api, func(t *testing.T) {
			accepted, rejected := t.TempDir(), t.TempDir()
			save := func(root, name, source string) {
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
					save(rejected, "Fwd"+c.ID, c.Source)
					continue
				}
				save(accepted, "Fwd"+c.ID, c.Source)
				save(accepted, "Run"+c.ID, "@IsTest private class Run"+c.ID+" { @IsTest static void run() { System.assertEquals('"+row[5]+"', '' + Fwd"+c.ID+".out()); } }")
			}
			firstError := func(root string) map[string]string {
				got := map[string]string{}
				for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if id := strings.TrimPrefix(strings.TrimSuffix(filepath.Base(d.File), ".cls"), "Fwd"); got[id] == "" {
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
				message, got := strings.TrimPrefix(row[5], "Fwd"+id+": "), refused[id]
				if got == "" {
					got = "accepted"
				}
				if row[3] != "false" {
					message, got = "Pass", ran[id]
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
