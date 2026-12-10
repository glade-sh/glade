package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecDeferredFutureNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/orglimits-versioned-keys/deferred-future"
	body, err := os.ReadFile(filepath.Join(fixture, "deferred.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(rows)), "\n")
	// Exercise the original legacy row and the latest saved worker API.
	for _, line := range []string{lines[1], lines[len(lines)-1]} {
		row := strings.Split(line, "\t")
		t.Run(row[1], func(t *testing.T) {
			replayExecDeferredFuture(t, row[1], row[5], string(body))
		})
	}
}

func replayExecDeferredFuture(t *testing.T, api, want, body string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes/FutureLimitWorker.cls")
	writeTestFile(t, path, "public class FutureLimitWorker { @future public static void capture(String key) { "+body+" } }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	db := filepath.Join(root, ".glade", "probe.sqlite")
	execute := func(source string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"exec", "--project", root, "--db", db, source}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("execute anonymous exited %d: %s", code, stderr.String())
		}
	}
	const query = "FROM Account WHERE Name='Deferred future probe'"
	execute("FutureLimitWorker.capture('Deferred future probe'); System.assertEquals(0,[SELECT COUNT() " + query + "]);")
	execute("Boolean visible=OrgLimits.getMap().containsKey('DailyFunctionsApiCallLimit'); " +
		"Account sample=[SELECT Description " + query + "]; " +
		"System.assertEquals('" + want + "','sync='+visible+',future='+sample.Description);")
}
