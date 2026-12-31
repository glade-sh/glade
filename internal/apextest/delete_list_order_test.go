package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Which records of a list a delete takes, and which it refuses, where no captured
// row says it. The answers are those of v0.5.4, which went row by row. Apex saved
// before API 50 keeps all of them. At 62.0 the table leaves out the lists with a
// parent behind its children in one part of the list: a flow that looks for the
// children refuses it (flow_delete_parent_and_children/org.tsv fn_*). The others
// are a parent first, two parents, a list in parts of 200 (captured since then for an
// untyped list, delete_untyped_list/org.tsv untyped_many_*), a record twice, another
// object in between, and a restricting lookup.
//
// The name of a method is the object, the list, its size, some or all, and the type
// of the list. The class explains the letters. Limits have captured rows of their
// own (flow_refused_delete, flow_batch_visits).
func TestDeleteListKeepsItsAnswers(t *testing.T) {
	const dir = "testdata/delete_list_order"
	data, err := os.ReadFile(filepath.Join(dir, "v0.5.4.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]string{}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.Split(line, "\t")
		if len(row) != 3 {
			t.Fatalf("line %d has %d cells", i+1, len(row))
		}
		if i == 0 {
			continue
		}
		if want[row[1]] == nil {
			want[row[1]] = map[string]string{}
		}
		want[row[1]][row[0]] = row[2]
	}
	for _, api := range []string{"49.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/DeleteListTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			seen := 0
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
				for _, c := range suite.Cases {
					answer, asked := want[api][c.MethodName]
					if !asked {
						continue
					}
					seen++
					got := "no answer"
					if c.Problem != nil {
						got = strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: ")
					}
					if got != answer {
						t.Errorf("%s\n   now %s\nv0.5.4 %s", c.MethodName, got, answer)
					}
				}
			}
			if seen != len(want[api]) || seen < 90 {
				t.Errorf("%d of %d lists answered", seen, len(want[api]))
			}
		})
	}
}
