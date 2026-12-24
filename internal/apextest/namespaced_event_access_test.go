package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE namespaced_event_access/org.tsv istest 50.0, 62.0, 67.0, 68.0: a
// platform event answers in a project with a namespace as in one without. Under
// a custom profile, Contract Manager, Marketing User and Standard User it needs a
// grant, by the plain or the prefixed name, to describe as accessible, to pass
// stripInaccessible and, from 67.0, to be published. unpackaged.tsv holds the
// same questions in an org without a namespace.
func TestNamespacedPlatformEventAccessMatchesNative(t *testing.T) {
	base := filepath.Join("testdata", "conformance", "namespaced_event_access")
	for file, namespace := range map[string]string{"org.tsv": "myns", "unpackaged.tsv": ""} {
		rows := readReleaseGateTSV(t, filepath.Join(base, file), "case,event,question,answer,apis")
		if len(rows) != 684 {
			t.Fatalf("%s: %d rows", file, len(rows))
		}
		t.Run(file, func(t *testing.T) {
			runConformanceAPIVersions(t, []string{"50.0", "62.0", "67.0", "68.0"}, func(t *testing.T, api string) {
				got := reportedEventAccess(t, namespacedEventProject(t, base, namespace, api))
				for _, row := range rows {
					if !strings.Contains(","+row[4]+",", ","+strings.TrimSuffix(api, ".0")+",") {
						continue
					}
					// Glade does not write the ObjectPermissions rows of a new event
					// for the administrator's profile, and keeps the name of a row as
					// the profile file writes it.
					if row[2] == "profileRows" && (strings.HasPrefix(row[0], "adm") || namespace != "" && strings.HasPrefix(row[0], "cust") && !strings.HasPrefix(row[0], "custb")) {
						continue
					}
					// Its describe maps list the plain name next to the prefixed one.
					if namespace != "" && (row[2] == "globalMap" || row[2] == "fieldMap") {
						continue
					}
					if answer := got[strings.Join(row[:3], "\t")]; answer != row[3] {
						t.Errorf("%s %s\nSalesforce %q\nGlade      %q", api, strings.Join(row[:3], " "), row[3], answer)
					}
				}
			})
		})
	}
}

func reportedEventAccess(t *testing.T, root string) map[string]string {
	t.Helper()
	got := map[string]string{}
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 2}).Suites {
		for _, result := range suite.Cases {
			if result.Problem == nil {
				t.Fatalf("%s reported nothing", result.MethodName)
			}
			_, lines, ok := strings.Cut(result.Problem.Message, "GPNEV\n")
			if !ok {
				t.Fatalf("%s: %s: %s", result.MethodName, result.Problem.Type, result.Problem.Message)
			}
			for _, line := range strings.Split(strings.TrimSuffix(lines, "\nEND"), "\n") {
				cells := strings.SplitN(line, "\t", 3)
				if len(cells) == 3 {
					got[result.MethodName+"\t"+cells[0]+"\t"+cells[1]] = strings.TrimRight(capturedUUID.ReplaceAllString(cells[2], "UUID"), " ")
				}
			}
		}
	}
	return got
}

// namespacedEventProject writes the captured project. Without a namespace its
// files name the events plainly.
func namespacedEventProject(t *testing.T, base, namespace, api string) string {
	t.Helper()
	root := t.TempDir()
	source := os.DirFS(base)
	if err := fs.WalkDir(source, "force-app", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		text := string(data)
		if namespace == "" {
			text = strings.ReplaceAll(text, "myns__", "")
		}
		writeFile(t, filepath.Join(root, path), text)
		if strings.HasSuffix(path, ".cls") {
			writeFile(t, filepath.Join(root, path+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"`+namespace+`","sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
	return root
}
