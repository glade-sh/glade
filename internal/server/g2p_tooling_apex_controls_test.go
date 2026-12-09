package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func g2pToolingFixture(t *testing.T) *Server {
	t.Helper()
	p := g2pApexProject(t, nil, "67.0")
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, objects)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(index)
	s := NewWithSource(&org, source)
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	s.SetProjectIndex(index)
	return s
}

func g2pSupplement(t *testing.T, name, header string) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join(g2pApexRoot, "..", name, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], "|") != header {
		t.Fatalf("missing native supplemental rows in %s", name)
	}
	return rows[1:]
}

func TestG2PToolingCountReadback(t *testing.T) {
	const name = "g2p_apex_counts"
	s := g2pToolingFixture(t)
	rows := g2pSupplement(t, name, "ledger|api|inventory|case|method|route|request|http_status|observation")
	if len(rows) != 2*19 {
		t.Fatal("incomplete count matrix", len(rows))
	}
	for i, row := range rows {
		t.Run(row[1]+"/"+row[3], func(t *testing.T) {
			t.Logf("NATIVE %s_count internal/apextest/testdata/conformance/%s/org.tsv:%d tooling/query %s", row[3], name, i+2, row[1])
			var opts struct{ Headers map[string]string }
			if err := json.Unmarshal([]byte(row[6]), &opts); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(row[4], "/services/data/v"+row[1]+"/"+row[5], nil)
			for k, v := range opts.Headers {
				req.Header.Set(k, v)
			}
			response := httptest.NewRecorder()
			s.ServeHTTP(response, req)
			var got, want any
			if err := json.Unmarshal([]byte(row[8]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if strconv.Itoa(response.Code) != row[7] || !reflect.DeepEqual(got, want) {
				t.Fatalf("native status %s response %s, local status %d response %s", row[7], row[8], response.Code, response.Body.String())
			}
		})
	}
}

func TestG2PToolingStoredClassAPI(t *testing.T) {
	const name = "g2p_apex_metadata"
	s := g2pToolingFixture(t)
	rows := g2pSupplement(t, name, "ledger|api|route|input|observation|status|native")
	if len(rows) != 3*19 {
		t.Fatal("incomplete class save matrix", len(rows))
	}
	for i, row := range rows {
		t.Run(row[1]+"/"+row[3], func(t *testing.T) {
			t.Logf("NATIVE %s_saved_api internal/apextest/testdata/conformance/%s/org.tsv:%d %s %s", row[3], name, i+2, row[2], row[1])
			typename := "G2pMeta" + row[3] + strings.TrimSuffix(row[1], ".0")
			body := map[string]any{"Body": fmt.Sprintf("public class %s { public Boolean absent() { return G2pPrefs__c.getOrgDefaults() == null; } }", typename)}
			switch row[3] {
			case "omitted":
			case "null":
				body["ApiVersion"] = nil
			case "legacy20":
				body["ApiVersion"] = 20.0
			default:
				t.Fatalf("unknown native input %s", row[3])
			}
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			base := "/services/data/v" + row[1] + "/"
			create := httptest.NewRequest(http.MethodPost, base+"tooling/sobjects/ApexClass/", strings.NewReader(string(encoded)))
			create.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			s.ServeHTTP(response, create)
			var saved struct{ Success bool }
			if response.Code < 200 || response.Code >= 300 || json.Unmarshal(response.Body.Bytes(), &saved) != nil || !saved.Success {
				t.Fatalf("native accepted class creation before readback, local status %d %s", response.Code, response.Body.String())
			}
			query := fmt.Sprintf("SELECT ApiVersion FROM ApexClass WHERE Name='%s' AND NamespacePrefix=null", typename)
			req := httptest.NewRequest(http.MethodGet, base+row[2]+"?q="+url.QueryEscape(query), nil)
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			var result struct {
				Records []struct{ APIVersion *float64 }
			}
			want, err := strconv.ParseFloat(row[6], 64)
			if err != nil {
				t.Fatal(err)
			}
			if row[4] != "stored-api" || strconv.Itoa(rec.Code) != row[5] || json.Unmarshal(rec.Body.Bytes(), &result) != nil || len(result.Records) != 1 || result.Records[0].APIVersion == nil || *result.Records[0].APIVersion != want {
				t.Fatalf("native saved API %s, local status %d %s", row[6], rec.Code, rec.Body.String())
			}
		})
	}
}

// A successful save must publish the same class to Tooling and the compiler.
// A failed save must leave the name available for a subsequent corrected body.
func TestG2PToolingClassPublication(t *testing.T) {
	s := g2pToolingFixture(t)
	const base = "/services/data/v67.0/tooling/"
	save := func(source string) int {
		t.Helper()
		body, err := json.Marshal(map[string]string{"Body": source})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, base+"sobjects/ApexClass/", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		s.ServeHTTP(response, req)
		return response.Code
	}
	const name = "GateClassPublication"
	if got := save("public class " + name + " { public static Integer call() { return UnknownGateClass.call(); } }"); got != http.StatusBadRequest {
		t.Fatalf("invalid source HTTP %d", got)
	}
	query := "SELECT Id FROM ApexClass WHERE Name='" + name + "'"
	var inventory struct{ TotalSize *int }
	if err := json.Unmarshal([]byte(g2pApexGET(t, s, base+"query?q="+url.QueryEscape(query))), &inventory); err != nil || inventory.TotalSize == nil || *inventory.TotalSize != 0 {
		t.Fatalf("rejected source became visible: %+v, %v", inventory, err)
	}
	if got := save("public class " + name + " { public static Integer call() { return 19; } }"); got != http.StatusCreated {
		t.Fatalf("corrected source HTTP %d", got)
	}
	var execution struct {
		Compiled, Success                bool
		CompileProblem, ExceptionMessage string
	}
	statement := "System.assertEquals(19," + name + ".call());"
	if err := json.Unmarshal([]byte(g2pApexGET(t, s, base+"executeAnonymous/?anonymousBody="+url.QueryEscape(statement))), &execution); err != nil || !execution.Compiled || !execution.Success {
		t.Fatalf("cannot call saved source: %+v, %v", execution, err)
	}
}
