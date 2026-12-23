package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Only a definition whose own capture lacks the portal fields gets the marker.
func TestPortalFieldsAbsentOnlyInCapturedDefinitions(t *testing.T) {
	marked := func(t *testing.T, definition, config string) bool {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}]}`)
		if definition != "" {
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
		}
		if config != "" {
			writeFile(t, filepath.Join(root, "glade.yml"), config)
		}
		return slices.Contains(StandardFieldPolicyFeatures(Project{Root: root}), DeveloperWithoutPortalFieldsShape)
	}
	shapes := filepath.Join("..", "apextest", "testdata", "conformance", "developer_portal_fields_by_shape", "shapes")
	present := []string{"all-features-networks", "commerce-networks", "communities-networks", "enterprise"}
	entries, err := os.ReadDir(shapes)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(shapes, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		name := entry.Name()[:len(entry.Name())-len(".json")]
		if got, want := marked(t, string(data), ""), !slices.Contains(present, name); got != want {
			t.Errorf("%s: marker %v, want %v", name, got, want)
		}
	}
	for name, tc := range map[string][2]string{
		"no definition":        {"", ""},
		"glade.yml features":   {`{"edition":"Developer","features":["Communities"]}`, "org:\n  features: [Communities]\n"},
		"another feature":      {`{"edition":"Developer","features":["Communities","MultiCurrency"]}`, ""},
		"another setting":      {`{"edition":"Developer","features":["Communities"],"settings":{"chatterSettings":{"enableChatter":true}}}`, ""},
		"another key":          {`{"edition":"Developer","features":["Communities"],"country":"CA"}`, ""},
		"another edition":      {`{"edition":"Partner Developer","features":["Communities"]}`, ""},
		"feature with no rows": {`{"edition":"Developer","features":["Sites"]}`, ""},
	} {
		if marked(t, tc[0], tc[1]) {
			t.Errorf("%s: an uncaptured shape has the marker", name)
		}
	}
}
