package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestEntitySharingRESTNativeConformance(t *testing.T) {
	file, err := os.Open("testdata/conformance/entity_sharing_models/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("missing native sharing observations")
	}

	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			org := testOrg()
			org.Features = append(org.Features, project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled")
			variant := strings.Split(row[0], "/")[1]
			models := map[string][2]string{
				"lead-read":  {"ReadWrite", "Read"},
				"read-write": {"ReadWrite", "ReadWrite"},
				"transfer":   {"ReadWriteTransfer", "ReadWriteTransfer"},
			}
			model, ok := models[variant]
			if !ok {
				t.Fatalf("unknown sharing overlay %q", variant)
			}
			for i, name := range []string{"Case", "Lead"} {
				obj := org.Objects[name]
				obj.Definition.APIName = name
				obj.Definition.SharingModel = model[i]
				org.Objects[name] = obj
			}
			const query = "SELECT QualifiedApiName, InternalSharingModel, ExternalSharingModel FROM EntityDefinition WHERE QualifiedApiName IN ('Case', 'Lead')"
			path := "/services/data/v" + row[1] + "/query?q=" + url.QueryEscape(query)
			rec := httptest.NewRecorder()
			New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
			}
			var result struct {
				Records []struct {
					QualifiedAPIName     string `json:"QualifiedApiName"`
					InternalSharingModel string
					ExternalSharingModel string
				}
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			var observed []string
			for _, record := range result.Records {
				observed = append(observed, record.QualifiedAPIName+":"+record.InternalSharingModel+"/"+record.ExternalSharingModel)
			}
			sort.Strings(observed)
			if got := strings.Join(observed, ","); got != row[5] {
				t.Errorf("Glade %q, native %q", got, row[5])
			}
		})
	}
}
