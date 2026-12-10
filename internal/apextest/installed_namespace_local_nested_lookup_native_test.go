package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstalledNamespaceLocalNestedLookupNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_installed_namespace"
	const evidence = fixture + "/org.tsv"
	root := t.TempDir()
	provider := filepath.Join(root, "provider")
	subscriber := filepath.Join(root, "subscriber")
	const packageFixture = "testdata/conformance/custom_metadata_namespace/fixture"
	if err := os.CopyFS(provider, os.DirFS(packageFixture+"/provider")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sfdx-project.json", "glade.yml"} {
		writeFile(t, filepath.Join(subscriber, name), readFixtureFile(t, filepath.Join(packageFixture, "subscriber", name)))
	}

	rows, err := readTSV(evidence)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 || strings.Join(rows[0], "\t") != "ledger_row\tapi\troute\tsource\tobservation" {
		t.Fatal("expected installed namespace observations at APIs 50–68")
	}
	probe := readFixtureFile(t, fixture+"/G2PInstalledV50.cls")
	target := readFixtureFile(t, gate2ApexRoot+"/source/G2P582TargetV50.cls")
	for i, row := range rows[1:] {
		major := 50 + i
		api := fmt.Sprintf("%d.0", major)
		if len(row) != 5 || row[0] != "582" || row[1] != api || row[2] != "saved-test" || row[3] != fmt.Sprintf("G2PInstalledV%d", major) {
			t.Fatalf("invalid observation at %s:%d", evidence, i+2)
		}
		replace := strings.NewReplacer("V50", fmt.Sprintf("V%d", major))
		for class, source := range map[string]string{"G2PInstalledV50": probe, "G2P582TargetV50": target} {
			path := filepath.Join(subscriber, "force-app/main/default/classes", replace.Replace(class)+".cls")
			writeFile(t, path, replace.Replace(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		}
	}

	index := loadTestIndex(t, subscriber)
	deps := index.Dependencies
	if len(deps) != 1 || deps[0].Namespace != "gladens001" || deps[0].Status != "loaded" || deps[0].Objects == 0 {
		t.Fatal("managed namespace dependency did not load")
	}
	report := Run(index, Options{Parallelism: 1, NoDiskCache: true, SelectedMethod: "probe"})
	observed := map[string]string{}
	for _, suite := range report.Suites {
		for _, result := range suite.Cases {
			if result.Problem == nil || result.Problem.Type != "System.AssertException" {
				t.Fatalf("%s did not report its observation: %v", result.ClassName, result.Problem)
			}
			_, payload, ok := strings.Cut(result.Problem.Message, "G2P|")
			if !ok {
				t.Fatalf("%s missing observation: %s", result.ClassName, result.Problem.Message)
			}
			observed[result.ClassName] = payload
		}
	}
	for i, row := range rows[1:] {
		citation := fmt.Sprintf("NATIVE installed namespace local nested lookup internal/apextest/%s:%d %s %s", evidence, i+2, row[2], row[1])
		t.Run(citation, func(t *testing.T) {
			var want, got map[string]string
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil || len(want) != 12 {
				t.Fatalf("invalid native observation: %v", err)
			}
			if err := json.Unmarshal([]byte(observed[row[3]]), &got); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got, want) {
				t.Errorf("native %v, Glade %v", want, got)
			}
		})
	}
}
