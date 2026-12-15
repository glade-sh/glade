package apextest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/gladehome"
)

func useNativeDataWeaveToolchain(t *testing.T) {
	t.Helper()
	if home := os.Getenv("GLADE_DATAWEAVE_APEX_TEST_HOME"); home != "" {
		t.Setenv("GLADE_HOME", home)
		return
	}

	t.Setenv("GLADE_HOME", t.TempDir())
	engine := filepath.Join(t.TempDir(), dataweave.ExecutableName())
	build := exec.CommandContext(t.Context(), "go", "build", "-o", engine, "../../cmd/glade-dataweave")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build DataWeave helper: %v\n%s", err, output)
	}
	if _, err := gladehome.InstallDataWeaveFrom(t.Context(), engine); err != nil {
		t.Fatal(err)
	}
}

func TestRunDataWeaveLargeBlob(t *testing.T) {
	useNativeDataWeaveToolchain(t)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/dw/blobSize.dwl")
	writeFile(t, path, "%dw 2.0\ninput payload application/java\noutput text/plain\n---\nsizeOf(payload)")
	writeFile(t, path+"-meta.xml", `<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><isGlobal>false</isGlobal></DataWeaveResource>`)
	const body = `
		Integer size = 13 * 1024 * 1024;
		Map<String,Object> inputs = new Map<String,Object>{'payload' => Blob.valueOf('é'.repeat(size / 2))};
		System.assertEquals(String.valueOf(size), DataWeave.Script.createScript('blobSize').execute(inputs).getValueAsString());
		System.assertEquals(String.valueOf(size), new DataWeaveScriptResource.blobSize().execute(inputs).getValueAsString());
	`
	path = filepath.Join(root, "force-app/main/default/classes/BlobSizeTest.cls")
	writeFile(t, path, "@IsTest private class BlobSizeTest { @IsTest static void probe() {"+body+"} }")
	writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	if _, err := runAnonymousObservation(t, runner, index, body, "67.0"); err != nil {
		t.Fatal(err)
	}
	run := Run(index, Options{})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		t.Fatalf("large Blob: %+v", run.Suites)
	}
}
