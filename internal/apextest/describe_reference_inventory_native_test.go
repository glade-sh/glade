package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// NATIVE describe_reference_inventory/org.tsv. Check which fields contribute
// to the counts in describe_reference_targets, including objects with none.
func TestDescribeReferenceInventoryNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/describe_reference_inventory"
	source, err := os.ReadFile(filepath.Join(dir, "ReferenceInventory.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readObservationTable(t, filepath.Join(dir, "org.tsv"))
	gaps := readObservationTable(t, filepath.Join(dir, "gaps.tsv"))
	expanded := map[string]string{"C": "CreatedById", "L": "LastModifiedById", "O": "OwnerId", "T": "RecordTypeId", "P": "ParentId", "R": "RelatedRecordId", "N": "CommentCount"}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/ReferenceInventory.cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
			got := map[string]string{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil {
						t.Fatalf("missing observation for %s", result.MethodName)
					}
					_, text, ok := strings.Cut(result.Problem.Message, "REFS|")
					if !ok || !strings.HasSuffix(text, "|END") {
						t.Fatalf("%s: %s", result.MethodName, result.Problem.Message)
					}
					for _, item := range strings.Split(strings.TrimSuffix(text, "|END"), "|")[1:] {
						name, values, ok := strings.Cut(item, ":")
						if !ok || got[strings.ToLower(name)] != "" {
							t.Fatalf("unexpected row %q", item)
						}
						if values == "" {
							values = "-"
						}
						fields := strings.Split(values, ",")
						for i, f := range fields {
							if v := expanded[f]; v != "" {
								fields[i] = v
							}
						}
						slices.Sort(fields)
						got[strings.ToLower(name)] = name + ":" + strings.Join(fields, ",")
					}
				}
			}
			differences := make(map[string]string)
			for _, gap := range gaps {
				if slices.Contains(strings.Fields(gap[0]), api) {
					differences[gap[1]] = gap[2]
				}
			}
			for _, row := range rows {
				if !slices.Contains(strings.Fields(row[0]), api) {
					continue
				}
				key := strings.ToLower(row[1])
				observed, present := got[key]
				if !present {
					t.Errorf("missing object %s %s", api, row[1])
					continue
				}
				if observed == row[1]+":"+row[2] {
					observed = ""
				}
				if observed != differences[row[1]] {
					t.Errorf("DIFF\t%s\t%s\t%s", api, row[1], observed)
				}
				delete(differences, row[1])
				delete(got, key)
			}
			for name := range differences {
				t.Errorf("no native row for %s %s", api, name)
			}
			for name, fields := range got {
				t.Errorf("unexpected %s %s: %s", api, name, fields)
			}
		})
	}
}
