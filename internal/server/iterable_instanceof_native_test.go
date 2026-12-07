package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestToolingIterableTypeSpellingNativeConformance(t *testing.T) {
	const fixture = "../sema/testdata/conformance/iterable_instanceof"
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	reader := csv.NewReader(bytes.NewReader(read("canonical_spelling/org.tsv")))
	reader.Comma = '	'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	source := read("canonical_spelling/19-lowercase.apex")
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, source); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	classFile := filepath.Join(root, "G2Family.cls")
	writeServerTestFile(t, classFile, string(read("shared-types.cls")))
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "65.0", ApexFiles: []string{classFile}}, schema.Schema{})
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(index)
	for _, row := range rows[1:] {
		// API 60 is outside Glade Tooling's source window.
		if row[2] == "anonymous" || row[1] == "60.0" {
			continue
		}
		t.Run(row[0], func(t *testing.T) {
			rec := httptest.NewRecorder()
			var got string
			switch row[2] {
			case "tooling-rest":
				target := "/services/data/v" + row[1] + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(string(source))
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
				var result struct {
					Compiled       bool
					Success        bool
					Line, Column   int
					CompileProblem string
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Compiled || result.Success {
					t.Fatalf("expected compile failure at HTTP %d: %v", rec.Code, err)
				}
				got = fmt.Sprintf("compile error: %d:%d %s", result.Line, result.Column, result.CompileProblem)
			case "tooling-soap":
				target := strings.Replace(soapApexTestPath, "65.0", row[1], 1)
				body := soapEnvelope("<apex:executeAnonymous><apex:String>" + escaped.String() + "</apex:String></apex:executeAnonymous>")
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
				result := decodeSOAPResult(t, rec.Body.String())
				if result["compiled"] != "false" || result["success"] != "false" {
					t.Fatalf("expected SOAP compile failure at HTTP %d", rec.Code)
				}
				got = fmt.Sprintf("compile error: %s:%s %s", result["line"], result["column"], result["compileProblem"])
			default:
				t.Fatalf("unrecognized capture route %q", row[2])
			}
			if rec.Code != http.StatusOK || got != row[5] {
				t.Fatalf("HTTP %d got %q, want %q", rec.Code, got, row[5])
			}
		})
	}
}
