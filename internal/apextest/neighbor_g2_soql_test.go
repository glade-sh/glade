package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborG2FieldsVersionNativeConformance(t *testing.T) {
	replayNeighborG2SOQL(t, "api50_51_gates", "neighbor-g2-32")
}

func replayNeighborG2SOQL(t *testing.T, family, probe string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family, probe)
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) == 0 {
		t.Fatal("no native captures")
	}
	for i, row := range rows {
		id, api, route := row[0], row[1], row[2]
		t.Run(id, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", id, dir, i+2, route, api)
			parts := strings.Split(id, "_")
			body, err := os.ReadFile(filepath.Join(dir, parts[3]+"-"+parts[4]+".apex"))
			if err != nil {
				t.Fatal(err)
			}

			var result sema.Result
			switch route {
			case "saved":
				root := t.TempDir()
				path := filepath.Join(root, "Probe.cls")
				source := "public class Probe {\n    public static void verify() {\n        " +
					strings.ReplaceAll(strings.TrimSuffix(string(body), "\n"), "\n", "\n        ") + "\n    }\n}\n"
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":".","default":true}],"sourceApiVersion":"68.0"}`)
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				result = sema.Analyze(typesys.Build(p, schema.Schema{}))
			case "anonymous":
				result = sema.AnalyzeAnonymous(typesys.Index{}, string(body), api)
			default:
				t.Fatalf("unexpected route %q", route)
			}

			var got []string
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				message := d.NativeMessage
				if message == "" {
					message = d.Message
				}
				message = strings.ReplaceAll(message, "\n", " \\n ")
				if d.Range != nil && d.Code != "GLADESEMA_VERSION" {
					message = fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, strings.TrimPrefix(message, " "))
				}
				got = append(got, message)
			}
			want := strings.TrimPrefix(row[5], "compile error: ")
			if row[3] == "true" && row[4] == "true" && row[5] == "observed: []" {
				want = ""
			}
			if actual := strings.Join(got, " | "); actual != want {
				t.Errorf("diagnostics = %q, want %q", actual, want)
			}
		})
	}
}
