package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnterprisePermissionDescribeNativeConformance(t *testing.T) {
	const source = `
Map<String,Boolean> obs = new Map<String,Boolean>();
for (String name : new List<String>{'Profile','PermissionSet'}) {
    obs.put(name, Schema.getGlobalDescribe().get(name).getDescribe().fields.getMap().containsKey('PermissionsFieldServiceAccess'));
}
System.debug('OBS|'+JSON.serialize(obs));`
	const fixture = "testdata/conformance/standard_describe_profiles"
	for _, api := range []string{"62.0", "67.0"} {
		for route, file := range map[string]string{"anonymous": "apex-fields.tsv", "isTest": "named-fields.tsv"} {
			for edition, shape := range map[string]string{"Developer": "P0", "Enterprise": "P11"} {
				t.Run(api+"/"+route+"/"+edition, func(t *testing.T) {
					path := filepath.Join(fixture, shape, "api"+strings.TrimSuffix(api, ".0"), "default", file)
					capture, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					want := map[string]bool{}
					for _, object := range []string{"Profile", "PermissionSet"} {
						want[object] = strings.Contains(string(capture), "\n"+object+"\tPermissionsFieldServiceAccess\t")
					}
					encoded, err := json.Marshal(want)
					if err != nil {
						t.Fatal(err)
					}
					got := runEditionDescribeProbe(t, api, route, edition, source)
					compareTier2DebugJSON(t, got, "OBS|"+string(encoded))
				})
			}
		}
	}
}
