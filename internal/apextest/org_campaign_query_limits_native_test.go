package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOrgCampaignInfluenceQueryLimitsNative(t *testing.T) {
	const fixture = "testdata/conformance/org_influence_query_limits"
	const class = "InfluenceQueryLimits62Test"
	const classes = "force-app/main/default/classes"
	body, err := os.ReadFile(filepath.Join(fixture, "project", classes, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "source_api,phase,route,observation")
	for _, row := range rows {
		api := row[0]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Enterprise","settings":{"campaignSettings":{"enableCampaignInfluence2":true}}}`)
			path := filepath.Join(root, classes, class+".cls")
			writeFile(t, path, string(body))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			message := runIsTestRouteProbe(t, loadTestIndex(t, root), class, "observe")
			_, payload, found := strings.Cut(message, "OBSERVED|capture|")
			var got, want map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(row[3]), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("native %s; Glade %s", row[3], message)
			}
		})
	}
}
