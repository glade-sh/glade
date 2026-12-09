package gladecli

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
)

const visitsLookupFixture = "../apextest/testdata/conformance/g2p_visits_lookup"

func readVisitsSource(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(visitsLookupFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func visitsLookupServer(t *testing.T, shape, api string) *server.Server {
	t.Helper()
	root := t.TempDir()
	if err := copySelectionFixture("../apextest/testdata/conformance/g2p_visits_lookup_soap/project", root); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	if shape == "developer" {
		p := filepath.Join(root, "config/project-scratch-def.json")
		s, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, p, strings.Replace(string(s), "Enterprise", "Developer", 1))
	}
	n := strings.TrimSuffix(api, ".0")
	for _, c := range []struct{ name, ext, folder, kind string }{
		{"Rest", "cls", "classes", "ApexClass"}, {"Modes", "cls", "classes", "ApexClass"}, {"Queue", "cls", "classes", "ApexClass"}, {"Trig", "trigger", "triggers", "ApexTrigger"},
	} {
		p := filepath.Join(root, "force-app/main/default", c.folder, "G2Visits"+n+c.name+"."+c.ext)
		writeTestFile(t, p, strings.ReplaceAll(readVisitsSource(t, c.name+"."+c.ext+".in"), "VERSION", n))
		writeTestFile(t, p+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", c.kind, api, c.kind))
	}
	org, err := orgForProject(root)
	if err != nil {
		t.Fatal(err)
	}
	assignVisitsLookupGrant(t, &org)
	metadata, err := serverSourceMetadata(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := server.NewWithSource(&org, metadata)
	t.Cleanup(func() { handler.Close() })
	index, err := loadIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	handler.SetProjectIndex(index)
	return handler
}

func visitsLookupSOAP(t *testing.T, h *server.Server, api, source, wantException string) {
	t.Helper()
	rec := httptest.NewRecorder()
	body := `<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/"><Body><executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><apexcode>` + html.EscapeString(source) + `</apexcode></executeAnonymous></Body></Envelope>`
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/services/Soap/s/"+api+"/local", strings.NewReader(body)))
	var decoded struct {
		Result struct {
			Compiled       bool   `xml:"compiled"`
			Success        bool   `xml:"success"`
			Exception      string `xml:"exceptionMessage"`
			CompileProblem string `xml:"compileProblem"`
		} `xml:"Body>executeAnonymousResponse>result"`
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	result := decoded.Result
	if rec.Code != 200 || !result.Compiled || result.Success != (wantException == "") || result.Exception != wantException {
		t.Fatalf("SOAP %s returned HTTP %d, compile problem %q, exception %q, body %s", api, rec.Code, result.CompileProblem, result.Exception, rec.Body)
	}
}

func TestVisitsLookupSavedRoutesNative(t *testing.T) {
	rows := strings.Split(strings.TrimSpace(readVisitsSource(t, "org.tsv")), "\n")
	if len(rows) != 184 {
		t.Fatalf("native rows = %d, want 183", len(rows)-1)
	}
	for _, shape := range []string{"developer", "retail"} {
		for n := 50; n <= 68; n++ {
			api := strconv.Itoa(n) + ".0"
			t.Run(shape+"/"+api, func(t *testing.T) {
				h := visitsLookupServer(t, shape, api)
				for i, line := range rows[1:] {
					cells := strings.Split(line, "\t")
					if len(cells) != 5 {
						t.Fatalf("invalid native row %d", i+2)
					}
					route, key := cells[2], cells[3]
					if cells[0] != shape || cells[1] != api {
						continue
					}
					t.Run(route+"/"+key, func(t *testing.T) {
						t.Logf("NATIVE %s internal/apextest/testdata/conformance/g2p_visits_lookup/org.tsv:%d %s %s", key, i+2, route, api)
						var want []string
						if err := json.Unmarshal([]byte(cells[4]), &want); err != nil {
							t.Fatal(err)
						}
						var source string
						switch route {
						case "apexrest":
							rec := httptest.NewRecorder()
							h.ServeHTTP(rec, httptest.NewRequest("GET", fmt.Sprintf("/services/apexrest/g2visits%d/", n), nil))
							var got []string
							if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != 200 || err != nil || !slices.Equal(got, want) {
								t.Fatalf("Apex REST %d %s, want %v", rec.Code, rec.Body, want)
							}
							return
						case "trigger":
							source = fmt.Sprintf("Account a=new Account(Name='G2VisitsTrigger%d'); insert a; String actual=[SELECT Description FROM Account WHERE Id=:a.Id].Description;", n)
						case "queueable":
							visitsLookupSOAP(t, h, api, fmt.Sprintf("System.enqueueJob(new G2Visits%dQueue());", n), "")
							source = fmt.Sprintf("String actual=[SELECT Description FROM Account WHERE Name='G2VisitsQueue%d' LIMIT 1].Description;", n)
						case "named":
							source = fmt.Sprintf("String actual=JSON.serialize(G2Visits%dModes.%s());", n, key)
						case "soap":
							file := key + ".apex"
							if key == "scalar/control" {
								file = "scalar.apex"
							}
							source = readVisitsSource(t, file)
							if len(want) == 1 && strings.HasPrefix(want[0], "THROW ") {
								visitsLookupSOAP(t, h, api, source, strings.TrimPrefix(want[0], "THROW "))
								return
							}
							source += "\nString actual=JSON.serialize(outcomes);"
						default:
							t.Fatalf("unknown route %q", route)
						}
						source += "\nSystem.assertEquals('" + strings.ReplaceAll(cells[4], `\`, `\\`) + "',actual);"
						visitsLookupSOAP(t, h, api, source, "")
					})
				}
			})
		}
	}
}
