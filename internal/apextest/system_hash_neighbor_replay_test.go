package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func replaySystemHashNeighbor(t *testing.T, probe, source string, classes ...string) {
	t.Helper()
	folder := filepath.Join("testdata/conformance/system_hash", "r3g5-"+probe)
	read := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	body := read(source + ".apex")
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		if row[2] != "anonymous" && row[2] != "saved class" {
			continue
		}
		t.Run(row[2]+"/"+row[1], func(t *testing.T) {
			api := row[1]
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			classDir := filepath.Join(root, "force-app/main/default/classes")
			writeClass := func(name, code string) {
				path := filepath.Join(classDir, name+".cls")
				writeFile(t, path, code)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			for _, class := range classes {
				writeClass(class, read(class+".cls"))
			}
			source := body + "\nSystem.debug(observed);"
			if row[2] == "saved class" {
				writeClass("HashObservation", "public class HashObservation { public static String run() {\n"+body+"\nreturn observed; } }")
				source = "System.debug(HashObservation.run());"
			}
			index := loadTestIndex(t, root)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			result, err := runSOSLAnonymous(t, runner.newMachine(), index, api, source)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != row[5] {
				t.Fatalf("got %q, native %q", result.Debug, row[5])
			}
		})
	}
}
