package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type gate026FinanceRow struct {
	api, route, outcome, classAPI, triggerAPI, citation string
}

func TestGate026FinanceNative(t *testing.T) {
	const conformance = "../apextest/testdata/conformance"
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	for _, probe := range []struct{ id, dir string }{
		{"12", "g2p_finance_reference"},
		{"13", "g2p_finance_describe"},
		{"15", "g2p_constructor_access"},
	} {
		t.Run(probe.dir, func(t *testing.T) {
			dir := filepath.Join(conformance, probe.dir)
			path := filepath.Join(dir, "org.tsv")
			table, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(string(table), "\n"), "\n")
			if len(lines) < 2 || lines[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
				t.Fatalf("invalid native table %s", path)
			}
			missing := map[string]bool{}
			for api := 50; api <= 68; api++ {
				missing[fmt.Sprintf("%d.0/anonymous", api)] = true
				if probe.id == "13" {
					missing[fmt.Sprintf("%d.0/saved class", api)] = true
				}
			}
			for i, line := range lines[1:] {
				fields := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
				if len(fields) != 9 || fields[0] != "R5G2-"+probe.id || fields[3] != "true" || fields[4] != "true" || fields[8] != "n/a" {
					t.Fatalf("unexpected native row %s:%d", path, i+2)
				}
				cite := fmt.Sprintf("NATIVE %s %s:%d %s %s", probe.dir, path, i+2, fields[2], fields[1])
				row := gate026FinanceRow{fields[1], fields[2], fields[5], fields[6], fields[7], cite}
				key := row.api + "/" + row.route
				if !missing[key] {
					t.Fatal(cite, "unexpected or duplicate API and route")
				}
				delete(missing, key)
				t.Run(key, func(t *testing.T) {
					var actual []string
					for _, message := range gate026FinanceReplay(t, dir, probe.id, row) {
						body, ok := strings.CutPrefix(message, "R5G2|"+probe.id+"|")
						if !ok {
							t.Fatalf("%s: unexpected debug output %q", cite, message)
						}
						actual = append(actual, body)
					}
					if strings.Join(actual, "; ") == row.outcome {
						return
					}
					want := strings.Split(row.outcome, "; ")
					if len(actual) != len(want) {
						t.Errorf("%s: Glade emitted %d observations, native emitted %d", cite, len(actual), len(want))
					}
					for j := 0; j < min(len(want), len(actual)); j++ {
						if actual[j] != want[j] {
							t.Errorf("%s observation %d\nGlade %q\nnative %q", cite, j+1, actual[j], want[j])
						}
					}
				})
			}
			for key := range missing {
				t.Errorf("missing native row %s %s", probe.dir, key)
			}
		})
	}
}

func gate026FinanceReplay(t *testing.T, dir, id string, row gate026FinanceRow) []string {
	t.Helper()
	project := t.TempDir()
	read := func(path string) string {
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write := func(path, src string) { writeTestFile(t, filepath.Join(project, path), src) }
	write("sfdx-project.json", fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.api))
	defaults := filepath.Join("force-app", "main", "default")
	if err := os.MkdirAll(filepath.Join(project, defaults), 0755); err != nil {
		t.Fatal(err)
	}
	src := read(id + ".apex")
	writeComponent := func(folder, name, kind, version, body string) {
		path := filepath.Join(defaults, folder, name)
		write(path, body)
		write(path+"-meta.xml", fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%[1]s>`, kind, version))
	}
	switch id {
	case "12":
		if row.route != "anonymous" || row.classAPI != "n/a" || row.triggerAPI != "n/a" {
			t.Fatal(row.citation, "unexpected metadata")
		}
	case "13":
		if row.triggerAPI != "n/a" {
			t.Fatal(row.citation, "unexpected trigger metadata")
		}
		if row.route == "saved class" && row.classAPI == row.api {
			name := "GateDescribe" + strings.TrimSuffix(row.api, ".0")
			writeComponent("classes", name+".cls", "ApexClass", row.classAPI, "public class "+name+" {public static void run(){\n"+src+"\n}}")
			src = name + ".run();"
		} else if row.route != "anonymous" || row.classAPI != "n/a" {
			t.Fatal(row.citation, "unexpected describe route/version")
		}
	case "15":
		if row.route != "anonymous" || row.classAPI != row.api || row.triggerAPI != row.api {
			t.Fatal(row.citation, "unexpected constructor route/version")
		}
		for _, file := range []struct{ dir, name, kind, api string }{
			{"classes", "ApricotLanternDefaults.cls", "ApexClass", row.classAPI},
			{"triggers", "ApricotLanternDefaultsTrigger.trigger", "ApexTrigger", row.triggerAPI},
		} {
			writeComponent(file.dir, file.name, file.kind, file.api, read(filepath.Join("15-project", defaults, file.dir, file.name)))
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", project, "--json", src}, &stdout, &stderr); code != 0 {
		t.Fatalf("%s: exit=%d stdout=%s stderr=%s", row.citation, code, stdout.String(), stderr.String())
	}
	var result struct {
		Debug []string `json:"debug"`
	}
	envelope := decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
	if envelope.Status != "passed" || envelope.ExitCode != 0 {
		t.Fatalf("%s: unexpected CLI status %s, exit %d", row.citation, envelope.Status, envelope.ExitCode)
	}
	return result.Debug
}
