package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TestAnnotationNeighborsNativeConformance replays saved-class compiler results
// for the neighboring annotation shapes, including test classes.
func TestAnnotationNeighborsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/annotation-neighbors"
	cases := readSemaNativeTSV(t, dir, "cases.tsv")
	rows := readSemaNativeTSV(t, dir, "org.tsv")
	const observations = 88
	if len(cases) != observations+1 || strings.Join(cases[0], "\t") != "shape\troute\tapi\tsource" {
		t.Fatal("unexpected case matrix")
	}
	if len(rows) != observations+1 || strings.Join(rows[0], "\t") != "shape\troute\tapi\tobservation" {
		t.Fatal("unexpected native rows")
	}
	sources := make(map[string]string, observations)
	for _, c := range cases[1:] {
		key := strings.Join(c[:3], "/")
		if _, exists := sources[key]; exists {
			t.Fatalf("duplicate native case %q", key)
		}
		sources[key] = c[3]
	}
	for _, row := range rows[1:] {
		key := strings.Join(row[:3], "/")
		file, ok := sources[key]
		if !ok {
			t.Fatalf("unexpected or duplicate native observation %q", key)
		}
		delete(sources, key)
		t.Run(key, func(t *testing.T) {
			var want struct {
				Success bool `json:"success"`
				Errors  []struct {
					Message string `json:"message"`
					Line    int    `json:"line"`
					Column  int    `json:"column"`
				} `json:"errors"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			source, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row[2]))
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), string(source))
			if row[0] == "testfor" {
				writeTestFile(t, filepath.Join(root, "force-app/main/default/triggers/Example.trigger"), "trigger Example on Account (before insert) {}\n")
			}
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode %v: %s", err, stderr.String())
			}
			var got []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					got = append(got, d)
				}
			}
			if (code == 0) != want.Success || len(got) != len(want.Errors) {
				t.Fatalf("native=%+v code=%d errors=%+v", want, code, got)
			}
			for i, d := range got {
				w := want.Errors[i]
				if d.Message != w.Message {
					t.Errorf("native message=%q got=%q", w.Message, d.Message)
				}
				if d.Range == nil || d.Range.Start.Line != w.Line || d.Range.Start.Column != w.Column {
					t.Errorf("native position=%d:%d got=%+v", w.Line, w.Column, d.Range)
				}
			}
		})
	}
}

// The new method-only diagnostic does not change the prior field or property behavior.
func TestAuraScopeOtherTargetsRetainBase(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"55.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), `public class Probe { @AuraEnabled(scope='global') public String field; @AuraEnabled(scope='global') public String property { get; set; } }`)
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode %v: %s", err, stderr.String())
	}
	if code != 0 {
		t.Fatalf("expected base acceptance, code=%d diagnostics=%+v", code, report.Diagnostics)
	}
}

// Fields and properties retain the pre-55 message and annotation range from the campaign base.
func TestAuraScopeOtherTargetsPre55RetainBasePosition(t *testing.T) {
	for _, declaration := range []string{"public String field;", "public String property { get; set; }"} {
		t.Run(declaration, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"54.0"}`)
			source := "public class Probe { @AuraEnabled(scope='global') " + declaration + " }"
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), source)
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			var errors []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if code != 1 || len(errors) != 1 || errors[0].Message != "Annotation property, scope on AuraEnabled, must be in version 55 or higher" || errors[0].Range == nil || errors[0].Range.Start.Column != strings.Index(source, "@AuraEnabled")+1 {
				t.Fatalf("code=%d errors=%+v", code, errors)
			}
		})
	}
}
