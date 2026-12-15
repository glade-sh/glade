package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native anonymous rows and named rows are in org_knowledge_availability.
func TestOrgKnowledgeAvailabilityProjectRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range []struct {
			name, shape string
			enabled     bool
		}{
			{"plain", `{"edition":"Developer"}`, false},
			{"feature-only", `{"edition":"Developer","features":["Knowledge"]}`, false},
			{"setting-only", `{"edition":"Developer","settings":{"knowledgeSettings":{"enableKnowledge":true}}}`, true},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.shape)
				body := fmt.Sprintf(`for (String n : 'Knowledge__ka,Knowledge__kav'.split(',')) { System.assertEquals(%t,Schema.getGlobalDescribe().containsKey(n),n); System.assertEquals(%t,Type.forName('Schema.'+n)!=null,n); Boolean ok=true; try { Database.countQuery('SELECT COUNT() FROM '+n); } catch(System.QueryException e) {ok=false;} System.assertEquals(%t,ok,n); } System.assert(Schema.getGlobalDescribe().containsKey('Account'));`, tc.enabled, tc.enabled, tc.enabled)
				runStandardFieldEvidenceRoutes(t, root, api, body)
			})
		}
	}
	runCapturedObjectSettingRows(t, "org_knowledge_availability", "setting_only", "setting-only")
}

func runCapturedObjectSettingRows(t *testing.T, family, phase, shape string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	probe, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	body, _, ok := strings.Cut(string(probe), "System.debug(")
	if !ok {
		t.Fatal("missing native observation marker")
	}
	definition, err := os.ReadFile(filepath.Join(dir, "shapes", shape+".json"))
	if err != nil {
		t.Fatal(err)
	}
	observations := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if row["phase"] != phase {
			continue
		}
		api := row["source_api"]
		if row["route"] != "anonymous" || observations[api] != "" || row["observation"] == "" {
			t.Fatalf("invalid native %s row for API %q", phase, api)
		}
		observations[api] = row["observation"]
	}
	if len(observations) != 19 {
		t.Fatalf("native %s rows: got %d APIs, want 19", phase, len(observations))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		payload := observations[api]
		if payload == "" {
			t.Fatalf("missing native %s row for API %s", phase, api)
		}
		t.Run(api+"/native-"+phase, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			payload = strings.NewReplacer(`\`, `\\`, "'", `\'`).Replace(payload)
			runStandardFieldEvidenceRoutes(t, root, api, body+"System.assertEquals(JSON.deserializeUntyped('"+payload+"'), result);")
		})
	}
}
