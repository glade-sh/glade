package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Native rows: org_network_setting/org.tsv and org_features_additive/org.tsv.
func TestOrgNetworkAvailabilityProjectRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range []struct {
			name, shape string
			enabled     bool
		}{
			{"plain", `{"edition":"Developer"}`, false},
			{"communities-only", `{"edition":"Developer","features":["Communities"]}`, false},
			{"setting-only", `{"edition":"Developer","settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`, true},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.shape)
				body := fmt.Sprintf(`for(String n:'Network,NetworkMember'.split(',')){System.assertEquals(%t,Schema.getGlobalDescribe().containsKey(n),n);System.assertEquals(%t,Type.forName('Schema.'+n)!=null,n);Boolean ok=true;try{Database.countQuery('SELECT COUNT() FROM '+n);}catch(System.QueryException e){ok=false;}System.assertEquals(%t,ok,n);}System.assert(Schema.getGlobalDescribe().containsKey('Account'));`, tc.enabled, tc.enabled, tc.enabled)
				runStandardFieldEvidenceRoutes(t, root, api, body)
			})
		}
	}
}

// Compare the complete native payload with both versions of the checked-in
// probe. The project route test above also covers cache and named class use.
func TestOrgNetworkSettingNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/org_network_setting"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "source_api,phase,route,observation")
	if len(rows) != 12+2*len(orgFeatureSweepAPIs) {
		t.Fatal("incomplete native network observations")
	}
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		api, phase, route, expected := row[0], row[1], row[2], row[3]
		name := strings.Join(row[:3], "/")
		if seen[name] {
			t.Fatalf("duplicate native network observation %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			shape := `{"edition":"Developer","features":["Communities"]}`
			if phase != "communities_only" {
				path := filepath.Join(dir, "shapes", strings.ReplaceAll(phase, "_", "-")+".json")
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				shape = string(raw)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), shape)

			var message string
			switch route {
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
				if err != nil {
					t.Fatal(err)
				}
				message = runAnonymousRouteProbe(t, loadTestIndex(t, root), api, string(source))
			case "isTest":
				const class = "NetworkAvailability62Test"
				source, err := os.ReadFile(filepath.Join(dir, "project/force-app/main/default/classes", class+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				message = runIsTestRouteProbe(t, loadTestIndex(t, root), class, "observe")
			default:
				t.Fatalf("unknown native route %q", route)
			}
			_, observed, present := strings.Cut(message, "OBSERVED|capture|")
			var got, want map[string]any
			if !present || json.Unmarshal([]byte(observed), &got) != nil || json.Unmarshal([]byte(expected), &want) != nil {
				t.Fatalf("missing native network observation: %s", message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("native=%s; Glade=%s", expected, observed)
			}
		})
	}
	for _, api := range orgFeatureSweepAPIs {
		for _, route := range []string{"anonymous", "isTest"} {
			if name := api + "/setting_only/" + route; !seen[name] {
				t.Errorf("missing native network observation %s", name)
			}
		}
	}
}
