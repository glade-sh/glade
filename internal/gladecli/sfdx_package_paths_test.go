package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSFDXPackagePathCLI(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"packageDirectories":[{"path":"modules\\core","default":true}],"sourceApiVersion":"67.0"}`)
	class := filepath.Join(root, "modules", "core", "main", "default", "classes", "PathProbe.cls")
	writeTestFile(t, class, `@IsTest private class PathProbe {
		@IsTest static void counts() { System.assertEquals(1, 1); }
	}`)
	writeTestFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)

	run := func(args ...string) []byte {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), append(args, "--project", root), &stdout, &stderr); code != 0 {
			t.Errorf("%v exit = %d, stdout = %q, stderr = %q", args, code, stdout.String(), stderr.String())
			return nil
		}
		return stdout.Bytes()
	}
	run("check", "--no-progress", "--no-cache")
	run("config", "init", "--yes")
	if output := run("test", "--no-serve", "--no-progress", "--no-cache", "--json"); output != nil {
		var result struct {
			Summary testreport.Summary `json:"summary"`
		}
		if err := json.Unmarshal(output, &result); err != nil {
			t.Fatal(err)
		}
		if result.Summary.Total != 1 || result.Summary.Passed != 1 {
			t.Errorf("test summary = %#v, want one passing test", result.Summary)
		}
	}
}
