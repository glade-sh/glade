package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestContentDocumentPrivacyNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/content_child/file_privacy"
	const insertViewer = "// @INSERT_VIEWER@"
	viewer := readFixtureFile(t, filepath.Join(fixture, "viewer.apex"))
	seed := readFixtureFile(t, filepath.Join(fixture, "seed.apex"))
	query := readFixtureFile(t, filepath.Join(fixture, "query.apex"))
	table := strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(fixture, "org.tsv"))), "\n")
	if table[0] != "api\troute\toutcome" || len(table) < 2 {
		t.Fatal("invalid file privacy oracle")
	}

	// The Developer scratch org used public read/write sharing for Account.
	metadata := map[string]string{"objects/Account/Account.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>ReadWrite</sharingModel></CustomObject>`}
	for _, line := range table[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 3 {
			t.Fatalf("invalid file privacy row %q", line)
		}
		api, route, want := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			var observations []string
			switch route {
			case "istest":
				body := strings.ReplaceAll(viewer, insertViewer, "System.runAs(new User(Id=UserInfo.getUserId())) { insert viewer; }")
				body += seed + "\nId parentId = parent.Id;\nSystem.runAs(viewer) {\n" + query + "\n}"
				observations = attachmentViewsObservations(t, api, route, body, metadata)
			case "anonymous":
				index := contentChildIndex(t, api, metadata, nil)
				org := capturedFixtureOrg(t, index, api)
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true}).newMachine()
				run := func(body string) []string {
					t.Helper()
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					return result.Debug
				}
				run(strings.ReplaceAll(viewer, insertViewer, "insert viewer;"))
				var reader storage.Record
				for _, user := range machine.Org.Objects["User"].Records {
					if alias, _ := user.GetField("Alias"); alias.String == "g5view" {
						reader = user
						break
					}
				}
				if reader.ID == "" {
					t.Fatal("missing probe reader")
				}
				run(fmt.Sprintf("Id viewerId = '%s';\n", reader.ID) + seed)
				var parentID storage.ID
				var files []string
				for _, account := range machine.Org.Objects["Account"].Records {
					if name, _ := account.GetField("Name"); name.String == "G5PrivacyParent" {
						parentID = account.ID
						break
					}
				}
				for _, document := range machine.Org.Objects["ContentDocument"].Records {
					if title, _ := document.GetField("Title"); strings.HasPrefix(title.String, "G5Privacy") {
						files = append(files, fmt.Sprintf("'%s'", document.ID))
					}
				}
				if parentID == "" || len(files) != 3 {
					t.Fatalf("missing probe records: parent=%t, files=%d", parentID != "", len(files))
				}
				machine.SetCurrentUser(reader)
				observations = run(fmt.Sprintf("Id parentId = '%s';\nSet<Id> documentIds = new Set<Id>{%s};\n",
					parentID, strings.Join(files, ",")) + query)
			default:
				t.Fatalf("unknown file privacy route %q", route)
			}
			if got := strings.Join(observations, "; "); got != want {
				t.Fatalf("Glade %q; native %q", got, want)
			}
		})
	}
}
