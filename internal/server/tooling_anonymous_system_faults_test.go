package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const systemFaultFixture = "testdata/conformance/tooling_anonymous_system_faults/"

func TestToolingAnonymousSystemFaultNativeConformance(t *testing.T) {
	// Use the deployed helper verbatim so named frames carry its captured line numbers.
	report, err := os.ReadFile(systemFaultFixture + "native-run.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(report), "```apex\n")
	helper, _, end := strings.Cut(block, "```")
	if !ok || !end {
		t.Fatal("missing captured Apex helper")
	}
	neighbor, err := os.ReadFile(systemFaultFixture + "F16Neighbor68.cls")
	if err != nil {
		t.Fatal(err)
	}
	helpers := map[string]string{
		"ReceiptLocationHelper": helper,
		"F16Neighbor68":         string(neighbor),
	}
	helperHashes := make(map[string]bool, len(helpers))
	for _, source := range helpers {
		helperHashes[fmt.Sprintf("%x", sha256.Sum256([]byte(source)))] = true
	}
	handler := newToolingFaultServer(t, helpers)
	unescape := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t")

	cases := make(map[string]map[string]string)
	for _, c := range readSystemFaultTSV(t, "cases.tsv") {
		cases[c["case"]] = c
	}
	count := 0
	for _, row := range readSystemFaultTSV(t, "org.tsv") {
		count++
		t.Run(row["case"]+"/"+row["repeat"], func(t *testing.T) {
			c := cases[row["case"]]
			body := unescape.Replace(c["body"])
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
			if c["source_sha256"] != digest || row["source_sha256"] != digest {
				t.Fatal("anonymous source does not match capture")
			}
			if c["class_sha256"] != `\N` && !helperHashes[c["class_sha256"]] {
				t.Fatal("helper source does not match capture")
			}
			req := httptest.NewRequest(c["method"], c["route"]+"?anonymousBody="+url.QueryEscape(body), nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if fmt.Sprint(rec.Code) != row["http_status"] {
				t.Fatalf("HTTP status = %d, want %s", rec.Code, row["http_status"])
			}
			var got map[string]any
			dec := json.NewDecoder(rec.Body)
			dec.UseNumber()
			if err := dec.Decode(&got); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"compiled", "success", "compileProblem", "exceptionMessage", "line", "column", "exceptionStackTrace"} {
				var want any
				switch key {
				case "compiled", "success":
					want = row[key] == "true"
				case "line", "column":
					want = json.Number(row[key])
				default:
					if row[key] != `\N` {
						want = unescape.Replace(row[key])
					}
				}
				if value, ok := got[key]; !ok || value != want {
					t.Errorf("%s = %#v, want %#v", key, value, want)
				}
			}
		})
	}
	if count != 101 {
		t.Fatalf("replayed %d receipts, want 101", count)
	}
}

func readSystemFaultTSV(t *testing.T, name string) []map[string]string {
	t.Helper()
	data, err := os.ReadFile(systemFaultFixture + name)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	header := strings.Split(lines[0], "\t")
	var rows []map[string]string
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != len(header) {
			t.Fatalf("%s line %d has %d fields, want %d", name, i+2, len(fields), len(header))
		}
		row := make(map[string]string, len(fields))
		for j, key := range header {
			row[key] = fields[j]
		}
		rows = append(rows, row)
	}
	return rows
}

func newToolingFaultServer(t *testing.T, helpers map[string]string) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	for name, source := range helpers {
		classPath := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeServerTestFile(t, classPath, source)
		writeServerTestFile(t, classPath+"-meta.xml", `<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(idx)
	handler := NewWithSource(&org, source)
	handler.SetProjectIndex(idx)
	t.Cleanup(func() { handler.Close() })
	return handler
}
