package gladecli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE record-type-parent-missing internal/apextest/testdata/conformance/record_type_parent_object/org.tsv:2,19,20 metadata-deploy 50.0,67.0,68.0
// NATIVE record-type-parent-present internal/apextest/testdata/conformance/record_type_parent_object/org.tsv:21,38,39 metadata-deploy 50.0,67.0,68.0
// The project loaders behind glade db, exec (anonymous Apex), serve and the
// debugger reject the missing parent and accept the present one.
func TestRecordTypeParentObjectProjectLoaders(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	body, err := os.ReadFile("../apextest/testdata/conformance/record_type_parent_object/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	for _, line := range []int{2, 19, 20, 21, 38, 39} {
		row := strings.Split(lines[line-1], "\t")
		if len(row) != 9 {
			t.Fatalf("org.tsv:%d: %q", line, lines[line-1])
		}
		api, status, component, want := row[0], row[3], row[5], row[8]
		object, developer, _ := strings.Cut(component, ".")
		t.Run(fmt.Sprintf("org.tsv:%d/%s/%s", line, object, api), func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"parent probe","edition":"Developer"}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/ParentProbe.cls"), "public class ParentProbe { public static Integer one() { return 1; } }\n")
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/ParentProbe.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>
`)
			recordType := `<?xml version="1.0" encoding="UTF-8"?>
<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + developer + `</fullName><active>true</active><label>` + developer + `</label></RecordType>
`
			// Bind a database while the project loads, as a user would
			// before adding the record type.
			dbPath := filepath.Join(t.TempDir(), "bound.sqlite")
			store, _, err := openDBStore(io.Discard, dbPath, root)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", object, "recordTypes", developer+".recordType-meta.xml"), recordType)

			check := func(route string, err error) {
				t.Helper()
				switch status {
				case "Failed":
					if err == nil || err.Error() != want {
						t.Errorf("%s: record type validation = %v, want %q", route, err, want)
					}
				case "Succeeded":
					if err != nil {
						t.Errorf("%s: unexpected error: %v", route, err)
					}
				default:
					t.Fatalf("unexpected status %q", status)
				}
			}
			_, _, _, err = loadDBProject(root, true, nil)
			check("database", err)
			load := loadExecProject(root, true)
			if load.err != nil {
				t.Fatal(load.err)
			}
			check("exec", load.orgErr)
			_, _, _, err = loadDAPStartupState(root)
			check("DAP", err)
			if status == "Failed" {
				check("server", runServer(t.Context(), []string{"--project", root, "--addr", "invalid"}, io.Discard, io.Discard))
				t.Chdir(root)
				check("server in project", runServer(t.Context(), []string{"--addr", "invalid"}, io.Discard, io.Discard))
				store, _, err = openDBStore(io.Discard, dbPath, ".")
				if store != nil {
					_ = store.Close()
				}
				check("bound database", err)
				t.Chdir(t.TempDir())
			}
		})
	}
}
