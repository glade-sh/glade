package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecIndexedListAddNativeConformance(t *testing.T) {
	dir := "../apextest/testdata/conformance/list_add_assignment/incompatible-value"
	body, err := os.ReadFile(filepath.Join(dir, "incompatible.apex"))
	if err != nil {
		t.Fatal(err)
	}
	capture, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(capture)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if row[1] != "67.0" {
			continue
		}
		route := row[2]
		t.Run(route, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			source := string(body)
			switch route {
			case "named":
				path := filepath.Join(root, "force-app/main/default/classes/IndexedListProbe.cls")
				writeTestFile(t, path, "public class IndexedListProbe { public static void observe() { "+source+" } }")
				source = "IndexedListProbe.observe();"
			case "trigger":
				path := filepath.Join(root, "force-app/main/default/triggers/IndexedListProbe.trigger")
				writeTestFile(t, path, "trigger IndexedListProbe on Account (before insert) { "+source+" }")
				source = "insert new Account(Name='Indexed list probe');"
			case "anonymous":
			default:
				t.Fatalf("unexpected route %q", route)
			}
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr)
			if code == 0 || !strings.Contains(stderr.String(), row[5]) {
				t.Fatalf("native diagnostic %q; Glade exit %d: %s", row[5], code, stderr.String())
			}
		})
	}
}

// Native API 67 rejects deployment of IndexedListProbe. The local source tree
// can contain that class while unrelated requests still run.
func TestRunExecIgnoresUnreachedSavedCallDiagnostics(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	const invalidCall = "List<Integer> numbers = new List<Integer>(); numbers.add(0, 'not an Integer');"
	writeTestFile(t, filepath.Join(classes, "IndexedListProbe.cls"), "public class IndexedListProbe { public static void observe() { "+invalidCall+" } }")
	writeTestFile(t, filepath.Join(classes, "IndexedListProbe.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeTestFile(t, filepath.Join(classes, "Arithmetic.cls"), "public class Arithmetic { public static Integer two() { return 1 + 1; } }")

	check := func(source string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec exited %d: %s", code, stderr.String())
		}
	}
	check("System.assertEquals(2, 1 + 1);")
	check("System.assertEquals(2, Arithmetic.two());")

	triggers := filepath.Join(root, "force-app/main/default/triggers")
	writeTestFile(t, filepath.Join(triggers, "IndexedListProbeTrigger.trigger"), "trigger IndexedListProbeTrigger on Account (before insert) { "+invalidCall+" }")
	check("insert new Contact(LastName='Unrelated trigger');")
}
