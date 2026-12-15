package server

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestListSettingPrefixedAPINative(t *testing.T) {
	const family = "g2p_list_setting_null"
	dir := filepath.Join("..", "apextest", "testdata", "conformance", family)
	source, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(source) + "\nSystem.debug(String.join(outcomes,'|'));"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data := csv.NewReader(file)
	data.Comma = '\t'
	rows, err := data.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const versions, routes, casesPerRoute = 31, 2, 5
	if len(rows) != 1+versions*routes*casesPerRoute || strings.Join(rows[0], "\t") != "api\troute\tcase\tresult" {
		t.Fatalf("incomplete native matrix, got %d TSV lines", len(rows))
	}
	p, err := project.Load(filepath.Join(dir, "project"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, s)
	projectOrg := apextest.OrgFromIndex(index)
	// Each request clones the org, and this probe uses only these three settings.
	org := storage.NewOrgState()
	for _, name := range []string{"GateEmpty112__c", "GateOne112__c", "GateList112__c"} {
		org.Objects[name] = projectOrg.Objects[name]
	}
	host := New(&org)
	host.SetProjectIndex(index)
	if host.runtimeErr != nil {
		t.Fatal(host.runtimeErr)
	}
	cases := []string{"empty_null", "one_null", "two_null", "present", "missing"}
	expected := make(map[string]map[string]int)
	for i, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("malformed org.tsv:%d", i+2)
		}
		key := row[0] + "/" + row[1]
		if expected[key] == nil {
			expected[key] = make(map[string]int)
		}
		if _, duplicated := expected[key][row[2]]; duplicated {
			t.Fatalf("duplicate org.tsv:%d", i+2)
		}
		expected[key][row[2]] = i + 2
	}
	for major := 38; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, route := range []string{"tooling-get", "apex-debug-log"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				var got []string
				if route == "tooling-get" {
					query := url.Values{"anonymousBody": {body}}
					rec := httptest.NewRecorder()
					host.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil))
					var out struct {
						Compiled, Success bool
						Logs              string
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK || !out.Compiled || !out.Success {
						t.Fatalf("Tooling GET HTTP %d: %s", rec.Code, rec.Body.String())
					}
					got = strings.Split(out.Logs, "|")
				} else {
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: "v" + api})
					if err != nil {
						t.Fatal(err)
					}
					machine := host.runtime.CloneRuntime(nil)
					state := org.Clone()
					machine.SetOrg(&state)
					result, _, err := dap.NewHandler(dap.Snapshot{}).ExecuteToBreakpoint(machine, program)
					if err != nil {
						t.Fatal(err)
					}
					if len(result.Debug) != 1 {
						t.Fatalf("unexpected debugger output %q", result.Debug)
					}
					got = strings.Split(result.Debug[0], "|")
				}
				if len(got) != len(cases) {
					t.Fatalf("got %v, want %d observations", got, len(cases))
				}
				var assertions strings.Builder
				for i, name := range cases {
					line := expected[api+"/"+route][name]
					if line == 0 {
						t.Fatalf("missing native capture for %s", name)
					}
					want := rows[line-1][3]
					citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/%s/org.tsv:%d %s %s", name, family, line, route, api)
					t.Log(citation)
					if got[i] != want {
						t.Errorf("%s: got %q, want %q", citation, got[i], want)
					}
					if route == "apex-debug-log" {
						fmt.Fprintf(&assertions, "System.assertEquals('%s', outcomes[%d], '%s');\n", want, i, citation)
					}
				}
				if route == "apex-debug-log" {
					// The CLI captures these values from Apex SOAP. Check each
					// observation through that versioned HTTP endpoint as well.
					code := string(source) + "\nfor (String value : outcomes) { System.debug(value); }\n" + assertions.String()
					request := soapEnvelope(`<executeAnonymous xmlns="` + apexSOAPNamespace + `"><apexcode>` + html.EscapeString(code) + `</apexcode></executeAnonymous>`)
					request = strings.Replace(request, "<soapenv:Body>", `<soapenv:Header><DebuggingHeader xmlns="`+apexSOAPNamespace+`"><debugLevel>DEBUGONLY</debugLevel></DebuggingHeader></soapenv:Header><soapenv:Body>`, 1)
					rec := httptest.NewRecorder()
					host.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+api+"/local", strings.NewReader(request)))
					if rec.Code != http.StatusOK {
						t.Fatalf("Apex SOAP HTTP %d: %s", rec.Code, rec.Body.String())
					}
					wantNamespace := partnerSOAPNamespace
					if major >= 50 {
						wantNamespace = apexSOAPNamespace
					}
					result := decodeSOAPResult(t, rec.Body.String(), wantNamespace)
					if result["compiled"] != "true" || result["success"] != "true" {
						t.Fatalf("Apex SOAP: %v", result)
					}
					var response struct {
						Log string `xml:"Header>DebuggingInfo>debugLog"`
					}
					if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					log, err := apexlog.Parse(strings.NewReader(response.Log))
					if err != nil {
						t.Fatal(err)
					}
					var values []string
					for _, entry := range log.Entries {
						if entry.Kind == apexlog.EntryUserDebug {
							values = append(values, entry.Data.DebugMessage)
						}
					}
					if !slices.Equal(values, got) {
						t.Errorf("SOAP USER_DEBUG values %q, want %q", values, got)
					}
				}
			})
		}
	}
}
