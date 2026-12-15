package gladecli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContentVersionPublishLocationNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/content_version_publish_location"
	cases := readSemaNativeTSV(t, dir, "cases.tsv")
	native := readSemaNativeTSV(t, dir, "org.tsv")
	type capture struct{ id, api, route string }
	sources := make(map[capture]string)
	for _, row := range cases[1:] {
		sources[capture{row[0], row[1], row[2]}] = row[3]
	}
	if len(sources) != 36 {
		t.Fatalf("incomplete original case table: %d cases", len(sources))
	}
	// The additional captures run the same publish.apex body with each mode.
	// Expected outcomes for both routes come from their own native TSV rows.
	for major := 50; major <= 68; major++ {
		if major == 62 || major == 67 || major == 68 {
			continue
		}
		for _, id := range []string{"private", "publish", "version", "version-location", "version-other", "version-null"} {
			for _, route := range []string{"anonymous", "istest"} {
				sources[capture{id, fmt.Sprintf("%d.0", major), route}] = "publish.apex"
			}
		}
	}
	if len(native)-1 != len(sources) {
		t.Fatalf("incomplete capture: %d cases, %d observations", len(sources), len(native)-1)
	}
	for _, row := range native[1:] {
		key := capture{row[0], row[1], row[2]}
		source, ok := sources[key]
		if !ok {
			t.Fatalf("unexpected or duplicate native row: %+v", key)
		}
		delete(sources, key)
		t.Run(key.api+"/"+key.route+"/"+key.id, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(dir, source))
			if err != nil {
				t.Fatal(err)
			}
			probe := fmt.Sprintf("String mode = '%s';\n%s\nSystem.assertEquals('%s', observation);",
				key.id, body, strings.Join(row[3:], "|"))
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, key.api))
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
			switch key.route {
			case "anonymous":
				if err := runExec(t.Context(), []string{"--project", root, probe}, io.Discard); err != nil {
					t.Fatal(err)
				}
			case "istest":
				const class = "ContentPublishProbe"
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeTestFile(t, path, "@IsTest private class "+class+" { @IsTest static void publish() {\n"+probe+"\n} }")
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+key.api+"</apiVersion><status>Active</status></ApexClass>")
				runDocumentedPassingTest(t, []string{"test", "--project", root, "--class", class, "--method", "publish", "--json", "--no-cache", "--no-serve", "--no-progress"})
			default:
				t.Fatalf("unknown route %q", key.route)
			}
		})
	}
}
