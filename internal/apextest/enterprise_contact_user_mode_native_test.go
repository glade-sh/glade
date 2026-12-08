package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEnterpriseContactDoNotCallUserModeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/enterprise_contact_do_not_call"
	source, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		api, route, want := row[0], row[1], "OBS|"+row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			got := runEditionDescribeProbe(t, api, route, "Enterprise", string(source))
			compareTier2DebugJSON(t, got, want)
		})
	}
}

func runEditionDescribeProbe(t *testing.T, api, route, edition, source string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), fmt.Sprintf(`{"edition":%q}`, edition))
	path := filepath.Join(root, "force-app/main/default/classes/DescribeProbe.cls")
	writeFile(t, path, "@IsTest private class DescribeProbe { @IsTest static void probe() {\n"+routeProbeBody(source)+"\n} }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	index := loadTestIndex(t, root)
	switch route {
	case "anonymous":
		return runAnonymousRouteProbe(t, index, api, source)
	case "isTest":
		return runIsTestRouteProbe(t, index, "DescribeProbe", "probe")
	default:
		t.Fatalf("unknown native route: %s", route)
		return ""
	}
}
