package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestUnavailableNamespacedFlowActionNativeConformance(t *testing.T) {
	root := t.TempDir()
	const fixture = "../apextest/testdata/conformance/flow_action_namespace/project"
	const flow = "force-app/main/default/flows/Q3FlowPrefixed.flow-meta.xml"
	copySource := func(subproject, file string) {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, subproject, file))
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(root, file), string(body))
	}
	copySource("sub", flow)
	const packageConfig = `"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]`
	projectFile := filepath.Join(root, "sfdx-project.json")
	writeTestFile(t, projectFile, "{"+packageConfig+"}")

	check := func() (int, []diagnostic.Diagnostic) {
		t.Helper()
		var out, stderr bytes.Buffer
		code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
		var report diagnostic.Report
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
		}
		var errors []diagnostic.Diagnostic
		for _, d := range report.Diagnostics {
			if d.Severity == diagnostic.Error {
				errors = append(errors, d)
			}
		}
		return code, errors
	}
	const message = "Run_It (Action) - We can't find the basens__Q3Act action. Verify that it's available and that you have the permissions and licenses required to use it."
	if code, errors := check(); code != 1 || len(errors) != 1 || errors[0].Message != message || filepath.ToSlash(errors[0].File) != flow {
		t.Errorf("native deployment rejected the flow with %q, Glade exit=%d diagnostics=%+v", message, code, errors)
	}

	t.Run("SARIF with a missing page permission", func(t *testing.T) {
		page := filepath.Join(root, "force-app/main/default/pages/Show.page")
		writeTestFile(t, page, `<apex:page><apex:outputText value="{!$Permission.Missing}"/></apex:page>`)
		t.Cleanup(func() {
			if err := os.Remove(page); err != nil {
				t.Error(err)
			}
		})
		var out, stderr bytes.Buffer
		code := Run(context.Background(), []string{"check", "--project", root, "--format", "sarif", "--no-progress", "--no-cache"}, &out, &stderr)
		if code != 1 {
			t.Fatalf("SARIF check exit = %d, want 1: %s", code, stderr.String())
		}
		type sarifText struct {
			Text string
		}
		var report struct {
			Runs []struct {
				Tool struct {
					Driver struct {
						Rules []struct {
							ID               string
							ShortDescription sarifText
						}
					}
				}
				Results []struct {
					RuleID  string
					Level   string
					Message sarifText
				}
			}
		}
		if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Runs) != 1 {
			t.Fatalf("invalid SARIF report (%v): %s", err, out.String())
		}
		run := report.Runs[0]
		rules := make(map[string]string)
		for _, rule := range run.Tool.Driver.Rules {
			rules[rule.ID] = rule.ShortDescription.Text
		}
		want := map[string]string{
			"GLADEPROJECT006": message,
			"GLADEPROJECT007": "Field Missing does not exist. Check spelling.",
		}
		for _, result := range run.Results {
			if result.Level != "error" {
				continue
			}
			if expected, ok := want[result.RuleID]; !ok || result.Message.Text != expected || rules[result.RuleID] != expected {
				t.Errorf("result %q has rule %q with description %q", result.Message.Text, result.RuleID, rules[result.RuleID])
			} else {
				delete(want, result.RuleID)
			}
		}
		if len(want) > 0 {
			t.Errorf("missing SARIF results: %v", want)
		}
	})

	writeTestFile(t, projectFile, `{"namespace":"basens",`+packageConfig+"}")
	copySource("base", "force-app/main/default/classes/Q3Act.cls")
	copySource("base", "force-app/main/default/classes/Q3Act.cls-meta.xml")
	if code, errors := check(); code != 0 || len(errors) != 0 {
		t.Errorf("flow with its Apex action produced Glade exit=%d diagnostics=%+v", code, errors)
	}
}

func TestLocalFlowActionDeploymentNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/flow_record_action_dependency"
	data, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	reader := csv.NewReader(data)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apis := []string{
		"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0",
		"59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0",
		"68.0",
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			// The additional API captures used an API 68 deployment manifest.
			manifestAPI := "68.0"
			if api == "62.0" || api == "67.0" {
				manifestAPI = api
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, manifestAPI))
			base := "force-app/main/default"
			copySource := func(src, dst string) {
				t.Helper()
				body, err := os.ReadFile(filepath.Join(fixture, src))
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, dst), strings.ReplaceAll(string(body), "__API__", api))
			}
			for _, name := range []string{"HarborFlowAction", "PlainFlowAction"} {
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					file := filepath.Join(base, "classes", name+suffix)
					copySource(file, file)
				}
			}
			control := filepath.Join(base, "flows", "HarborFlowControl.flow-meta.xml")
			copySource(control, control)
			want := map[string]string{}
			for _, r := range rows[1:] {
				if r[1] == api && r[2] == "metadata-deploy-checkonly" {
					name := strings.TrimSuffix(r[0], "_action") + ".flow-meta.xml"
					file := filepath.Join(base, "flows", name)
					copySource(filepath.Join("deploy-checks", name), file)
					want[file] = r[5]
				}
			}
			if len(want) != 2 {
				t.Fatalf("missing deploy observations for %s", api)
			}
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			for _, d := range report.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if expected, ok := want[d.File]; !ok || expected != d.Message {
					t.Errorf("unexpected error %s in %s", d.Message, d.File)
				}
				delete(want, d.File)
			}
			if code != 1 || len(want) != 0 {
				t.Errorf("check exit %d, missing native rejections %v", code, want)
			}
		})
	}
}
