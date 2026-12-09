package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestDependencyCommunitiesSharingModelsNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_dependency_communities"
	const evidence = fixture + "/org.tsv"
	source, err := os.ReadFile(filepath.Join(fixture, "observation.apex"))
	if err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	// A source project's checkout name can also be a metadata directory name.
	if err := os.CopyFS(filepath.Join(workspace, "settings"), os.DirFS(filepath.Join(fixture, "dependency"))); err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, evidence)
	if len(rows) != 19 {
		t.Fatalf("native API observations = %d, want 19", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row["api"] != api || row["route"] != "anonymous" || row["compiled"] != "true" || row["success"] != "false" {
			t.Fatalf("unexpected native assertion transport at %s:%d", evidence, i+2)
		}
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE dependency Communities sharing models %s:%d anonymous %s", evidence, i+2, api)
			root := filepath.Join(workspace, "consumer"+api)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"CommunitySettings"}]}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities","EnableSetPasswordInApi"]}`)
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  dependencies:\n    - name: CommunitySettings\n      path: ../settings\n")
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program)
			if err == nil {
				t.Fatal("missing assertion carrying the probe result")
			}
			_, got, found := strings.Cut(err.Error(), "MODELS|")
			if !found || got != row["outcome"] {
				t.Fatalf("Glade %v, native %s", err, row["outcome"])
			}
		})
	}
}
