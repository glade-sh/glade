package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDeveloperDescribeWithoutKnowledgeNative(t *testing.T) {
	const evidence = "../apextest/testdata/conformance/g2p_knowledge_describe/org.tsv"
	f, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*8 {
		t.Fatalf("describe matrix: %d rows, %v", len(rows), err)
	}

	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	for _, name := range []string{"Account", "KnowledgeArticleVersion"} {
		def, ok := storage.StandardObjectDefinition(name)
		if !ok {
			t.Fatalf("missing definition for %s", name)
		}
		org.Objects[name] = storage.ObjectState{Definition: def}
	}
	h := New(&org)
	for i, row := range rows[1:] {
		api, object, suffix, accept, contentType := row[0], row[1], row[2], row[3], row[4]
		route := "/services/data/v" + api + "/sobjects/" + object + "/describe" + suffix
		t.Run(fmt.Sprintf("%s/%s/%d", api, object, i), func(t *testing.T) {
			t.Logf("NATIVE %s describe %s:%d GET %s %s", object, evidence, i+2, route, api)
			req := httptest.NewRequest(http.MethodGet, route, nil)
			if accept != "" {
				req.Header.Set("Accept", accept)
			}
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if strconv.Itoa(rec.Code) != row[5] || rec.Header().Get("Content-Type") != row[6] {
				t.Errorf("response %d %q, native %s %q", rec.Code, rec.Header().Get("Content-Type"), row[5], row[6])
			}
			var want, got any
			if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
				t.Fatal(err)
			}
			switch projected := want.(type) {
			case string:
				got = rec.Body.String()
			case map[string]any:
				var description map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &description); err != nil {
					t.Fatal(err)
				}
				fields := make(map[string]any, len(projected))
				for key := range projected {
					fields[key] = description[key]
				}
				got = fields
			default:
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response body %v, native %v", got, want)
			}
		})
	}
}
