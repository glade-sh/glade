package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE apextest/testdata/conformance/source_boundary/heap/org.tsv anonymous
// rows (APIs 62.0, 67.0): heap exhaustion in an anonymous block answers with
// line -1, column -1 and the stack "External entry point".
func TestAnonymousHeapLimitNativeResponse(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/source_boundary/heap/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		API, Route, Source string
		Native             json.RawMessage
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	bytes := regexp.MustCompile(`Apex heap size too large: [0-9]+`)
	ran := 0
	for _, c := range cases {
		if c.Route != "anonymous" {
			continue
		}
		ran++
		t.Run(c.API, func(t *testing.T) {
			var native struct{ Line, Column, ExceptionMessage, ExceptionStackTrace string }
			if err := json.Unmarshal(c.Native, &native); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+c.API+`"}`)
			dir := filepath.Join(root, "force-app/main/default/classes")
			writeServerTestFile(t, filepath.Join(dir, "Anchor.cls"), `public class Anchor {}`)
			writeServerTestFile(t, filepath.Join(dir, "Anchor.cls-meta.xml"), `<ApexClass><apiVersion>`+c.API+`</apiVersion></ApexClass>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			metadata, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			schema, err := gladeschema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			srv := newLightningTestServer(t, &org, metadata)
			srv.SetProjectIndex(typesys.Build(p, schema))
			if srv.runtimeErr != nil {
				t.Fatal(srv.runtimeErr)
			}
			srv.LimitMode = vm.LimitModeStrict
			// The local Tooling endpoint window starts above 62.0; the project
			// source version carries the captured API.
			body, _ := json.Marshal(map[string]string{"anonymousBody": c.Source})
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/tooling/executeAnonymous", strings.NewReader(string(body))))
			var got struct {
				Success             bool
				Line, Column        json.Number
				ExceptionMessage    string
				ExceptionStackTrace *string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("%v: %s", err, rec.Body.String())
			}
			if got.Success || got.ExceptionStackTrace == nil || *got.ExceptionStackTrace != native.ExceptionStackTrace ||
				got.Line.String() != native.Line || got.Column.String() != native.Column ||
				bytes.ReplaceAllString(got.ExceptionMessage, "<bytes>") != bytes.ReplaceAllString(native.ExceptionMessage, "<bytes>") {
				t.Fatalf("response=%s, native=%s", rec.Body.String(), c.Native)
			}
		})
	}
	if ran != 2 {
		t.Fatalf("anonymous heap rows=%d, want 2", ran)
	}
}
