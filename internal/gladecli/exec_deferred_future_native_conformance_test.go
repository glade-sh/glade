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
	row := strings.Split(strings.Split(string(rows), "\n")[1], "\t")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes/FutureLimitWorker.cls")
	writeTestFile(t, path, "public class FutureLimitWorker { @future public static void capture(String key) { "+string(body)+" } }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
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
		"System.assertEquals('" + row[5] + "','sync='+visible+',future='+sample.Description);")
}
