package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestConversationParentInputsNative(t *testing.T) {
	const fixture = "testdata/conformance/conversation_parent_inputs"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	seedRows, err := readTSV(filepath.Join(fixture, "attachment-seed.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(seedRows) != 20 {
		t.Fatalf("found %d attachment seed rows, want 19", len(seedRows)-1)
	}
	source := readFixtureFile(t, filepath.Join(fixture, "BuilderInputs.cls"))
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			var expected []string
			required := map[string][]string{}
			for _, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				object := strings.Join(row[1:5], "/")
				if _, exists := required[object]; !exists {
					expected = append(expected, object)
					required[object] = nil
				}
				if row[9] == "true" && row[11] == "false" && row[12] == "false" && row[13] == "false" {
					required[object] = append(required[object], row[6]+"="+row[7])
				}
			}
			for i, object := range expected {
				expected[i] = object + "/" + strings.Join(required[object], ",")
			}
			if len(expected) != 6 {
				t.Fatalf("native capture has %d objects", len(expected))
			}
			seed := seedRows[version-50+1]
			if seed[0] != api {
				t.Fatalf("expected source API %s, got %s", api, seed[0])
			}
			expected = append(expected, "SEED/"+seed[1])
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			class := filepath.Join(root, "force-app/main/default/classes/BuilderInputs.cls")
			writeFile(t, class, source)
			writeFile(t, class+"-meta.xml", gapClassMeta(api))
			var got []string
			result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"BuilderInputs"}, NoDiskCache: true, Parallelism: 1, debugSink: func(_, _ string, lines []string) { got = slices.Clone(lines) }})
			if result.Summary().Passed != 1 || !slices.Equal(got, expected) {
				t.Fatalf("saved field-map builder %+v\ngot %q\nnative %q", result.Summary(), got, expected)
			}
		})
	}
}
