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

	"github.com/glade-sh/glade/internal/testreport"
)

func TestNamedDMLFieldDenialNative(t *testing.T) {
	const source = "../apextest/testdata/conformance/g2p_named_dml_denial"
	const evidence = "internal/apextest/testdata/conformance/g2p_named_dml_denial/org.tsv"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(source, "project"))); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	// Reconstruct the source-versioned classes that Salesforce deployed together.
	for _, template := range []string{"GdDefault", "GdExplicit"} {
		path := filepath.Join(classes, template+".cls")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		start := 50
		if template == "GdExplicit" {
			start = 55
		}
		for version := start; version <= 68; version++ {
			name := fmt.Sprintf("%s%d", template, version)
			path := filepath.Join(classes, name+".cls")
			writeTestFile(t, path, strings.Replace(string(body), "class "+template+" {", "class "+name+" {", 1))
			writeTestFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>`, version))
		}
		for _, suffix := range []string{"", "-meta.xml"} {
			if err := os.Remove(path + suffix); err != nil {
				t.Fatal(err)
			}
		}
	}
	var stdout, stderr bytes.Buffer
	_, err := runTest(context.Background(), []string{"--project", root, "--no-serve", "--no-cache", "--no-progress", "--json"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	var envelope struct {
		Tests []testreport.Case `json:"tests"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	found := map[string]testreport.Case{}
	for _, r := range envelope.Tests {
		key := r.ClassName + "." + r.MethodName
		if _, ok := found[key]; ok {
			t.Fatalf("duplicate result %s", key)
		}
		found[key] = r
	}

	raw, err := os.ReadFile(filepath.Join(source, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")[1:]
	if len(rows) != 151 {
		t.Fatalf("native rows %d, want 151", len(rows))
	}
	for offset, row := range rows {
		cells := strings.Split(row, "\t")
		if len(cells) != 6 {
			t.Fatalf("invalid row %d", offset+2)
		}
		key := cells[2] + "." + cells[3]
		citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", cells[3], evidence, offset+2, cells[1], cells[0])
		local, ok := found[key]
		if !ok {
			t.Errorf("%s missing %s", citation, key)
			continue
		}
		delete(found, key)
		wantStatus, known := map[string]string{"Pass": "pass", "Fail": "fail"}[cells[4]]
		if !known || string(local.Status) != wantStatus {
			t.Errorf("%s status %s, want %s", citation, local.Status, cells[4])
		}
		var message *string
		if err := json.Unmarshal([]byte(cells[5]), &message); err != nil {
			t.Fatal(err)
		}
		got := ""
		if p := local.Problem; p != nil {
			got = p.Type + ": " + p.Message
		}
		if message == nil {
			t.Fatalf("%s native Message must be a JSON string", citation)
		}
		if got != *message {
			t.Errorf("%s message %q, want %q", citation, got, *message)
		}
	}
	if len(found) > 0 {
		t.Errorf("%d local results lack native evidence", len(found))
	}
}
