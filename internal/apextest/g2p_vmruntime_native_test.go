package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestG2PTriggerIDLiteral(t *testing.T) {
	const dir = "testdata/conformance/g2p_id_trigger"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "variant,api,status,observation,match")
	if len(rows) != 4 {
		t.Fatalf("expected four native trigger observations, got %d", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row[0] != "trigger" || row[1] != api || row[2] != "observed" {
			t.Fatalf("unexpected trigger row %d: %v", i+2, row)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			version := strings.TrimSuffix(api, ".0")
			for _, template := range []string{"G3ThistleVERSION.trigger", "G3ThistleVERSIONTest.cls"} {
				source, err := os.ReadFile(filepath.Join(dir, template))
				if err != nil {
					t.Fatal(err)
				}
				folder, typ := "classes", "ApexClass"
				if strings.HasSuffix(template, ".trigger") {
					folder, typ = "triggers", "ApexTrigger"
				}
				path := filepath.Join(root, "force-app/main/default", folder, strings.ReplaceAll(template, "VERSION", version))
				writeFile(t, path, strings.ReplaceAll(string(source), "VERSION", version))
				writeFile(t, path+"-meta.xml", fmt.Sprintf("<%[1]s><apiVersion>%s</apiVersion><status>Active</status></%[1]s>", typ, api))
			}
			got := runIsTestRouteProbe(t, loadTestIndex(t, root), "G3Thistle"+version+"Test", "capture")
			if !strings.HasSuffix(got, "Assertion Failed: G3OUT="+row[3]) {
				t.Fatalf("NATIVE %s internal/apextest/%s/org.tsv:%d trigger %s; Glade=%q", row[3], dir, i+2, api, got)
			}
		})
	}
}

func TestG2PQueueableOrgLimits(t *testing.T) {
	const dir = "testdata/conformance/g2p_queueable_orglimits"
	source, err := os.ReadFile(filepath.Join(dir, "NeighborLimit50Test.cls"))
	if err != nil {
		t.Fatal(err)
	}

	// The summary covers all nine versions. The seven individually preserved
	// results capture the visibility change at API 56 in the same queueable.
	summary := readReleaseGateTSV(t, filepath.Join(dir, "summary/org.tsv"), "probe_id,source,route,api,native_observation,glade_observation,match")
	const observation = "DailyFunctionsApiCallLimit absent throughout; DailyAsyncApexTests present at 56-58; parallel-trigger key absent"
	if len(summary) != 1 || summary[0][2] != "queueable via istest" || summary[0][3] != "50.0-58.0" || summary[0][4] != observation {
		t.Fatalf("unexpected native queueable summary: %v", summary)
	}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), neighborProbeNativeHeader)
	if len(rows) != 7 {
		t.Fatalf("expected seven queueable detail rows, got %d", len(rows))
	}
	for v := 50; v <= 58; v++ {
		api := fmt.Sprintf("%d.0", v)
		flags, citation := "false,false,false", "summary/org.tsv:2"
		if v >= 52 {
			row := rows[v-52]
			var ok bool
			flags, ok = strings.CutPrefix(row[5], "queueable keys=")
			if !ok || row[1] != api || row[2] != "istest" || row[6] != api {
				t.Fatalf("unexpected queueable row for %s: %v", api, row)
			}
			citation = "org.tsv:" + strconv.Itoa(v-50)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			name := fmt.Sprintf("NeighborLimit%dTest", v)
			file := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, file, strings.ReplaceAll(string(source), "NeighborLimit50Test", name))
			writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			t.Logf("NATIVE OrgLimits.getMap key flags %s internal/apextest/%s/%s queueable %s", flags, dir, citation, api)
			want := "Assertion Failed: OBS|" + strings.ReplaceAll(flags, ",", "|")
			got := runIsTestRouteProbe(t, loadTestIndex(t, root), name, "probe")
			if !strings.HasSuffix(got, want) {
				t.Fatalf("native=%q; Glade=%q", want, got)
			}
		})
	}
}
