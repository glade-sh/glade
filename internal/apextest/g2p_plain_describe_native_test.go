package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestG2PPlainDescribeNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_plain_describe"
	const evidence = fixture + "/org.tsv"
	rows := readReleaseGateTSV(t, evidence, "api,phase,route,ledger,class,method,message")
	if len(rows) != 204 {
		t.Fatalf("plain Developer native capture has %d method observations, want 204", len(rows))
	}
	type observation struct {
		line                int
		api, route, message string
	}
	expected := make(map[string]observation, len(rows))
	selectedSet := make(map[string]bool)
	var selected []string
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","settings":{},"features":[]}`)
	writeClass := func(stem string, version int) {
		t.Helper()
		source, err := os.ReadFile(filepath.Join(fixture, stem+".cls.in"))
		if err != nil {
			t.Fatal(err)
		}
		name := stem + strconv.Itoa(version)
		sourceText := strings.NewReplacer("VERSION", strconv.Itoa(version), "PEER", "68").Replace(string(source))
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, sourceText)
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", version))
	}
	for i, r := range rows {
		key := r[4] + "." + r[5]
		if _, duplicate := expected[key]; duplicate {
			t.Fatalf("duplicate native result %s", key)
		}
		expected[key] = observation{i + 2, r[0], r[2], r[6]}
		if !selectedSet[r[4]] {
			major, ok := strings.CutSuffix(r[0], ".0")
			version, err := strconv.Atoi(major)
			stem, matched := strings.CutSuffix(r[4], major)
			if !ok || err != nil || !matched || (stem != "G2DescSetup" && stem != "G2DescStandard") {
				t.Fatalf("invalid native class %s for API %s", r[4], r[0])
			}
			writeClass(stem, version)
			selected = append(selected, r[4])
			selectedSet[r[4]] = true
		}
	}
	writeClass("G2DescFrame", 68)
	report := Run(loadTestIndex(t, root), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
	seen := map[string]bool{}
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			name := c.ClassName + "." + c.MethodName
			row, ok := expected[name]
			if !ok || seen[name] {
				t.Fatalf("unexpected Glade observation %s", name)
			}
			seen[name] = true
			t.Run(name, func(t *testing.T) {
				t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", name, evidence, row.line, row.route, row.api)
				if c.Status != testreport.StatusFail || c.Problem == nil {
					t.Fatalf("expected observation assertion, got %s", c.Status)
				}
				got := c.Problem.Type + ": " + c.Problem.Message
				if got != row.message {
					t.Errorf("Glade %q\nnative %q", got, row.message)
				}
			})
		}
	}
	if len(seen) != len(expected) {
		t.Fatalf("executed %d of %d native rows", len(seen), len(expected))
	}
}
