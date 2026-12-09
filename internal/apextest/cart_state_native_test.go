package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestCartDeliveryStateGateNative(t *testing.T) {
	const root = "testdata/conformance/g2p_cart_state"
	const oracle = root + "/org.tsv"
	read := func(path string) string {
		t.Helper()
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}

	var sources map[string]string
	if err := json.Unmarshal([]byte(read(root+"/sources.json")), &sources); err != nil {
		t.Fatal(err)
	}
	shape := read("testdata/conformance/commerce_tax_price_controls/project-scratch-def.json")
	lines := strings.Split(strings.TrimSuffix(read(oracle), "\n"), "\n")
	seen := map[string]bool{}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 7 || sources[row[3]] == "" {
			t.Fatalf("%s:%d invalid row", oracle, i+2)
		}
		api, route, id := row[1], row[2], row[3]
		version, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		key := api + "/" + id
		if err != nil || api != fmt.Sprintf("%d.0", version) || version < 50 || version > 68 || seen[key] {
			t.Fatalf("%s:%d invalid API or duplicate row", oracle, i+2)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", id, oracle, i+2, route, api)
			dir := t.TempDir()
			name := fmt.Sprintf("GateCart%s%d", id, version)
			writeFile(t, filepath.Join(dir, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(dir, "config/project-scratch-def.json"), shape)
			class := filepath.Join(dir, "force-app/main/default/classes", name+".cls")
			writeFile(t, class, strings.ReplaceAll(sources[id], "NAME", name))
			writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))

			index := loadTestIndex(t, dir)
			result := sema.Analyze(index)
			var want, got []string
			var native []struct {
				Line, Column int
				Problem      string
			}
			if err := json.Unmarshal([]byte(row[6]), &native); err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			for _, d := range native {
				want = append(want, fmt.Sprintf("%d:%d %s", d.Line, d.Column, d.Problem))
			}
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				var at diagnostic.Position
				if d.Range != nil {
					at = d.Range.Start
				}
				if d.NativePosition != nil {
					at = *d.NativePosition
				}
				if d.NativeLine != nil {
					at.Line = *d.NativeLine
				}
				message := d.NativeMessage
				if message == "" {
					message = d.Message
				}
				got = append(got, fmt.Sprintf("%d:%d %s", at.Line, at.Column, message))
			}
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(want, got) || row[4] != strconv.FormatBool(len(got) == 0) {
				t.Fatalf("%s: native %q, Glade %q", citation, want, got)
			}
			outcome := "compile-error"
			if len(got) == 0 {
				outcome = "deployed"
				if route == "istest" {
					run := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "verify", NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("%s: unexpected selection %+v", citation, run.Summary())
					}
					c := run.Suites[0].Cases[0]
					outcome = string(c.Status)
					switch c.Status {
					case testreport.StatusPass:
						outcome = "Pass"
					case testreport.StatusFail:
						outcome = "Fail"
						if c.Problem != nil {
							outcome += " " + c.Problem.Type + ": " + c.Problem.ResultMessage()
						}
					}
				}
			}
			if outcome != row[5] {
				t.Fatalf("%s: native %q, Glade %q", citation, row[5], outcome)
			}
		})
	}
	if len(sources) != 16 || len(lines) != 1+19*len(sources) || lines[0] != "ledger_row\tapi\troute\tcase\tcompiled\toutcome\tdiagnostics" {
		t.Fatalf("incomplete cart state matrix in %s", oracle)
	}
}
