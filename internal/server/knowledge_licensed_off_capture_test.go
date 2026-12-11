package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestKnowledgeLicensedDeveloperOffRESTCapture(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_knowledge_rest_describe/licensed_developer_off/org.tsv"
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("expected 19 native licensed-off observations, got %d lines, error %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Knowledge"})
			if !org.HasFeatureReadOnly("Knowledge") || org.HasFeatureReadOnly("KnowledgeEnabled") {
				t.Fatal("fixture must be licensed with Knowledge disabled")
			}
			storage.EnsureStandardObject(&org, "KnowledgeArticleVersion")
			rec := httptest.NewRecorder()
			New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, row[2], nil))
			var got, want []salesforceError
			if err := json.Unmarshal([]byte(row[6]), &want); err != nil {
				t.Fatalf("invalid captured error: %v", err)
			}
			if strconv.Itoa(rec.Code) != row[4] || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("got HTTP %d %s, want HTTP %s %s", rec.Code, rec.Body, row[4], row[6])
			}
		})
	}
}
