package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var seededRecords = regexp.MustCompile(`\b(insert|update) (new List<Pa|new Pa|new Task|a;)`)

var recordIDInText = regexp.MustCompile(`\b[a-zA-Z0-9]{15}(?:[A-Z0-5]{3})?\b`)

// A parent that sharing hides from the reader, in every place where a query
// reads it, and the UserRecordAccess fields on pages.
//
// NATIVE hidden-parent hidden_parent_access/org.tsv istest 50.0,62.0,67.0,68.0
func TestHiddenParentMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "hidden_parent_access")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	if len(native) != 4 {
		t.Fatalf("rows of %d versions", len(native))
	}
	for api, rows := range native {
		t.Run(api, func(t *testing.T) {
			result := Run(loadTestIndex(t, hiddenParentProject(t, root, api, "PaProbe__V__")), Options{NoDiskCache: true, Parallelism: 1})
			compared := 0
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					want, ok := rows[test.MethodName]
					if !ok || test.Problem == nil {
						t.Errorf("%s: row %t, problem %v", test.MethodName, ok, test.Problem)
						continue
					}
					compared++
					if !strings.Contains(test.Problem.Message, "PA ") {
						t.Errorf("%s: %s", test.MethodName, test.Problem.Message)
						continue
					}
					got := hiddenParentAnswers(recordIDInText.ReplaceAllString(test.Problem.Message, "ID"))
					expected := hiddenParentAnswers(want)
					for i := range max(len(got), len(expected)) {
						var g, w string
						if i < len(got) {
							g = got[i]
						}
						if i < len(expected) {
							w = expected[i]
						}
						if g != w {
							t.Errorf("%s: %q, want %q", test.MethodName, g, w)
						}
					}
				}
			}
			if compared != len(rows) {
				t.Errorf("compared %d methods of %d", compared, len(rows))
			}
		})
	}
}

func hiddenParentAnswers(outcome string) []string {
	_, text, _ := strings.Cut(outcome, "PA ")
	var answers []string
	for _, group := range strings.Split(text, " | ") {
		for _, answer := range strings.Split(group, "; ") {
			if !strings.HasPrefix(answer, "default f=") && !strings.HasPrefix(answer, "USER_MODE f=") {
				answers = append(answers, answer)
			}
		}
	}
	return answers
}

// Who can read on in a query locator or cursor of another user.
//
// NATIVE other-user-fetch hidden_parent_access/fetch.tsv istest 50.0-68.0
func TestHandleOfAnotherUserMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "hidden_parent_access")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "fetch.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	for api, rows := range native {
		t.Run(api, func(t *testing.T) {
			result := Run(loadTestIndex(t, hiddenParentProject(t, root, api, "PaFetch__V__")), Options{NoDiskCache: true, Parallelism: 1})
			compared := 0
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					compared++
					message := ""
					if test.Problem != nil {
						message = strings.TrimPrefix(test.Problem.Message, "Assertion Failed: ")
					}
					if message != rows[test.MethodName] {
						t.Errorf("%s: %s, want %s", test.MethodName, message, rows[test.MethodName])
					}
				}
			}
			if compared != len(rows) || compared == 0 {
				t.Errorf("compared %d methods of %d", compared, len(rows))
			}
		})
	}
}

// hiddenParentProject is the captured project with one probe at one version.
func hiddenParentProject(t *testing.T, root, api, class string) string {
	t.Helper()
	version, _, _ := strings.Cut(api, ".")
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	for _, path := range []string{"objects/Account/Account.object-meta.xml", "objects/Contact/Contact.object-meta.xml", "objects/Case/Case.object-meta.xml", "objects/Opportunity/Opportunity.object-meta.xml", "objects/PaV__c/PaV__c.object-meta.xml", "objects/PaK__c/PaK__c.object-meta.xml", "permissionsets/PaUse.permissionset-meta.xml", "classes/" + class + ".cls", "classes/" + class + ".cls-meta.xml"} {
		body := strings.NewReplacer("__V__", version, "__API__", api).Replace(readTestFile(t, filepath.Join(root, "project", "force-app", "main", "default", path)))
		if version >= "67" {
			// The test user of the capture had the permission set (RUN-FACTS.txt).
			body = seededRecords.ReplaceAllString(body, "$1 as system $2")
		}
		writeFile(t, filepath.Join(project, "force-app", "main", "default", strings.ReplaceAll(path, "__V__", version)), body)
	}
	return project
}
