package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestG2ReceiverNative(t *testing.T) {
	const evidence = "internal/apextest/testdata/conformance/g2p_receiver/org.tsv"
	root := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_receiver")
	table, err := os.ReadFile(filepath.Join(root, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(table), "\n"), "\n")
	if lines[0] != "ledger_row\tshape\tcontrol\tapi\towner_api\troute\tsource\tnative_json" {
		t.Fatalf("unknown native columns %q", lines[0])
	}
	p, err := project.Load(filepath.Join(root, "local"))
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	srv := newLightningTestServer(t, &org, metadata)
	srv.SetProjectIndex(typesys.Build(p, objects))
	if srv.runtimeErr != nil {
		t.Fatal(srv.runtimeErr)
	}

	sources, err := filepath.Glob(filepath.Join(root, "anonymous", "*.apex"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("receiver sources: %v, count %d", err, len(sources))
	}
	pending := make(map[string]bool)
	for _, src := range sources {
		for api := 50; api <= 68; api++ {
			pending[fmt.Sprintf("%s/%d.0", filepath.Base(src), api)] = true
		}
	}
	fields := []string{"compiled", "success", "line", "column", "compileProblem", "exceptionMessage", "exceptionStackTrace"}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 8 || row[5] != "tooling" {
			t.Fatalf("invalid row %s:%d", evidence, i+2)
		}
		api, filename := row[3], row[6]
		name := filename + "/" + api
		if !pending[name] {
			t.Fatalf("unexpected or repeated native case %q at line %d", name, i+2)
		}
		delete(pending, name)
		source, err := os.ReadFile(filepath.Join(root, "anonymous", filename))
		if err != nil {
			t.Fatal(err)
		}
		t.Run(name, func(t *testing.T) {
			t.Logf("NATIVE enum map put %s %s %s:%d %s %s", row[1], row[2], evidence, i+2, row[5], api)
			params := url.Values{"anonymousBody": {string(source)}}
			request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous/?"+params.Encode(), nil)
			request.Header.Set("Accept", "application/json")
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, request)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
			}
			var got, want map[string]any
			if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for _, key := range fields {
				actual, present := got[key]
				expected, captured := want[key]
				if !present || !captured || !reflect.DeepEqual(actual, expected) {
					t.Errorf("%s: Glade %#v (present %t), native %#v (present %t)", key, actual, present, expected, captured)
				}
			}
		})
	}
	if len(pending) != 0 {
		t.Fatalf("missing %d receiver captures", len(pending))
	}
}
