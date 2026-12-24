package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A static variable of a superclass does not hide a type of its name from the
// subclass, except for a method call in instance code. gaps.tsv would list calls
// that Salesforce refuses and Glade accepts. Whether Glade gives the right value
// at run time is not checked here.
//
// NATIVE inherited static names a type ../apextest/testdata/conformance/inherited-static-names-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestInheritedStaticDoesNotHideTypeNative(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "inherited-static-names-type")
	read := func(name string) string {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(raw))
	}
	var cases []struct {
		ID, Source string
		Helper     bool
	}
	if err := json.Unmarshal([]byte(read("cases.json")), &cases); err != nil {
		t.Fatal(err)
	}
	files, names := map[string]string{}, map[string]string{}
	for _, c := range cases {
		name := c.ID
		if !c.Helper {
			name = "Fwn" + c.ID
			names[c.ID] = name + ".cls"
		}
		files[name+".cls"] = c.Source
	}
	gaps := map[string]bool{}
	for _, line := range strings.Split(read("gaps.tsv"), "\n")[1:] {
		id, _, _ := strings.Cut(line, "\t")
		gaps[id] = true
	}
	rows := strings.Split(read("org.tsv"), "\n")[1:]
	if len(rows) != 4*len(names) {
		t.Fatalf("got %d native rows, want 4 for each of %d cases", len(rows), len(names))
	}
	refused := map[string]map[string]string{}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		id, api, accepted := row[0], row[1], row[3] == "True"
		if refused[api] == nil {
			refused[api] = map[string]string{}
			for _, d := range analyzeDeclarationProjectWithAPIVersion(t, files, api).Diagnostics {
				refused[api][filepath.Base(d.File)] = d.Message
			}
		}
		message, found := refused[api][names[id]]
		switch {
		case accepted && found:
			t.Errorf("%s %s: Salesforce accepts the class; Glade reports %q", id, api, message)
		case !accepted && found == gaps[id]:
			t.Errorf("%s %s: native %q; Glade refuses: %v; declared gap: %v", id, api, row[5], found, gaps[id])
		}
	}
}
