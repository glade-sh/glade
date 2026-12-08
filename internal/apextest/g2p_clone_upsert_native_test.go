package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG2PCloneUpsertNativeConformance(t *testing.T) {
	const topic = "g2p_clone_upsert"
	body, err := os.ReadFile(filepath.Join("testdata/conformance", topic, "project", "clear-id.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := g2pTopicRows(t, topic)
	if len(rows) != 6 {
		t.Fatalf("want six native clone upsert observations, got %d", len(rows))
	}
	for _, row := range rows {
		api, route := row["api"], row["route"]
		t.Run(api+"/"+route, func(t *testing.T) {
			root := g2pProject(t, topic, api)
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [CloneKeyRead]\n")
			var got, want string
			switch route {
			case "anonymous":
				source := strings.Replace(string(body), "System.assert(false, observation);", "System.debug(observation);", 1)
				machine := g2pLiveEventMachine(t, loadTestIndex(t, root), api)
				result := g2pRunEventScript(t, machine, api, source)
				got = "OBS|" + g2pEventDebug(t, result)
				want = row["outcome"]
			case "istest":
				const class = "CloneKeyObservation"
				classFile := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
				writeFile(t, classFile, "@IsTest private class "+class+" { @IsTest static void obs() {\n"+string(body)+"\n} }")
				writeFile(t, classFile+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				got = g2pIsTestObservation(t, loadTestIndex(t, root), class)
				want = "obs=Fail System.AssertException: Assertion Failed: " + row["outcome"]
			default:
				t.Fatalf("unknown native route %q", route)
			}
			if got != want {
				t.Errorf("Glade %q\nnative %q", got, want)
			}
		})
	}
}
