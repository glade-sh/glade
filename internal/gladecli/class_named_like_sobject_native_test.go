package gladecli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A class that shares its name with an SObject is meant by a name that the code
// writes. A relationship, a child relationship and a query row lead to the
// SObject. Glade does not decide the members of the SObject there (SnBad), and
// accepts a standard field on a variable of the class (SnMiss 5:15).
//
// NATIVE class_named_like_sobject internal/apextest/testdata/conformance/class_named_like_sobject/deploy.tsv deploy 50.0, 62.0, 68.0
//
// sameNameOpen has the statements that v0.4.3 already judged by the members of
// the class (methods of a String member, assignments, arguments, a plain
// c.Account.Name with a private Name), three assignments and a private setter
// of the class that Glade accepts, and the column of two writes to final fields.
func TestClassNamedLikeSObjectNativeRows(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/class_named_like_sobject"
	data, err := os.ReadFile(filepath.Join(fixture, "deploy.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	sameNameOpen := map[string]bool{"SnMiss.cls:5": true, "SfMiss.cls:3": true, "SfMiss.cls:4": true, "SfMiss.cls:5": true, "SfWrite.cls:5": true, "SpRead.cls:3": true, "SpWrite.cls:4": true, "SpWrite.cls:5": true,
		"SrArg.cls:3": true, "SrArg.cls:4": true, "SrBadClass.cls:3": true, "SrBadClass.cls:4": true, "SrBadClass.cls:5": true, "SrCall.cls:3": true, "SrCall.cls:4": true, "SrCall.cls:5": true,
		"SrChild.cls:6": true, "SrTypes.cls:3": true, "SrTypes.cls:4": true, "SrTypes.cls:5": true, "SrTypes.cls:6": true, "SrTypes.cls:7": true}
	open := func(row deployedComponentRow) bool {
		line, _, _ := strings.Cut(row.position, ":")
		return row.file == "SnBad.cls" || sameNameOpen[row.file+":"+line]
	}
	for _, bundle := range []string{"top-level", "inner", "members", "private-members", "final-members"} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(bundle+"/"+api, func(t *testing.T) {
				native, rows := make(map[deployedComponentRow]int), 0
				for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
					cells := strings.Split(line, "\t")
					if len(cells) != 8 {
						t.Fatalf("a row has %d cells: %s", len(cells), line)
					}
					row := deployedComponentRow{cells[4], cells[5] + ":" + cells[6], cells[7]}
					if cells[0] == bundle && cells[1] == api {
						rows++
						if !open(row) {
							native[row]++
						}
					}
				}
				if rows == 0 {
					t.Fatal("no native rows")
				}
				root := writePlainDeveloperProject(t, api)
				copyDeployedSources(t, filepath.Join(fixture, bundle), root, "__API__", api)
				glade := deployedComponentRows(t, root)
				for row := range glade {
					if open(row) {
						delete(glade, row)
					}
				}
				compareDeployedComponents(t, native, glade)
			})
		}
	}
}
