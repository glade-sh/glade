package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// LIKE on a picklist compares the label of the value: of an active and of an
// inactive entry, of the field itself, through a parent, on a standard field
// and in a search. = and IN compare the value.
//
// NATIVE picklist-like picklist_like/org.tsv istest 50.0,62.0,67.0,68.0
func TestLikeOnAPicklistMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "picklist_like")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	for api, rows := range native {
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			copyTreeWith(t, filepath.Join(root, "project", "force-app"), filepath.Join(project, "force-app"), "__API__", api)
			result := Run(loadTestIndex(t, project), Options{NoDiskCache: true, Parallelism: 1})
			compared := 0
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					message := ""
					if test.Problem != nil {
						message = test.Problem.Message
					}
					got := picklistLikeAnswers(message)
					for name, want := range picklistLikeAnswers(rows[test.MethodName]) {
						if picklistLikeNotCompared(api, name, want) {
							continue
						}
						compared++
						if got[name] != want {
							t.Errorf("%s %s = %q, want %q", test.MethodName, name, got[name], want)
						}
					}
				}
			}
			if compared < 60 {
				t.Errorf("compared %d answers", compared)
			}
		})
	}
}

// picklistLikeNotCompared names what Glade still answers differently
// (KNOWN-ISSUES): < and > compare the value, not the label; a list of texts in
// the query after LIKE is accepted; a multi-select picklist accepts operators
// that Salesforce refuses; and at 50.0 a descending sort has null first.
func picklistLikeNotCompared(api, name, want string) bool {
	return strings.HasPrefix(name, "<") || strings.HasPrefix(name, ">") || name == "LIKE (two texts)" ||
		strings.HasSuffix(want, "invalid operator on multipicklist field") ||
		name == "ORDER BY DESC" && api == "50.0"
}

// picklistLikeAnswers holds the records found by condition, in any order.
func picklistLikeAnswers(outcome string) map[string]string {
	_, text, _ := strings.Cut(outcome, "OBS ")
	answers := map[string]string{}
	for _, part := range strings.Split(text, " ; ") {
		name, found, ok := strings.Cut(part, ": ")
		if !ok {
			continue
		}
		if !strings.HasPrefix(name, "ORDER BY") {
			names := strings.Split(found, ", ")
			slices.Sort(names)
			found = strings.Join(names, ", ")
		}
		answers[name] = found
	}
	return answers
}

func copyTreeWith(t *testing.T, src, dst, token, value string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(src, "main", "default", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	fields, err := filepath.Glob(filepath.Join(src, "main", "default", "objects", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	deep, err := filepath.Glob(filepath.Join(src, "main", "default", "objects", "*", "fields", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range slices.Concat(files, fields, deep) {
		if !strings.HasSuffix(path, ".xml") && !strings.HasSuffix(path, ".cls") {
			continue
		}
		name, err := filepath.Rel(src, path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dst, name), strings.ReplaceAll(readTestFile(t, path), token, value))
	}
}
